package commands

import (
	"context"
	"fmt"

	"github.com/bwmarrin/discordgo"
	"github.com/disgoorg/snowflake/v2"

	"github.com/disgoorg/disgolink/v4/disgolink"

	"geniemusic/models"
)

func Pause(bot *models.Bot, event *discordgo.InteractionCreate, data discordgo.ApplicationCommandInteractionData) error {
	player := bot.Lavalink.ExistingPlayer(snowflake.MustParse(event.GuildID))
	if player == nil {
		return bot.Session.InteractionRespond(event.Interaction, &discordgo.InteractionResponse{
			Type: discordgo.InteractionResponseChannelMessageWithSource,
			Data: &discordgo.InteractionResponseData{
				Content: "❌ No player found. Use `/play` first!",
				Flags:   discordgo.MessageFlagsEphemeral,
			},
		})
	}

	if player.Paused {
		return bot.Session.InteractionRespond(event.Interaction, &discordgo.InteractionResponse{
			Type: discordgo.InteractionResponseChannelMessageWithSource,
			Data: &discordgo.InteractionResponseData{
				Content: "⏸️ Player is already paused! Use `/resume` to continue.",
				Flags:   discordgo.MessageFlagsEphemeral,
			},
		})
	}

	if err := player.Update(context.TODO(), disgolink.WithPaused(true)); err != nil {
		return bot.Session.InteractionRespond(event.Interaction, &discordgo.InteractionResponse{
			Type: discordgo.InteractionResponseChannelMessageWithSource,
			Data: &discordgo.InteractionResponseData{
				Content: fmt.Sprintf("❌ Failed to pause: `%s`", err),
				Flags:   discordgo.MessageFlagsEphemeral,
			},
		})
	}

	// Don't respond here, let main.go handle the ephemeral response
	return nil
}
