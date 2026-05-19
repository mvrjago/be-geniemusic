package handlers

import (
	"context"

	"github.com/bwmarrin/discordgo"
	"github.com/disgoorg/snowflake/v2"

	"geniemusic/models"
	"geniemusic/utils"
)

type VoiceHandler struct {
	Bot *models.Bot
}

func NewVoiceHandler(bot *models.Bot) *VoiceHandler {
	return &VoiceHandler{Bot: bot}
}

func (vh *VoiceHandler) OnVoiceStateUpdate(session *discordgo.Session, event *discordgo.VoiceStateUpdate) {
	// Only handle bot's own voice state
	if event.UserID != session.State.User.ID {
		return
	}

	if event.ChannelID == "" {
		utils.LogInfo("🎤 Bot left voice channel in guild %s", event.GuildID)
		vh.Bot.Queues.Delete(event.GuildID)
		utils.LogDebug("Queue cleared for guild %s", event.GuildID)
	} else {
		utils.LogInfo("🎤 Bot voice state updated | Guild: %s | Channel: %s | SessionID: %s",
			event.GuildID, event.ChannelID, event.SessionID[:20]+"...")
	}

	var channelID *snowflake.ID
	if event.ChannelID != "" {
		id := snowflake.MustParse(event.ChannelID)
		channelID = &id
	}

	vh.Bot.Lavalink.OnVoiceStateUpdate(
		context.TODO(),
		snowflake.MustParse(event.GuildID),
		channelID,
		event.SessionID,
	)
	utils.LogDebug("Voice state forwarded to Lavalink for guild %s", event.GuildID)
}

func (vh *VoiceHandler) OnVoiceServerUpdate(session *discordgo.Session, event *discordgo.VoiceServerUpdate) {
	utils.LogInfo("🎙️ Voice server update | Guild: %s | Endpoint: %s",
		event.GuildID, event.Endpoint)

	vh.Bot.Lavalink.OnVoiceServerUpdate(
		context.TODO(),
		snowflake.MustParse(event.GuildID),
		event.Token,
		event.Endpoint,
	)
	utils.LogDebug("Voice server update forwarded to Lavalink for guild %s", event.GuildID)
}
