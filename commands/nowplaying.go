package commands

import (
	"fmt"
	"time"

	"github.com/bwmarrin/discordgo"
	"github.com/disgoorg/disgolink/v4/lavalink"
	"github.com/disgoorg/snowflake/v2"

	"geniemusic/models"
)

func NowPlaying(bot *models.Bot, event *discordgo.InteractionCreate, data discordgo.ApplicationCommandInteractionData) error {
	player := bot.Lavalink.ExistingPlayer(snowflake.MustParse(event.GuildID))
	if player == nil {
		return bot.Session.InteractionRespond(event.Interaction, &discordgo.InteractionResponse{
			Type: discordgo.InteractionResponseChannelMessageWithSource,
			Data: &discordgo.InteractionResponseData{
				Content: "No player found",
			},
		})
	}

	track := player.Track
	if track == nil {
		return bot.Session.InteractionRespond(event.Interaction, &discordgo.InteractionResponse{
			Type: discordgo.InteractionResponseChannelMessageWithSource,
			Data: &discordgo.InteractionResponseData{
				Content: "No track playing",
			},
		})
	}

	queue := bot.Queues.Get(event.GuildID)
	volume := bot.Volumes[event.GuildID]
	if volume == 0 {
		volume = 1.0
	}
	volumePercent := int(volume * 100)

	// Get current position
	currentPosition := player.Position()

	// Get loop mode emoji
	loopEmoji := "🔁"
	loopLabel := "Loop"
	switch queue.Type {
	case models.QueueTypeRepeatTrack:
		loopEmoji = "🔂"
		loopLabel = "Loop Track"
	case models.QueueTypeRepeatQueue:
		loopEmoji = "🔁🔄"
		loopLabel = "Loop Queue"
	}

	// Get status
	statusEmoji := "▶️"
	statusText := "Playing"
	if player.Paused {
		statusEmoji = "⏸️"
		statusText = "Paused"
	}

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

	embed := &discordgo.MessageEmbed{
		Title:       "🎶 GenieMusic Player",
		Description: fmt.Sprintf("## [%s](%s)\n\n%s `%s / %s`", track.Info.Title, *track.Info.URI, progressBar, formatDuration(currentPosition), formatDuration(track.Info.Length)),
		Color:       0x5865F2,
		Thumbnail: &discordgo.MessageEmbedThumbnail{
			URL: *track.Info.ArtworkURL,
		},
		Fields: []*discordgo.MessageEmbedField{
			{Name: "🎤 Author", Value: track.Info.Author, Inline: true},
			{Name: "⏱ Duration", Value: formatDuration(track.Info.Length), Inline: true},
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

	// Create buttons - layout sama dengan play embed
	buttons := []discordgo.MessageComponent{
		// Row 1: Pause, Resume, Skip, Stop
		discordgo.ActionsRow{
			Components: []discordgo.MessageComponent{
				discordgo.Button{
					Label:    "Pause",
					Style:    discordgo.SecondaryButton,
					CustomID: "pause_button",
					Emoji:    &discordgo.ComponentEmoji{Name: "⏸️ Pause"},
				},
				discordgo.Button{
					Label:    "Resume",
					Style:    discordgo.SuccessButton,
					CustomID: "resume_button",
					Emoji:    &discordgo.ComponentEmoji{Name: "▶️ Resume"},
				},
				discordgo.Button{
					Label:    "Skip",
					Style:    discordgo.SecondaryButton,
					CustomID: "skip_button",
					Emoji:    &discordgo.ComponentEmoji{Name: "⏭️ Skip"},
				},
				discordgo.Button{
					Label:    "Stop",
					Style:    discordgo.DangerButton,
					CustomID: "stop_button",
					Emoji:    &discordgo.ComponentEmoji{Name: "⏹️ Stop"},
				},
			},
		},
		// Row 2: Queue, Shuffle, Loop, Clear
		discordgo.ActionsRow{
			Components: []discordgo.MessageComponent{
				discordgo.Button{
					Label:    "Queue",
					Style:    discordgo.SecondaryButton,
					CustomID: "playlist_button",
					Emoji:    &discordgo.ComponentEmoji{Name: "📋 Queue"},
				},
				discordgo.Button{
					Label:    "Shuffle",
					Style:    discordgo.SecondaryButton,
					CustomID: "shuffle_button",
					Emoji:    &discordgo.ComponentEmoji{Name: "🔀 Shuffle"},
				},
				discordgo.Button{
					Label:    loopLabel,
					Style:    discordgo.PrimaryButton,
					CustomID: "loop_button",
					Emoji:    &discordgo.ComponentEmoji{Name: loopEmoji},
				},
				discordgo.Button{
					Label:    "Clear",
					Style:    discordgo.SecondaryButton,
					CustomID: "clear_button",
					Emoji:    &discordgo.ComponentEmoji{Name: "🗑️ Clear"},
				},
			},
		},
		// Row 3: Vol -, Vol +
		discordgo.ActionsRow{
			Components: []discordgo.MessageComponent{
				discordgo.Button{
					Label:    "Vol -",
					Style:    discordgo.PrimaryButton,
					CustomID: "vol_down_button",
					Emoji:    &discordgo.ComponentEmoji{Name: "🔉 Vol -"},
				},
				discordgo.Button{
					Label:    "Vol +",
					Style:    discordgo.PrimaryButton,
					CustomID: "vol_up_button",
					Emoji:    &discordgo.ComponentEmoji{Name: "🔊 Vol +"},
				},
			},
		},
	}

	return bot.Session.InteractionRespond(event.Interaction, &discordgo.InteractionResponse{
		Type: discordgo.InteractionResponseChannelMessageWithSource,
		Data: &discordgo.InteractionResponseData{
			Embeds:     []*discordgo.MessageEmbed{embed},
			Components: buttons,
		},
	})
}

func formatDuration(duration lavalink.Duration) string {
	if duration == 0 {
		return "0:00"
	}
	minutes := duration.Minutes()
	seconds := duration.SecondsPart()
	return fmt.Sprintf("%d:%02d", minutes, seconds)
}
