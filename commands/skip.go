package commands

import (
	"context"
	"fmt"

	"github.com/bwmarrin/discordgo"
	"github.com/disgoorg/snowflake/v2"

	"github.com/disgoorg/disgolink/v4/disgolink"

	"geniemusic/models"
	"geniemusic/utils"
)

func Skip(bot *models.Bot, event *discordgo.InteractionCreate, data discordgo.ApplicationCommandInteractionData) error {
	utils.LogCommand(event.Member.User.ID, event.Member.User.Username, "skip", event.GuildID)

	player := bot.Lavalink.ExistingPlayer(snowflake.MustParse(event.GuildID))
	if player == nil {
		// Return error, biar main.go yang handle response
		return fmt.Errorf("no player found")
	}

	queue := bot.Queues.Get(event.GuildID)
	if queue == nil {
		return fmt.Errorf("no queue found")
	}

	nextTrack, ok := queue.Next()
	if !ok {
		queue.Clear()
		bot.Lavalink.RemovePlayer(snowflake.MustParse(event.GuildID))
		bot.Session.ChannelVoiceJoinManual(event.GuildID, "", false, false)
		return fmt.Errorf("no more tracks in queue")
	}

	if err := player.Update(context.TODO(), disgolink.WithTrack(nextTrack), disgolink.WithPaused(false)); err != nil {
		return fmt.Errorf("failed to skip: %v", err)
	}

	utils.LogSuccess("Skipped to next track for guild %s", event.GuildID)

	// Don't send response here, let main.go handle it
	return nil
}
