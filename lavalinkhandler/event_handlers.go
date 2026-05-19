package lavalinkhandler

import (
	"context"
	"fmt"
	"time"

	"github.com/bwmarrin/discordgo"
	"github.com/disgoorg/snowflake/v2"

	"github.com/disgoorg/disgolink/v4/disgolink"
	"github.com/disgoorg/disgolink/v4/lavalink"

	"geniemusic/models"
	"geniemusic/utils"
)

type EventHandler struct {
	Bot *models.Bot
}

func NewEventHandler(bot *models.Bot) *EventHandler {
	return &EventHandler{Bot: bot}
}

// OnTrackStart handles track start events
// OnTrackStart handles track start events
func (eh *EventHandler) OnTrackStart(event disgolink.PlayerTrackStartEvent) {
	utils.LogSuccess("🎵 TRACK START | Title: %s | Artist: %s | Guild: %s",
		event.Track.Info.Title,
		event.Track.Info.Author,
		event.GuildID)

	guildID := event.GuildID.String()
	eh.sendNewNowPlayingMessage(guildID, event.Track)

	// Cancel auto-leave timer
	eh.cancelAutoLeaveTimer(guildID)

	// Start fallback auto-next timer berdasarkan durasi lagu
	durationMs := int64(event.Track.Info.Length)
	go eh.startAutoNextTimer(guildID, event.Track.Info.Title, durationMs)
}

// startAutoNextTimer adalah fallback jika OnTrackEnd tidak terpanggil
func (eh *EventHandler) startAutoNextTimer(guildID string, trackTitle string, durationMs int64) {
	// Durasi lagu dalam milliseconds + 2 detik buffer
	waitTime := time.Duration(durationMs)*time.Millisecond + 2*time.Second

	utils.LogDebug("Auto-next timer started for track '%s' - will fire in %v", trackTitle, waitTime)

	time.Sleep(waitTime)

	// Cek apakah bot masih di voice channel dan player masih ada
	player := eh.Bot.Lavalink.ExistingPlayer(snowflake.MustParse(guildID))
	if player == nil || player.Track == nil {
		utils.LogDebug("Auto-next timer: No active player for guild %s", guildID)
		return
	}

	// Cek apakah track yang sedang diputar masih sama
	currentTrack := player.Track
	if currentTrack == nil || currentTrack.Info.Title != trackTitle {
		utils.LogDebug("Auto-next timer: Track already changed for guild %s", guildID)
		return
	}

	// Hitung posisi saat ini (konversi ke int64)
	currentPosition := int64(player.Position())

	// Jika lagu sudah melewati 90% durasi, anggap sudah selesai
	if currentPosition < durationMs-1000 {
		utils.LogDebug("Auto-next timer: Track not finished yet for guild %s (pos: %d, dur: %d)",
			guildID, currentPosition, durationMs)
		return
	}

	utils.LogInfo("Auto-next timer: Track '%s' seems finished, forcing next track for guild %s",
		trackTitle, guildID)

	// Force play next track
	eh.forceNextTrack(guildID)
}

// forceNextTrack memaksa memutar track berikutnya
func (eh *EventHandler) forceNextTrack(guildID string) {
	queue := eh.Bot.Queues.Get(guildID)
	if queue == nil {
		utils.LogDebug("Force next track: Queue is nil for guild %s", guildID)
		return
	}

	var nextTrack lavalink.Track
	var hasNext bool

	switch queue.Type {
	case models.QueueTypeNormal:
		if len(queue.Tracks) > 0 {
			nextTrack, hasNext = queue.Next()
		}
	case models.QueueTypeRepeatTrack:
		player := eh.Bot.Lavalink.ExistingPlayer(snowflake.MustParse(guildID))
		if player != nil && player.Track != nil {
			nextTrack = *player.Track
			hasNext = true
		}
	case models.QueueTypeRepeatQueue:
		player := eh.Bot.Lavalink.ExistingPlayer(snowflake.MustParse(guildID))
		if player != nil && player.Track != nil {
			queue.Add(*player.Track)
		}
		if len(queue.Tracks) > 0 {
			nextTrack, hasNext = queue.Next()
		}
	}

	if !hasNext {
		utils.LogInfo("Force next track: No next track for guild %s", guildID)
		eh.sendQueueEmptyMessage(guildID)
		eh.startAutoLeaveTimer(guildID)
		return
	}

	utils.LogSuccess("Force next track: Playing '%s' for guild %s", nextTrack.Info.Title, guildID)

	player := eh.Bot.Lavalink.ExistingPlayer(snowflake.MustParse(guildID))
	if player != nil {
		if err := player.Update(context.TODO(), disgolink.WithTrack(nextTrack), disgolink.WithPaused(false)); err != nil {
			utils.LogError("Force next track failed: %v", err)
		}
	}
}

// OnTrackEnd handles track end events - FIXED AUTO-NEXT
// OnTrackEnd handles track end events - tetap dipertahankan
func (eh *EventHandler) OnTrackEnd(event disgolink.PlayerTrackEndEvent) {
	utils.LogInfo("⏹️ TRACK END | Title: %s | Reason: %s | Guild: %s",
		event.Track.Info.Title,
		event.Reason,
		event.GuildID)

	// Jika event ini terpanggil, cancel timer karena kita sudah punya cara lain
	// Tapi tetap proses normal
	guildID := event.GuildID.String()
	queue := eh.Bot.Queues.Get(guildID)

	if event.Reason == lavalink.TrackEndReasonFinished ||
		event.Reason == lavalink.TrackEndReasonLoadFailed {

		var nextTrack lavalink.Track
		var hasNext bool

		switch queue.Type {
		case models.QueueTypeNormal:
			if len(queue.Tracks) > 0 {
				nextTrack, hasNext = queue.Next()
			}
		case models.QueueTypeRepeatTrack:
			nextTrack = event.Track
			hasNext = true
		case models.QueueTypeRepeatQueue:
			queue.Add(event.Track)
			if len(queue.Tracks) > 0 {
				nextTrack, hasNext = queue.Next()
			}
		}

		if hasNext {
			utils.LogSuccess("▶️ PLAYING NEXT (OnTrackEnd) | Title: %s", nextTrack.Info.Title)
			event.Player.Update(context.TODO(), disgolink.WithTrack(nextTrack), disgolink.WithPaused(false))
		} else {
			eh.sendQueueEmptyMessage(guildID)
			eh.startAutoLeaveTimer(guildID)
		}
	}
}

// OnTrackException handles track exception events
func (eh *EventHandler) OnTrackException(event disgolink.PlayerTrackExceptionEvent) {
	utils.LogError("❌ TRACK EXCEPTION | Guild: %s | Error: %v", event.GuildID, event.Exception)
}

// OnTrackStuck handles track stuck events
func (eh *EventHandler) OnTrackStuck(event disgolink.PlayerTrackStuckEvent) {
	utils.LogWarning("⚠️ TRACK STUCK | Guild: %s | Threshold: %dms", event.GuildID, event.Threshold)
	if err := event.Player.Update(context.TODO(), disgolink.WithTrack(lavalink.Track{})); err != nil {
		utils.LogError("Failed to skip stuck track: %v", err)
	}
}

// OnWebSocketClosed handles WebSocket closed events
func (eh *EventHandler) OnWebSocketClosed(event disgolink.PlayerWebSocketClosedEvent) {
	utils.LogWarning("🔌 WEBSOCKET CLOSED | Guild: %s | Code: %d | Reason: %s",
		event.GuildID, event.Code, event.Reason)
	if event.Code == 4014 {
		queue := eh.Bot.Queues.Get(event.GuildID.String())
		if queue != nil {
			queue.Clear()
		}
		eh.Bot.Lavalink.RemovePlayer(event.GuildID)
	}
}

// sendQueueEmptyMessage sends a message that queue is empty
func (eh *EventHandler) sendQueueEmptyMessage(guildID string) {
	msgInfo, exists := eh.Bot.NowPlayingMessages[guildID]
	if !exists || msgInfo.ChannelID == "" {
		channels, _ := eh.Bot.Session.GuildChannels(guildID)
		for _, ch := range channels {
			if ch.Type == discordgo.ChannelTypeGuildText {
				msgInfo = &models.NowPlayingMessage{ChannelID: ch.ID}
				break
			}
		}
		if msgInfo == nil || msgInfo.ChannelID == "" {
			return
		}
	}

	embed := &discordgo.MessageEmbed{
		Title:       "📭 Queue Empty",
		Description: "No more songs in the queue!",
		Color:       0xFFA500,
		Fields: []*discordgo.MessageEmbedField{
			{Name: "⏰ Auto-Leave", Value: "Bot will leave voice channel in **5 minutes** if no new song is added.", Inline: false},
		},
		Footer:    &discordgo.MessageEmbedFooter{Text: "Use /play to add more songs!"},
		Timestamp: time.Now().Format(time.RFC3339),
	}
	eh.Bot.Session.ChannelMessageSendComplex(msgInfo.ChannelID, &discordgo.MessageSend{Embeds: []*discordgo.MessageEmbed{embed}})
}

// startAutoLeaveTimer starts auto-leave timer
func (eh *EventHandler) startAutoLeaveTimer(guildID string) {
	eh.cancelAutoLeaveTimer(guildID)
	timer := time.AfterFunc(5*time.Minute, func() {
		eh.autoLeave(guildID)
	})
	eh.Bot.Mu.Lock()
	eh.Bot.LeaveTimers[guildID] = timer
	eh.Bot.Mu.Unlock()
	utils.LogDebug("Auto-leave timer started for guild %s", guildID)
}

// cancelAutoLeaveTimer cancels auto-leave timer
func (eh *EventHandler) cancelAutoLeaveTimer(guildID string) {
	eh.Bot.Mu.Lock()
	defer eh.Bot.Mu.Unlock()
	if timer, exists := eh.Bot.LeaveTimers[guildID]; exists {
		timer.Stop()
		delete(eh.Bot.LeaveTimers, guildID)
		utils.LogDebug("Auto-leave timer cancelled for guild %s", guildID)
	}
}

// autoLeave makes bot leave voice channel
func (eh *EventHandler) autoLeave(guildID string) {
	utils.LogInfo("Auto-leave triggered for guild %s, leaving voice channel...", guildID)
	eh.Bot.Mu.Lock()
	delete(eh.Bot.LeaveTimers, guildID)
	eh.Bot.Mu.Unlock()

	queue := eh.Bot.Queues.Get(guildID)
	if queue != nil {
		queue.Clear()
	}
	eh.Bot.Session.ChannelVoiceJoinManual(guildID, "", false, false)
	eh.Bot.Lavalink.RemovePlayer(snowflake.MustParse(guildID))
	delete(eh.Bot.NowPlayingMessages, guildID)
	eh.stopProgressUpdater(guildID)
}

// stopProgressUpdater stops progress updater
func (eh *EventHandler) stopProgressUpdater(guildID string) {
	eh.Bot.Mu.Lock()
	defer eh.Bot.Mu.Unlock()
	if stopChan, exists := eh.Bot.ProgressUpdaters[guildID]; exists {
		close(stopChan)
		delete(eh.Bot.ProgressUpdaters, guildID)
	}
}

// sendNewNowPlayingMessage sends new now playing message
func (eh *EventHandler) sendNewNowPlayingMessage(guildID string, track lavalink.Track) {
	// Cancel auto-leave timer when new track starts
	eh.cancelAutoLeaveTimer(guildID)

	msgInfo, exists := eh.Bot.NowPlayingMessages[guildID]
	if !exists || msgInfo.ChannelID == "" {
		channels, _ := eh.Bot.Session.GuildChannels(guildID)
		for _, ch := range channels {
			if ch.Type == discordgo.ChannelTypeGuildText {
				msgInfo = &models.NowPlayingMessage{ChannelID: ch.ID}
				break
			}
		}
		if msgInfo == nil || msgInfo.ChannelID == "" {
			return
		}
	}

	queue := eh.Bot.Queues.Get(guildID)
	volume := eh.Bot.Volumes[guildID]
	if volume == 0 {
		volume = 1.0
	}
	volumePercent := int(volume * 100)

	loopLabel := "Loop"
	switch queue.Type {
	case models.QueueTypeRepeatTrack:
		loopLabel = "Loop Track"
	case models.QueueTypeRepeatQueue:
		loopLabel = "Loop Queue"
	}

	embed := &discordgo.MessageEmbed{
		Title:       "🎶 GenieMusic Player",
		Description: fmt.Sprintf("## [%s](%s)\n\n▱▱▱▱▱▱▱▱▱▱ `0:00 / %s`", track.Info.Title, *track.Info.URI, utils.FormatDuration(track.Info.Length)),
		Color:       0x5865F2,
		Thumbnail:   &discordgo.MessageEmbedThumbnail{URL: *track.Info.ArtworkURL},
		Fields: []*discordgo.MessageEmbedField{
			{Name: "Author", Value: track.Info.Author, Inline: true},
			{Name: "Duration", Value: utils.FormatDuration(track.Info.Length), Inline: true},
			{Name: "Queue", Value: fmt.Sprintf("%d songs", len(queue.Tracks)), Inline: true},
			{Name: "Volume", Value: fmt.Sprintf("%d%%", volumePercent), Inline: true},
			{Name: "Status", Value: "▶️ Playing", Inline: true},
			{Name: "Mode", Value: string(queue.Type), Inline: true},
		},
		Footer:    &discordgo.MessageEmbedFooter{Text: "geniemetrix.com • High Quality Audio"},
		Timestamp: time.Now().Format(time.RFC3339),
	}

	buttons := []discordgo.MessageComponent{
		discordgo.ActionsRow{Components: []discordgo.MessageComponent{
			discordgo.Button{Label: "Pause", Style: discordgo.SecondaryButton, CustomID: "pause_button"},
			discordgo.Button{Label: "Resume", Style: discordgo.SuccessButton, CustomID: "resume_button"},
			discordgo.Button{Label: "Skip", Style: discordgo.SecondaryButton, CustomID: "skip_button"},
			discordgo.Button{Label: "Stop", Style: discordgo.DangerButton, CustomID: "stop_button"},
		}},
		discordgo.ActionsRow{Components: []discordgo.MessageComponent{
			discordgo.Button{Label: "Queue", Style: discordgo.SecondaryButton, CustomID: "playlist_button"},
			discordgo.Button{Label: "Shuffle", Style: discordgo.SecondaryButton, CustomID: "shuffle_button"},
			discordgo.Button{Label: loopLabel, Style: discordgo.PrimaryButton, CustomID: "loop_button"},
			discordgo.Button{Label: "Clear", Style: discordgo.SecondaryButton, CustomID: "clear_button"},
		}},
		discordgo.ActionsRow{Components: []discordgo.MessageComponent{
			discordgo.Button{Label: "Vol -", Style: discordgo.PrimaryButton, CustomID: "vol_down_button"},
			discordgo.Button{Label: "Vol +", Style: discordgo.PrimaryButton, CustomID: "vol_up_button"},
		}},
	}

	msg, err := eh.Bot.Session.ChannelMessageSendComplex(msgInfo.ChannelID, &discordgo.MessageSend{
		Embeds:     []*discordgo.MessageEmbed{embed},
		Components: buttons,
	})
	if err == nil {
		eh.Bot.NowPlayingMessages[guildID] = &models.NowPlayingMessage{
			ChannelID: msg.ChannelID,
			MessageID: msg.ID,
		}
	}
}

// updateNowPlayingProgress updates progress bar
func (eh *EventHandler) updateNowPlayingProgress(guildID string) {
	msgInfo, exists := eh.Bot.NowPlayingMessages[guildID]
	if !exists || msgInfo.MessageID == "" {
		return
	}

	player := eh.Bot.Lavalink.ExistingPlayer(snowflake.MustParse(guildID))
	if player == nil || player.Track == nil {
		return
	}

	track := player.Track
	queue := eh.Bot.Queues.Get(guildID)
	volume := eh.Bot.Volumes[guildID]
	if volume == 0 {
		volume = 1.0
	}
	volumePercent := int(volume * 100)

	currentPosition := player.Position()
	trackLength := track.Info.Length

	progressBar := utils.GenerateProgressBar(currentPosition, trackLength)
	currentTime := utils.FormatTime(currentPosition)
	totalTime := utils.FormatTime(trackLength)

	loopLabel := "Loop"
	switch queue.Type {
	case models.QueueTypeRepeatTrack:
		loopLabel = "Loop Track"
	case models.QueueTypeRepeatQueue:
		loopLabel = "Loop Queue"
	}

	statusEmoji := "▶️"
	statusText := "Playing"
	if player.Paused {
		statusEmoji = "⏸️"
		statusText = "Paused"
	}

	embed := &discordgo.MessageEmbed{
		Title:       "🎶 GenieMusic Player",
		Description: fmt.Sprintf("## [%s](%s)\n\n%s `%s / %s`", track.Info.Title, *track.Info.URI, progressBar, currentTime, totalTime),
		Color:       0x5865F2,
		Thumbnail:   &discordgo.MessageEmbedThumbnail{URL: *track.Info.ArtworkURL},
		Fields: []*discordgo.MessageEmbedField{
			{Name: "Author", Value: track.Info.Author, Inline: true},
			{Name: "Duration", Value: totalTime, Inline: true},
			{Name: "Queue", Value: fmt.Sprintf("%d songs", len(queue.Tracks)), Inline: true},
			{Name: "Volume", Value: fmt.Sprintf("%d%%", volumePercent), Inline: true},
			{Name: "Status", Value: fmt.Sprintf("%s %s", statusEmoji, statusText), Inline: true},
			{Name: "Mode", Value: string(queue.Type), Inline: true},
		},
		Footer:    &discordgo.MessageEmbedFooter{Text: "geniemetrix.com • High Quality Audio"},
		Timestamp: time.Now().Format(time.RFC3339),
	}

	buttons := []discordgo.MessageComponent{
		discordgo.ActionsRow{Components: []discordgo.MessageComponent{
			discordgo.Button{Label: "Pause", Style: discordgo.SecondaryButton, CustomID: "pause_button"},
			discordgo.Button{Label: "Resume", Style: discordgo.SuccessButton, CustomID: "resume_button"},
			discordgo.Button{Label: "Skip", Style: discordgo.SecondaryButton, CustomID: "skip_button"},
			discordgo.Button{Label: "Stop", Style: discordgo.DangerButton, CustomID: "stop_button"},
		}},
		discordgo.ActionsRow{Components: []discordgo.MessageComponent{
			discordgo.Button{Label: "Queue", Style: discordgo.SecondaryButton, CustomID: "playlist_button"},
			discordgo.Button{Label: "Shuffle", Style: discordgo.SecondaryButton, CustomID: "shuffle_button"},
			discordgo.Button{Label: loopLabel, Style: discordgo.PrimaryButton, CustomID: "loop_button"},
			discordgo.Button{Label: "Clear", Style: discordgo.SecondaryButton, CustomID: "clear_button"},
		}},
		discordgo.ActionsRow{Components: []discordgo.MessageComponent{
			discordgo.Button{Label: "Vol -", Style: discordgo.PrimaryButton, CustomID: "vol_down_button"},
			discordgo.Button{Label: "Vol +", Style: discordgo.PrimaryButton, CustomID: "vol_up_button"},
		}},
	}

	_, err := eh.Bot.Session.ChannelMessageEditComplex(&discordgo.MessageEdit{
		Channel:    msgInfo.ChannelID,
		ID:         msgInfo.MessageID,
		Embeds:     &[]*discordgo.MessageEmbed{embed},
		Components: &buttons,
	})
	if err != nil {
		utils.LogDebug("Failed to update progress: %v", err)
	}
}
