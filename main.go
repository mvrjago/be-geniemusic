package main

import (
	"context"
	"fmt"
	"os"
	"os/signal"
	"regexp"
	"strconv"
	"syscall"
	"time"

	"github.com/bwmarrin/discordgo"
	"github.com/disgoorg/log"
	"github.com/disgoorg/snowflake/v2"
	"github.com/joho/godotenv"

	"github.com/disgoorg/disgolink/v4/disgolink"
	"github.com/disgoorg/disgolink/v4/lavalink"
)

var (
	urlPattern    = regexp.MustCompile("^https?://[-a-zA-Z0-9+&@#/%?=~_|!:,.;]*[-a-zA-Z0-9+&@#/%=~_|]?")
	searchPattern = regexp.MustCompile(`^(.{2})search:(.+)`)
)

type Bot struct {
	Session  *discordgo.Session
	Lavalink *disgolink.Client
	Handlers map[string]func(event *discordgo.InteractionCreate, data discordgo.ApplicationCommandInteractionData) error
	Queues   *QueueManager
	Volumes  map[string]float64
}

func main() {
	if err := godotenv.Load(); err != nil {
		log.Warn("No .env file found, using system environment variables")
	}

	Token := os.Getenv("TOKEN")
	NodeName := os.Getenv("NODE_NAME")
	NodeAddress := os.Getenv("NODE_ADDRESS")
	NodePassword := os.Getenv("NODE_PASSWORD")
	NodeSecure, _ := strconv.ParseBool(os.Getenv("NODE_SECURE"))

	if Token == "" {
		log.Fatal("TOKEN is not set in .env file. Please check your .env file.")
	}
	log.Info("Token loaded successfully (length: ", len(Token), ")")

	log.SetFlags(log.LstdFlags | log.Lshortfile)
	log.SetLevel(log.LevelInfo)
	log.Info("Starting Geniemusic Bot")
	log.Info("Geniemusic Version: ", discordgo.VERSION)
	log.Info("Geniemusic Version: ", disgolink.Version)

	b := &Bot{
		Queues: &QueueManager{
			queues: make(map[string]*Queue),
		},
		Volumes: make(map[string]float64),
	}

	session, err := discordgo.New("Bot " + Token)
	if err != nil {
		log.Fatal("Error creating Discord session: ", err)
	}
	b.Session = session

	session.State.TrackVoice = true
	session.Identify.Intents = discordgo.IntentGuilds | discordgo.IntentsGuildVoiceStates

	session.AddHandler(b.onApplicationCommand)
	session.AddHandler(b.onVoiceStateUpdate)
	session.AddHandler(b.onVoiceServerUpdate)

	if err = session.Open(); err != nil {
		log.Fatal("Error opening Discord connection: ", err)
	}
	defer session.Close()

	err = session.UpdateStatusComplex(discordgo.UpdateStatusData{
		Activities: []*discordgo.Activity{
			{
				Name: "/play",
				Type: discordgo.ActivityTypeListening,
			},
		},
		Status: "online",
	})

	if err != nil {
		log.Error("failed to set status: ", err)
	}

	if err != nil {
		log.Error("failed to set status: ", err)
	}

	registerCommands(session)

	b.Lavalink = disgolink.New(snowflake.MustParse(session.State.User.ID),
		disgolink.WithListenerFunc(b.onTrackStart),
		disgolink.WithListenerFunc(b.onTrackEnd),
		disgolink.WithListenerFunc(b.onTrackException),
		disgolink.WithListenerFunc(b.onTrackStuck),
		disgolink.WithListenerFunc(b.onWebSocketClosed),
	)
	b.Handlers = map[string]func(event *discordgo.InteractionCreate, data discordgo.ApplicationCommandInteractionData) error{
		"play":        b.play,
		"pause":       b.pause,
		"now-playing": b.nowPlaying,
		"stop":        b.stop,
		"queue":       b.queue,
		"clear-queue": b.clearQueue,
		"queue-type":  b.queueType,
		"shuffle":     b.shuffle,
	}

	ctx, cancel := context.WithTimeout(context.Background(), 10*time.Second)
	defer cancel()
	node, err := b.Lavalink.AddNode(ctx, disgolink.NodeConfig{
		Name:     NodeName,
		Address:  NodeAddress,
		Password: NodePassword,
		Secure:   NodeSecure,
	})
	if err != nil {
		log.Fatal("Failed to connect to Lavalink: ", err)
	}
	version, err := node.Rest.Version(ctx)
	if err != nil {
		log.Fatal("Failed to get Lavalink version: ", err)
	}
	log.Infof("Node Version: %s", version)

	s := make(chan os.Signal, 1)
	signal.Notify(s, syscall.SIGINT, syscall.SIGTERM, os.Interrupt)
	<-s
}

func (b *Bot) onApplicationCommand(session *discordgo.Session, event *discordgo.InteractionCreate) {
	if event.Type == discordgo.InteractionMessageComponent {

		data := event.MessageComponentData()

		switch data.CustomID {

		case "pause_button":

			player := b.Lavalink.ExistingPlayer(snowflake.MustParse(event.GuildID))
			if player == nil {
				return
			}

			_ = b.Session.InteractionRespond(event.Interaction, &discordgo.InteractionResponse{
				Type: discordgo.InteractionResponseDeferredMessageUpdate,
			})

			err := player.Update(
				context.TODO(),
				disgolink.WithPaused(!player.Paused),
			)

			if err != nil {
				log.Error("error handling pause button: ", err)
			}

			return

		case "skip_button":

			player := b.Lavalink.ExistingPlayer(
				snowflake.MustParse(event.GuildID),
			)

			if player == nil {
				return
			}

			queue := b.Queues.Get(event.GuildID)
			if queue == nil {
				return
			}

			_ = b.Session.InteractionRespond(
				event.Interaction,
				&discordgo.InteractionResponse{
					Type: discordgo.InteractionResponseDeferredMessageUpdate,
				},
			)

			nextTrack, ok := queue.Next()

			if !ok {

				queue.Clear()

				b.Lavalink.RemovePlayer(
					snowflake.MustParse(event.GuildID),
				)

				err := b.Session.ChannelVoiceJoinManual(
					event.GuildID,
					"",
					false,
					false,
				)

				if err != nil {
					log.Error("error disconnecting voice: ", err)
				}

				return
			}

			err := player.Update(
				context.TODO(),
				disgolink.WithPaused(false),
				disgolink.WithTrack(nextTrack),
			)

			if err != nil {
				log.Error("error skipping track: ", err)
			}

			return

		case "playlist_button":

			queue := b.Queues.Get(event.GuildID)
			if queue == nil {
				return
			}

			if len(queue.Tracks) == 0 {

				_ = b.Session.InteractionRespond(event.Interaction, &discordgo.InteractionResponse{
					Type: discordgo.InteractionResponseChannelMessageWithSource,
					Data: &discordgo.InteractionResponseData{
						Content: "No tracks in queue",
						Flags:   discordgo.MessageFlagsEphemeral,
					},
				})

				return
			}

			var tracks string

			for i, track := range queue.Tracks {
				tracks += fmt.Sprintf(
					"%d. [%s](%s)\n",
					i+1,
					track.Info.Title,
					*track.Info.URI,
				)
			}

			_ = b.Session.InteractionRespond(event.Interaction, &discordgo.InteractionResponse{
				Type: discordgo.InteractionResponseChannelMessageWithSource,
				Data: &discordgo.InteractionResponseData{
					Content: fmt.Sprintf("📋 Queue:\n\n%s", tracks),
					Flags:   discordgo.MessageFlagsEphemeral,
				},
			})

			return
		case "stop_button":

			player := b.Lavalink.ExistingPlayer(snowflake.MustParse(event.GuildID))
			if player == nil {
				return
			}

			queue := b.Queues.Get(event.GuildID)
			if queue != nil {
				queue.Clear()
			}

			delete(b.Volumes, event.GuildID)

			err := player.Update(
				context.TODO(),
				disgolink.WithEncodedTrack(""),
			)

			if err != nil {
				log.Error("error stopping player: ", err)
			}

			b.Lavalink.RemovePlayer(snowflake.MustParse(event.GuildID))

			err = b.Session.ChannelVoiceJoinManual(
				event.GuildID,
				"",
				false,
				false,
			)

			if err != nil {
				log.Error("error disconnecting voice: ", err)
			}

			_ = b.Session.InteractionRespond(event.Interaction, &discordgo.InteractionResponse{
				Type: discordgo.InteractionResponseChannelMessageWithSource,
				Data: &discordgo.InteractionResponseData{
					Content: "⏹️ Music stopped and disconnected.",
					Flags:   discordgo.MessageFlagsEphemeral,
				},
			})

			return

		case "vol_up_button":

			player := b.Lavalink.ExistingPlayer(snowflake.MustParse(event.GuildID))
			if player == nil {
				return
			}

			currentVolume := b.Volumes[event.GuildID]

			if currentVolume == 0 {
				currentVolume = 1.0
			}
			currentVolume += 0.1

			b.Volumes[event.GuildID] = currentVolume

			volume := lavalink.Volume(currentVolume)

			filters := lavalink.Filters{
				Volume: &volume,
			}

			err := player.Update(
				context.TODO(),
				disgolink.WithFilters(filters),
			)

			if err != nil {
				log.Error("error increasing volume: ", err)
				return
			}

			percent := int(currentVolume * 100)

			_ = b.Session.InteractionRespond(event.Interaction, &discordgo.InteractionResponse{
				Type: discordgo.InteractionResponseChannelMessageWithSource,
				Data: &discordgo.InteractionResponseData{
					Content: fmt.Sprintf("🔊 Volume changed to `%d%%`", percent),
					Flags:   discordgo.MessageFlagsEphemeral,
				},
			})

			return

		case "vol_down_button":

			player := b.Lavalink.ExistingPlayer(snowflake.MustParse(event.GuildID))
			if player == nil {
				return
			}

			currentVolume := b.Volumes[event.GuildID]

			if currentVolume == 0 {
				currentVolume = 1.0
			}
			currentVolume -= 0.1

			b.Volumes[event.GuildID] = currentVolume

			volume := lavalink.Volume(currentVolume)

			filters := lavalink.Filters{
				Volume: &volume,
			}

			err := player.Update(
				context.TODO(),
				disgolink.WithFilters(filters),
			)

			if err != nil {
				log.Error("error decreasing volume: ", err)
				return
			}

			percent := int(currentVolume * 100)

			_ = b.Session.InteractionRespond(event.Interaction, &discordgo.InteractionResponse{
				Type: discordgo.InteractionResponseChannelMessageWithSource,
				Data: &discordgo.InteractionResponseData{
					Content: fmt.Sprintf("🔉 Volume changed to `%d%%`", percent),
					Flags:   discordgo.MessageFlagsEphemeral,
				},
			})

			return
		}
	}
	data := event.ApplicationCommandData()

	handler, ok := b.Handlers[data.Name]
	if !ok {
		log.Info("unknown command: ", data.Name)
		return
	}

	if err := handler(event, data); err != nil {
		log.Error("error handling command: ", err)
	}
}

func (b *Bot) onVoiceStateUpdate(session *discordgo.Session, event *discordgo.VoiceStateUpdate) {
	if event.UserID != session.State.User.ID {
		return
	}

	var channelID *snowflake.ID
	if event.ChannelID != "" {
		id := snowflake.MustParse(event.ChannelID)
		channelID = &id
	}
	b.Lavalink.OnVoiceStateUpdate(context.TODO(), snowflake.MustParse(event.GuildID), channelID, event.SessionID)
	if event.ChannelID == "" {
		b.Queues.Delete(event.GuildID)
	}
}

func (b *Bot) onVoiceServerUpdate(session *discordgo.Session, event *discordgo.VoiceServerUpdate) {
	b.Lavalink.OnVoiceServerUpdate(context.TODO(), snowflake.MustParse(event.GuildID), event.Token, event.Endpoint)
}
