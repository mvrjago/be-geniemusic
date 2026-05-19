package commands

import (
	"github.com/bwmarrin/discordgo"

	"geniemusic/models"
	"geniemusic/utils"
)

func Shuffle(bot *models.Bot, event *discordgo.InteractionCreate, data discordgo.ApplicationCommandInteractionData) error {
	utils.LogCommand(event.Member.User.ID, event.Member.User.Username, "shuffle", event.GuildID)

	queue := bot.Queues.Get(event.GuildID)
	if queue == nil {
		return bot.Session.InteractionRespond(event.Interaction, &discordgo.InteractionResponse{
			Type: discordgo.InteractionResponseChannelMessageWithSource,
			Data: &discordgo.InteractionResponseData{
				Content: "❌ No queue found. Add some songs first!",
				Flags:   discordgo.MessageFlagsEphemeral,
			},
		})
	}

	if len(queue.Tracks) == 0 {
		return bot.Session.InteractionRespond(event.Interaction, &discordgo.InteractionResponse{
			Type: discordgo.InteractionResponseChannelMessageWithSource,
			Data: &discordgo.InteractionResponseData{
				Content: "📭 Queue is empty! Add some songs first.",
				Flags:   discordgo.MessageFlagsEphemeral,
			},
		})
	}

	queue.Shuffle()
	utils.LogSuccess("Queue shuffled for guild %s (%d tracks)", event.GuildID, len(queue.Tracks))

	return bot.Session.InteractionRespond(event.Interaction, &discordgo.InteractionResponse{
		Type: discordgo.InteractionResponseChannelMessageWithSource,
		Data: &discordgo.InteractionResponseData{
			Content: "🔀 **Queue shuffled!** The order of pending tracks has been randomized.",
			Flags:   discordgo.MessageFlagsEphemeral,
		},
	})
}
