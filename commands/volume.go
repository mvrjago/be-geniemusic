package commands

import (
	"context"
	"fmt"

	"github.com/bwmarrin/discordgo"
	"github.com/disgoorg/snowflake/v2"

	"github.com/disgoorg/disgolink/v4/disgolink"
	"github.com/disgoorg/disgolink/v4/lavalink"

	"geniemusic/models"
)

func VolumeUp(bot *models.Bot, event *discordgo.InteractionCreate, data discordgo.ApplicationCommandInteractionData) error {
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

	currentVolume := bot.Volumes[event.GuildID]
	if currentVolume == 0 {
		currentVolume = 1.0
	}
	currentVolume += 0.1
	if currentVolume > 1.5 {
		currentVolume = 1.5
	}
	bot.Volumes[event.GuildID] = currentVolume

	volume := lavalink.Volume(currentVolume)
	if err := player.Update(context.TODO(), disgolink.WithFilters(lavalink.Filters{Volume: &volume})); err != nil {
		return err
	}

	percent := int(currentVolume * 100)
	return bot.Session.InteractionRespond(event.Interaction, &discordgo.InteractionResponse{
		Type: discordgo.InteractionResponseChannelMessageWithSource,
		Data: &discordgo.InteractionResponseData{
			Content: fmt.Sprintf("🔊 Volume: **%d%%**", percent),
			Flags:   discordgo.MessageFlagsEphemeral,
		},
	})
}

func VolumeDown(bot *models.Bot, event *discordgo.InteractionCreate, data discordgo.ApplicationCommandInteractionData) error {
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

	currentVolume := bot.Volumes[event.GuildID]
	if currentVolume == 0 {
		currentVolume = 1.0
	}
	currentVolume -= 0.1
	if currentVolume < 0 {
		currentVolume = 0
	}
	bot.Volumes[event.GuildID] = currentVolume

	volume := lavalink.Volume(currentVolume)
	if err := player.Update(context.TODO(), disgolink.WithFilters(lavalink.Filters{Volume: &volume})); err != nil {
		return err
	}

	percent := int(currentVolume * 100)
	return bot.Session.InteractionRespond(event.Interaction, &discordgo.InteractionResponse{
		Type: discordgo.InteractionResponseChannelMessageWithSource,
		Data: &discordgo.InteractionResponseData{
			Content: fmt.Sprintf("🔉 Volume: **%d%%**", percent),
			Flags:   discordgo.MessageFlagsEphemeral,
		},
	})
}
