package commands

import (
	"fmt"

	"github.com/bwmarrin/discordgo"

	"geniemusic/models"
)

func QueueType(bot *models.Bot, event *discordgo.InteractionCreate, data discordgo.ApplicationCommandInteractionData) error {
	queue := bot.Queues.Get(event.GuildID)
	if queue == nil {
		return bot.Session.InteractionRespond(event.Interaction, &discordgo.InteractionResponse{
			Type: discordgo.InteractionResponseChannelMessageWithSource,
			Data: &discordgo.InteractionResponseData{
				Content: "No player found",
			},
		})
	}

	queue.Type = models.QueueType(data.Options[0].Value.(string))
	return bot.Session.InteractionRespond(event.Interaction, &discordgo.InteractionResponse{
		Type: discordgo.InteractionResponseChannelMessageWithSource,
		Data: &discordgo.InteractionResponseData{
			Content: fmt.Sprintf("Queue type set to `%s`", queue.Type),
		},
	})
}
