package commands

import (
	"context"
	"fmt"
	"regexp"
	"time"

	"github.com/bwmarrin/discordgo"
	"github.com/disgoorg/snowflake/v2"

	"github.com/disgoorg/disgolink/v4/disgolink"
	"github.com/disgoorg/disgolink/v4/lavalink"

	"geniemusic/models"
	"geniemusic/updater"
	"geniemusic/utils"
)

var (
	urlPattern    = regexp.MustCompile("^https?://[-a-zA-Z0-9+&@#/%?=~_|!:,.;]*[-a-zA-Z0-9+&@#/%=~_|]?")
	searchPattern = regexp.MustCompile(`^(.{2})search:(.+)`)
)

func Play(bot *models.Bot, event *discordgo.InteractionCreate, data discordgo.ApplicationCommandInteractionData) error {
	identifier := data.Options[0].StringValue()
	userName := event.Member.User.Username
	guildID := event.GuildID

	utils.LogCommand(event.Member.User.ID, userName, "play", guildID)

	if !urlPattern.MatchString(identifier) && !searchPattern.MatchString(identifier) {
		identifier = lavalink.SearchTypeYouTube.Apply(identifier)
	}

	// Get user voice state
	voiceState, err := bot.Session.State.VoiceState(event.GuildID, event.Member.User.ID)
	if err != nil {
		return bot.Session.InteractionRespond(event.Interaction, &discordgo.InteractionResponse{
			Type: discordgo.InteractionResponseChannelMessageWithSource,
			Data: &discordgo.InteractionResponseData{
				Content: fmt.Sprintf("❌ Error: `%s`", err),
				Flags:   discordgo.MessageFlagsEphemeral,
			},
		})
	}

	if voiceState == nil || voiceState.ChannelID == "" {
		return bot.Session.InteractionRespond(event.Interaction, &discordgo.InteractionResponse{
			Type: discordgo.InteractionResponseChannelMessageWithSource,
			Data: &discordgo.InteractionResponseData{
				Content: "❌ You need to be in a voice channel first!",
				Flags:   discordgo.MessageFlagsEphemeral,
			},
		})
	}

	// Defer response
	if err := bot.Session.InteractionRespond(event.Interaction, &discordgo.InteractionResponse{
		Type: discordgo.InteractionResponseDeferredChannelMessageWithSource,
	}); err != nil {
		return err
	}

	player := bot.Lavalink.Player(snowflake.MustParse(event.GuildID))
	queue := bot.Queues.Get(event.GuildID)

	ctx, cancel := context.WithTimeout(context.Background(), 10*time.Second)
	defer cancel()

	var toPlay *lavalink.Track
	bot.Lavalink.BestNode().Rest.LoadTracksHandler(ctx, identifier, disgolink.NewTrackLoadingResultHandler(
		// Single track
		func(track lavalink.Track) {
			if player.Track == nil {
				toPlay = &track
				sendNowPlayingEmbed(bot, event, track, queue, guildID)
			} else {
				queue.Add(track)
				// Ephemeral response using FollowupMessageCreate
				bot.Session.FollowupMessageCreate(event.Interaction, true, &discordgo.WebhookParams{
					Content: fmt.Sprintf("✅ **Added to queue:** %s", track.Info.Title),
				})
			}
		},
		// Playlist
		func(playlist lavalink.Playlist) {
			if player.Track == nil {
				toPlay = &playlist.Tracks[0]
				queue.Add(playlist.Tracks[1:]...)
				sendNowPlayingEmbed(bot, event, playlist.Tracks[0], queue, guildID)
			} else {
				queue.Add(playlist.Tracks...)
				// Ephemeral response using FollowupMessageCreate
				bot.Session.FollowupMessageCreate(event.Interaction, true, &discordgo.WebhookParams{
					Content: fmt.Sprintf("📀 **Added playlist:** %s (%d tracks)", playlist.Info.Name, len(playlist.Tracks)),
				})
			}
		},
		// Search result
		func(tracks []lavalink.Track) {
			if player.Track == nil {
				toPlay = &tracks[0]
				sendNowPlayingEmbed(bot, event, tracks[0], queue, guildID)
			} else {
				queue.Add(tracks[0])
				// Ephemeral response using FollowupMessageCreate
				bot.Session.FollowupMessageCreate(event.Interaction, true, &discordgo.WebhookParams{
					Content: fmt.Sprintf("✅ **Added to queue:** %s", tracks[0].Info.Title),
				})
			}
		},
		// No results
		func() {
			bot.Session.FollowupMessageCreate(event.Interaction, true, &discordgo.WebhookParams{
				Content: fmt.Sprintf("❌ **Nothing found for:** `%s`", identifier),
			})
		},
		// Error
		func(err error) {
			utils.LogError("Error loading track: %v", err)
			bot.Session.FollowupMessageCreate(event.Interaction, true, &discordgo.WebhookParams{
				Content: fmt.Sprintf("❌ **Error:** `%s`", err),
			})
		},
	))

	if toPlay == nil {
		return nil
	}

	// Join voice channel
	voice, _ := bot.Session.State.VoiceState(event.GuildID, bot.Session.State.User.ID)

	if voice != nil && voice.ChannelID != "" && voice.ChannelID != voiceState.ChannelID {
		bot.Session.ChannelVoiceJoinManual(event.GuildID, "", false, false)
		time.Sleep(500 * time.Millisecond)
	}

	if voice == nil || voice.ChannelID != voiceState.ChannelID {
		if err = bot.Session.ChannelVoiceJoinManual(event.GuildID, voiceState.ChannelID, false, false); err != nil {
			return err
		}
	}

	return player.Update(context.TODO(), disgolink.WithTrack(*toPlay))
}

// sendNowPlayingEmbed - Fungsi untuk mengirim embed dengan buttons
func sendNowPlayingEmbed(bot *models.Bot, event *discordgo.InteractionCreate, track lavalink.Track, queue *models.Queue, guildID string) {
	// Get current volume
	volume := bot.Volumes[guildID]
	if volume == 0 {
		volume = 1.0
	}
	volumePercent := int(volume * 100)

	// Get current loop mode emoji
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

	// Get status emoji (playing/paused)
	player := bot.Lavalink.ExistingPlayer(snowflake.MustParse(guildID))
	statusEmoji := "▶️"
	statusText := "Playing"
	if player != nil && player.Paused {
		statusEmoji = "⏸️"
		statusText = "Paused"
	}

	// Create embed
	embed := &discordgo.MessageEmbed{
		Title:       "🎶 GenieMusic Player",
		Description: fmt.Sprintf("## [%s](%s)\n\n▱▱▱▱▱▱▱▱▱▱ `0:00 / %s`", track.Info.Title, *track.Info.URI, utils.FormatDuration(track.Info.Length)),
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

	// Send response and save message info
	_, err := bot.Session.InteractionResponseEdit(event.Interaction, &discordgo.WebhookEdit{
		Embeds:     &[]*discordgo.MessageEmbed{embed},
		Components: &buttons,
	})

	if err == nil {
		// Get the message that was just sent
		resp, err := bot.Session.InteractionResponse(event.Interaction)
		if err == nil && resp != nil {
			bot.NowPlayingMessages[guildID] = &models.NowPlayingMessage{
				ChannelID: resp.ChannelID,
				MessageID: resp.ID,
			}
			utils.LogDebug("Saved now playing message for guild %s: %s", guildID, resp.ID)
			// Start progress updater
			updater.StartProgressUpdater(bot, guildID)
		}
	}
}
