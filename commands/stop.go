package commands

import (
	"github.com/bwmarrin/discordgo"
	"github.com/disgoorg/snowflake/v2"

	"geniemusic/models"
	"geniemusic/updater"
	"geniemusic/utils"
)

func Stop(bot *models.Bot, event *discordgo.InteractionCreate, data discordgo.ApplicationCommandInteractionData) error {
	utils.LogCommand(event.Member.User.ID, event.Member.User.Username, "stop", event.GuildID)

	player := bot.Lavalink.ExistingPlayer(snowflake.MustParse(event.GuildID))
	if player == nil {
		return bot.Session.InteractionRespond(event.Interaction, &discordgo.InteractionResponse{
			Type: discordgo.InteractionResponseChannelMessageWithSource,
			Data: &discordgo.InteractionResponseData{
				Content: "No player found",
				Flags:   discordgo.MessageFlagsEphemeral,
			},
		})
	}

	if err := bot.Session.ChannelVoiceJoinManual(event.GuildID, "", false, false); err != nil {
		return bot.Session.InteractionRespond(event.Interaction, &discordgo.InteractionResponse{
			Type: discordgo.InteractionResponseChannelMessageWithSource,
			Data: &discordgo.InteractionResponseData{
				Content: "Error while disconnecting",
				Flags:   discordgo.MessageFlagsEphemeral,
			},
		})
	}

	queue := bot.Queues.Get(event.GuildID)
	queue.Clear()
	delete(bot.Volumes, event.GuildID)

	// Stop progress updater
	updater.StopProgressUpdater(bot, event.GuildID)

	// Delete saved message
	delete(bot.NowPlayingMessages, event.GuildID)

	return bot.Session.InteractionRespond(event.Interaction, &discordgo.InteractionResponse{
		Type: discordgo.InteractionResponseChannelMessageWithSource,
		Data: &discordgo.InteractionResponseData{
			Content: "⏹️ Stopped and cleared queue",
			Flags:   discordgo.MessageFlagsEphemeral,
		},
	})
}
