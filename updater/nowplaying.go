package updater

import (
	"fmt"
	"time"

	"github.com/bwmarrin/discordgo"
	"github.com/disgoorg/snowflake/v2"

	"geniemusic/models"
	"geniemusic/utils"
)

// StartProgressUpdater memulai goroutine untuk update progress bar
func StartProgressUpdater(bot *models.Bot, guildID string) {
	bot.Mu.Lock()
	// Hentikan updater lama jika ada
	if stopChan, exists := bot.ProgressUpdaters[guildID]; exists {
		close(stopChan)
	}

	stopChan := make(chan bool)
	bot.ProgressUpdaters[guildID] = stopChan
	bot.Mu.Unlock()

	go func() {
		ticker := time.NewTicker(3 * time.Second)
		defer ticker.Stop()

		for {
			select {
			case <-ticker.C:
				updateNowPlayingMessage(bot, guildID)
			case <-stopChan:
				return
			}
		}
	}()
}

// StopProgressUpdater menghentikan goroutine progress updater
func StopProgressUpdater(bot *models.Bot, guildID string) {
	bot.Mu.Lock()
	defer bot.Mu.Unlock()

	if stopChan, exists := bot.ProgressUpdaters[guildID]; exists {
		close(stopChan)
		delete(bot.ProgressUpdaters, guildID)
	}
}

// updateNowPlayingMessage mengupdate pesan now playing dengan progress terbaru
func updateNowPlayingMessage(bot *models.Bot, guildID string) {
	// Get saved message info
	msgInfo, exists := bot.NowPlayingMessages[guildID]
	if !exists || msgInfo.MessageID == "" {
		return
	}

	// Get current player state
	player := bot.Lavalink.ExistingPlayer(snowflake.MustParse(guildID))
	if player == nil || player.Track == nil {
		return
	}

	track := player.Track
	queue := bot.Queues.Get(guildID)
	volume := bot.Volumes[guildID]
	if volume == 0 {
		volume = 1.0
	}
	volumePercent := int(volume * 100)

	currentPosition := player.Position()
	trackLength := track.Info.Length

	// Generate progress bar (langsung pakai lavalink.Duration)
	progressBar := utils.GenerateProgressBar(currentPosition, trackLength)
	currentTime := utils.FormatTime(currentPosition)
	totalTime := utils.FormatTime(trackLength)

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

	// Create updated embed
	embed := &discordgo.MessageEmbed{
		Title:       "🎶 GenieMusic Player",
		Description: fmt.Sprintf("## [%s](%s)\n\n%s `%s / %s`", track.Info.Title, *track.Info.URI, progressBar, currentTime, totalTime),
		Color:       0x5865F2,
		Thumbnail: &discordgo.MessageEmbedThumbnail{
			URL: *track.Info.ArtworkURL,
		},
		Fields: []*discordgo.MessageEmbedField{
			{Name: "🎤 Author", Value: track.Info.Author, Inline: true},
			{Name: "⏱ Duration", Value: totalTime, Inline: true},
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
				discordgo.Button{Label: loopLabel, Style: discordgo.PrimaryButton, CustomID: "loop_button", Emoji: &discordgo.ComponentEmoji{Name: loopEmoji}},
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
	_, err := bot.Session.ChannelMessageEditComplex(&discordgo.MessageEdit{
		Channel:    msgInfo.ChannelID,
		ID:         msgInfo.MessageID,
		Embeds:     &[]*discordgo.MessageEmbed{embed},
		Components: &buttons,
	})
	if err != nil {
		utils.LogDebug("Failed to update progress: %v", err)
	}
}
