package commands

import (
	"github.com/bwmarrin/discordgo"

	"geniemusic/models"
	"geniemusic/utils"
)

func ClearQueue(bot *models.Bot, event *discordgo.InteractionCreate, data discordgo.ApplicationCommandInteractionData) error {
	utils.LogCommand(event.Member.User.ID, event.Member.User.Username, "clear", event.GuildID)

	queue := bot.Queues.Get(event.GuildID)
	if queue == nil {
		return bot.Session.InteractionRespond(event.Interaction, &discordgo.InteractionResponse{
			Type: discordgo.InteractionResponseChannelMessageWithSource,
			Data: &discordgo.InteractionResponseData{
				Content: "❌ No queue found.",
				Flags:   discordgo.MessageFlagsEphemeral,
			},
		})
	}

	trackCount := len(queue.Tracks)
	if trackCount == 0 {
		return bot.Session.InteractionRespond(event.Interaction, &discordgo.InteractionResponse{
			Type: discordgo.InteractionResponseChannelMessageWithSource,
			Data: &discordgo.InteractionResponseData{
				Content: "📭 Queue is already empty!",
				Flags:   discordgo.MessageFlagsEphemeral,
			},
		})
	}

	queue.Clear()
	utils.LogSuccess("Queue cleared for guild %s (removed %d tracks)", event.GuildID, trackCount)

	return bot.Session.InteractionRespond(event.Interaction, &discordgo.InteractionResponse{
		Type: discordgo.InteractionResponseChannelMessageWithSource,
		Data: &discordgo.InteractionResponseData{
			Content: "🗑️ **Queue cleared!** All pending tracks have been removed.",
			Flags:   discordgo.MessageFlagsEphemeral,
		},
	})
}
