package main

import (
	"context"
	"fmt"
	"os"
	"os/signal"
	"strconv"
	"syscall"
	"time"

	"github.com/bwmarrin/discordgo"
	"github.com/disgoorg/log"
	"github.com/disgoorg/snowflake/v2"
	"github.com/joho/godotenv"

	"github.com/disgoorg/disgolink/v4/disgolink"

	"geniemusic/commands"
	"geniemusic/handlers"
	"geniemusic/lavalinkhandler"
	"geniemusic/models"
	"geniemusic/utils"
)

func main() {
	// ============================================================
	// 1. LOAD ENVIRONMENT VARIABLES
	// ============================================================
	if err := godotenv.Load(); err != nil {
		utils.LogWarning("No .env file found, using system environment variables")
	}

	Token := os.Getenv("TOKEN")
	NodeName := os.Getenv("NODE_NAME")
	NodeAddress := os.Getenv("NODE_ADDRESS")
	NodePassword := os.Getenv("NODE_PASSWORD")
	NodeSecure, _ := strconv.ParseBool(os.Getenv("NODE_SECURE"))

	if Token == "" {
		log.Fatal("❌ TOKEN is not set in .env file")
	}
	utils.LogSuccess("Token loaded successfully (length: %d)", len(Token))

	// ============================================================
	// 2. SETUP LOGGING
	// ============================================================
	logLevel := os.Getenv("LOG_LEVEL")
	switch logLevel {
	case "debug":
		log.SetLevel(log.LevelDebug)
	case "warn":
		log.SetLevel(log.LevelWarn)
	case "error":
		log.SetLevel(log.LevelError)
	default:
		log.SetLevel(log.LevelInfo) // default INFO untuk production
	}
	log.SetFlags(log.LstdFlags | log.Lshortfile)
	utils.LogInfo("========================================")
	utils.LogInfo("Starting Geniemusic Bot v1.1.1")
	utils.LogInfo("DiscordGo Version: %s", discordgo.VERSION)
	utils.LogInfo("========================================")

	// ============================================================
	// 3. INITIALIZE BOT STRUCT
	// ============================================================
	bot := &models.Bot{
		Queues: &models.QueueManager{
			Queues: make(map[string]*models.Queue),
		},
		Volumes:            make(map[string]float64),
		NowPlayingMessages: make(map[string]*models.NowPlayingMessage),
		ProgressUpdaters:   make(map[string]chan bool),
	}
	utils.LogDebug("Bot struct initialized")

	// ============================================================
	// 4. CREATE DISCORD SESSION
	// ============================================================
	utils.LogDebug("Creating Discord session...")
	session, err := discordgo.New("Bot " + Token)
	if err != nil {
		log.Fatal("❌ Error creating Discord session: ", err)
	}
	bot.Session = session
	utils.LogSuccess("Discord session created")

	// Setup intents
	session.State.TrackVoice = true
	session.Identify.Intents = discordgo.IntentGuilds | discordgo.IntentsGuildVoiceStates
	utils.LogDebug("Intents configured: Guilds, VoiceStates")

	// ============================================================
	// 5. CREATE EVENT HANDLERS
	// ============================================================
	voiceHandler := handlers.NewVoiceHandler(bot)
	lavalinkHandler := lavalinkhandler.NewEventHandler(bot)
	utils.LogDebug("Handlers created: VoiceHandler, LavalinkEventHandler")

	// ============================================================
	// 6. REGISTER HANDLERS TO DISCORD
	// ============================================================
	session.AddHandler(func(s *discordgo.Session, i *discordgo.InteractionCreate) {
		onInteractionCreate(bot, s, i)
	})
	session.AddHandler(voiceHandler.OnVoiceStateUpdate)
	session.AddHandler(voiceHandler.OnVoiceServerUpdate)
	utils.LogDebug("Event handlers registered to Discord")

	// ============================================================
	// 7. OPEN DISCORD CONNECTION
	// ============================================================
	utils.LogDebug("Opening Discord connection...")
	if err = session.Open(); err != nil {
		log.Fatal("❌ Error opening Discord connection: ", err)
	}
	defer func() {
		utils.LogInfo("Closing Discord connection...")
		session.Close()
	}()
	utils.LogSuccess("Discord connection opened")

	// ============================================================
	// 8. SET BOT STATUS
	// ============================================================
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
		utils.LogError("Failed to set status: %v", err)
	} else {
		utils.LogInfo("Bot status set to online - Listening to /play")
	}

	// ============================================================
	// 9. REGISTER SLASH COMMANDS
	// ============================================================
	registerCommands(session)
	utils.LogSuccess("Slash commands registered to Discord")

	// ============================================================
	// 10. INITIALIZE LAVALINK CLIENT
	// ============================================================
	bot.Lavalink = disgolink.New(snowflake.MustParse(session.State.User.ID),
		disgolink.WithListenerFunc(lavalinkHandler.OnTrackStart),
		disgolink.WithListenerFunc(lavalinkHandler.OnTrackEnd),
		disgolink.WithListenerFunc(lavalinkHandler.OnTrackException),
		disgolink.WithListenerFunc(lavalinkHandler.OnTrackStuck),
		disgolink.WithListenerFunc(lavalinkHandler.OnWebSocketClosed),
	)
	utils.LogDebug("Lavalink client initialized")

	// ============================================================
	// 11. CONNECT TO LAVALINK NODE
	// ============================================================
	utils.LogInfo("Connecting to Lavalink node: %s", NodeAddress)
	ctx, cancel := context.WithTimeout(context.Background(), 10*time.Second)
	defer cancel()

	node, err := bot.Lavalink.AddNode(ctx, disgolink.NodeConfig{
		Name:     NodeName,
		Address:  NodeAddress,
		Password: NodePassword,
		Secure:   NodeSecure,
	})
	if err != nil {
		log.Fatal("❌ Failed to connect to Lavalink: ", err)
	}
	utils.LogSuccess("Lavalink node connected: %s", NodeName)

	version, err := node.Rest.Version(ctx)
	if err != nil {
		utils.LogError("Failed to get Lavalink version: %v", err)
	} else {
		utils.LogSuccess("Lavalink version: %s", version)
	}

	// ============================================================
	// 12. BOT IS READY
	// ============================================================
	utils.LogSuccess("========================================")
	utils.LogSuccess("🎵 Geniemusic Bot is now running!")
	utils.LogSuccess("📝 Commands: /play, /pause, /skip, /stop, /queue")
	utils.LogSuccess("========================================")

	// ============================================================
	// 13. WAIT FOR SHUTDOWN SIGNAL
	// ============================================================
	s := make(chan os.Signal, 1)
	signal.Notify(s, syscall.SIGINT, syscall.SIGTERM, os.Interrupt)
	<-s

	utils.LogInfo("========================================")
	utils.LogInfo("Shutting down gracefully...")
	utils.LogInfo("Bot stopped")
	utils.LogInfo("========================================")
}

// ============================================================
// HANDLE INTERACTIONS (SLASH COMMANDS & BUTTONS)
// ============================================================
func onInteractionCreate(bot *models.Bot, session *discordgo.Session, event *discordgo.InteractionCreate) {
	// Handle button interactions
	if event.Type == discordgo.InteractionMessageComponent {
		customID := event.MessageComponentData().CustomID
		guildID := event.GuildID

		var responseMessage string

		switch customID {
		case "pause_button":
			commands.Pause(bot, event, discordgo.ApplicationCommandInteractionData{})
			responseMessage = "⏸️ **Paused!** Use `/resume` to continue playing."
		case "resume_button":
			commands.Resume(bot, event, discordgo.ApplicationCommandInteractionData{})
			responseMessage = "▶️ **Resumed!** Playback continued."
		case "skip_button":
			commands.Skip(bot, event, discordgo.ApplicationCommandInteractionData{})
			responseMessage = "⏭️ **Skipped!** Playing next track."
		case "stop_button":
			commands.Stop(bot, event, discordgo.ApplicationCommandInteractionData{})
			responseMessage = "⏹️ **Stopped!** Playback ended."
		case "clear_button":
			commands.ClearQueue(bot, event, discordgo.ApplicationCommandInteractionData{})
			responseMessage = "🗑️ **Queue cleared!** All pending tracks removed."
		case "shuffle_button":
			commands.Shuffle(bot, event, discordgo.ApplicationCommandInteractionData{})
			responseMessage = "🔀 **Queue shuffled!** Order randomized."
		case "loop_button":
			commands.LoopButton(bot, event)
			responseMessage = "🔄 **Loop mode changed!** Check the player for current mode."
		case "vol_up_button":
			commands.VolumeUp(bot, event, discordgo.ApplicationCommandInteractionData{})
			responseMessage = "🔊 **Volume increased!**"
		case "vol_down_button":
			commands.VolumeDown(bot, event, discordgo.ApplicationCommandInteractionData{})
			responseMessage = "🔉 **Volume decreased!**"
		case "playlist_button":
			// Queue sudah ephemeral di fungsi QueueCommand
			commands.QueueCommand(bot, event, discordgo.ApplicationCommandInteractionData{})
			return
		default:
			responseMessage = "❓ Unknown button"
		}

		// Send ephemeral response (hanya user yang klik yang bisa lihat)
		if responseMessage != "" {
			session.InteractionRespond(event.Interaction, &discordgo.InteractionResponse{
				Type: discordgo.InteractionResponseChannelMessageWithSource,
				Data: &discordgo.InteractionResponseData{
					Content: responseMessage,
					Flags:   discordgo.MessageFlagsEphemeral, // <-- INI PENTING
				},
			})
		}

		// Update the now playing embed
		updateNowPlayingEmbed(bot, session, guildID)
		return
	}

	// Handle slash commands
	if event.Type != discordgo.InteractionApplicationCommand {
		return
	}

	data := event.ApplicationCommandData()
	utils.LogCommand(event.Member.User.ID, event.Member.User.Username, data.Name, event.GuildID)

	switch data.Name {
	case "play":
		// Play akan mengirim embed, tidak perlu ephemeral
		if err := commands.Play(bot, event, data); err != nil {
			utils.LogError("Error executing play command: %v", err)
		}
	case "pause":
		if err := commands.Pause(bot, event, data); err != nil {
			utils.LogError("Error executing pause command: %v", err)
		}
		// Kirim ephemeral response
		session.InteractionRespond(event.Interaction, &discordgo.InteractionResponse{
			Type: discordgo.InteractionResponseChannelMessageWithSource,
			Data: &discordgo.InteractionResponseData{
				Content: "⏸️ **Paused!** Use `/resume` to continue playing.",
				Flags:   discordgo.MessageFlagsEphemeral,
			},
		})
	case "resume":
		if err := commands.Resume(bot, event, data); err != nil {
			utils.LogError("Error executing resume command: %v", err)
		}
		session.InteractionRespond(event.Interaction, &discordgo.InteractionResponse{
			Type: discordgo.InteractionResponseChannelMessageWithSource,
			Data: &discordgo.InteractionResponseData{
				Content: "▶️ **Resumed!** Playback continued.",
				Flags:   discordgo.MessageFlagsEphemeral,
			},
		})
	case "skip":
		if err := commands.Skip(bot, event, data); err != nil {
			utils.LogError("Error executing skip command: %v", err)
		}
		session.InteractionRespond(event.Interaction, &discordgo.InteractionResponse{
			Type: discordgo.InteractionResponseChannelMessageWithSource,
			Data: &discordgo.InteractionResponseData{
				Content: "⏭️ **Skipped!** Playing next track.",
				Flags:   discordgo.MessageFlagsEphemeral,
			},
		})
	case "stop":
		if err := commands.Stop(bot, event, data); err != nil {
			utils.LogError("Error executing stop command: %v", err)
		}
		session.InteractionRespond(event.Interaction, &discordgo.InteractionResponse{
			Type: discordgo.InteractionResponseChannelMessageWithSource,
			Data: &discordgo.InteractionResponseData{
				Content: "⏹️ **Stopped!** Playback ended.",
				Flags:   discordgo.MessageFlagsEphemeral,
			},
		})
	case "now-playing":
		if err := commands.NowPlaying(bot, event, data); err != nil {
			utils.LogError("Error executing now-playing command: %v", err)
		}
		// NowPlaying mengirim embed, tidak perlu ephemeral tambahan
	case "queue":
		if err := commands.QueueCommand(bot, event, data); err != nil {
			utils.LogError("Error executing queue command: %v", err)
		}
		// QueueCommand sudah memiliki Flags Ephemeral di dalamnya
	case "clear":
		if err := commands.ClearQueue(bot, event, data); err != nil {
			utils.LogError("Error executing clear command: %v", err)
		}
		session.InteractionRespond(event.Interaction, &discordgo.InteractionResponse{
			Type: discordgo.InteractionResponseChannelMessageWithSource,
			Data: &discordgo.InteractionResponseData{
				Content: "🗑️ **Queue cleared!** All pending tracks removed.",
				Flags:   discordgo.MessageFlagsEphemeral,
			},
		})
	case "shuffle":
		if err := commands.Shuffle(bot, event, data); err != nil {
			utils.LogError("Error executing shuffle command: %v", err)
		}
		session.InteractionRespond(event.Interaction, &discordgo.InteractionResponse{
			Type: discordgo.InteractionResponseChannelMessageWithSource,
			Data: &discordgo.InteractionResponseData{
				Content: "🔀 **Queue shuffled!** Order randomized.",
				Flags:   discordgo.MessageFlagsEphemeral,
			},
		})
	case "loop":
		if err := commands.Loop(bot, event, data); err != nil {
			utils.LogError("Error executing loop command: %v", err)
		}
		session.InteractionRespond(event.Interaction, &discordgo.InteractionResponse{
			Type: discordgo.InteractionResponseChannelMessageWithSource,
			Data: &discordgo.InteractionResponseData{
				Content: "🔄 **Loop mode changed!** Check the player for current mode.",
				Flags:   discordgo.MessageFlagsEphemeral,
			},
		})
	default:
		utils.LogWarning("Unknown slash command: %s", data.Name)
	}
}

// ============================================================
// REGISTER SLASH COMMANDS TO DISCORD
// ============================================================
func registerCommands(s *discordgo.Session) {
	utils.LogDebug("Registering slash commands to Discord...")

	cmdList := []*discordgo.ApplicationCommand{
		{
			Name:        "play",
			Description: "Play a song from YouTube or SoundCloud",
			Options: []*discordgo.ApplicationCommandOption{
				{
					Type:        discordgo.ApplicationCommandOptionString,
					Name:        "query",
					Description: "Song name, URL, or search query",
					Required:    true,
				},
			},
		},
		{
			Name:        "pause",
			Description: "Pause the current song",
		},
		{
			Name:        "resume",
			Description: "Resume the current song",
		},
		{
			Name:        "skip",
			Description: "Skip the current song",
		},
		{
			Name:        "stop",
			Description: "Stop playback and clear queue",
		},
		{
			Name:        "now-playing",
			Description: "Show currently playing song",
		},
		{
			Name:        "queue",
			Description: "Show current song queue",
		},
		{
			Name:        "clear",
			Description: "Clear all queued songs",
		},
		{
			Name:        "shuffle",
			Description: "Shuffle the song queue",
		},
		{
			Name:        "loop",
			Description: "Toggle or set loop mode",
			Options: []*discordgo.ApplicationCommandOption{
				{
					Type:        discordgo.ApplicationCommandOptionString,
					Name:        "mode",
					Description: "Loop mode: off, track, or queue",
					Required:    false,
					Choices: []*discordgo.ApplicationCommandOptionChoice{
						{Name: "Off (Normal playback)", Value: "off"},
						{Name: "Single Track (repeat current)", Value: "track"},
						{Name: "Full Queue (repeat all)", Value: "queue"},
					},
				},
			},
		},
	}

	successCount := 0
	for _, cmd := range cmdList {
		_, err := s.ApplicationCommandCreate(s.State.User.ID, "", cmd)
		if err != nil {
			utils.LogError("Failed to create command %s: %v", cmd.Name, err)
		} else {
			utils.LogDebug("Command registered: /%s", cmd.Name)
			successCount++
		}
	}

	utils.LogSuccess("Registered %d/%d slash commands", successCount, len(cmdList))
}

// updateNowPlayingEmbed - Update embed now playing yang sudah ada
func updateNowPlayingEmbed(bot *models.Bot, session *discordgo.Session, guildID string) {
	// Get saved message info
	msgInfo, exists := bot.NowPlayingMessages[guildID]
	if !exists || msgInfo.MessageID == "" {
		utils.LogDebug("No saved now playing message for guild %s, skipping update", guildID)
		return
	}

	// Get current player state
	player := bot.Lavalink.ExistingPlayer(snowflake.MustParse(guildID))
	if player == nil || player.Track == nil {
		utils.LogDebug("No active player for guild %s, skipping update", guildID)
		return
	}

	track := player.Track
	queue := bot.Queues.Get(guildID)
	volume := bot.Volumes[guildID]
	if volume == 0 {
		volume = 1.0
	}
	volumePercent := int(volume * 100)

	// Get loop mode emoji
	loopEmoji := "🔁"
	loopLabel := "Loop"
	switch queue.Type {
	case models.QueueTypeRepeatTrack:
		loopEmoji = "🔁"
		loopLabel = "Loop Track"
	case models.QueueTypeRepeatQueue:
		loopEmoji = "🔁"
		loopLabel = "Loop Queue"
	}

	// Get status
	statusEmoji := "▶️"
	statusText := "Playing"
	if player.Paused {
		statusEmoji = "⏸️"
		statusText = "Paused"
	}

	// Get current position
	currentPosition := player.Position()

	// Create progress bar
	progress := 0
	if track.Info.Length > 0 {
		progress = int(float64(currentPosition) / float64(track.Info.Length) * 20)
	}
	if progress > 20 {
		progress = 20
	}
	progressBar := ""
	for i := 0; i < 20; i++ {
		if i < progress {
			progressBar += "●"
		} else {
			progressBar += "▱"
		}
	}

	// Create updated embed
	embed := &discordgo.MessageEmbed{
		Title:       "🎶 GenieMusic Player",
		Description: fmt.Sprintf("## [%s](%s)\n\n%s `%s / %s`", track.Info.Title, *track.Info.URI, progressBar, utils.FormatDuration(currentPosition), utils.FormatDuration(track.Info.Length)),
		Color:       0x5865F2,
		Thumbnail: &discordgo.MessageEmbedThumbnail{
			URL: *track.Info.ArtworkURL,
		},
		Fields: []*discordgo.MessageEmbedField{
			{Name: "🎤 Author", Value: track.Info.Author, Inline: true},
			{Name: "⏱ Duration", Value: utils.FormatDuration(track.Info.Length), Inline: true},
			{Name: "📋 Queue", Value: fmt.Sprintf("%d songs", len(queue.Tracks)), Inline: true},
			{Name: "🔊 Volume", Value: fmt.Sprintf("%d%%", volumePercent), Inline: true},
			{Name: "🎵 Status", Value: fmt.Sprintf("%s %s", statusEmoji, statusText), Inline: true},
			{Name: "🔁 Mode", Value: fmt.Sprintf("%s %s", loopEmoji, queue.Type), Inline: true},
		},
		Footer: &discordgo.MessageEmbedFooter{
			Text: "geniemetrix.com • High Quality Audio",
		},
		Timestamp: time.Now().Format(time.RFC3339),
	}

	// Create buttons
	buttons := []discordgo.MessageComponent{
		discordgo.ActionsRow{
			Components: []discordgo.MessageComponent{
				discordgo.Button{Label: "⏸️ Pause", Style: discordgo.SecondaryButton, CustomID: "pause_button"},
				discordgo.Button{Label: "▶️ Resume", Style: discordgo.SuccessButton, CustomID: "resume_button"},
				discordgo.Button{Label: "⏭️ Skip", Style: discordgo.SecondaryButton, CustomID: "skip_button"},
				discordgo.Button{Label: "⏹️ Stop", Style: discordgo.DangerButton, CustomID: "stop_button"},
			},
		},
		discordgo.ActionsRow{
			Components: []discordgo.MessageComponent{
				discordgo.Button{Label: "📋 Queue", Style: discordgo.SecondaryButton, CustomID: "playlist_button"},
				discordgo.Button{Label: "🔀 Shuffle", Style: discordgo.SecondaryButton, CustomID: "shuffle_button"},
				discordgo.Button{Label: loopLabel, Style: discordgo.PrimaryButton, CustomID: "loop_button"},
				discordgo.Button{Label: "🗑️ Clear", Style: discordgo.SecondaryButton, CustomID: "clear_button"},
			},
		},
		discordgo.ActionsRow{
			Components: []discordgo.MessageComponent{
				discordgo.Button{Label: "🔉 Vol -", Style: discordgo.PrimaryButton, CustomID: "vol_down_button"},
				discordgo.Button{Label: "🔊 Vol +", Style: discordgo.PrimaryButton, CustomID: "vol_up_button"},
			},
		},
	}

	// Edit the existing message
	_, err := session.ChannelMessageEditComplex(&discordgo.MessageEdit{
		Channel:    msgInfo.ChannelID,
		ID:         msgInfo.MessageID,
		Embeds:     &[]*discordgo.MessageEmbed{embed},
		Components: &buttons,
	})
	if err != nil {
		utils.LogError("Failed to update now playing message for guild %s: %v", guildID, err)
	} else {
		utils.LogDebug("Updated now playing message for guild %s", guildID)
	}
}
