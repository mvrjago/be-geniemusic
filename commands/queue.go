package commands

import (
	"fmt"

	"github.com/bwmarrin/discordgo"

	"geniemusic/models"
)

func QueueCommand(bot *models.Bot, event *discordgo.InteractionCreate, data discordgo.ApplicationCommandInteractionData) error {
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

	if len(queue.Tracks) == 0 {
		return bot.Session.InteractionRespond(event.Interaction, &discordgo.InteractionResponse{
			Type: discordgo.InteractionResponseChannelMessageWithSource,
			Data: &discordgo.InteractionResponseData{
				Content: "📭 Queue is empty! Use `/play` to add songs.",
				Flags:   discordgo.MessageFlagsEphemeral,
			},
		})
	}

	var tracks string
	for i, track := range queue.Tracks {
		if i >= 10 {
			tracks += fmt.Sprintf("\n... and %d more", len(queue.Tracks)-10)
			break
		}
		tracks += fmt.Sprintf("%d. **%s**\n", i+1, track.Info.Title)
	}

	loopEmoji := "🔁"
	switch queue.Type {
	case models.QueueTypeRepeatTrack:
		loopEmoji = "🔁"
	case models.QueueTypeRepeatQueue:
		loopEmoji = "🔁" // Ganti dengan emoji standar
	}

	return bot.Session.InteractionRespond(event.Interaction, &discordgo.InteractionResponse{
		Type: discordgo.InteractionResponseChannelMessageWithSource,
		Data: &discordgo.InteractionResponseData{
			Content: fmt.Sprintf("**📋 Queue** (%d tracks) %s:\n%s", len(queue.Tracks), loopEmoji, tracks),
			Flags:   discordgo.MessageFlagsEphemeral,
		},
	})
}
