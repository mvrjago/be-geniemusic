package buttons

import (
	"context"
	"fmt"
	"geniemusic/models"

	"github.com/bwmarrin/discordgo"
	"github.com/disgoorg/disgolink/v4/disgolink"
	"github.com/disgoorg/disgolink/v4/lavalink"
	"github.com/disgoorg/snowflake/v2"
)

type ButtonHandler struct {
	Bot *models.Bot
}

func NewButtonHandler(bot *models.Bot) *ButtonHandler {
	return &ButtonHandler{Bot: bot}
}

func (h *ButtonHandler) HandlePause(s *discordgo.Session, i *discordgo.InteractionCreate) {
	player := h.Bot.Lavalink.ExistingPlayer(snowflake.MustParse(i.GuildID))
	if player == nil {
		s.InteractionRespond(i.Interaction, &discordgo.InteractionResponse{
			Type: discordgo.InteractionResponseChannelMessageWithSource,
			Data: &discordgo.InteractionResponseData{
				Content: "No player",
				Flags:   discordgo.MessageFlagsEphemeral,
			},
		})
		return
	}

	s.InteractionRespond(i.Interaction, &discordgo.InteractionResponse{
		Type: discordgo.InteractionResponseDeferredMessageUpdate,
	})

	player.Update(context.TODO(), disgolink.WithPaused(!player.Paused))
}

func (h *ButtonHandler) HandleSkip(s *discordgo.Session, i *discordgo.InteractionCreate) {
	player := h.Bot.Lavalink.ExistingPlayer(snowflake.MustParse(i.GuildID))
	if player == nil {
		return
	}

	queue := h.Bot.Queues.Get(i.GuildID)
	s.InteractionRespond(i.Interaction, &discordgo.InteractionResponse{
		Type: discordgo.InteractionResponseDeferredMessageUpdate,
	})

	nextTrack, ok := queue.Next()
	if !ok {
		queue.Clear()
		h.Bot.Lavalink.RemovePlayer(snowflake.MustParse(i.GuildID))
		s.ChannelVoiceJoinManual(i.GuildID, "", false, false)
		return
	}

	player.Update(context.TODO(), disgolink.WithTrack(nextTrack), disgolink.WithPaused(false))
}

func (h *ButtonHandler) HandleStop(s *discordgo.Session, i *discordgo.InteractionCreate) {
	player := h.Bot.Lavalink.ExistingPlayer(snowflake.MustParse(i.GuildID))
	if player == nil {
		return
	}

	queue := h.Bot.Queues.Get(i.GuildID)
	if queue != nil {
		queue.Clear()
	}
	delete(h.Bot.Volumes, i.GuildID)

	player.Update(context.TODO(), disgolink.WithEncodedTrack(""))
	h.Bot.Lavalink.RemovePlayer(snowflake.MustParse(i.GuildID))
	s.ChannelVoiceJoinManual(i.GuildID, "", false, false)

	s.InteractionRespond(i.Interaction, &discordgo.InteractionResponse{
		Type: discordgo.InteractionResponseChannelMessageWithSource,
		Data: &discordgo.InteractionResponseData{
			Content: "⏹️ Stopped",
			Flags:   discordgo.MessageFlagsEphemeral,
		},
	})
}

func (h *ButtonHandler) HandlePlaylist(s *discordgo.Session, i *discordgo.InteractionCreate) {
	queue := h.Bot.Queues.Get(i.GuildID)
	if queue == nil || len(queue.Tracks) == 0 {
		s.InteractionRespond(i.Interaction, &discordgo.InteractionResponse{
			Type: discordgo.InteractionResponseChannelMessageWithSource,
			Data: &discordgo.InteractionResponseData{
				Content: "📭 Queue empty",
				Flags:   discordgo.MessageFlagsEphemeral,
			},
		})
		return
	}

	var tracks string
	for idx, track := range queue.Tracks {
		if idx >= 10 {
			tracks += fmt.Sprintf("\n... and %d more", len(queue.Tracks)-10)
			break
		}
		tracks += fmt.Sprintf("%d. **%s**\n", idx+1, track.Info.Title)
	}

	s.InteractionRespond(i.Interaction, &discordgo.InteractionResponse{
		Type: discordgo.InteractionResponseChannelMessageWithSource,
		Data: &discordgo.InteractionResponseData{
			Content: fmt.Sprintf("**Queue** (%d tracks):\n%s", len(queue.Tracks), tracks),
			Flags:   discordgo.MessageFlagsEphemeral,
		},
	})
}

func (h *ButtonHandler) HandleVolUp(s *discordgo.Session, i *discordgo.InteractionCreate) {
	player := h.Bot.Lavalink.ExistingPlayer(snowflake.MustParse(i.GuildID))
	if player == nil {
		return
	}

	current := h.Bot.Volumes[i.GuildID]
	if current == 0 {
		current = 1.0
	}
	current += 0.1
	h.Bot.Volumes[i.GuildID] = current

	volume := lavalink.Volume(current)
	player.Update(context.TODO(), disgolink.WithFilters(lavalink.Filters{Volume: &volume}))

	s.InteractionRespond(i.Interaction, &discordgo.InteractionResponse{
		Type: discordgo.InteractionResponseDeferredMessageUpdate,
	})

	percent := int(current * 100)
	s.FollowupMessageCreate(i.Interaction, false, &discordgo.WebhookParams{
		Content: fmt.Sprintf("🔊 Volume: %d%%", percent),
		Flags:   discordgo.MessageFlagsEphemeral,
	})
}

func (h *ButtonHandler) HandleVolDown(s *discordgo.Session, i *discordgo.InteractionCreate) {
	player := h.Bot.Lavalink.ExistingPlayer(snowflake.MustParse(i.GuildID))
	if player == nil {
		return
	}

	current := h.Bot.Volumes[i.GuildID]
	if current == 0 {
		current = 1.0
	}
	current -= 0.1
	if current < 0 {
		current = 0
	}
	h.Bot.Volumes[i.GuildID] = current

	volume := lavalink.Volume(current)
	player.Update(context.TODO(), disgolink.WithFilters(lavalink.Filters{Volume: &volume}))

	s.InteractionRespond(i.Interaction, &discordgo.InteractionResponse{
		Type: discordgo.InteractionResponseDeferredMessageUpdate,
	})

	percent := int(current * 100)
	s.FollowupMessageCreate(i.Interaction, false, &discordgo.WebhookParams{
		Content: fmt.Sprintf("🔉 Volume: %d%%", percent),
		Flags:   discordgo.MessageFlagsEphemeral,
	})
}
