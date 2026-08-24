package main

import (
	"context"
	"fmt"
	"time"

	"github.com/bwmarrin/discordgo"
	"github.com/disgoorg/omit"
	"github.com/disgoorg/snowflake/v2"

	"github.com/disgoorg/disgolink/v4/disgolink"
	"github.com/disgoorg/disgolink/v4/lavalink"
)

func (b *Bot) shuffle(event *discordgo.InteractionCreate, data discordgo.ApplicationCommandInteractionData) error {
	queue := b.Queues.Get(event.GuildID)
	if queue == nil {
		return b.Session.InteractionRespond(event.Interaction, &discordgo.InteractionResponse{
			Type: discordgo.InteractionResponseChannelMessageWithSource,
			Data: &discordgo.InteractionResponseData{
				Content: "No player found",
			},
		})
	}

	queue.Shuffle()
	return b.Session.InteractionRespond(event.Interaction, &discordgo.InteractionResponse{
		Type: discordgo.InteractionResponseChannelMessageWithSource,
		Data: &discordgo.InteractionResponseData{
			Content: "Queue shuffled",
		},
	})
}

func (b *Bot) queueType(event *discordgo.InteractionCreate, data discordgo.ApplicationCommandInteractionData) error {
	queue := b.Queues.Get(event.GuildID)
	if queue == nil {
		return b.Session.InteractionRespond(event.Interaction, &discordgo.InteractionResponse{
			Type: discordgo.InteractionResponseChannelMessageWithSource,
			Data: &discordgo.InteractionResponseData{
				Content: "No player found",
			},
		})
	}

	queue.Type = QueueType(data.Options[0].Value.(string))
	return b.Session.InteractionRespond(event.Interaction, &discordgo.InteractionResponse{
		Type: discordgo.InteractionResponseChannelMessageWithSource,
		Data: &discordgo.InteractionResponseData{
			Content: fmt.Sprintf("Queue type set to `%s`", queue.Type),
		},
	})
}

func (b *Bot) clearQueue(event *discordgo.InteractionCreate, data discordgo.ApplicationCommandInteractionData) error {
	queue := b.Queues.Get(event.GuildID)
	if queue == nil {
		return b.Session.InteractionRespond(event.Interaction, &discordgo.InteractionResponse{
			Type: discordgo.InteractionResponseChannelMessageWithSource,
			Data: &discordgo.InteractionResponseData{
				Content: "No player found",
			},
		})
	}

	queue.Clear()
	return b.Session.InteractionRespond(event.Interaction, &discordgo.InteractionResponse{
		Type: discordgo.InteractionResponseChannelMessageWithSource,
		Data: &discordgo.InteractionResponseData{
			Content: "Queue cleared",
		},
	})
}

func (b *Bot) queue(event *discordgo.InteractionCreate, data discordgo.ApplicationCommandInteractionData) error {
	queue := b.Queues.Get(event.GuildID)
	if queue == nil {
		return b.Session.InteractionRespond(event.Interaction, &discordgo.InteractionResponse{
			Type: discordgo.InteractionResponseChannelMessageWithSource,
			Data: &discordgo.InteractionResponseData{
				Content: "No player found",
			},
		})
	}

	if len(queue.Tracks) == 0 {
		return b.Session.InteractionRespond(event.Interaction, &discordgo.InteractionResponse{
			Type: discordgo.InteractionResponseChannelMessageWithSource,
			Data: &discordgo.InteractionResponseData{
				Content: "No tracks in queue",
			},
		})
	}

	var tracks string
	for i, track := range queue.Tracks {
		tracks += fmt.Sprintf("%d. [`%s`](<%s>)\n", i+1, track.Info.Title, *track.Info.URI)
	}

	return b.Session.InteractionRespond(event.Interaction, &discordgo.InteractionResponse{
		Type: discordgo.InteractionResponseChannelMessageWithSource,
		Data: &discordgo.InteractionResponseData{
			Content: fmt.Sprintf("Queue `%s`:\n%s", queue.Type, tracks),
		},
	})
}

func (b *Bot) pause(event *discordgo.InteractionCreate, data discordgo.ApplicationCommandInteractionData) error {
	player := b.Lavalink.ExistingPlayer(snowflake.MustParse(event.GuildID))
	if player == nil {
		return b.Session.InteractionRespond(event.Interaction, &discordgo.InteractionResponse{
			Type: discordgo.InteractionResponseChannelMessageWithSource,
			Data: &discordgo.InteractionResponseData{
				Content: "No player found",
			},
		})
	}

	if err := player.Update(context.TODO(), disgolink.WithPaused(!player.Paused)); err != nil {
		return b.Session.InteractionRespond(event.Interaction, &discordgo.InteractionResponse{
			Type: discordgo.InteractionResponseChannelMessageWithSource,
			Data: &discordgo.InteractionResponseData{
				Content: fmt.Sprintf("Error while pausing: `%s`", err),
			},
		})
	}

	status := "playing"
	if player.Paused {
		status = "paused"
	}

	return b.Session.InteractionRespond(event.Interaction, &discordgo.InteractionResponse{
		Type: discordgo.InteractionResponseChannelMessageWithSource,
		Data: &discordgo.InteractionResponseData{
			Content: fmt.Sprintf("Player is now %s", status),
		},
	})
}

func (b *Bot) skip(event *discordgo.InteractionCreate, data discordgo.ApplicationCommandInteractionData) error {

	player := b.Lavalink.ExistingPlayer(snowflake.MustParse(event.GuildID))
	if player == nil {
		return nil
	}

	return player.Update(
		context.TODO(),
		disgolink.WithEncodedTrack(""),
	)
}

func (b *Bot) stop(event *discordgo.InteractionCreate, data discordgo.ApplicationCommandInteractionData) error {
	player := b.Lavalink.ExistingPlayer(snowflake.MustParse(event.GuildID))
	if player == nil {
		return b.Session.InteractionRespond(event.Interaction, &discordgo.InteractionResponse{
			Type: discordgo.InteractionResponseChannelMessageWithSource,
			Data: &discordgo.InteractionResponseData{
				Content: "No player found",
			},
		})
	}

	if err := b.Session.ChannelVoiceJoinManual(event.GuildID, "", false, false); err != nil {
		return b.Session.InteractionRespond(event.Interaction, &discordgo.InteractionResponse{
			Type: discordgo.InteractionResponseChannelMessageWithSource,
			Data: &discordgo.InteractionResponseData{
				Content: fmt.Sprintf("Error while disconnecting: `%s`", err),
			},
		})
	}

	return b.Session.InteractionRespond(event.Interaction, &discordgo.InteractionResponse{
		Type: discordgo.InteractionResponseChannelMessageWithSource,
		Data: &discordgo.InteractionResponseData{
			Content: "Player stopped",
		},
	})
}

func (b *Bot) nowPlaying(event *discordgo.InteractionCreate, data discordgo.ApplicationCommandInteractionData) error {
	player := b.Lavalink.ExistingPlayer(snowflake.MustParse(event.GuildID))
	if player == nil {
		return b.Session.InteractionRespond(event.Interaction, &discordgo.InteractionResponse{
			Type: discordgo.InteractionResponseChannelMessageWithSource,
			Data: &discordgo.InteractionResponseData{
				Content: "No player found",
			},
		})
	}

	track := player.Track
	if track == nil {
		return b.Session.InteractionRespond(event.Interaction, &discordgo.InteractionResponse{
			Type: discordgo.InteractionResponseChannelMessageWithSource,
			Data: &discordgo.InteractionResponseData{
				Content: "No track found",
			},
		})
	}

	return b.Session.InteractionRespond(event.Interaction, &discordgo.InteractionResponse{
		Type: discordgo.InteractionResponseChannelMessageWithSource,
		Data: &discordgo.InteractionResponseData{
			Content: fmt.Sprintf("Now playing: [`%s`](<%s>)\n\n %s / %s", track.Info.Title, *track.Info.URI, formatPosition(player.Position()), formatPosition(track.Info.Length)),
		},
	})
}

func formatPosition(position lavalink.Duration) string {
	if position == 0 {
		return "0:00"
	}
	return fmt.Sprintf("%d:%02d", position.Minutes(), position.SecondsPart())
}

func (b *Bot) play(event *discordgo.InteractionCreate, data discordgo.ApplicationCommandInteractionData) error {
	identifier := data.Options[0].StringValue()
	if !urlPattern.MatchString(identifier) && !searchPattern.MatchString(identifier) {
		identifier = lavalink.SearchTypeYouTube.Apply(identifier)
	}

	voiceState, err := b.Session.State.VoiceState(event.GuildID, event.Member.User.ID)
	if err != nil {
		return b.Session.InteractionRespond(event.Interaction, &discordgo.InteractionResponse{
			Type: discordgo.InteractionResponseChannelMessageWithSource,
			Data: &discordgo.InteractionResponseData{
				Content: fmt.Sprintf("Error while getting voice state: `%s`", err),
			},
		})
	}

	if err := b.Session.InteractionRespond(event.Interaction, &discordgo.InteractionResponse{
		Type: discordgo.InteractionResponseDeferredChannelMessageWithSource,
	}); err != nil {
		return err
	}

	player := b.Lavalink.Player(snowflake.MustParse(event.GuildID))
	queue := b.Queues.Get(event.GuildID)

	ctx, cancel := context.WithTimeout(context.Background(), 10*time.Second)
	defer cancel()

	var toPlay *lavalink.Track
	b.Lavalink.BestNode().Rest.LoadTracksHandler(ctx, identifier, disgolink.NewTrackLoadingResultHandler(
		func(track lavalink.Track) {
			_, _ = b.Session.InteractionResponseEdit(event.Interaction, &discordgo.WebhookEdit{
				Content: omit.Ptr(fmt.Sprintf("🎵 Now Playing: [`%s`](<%s>)", track.Info.Title, *track.Info.URI)),
			})
			if player.Track == nil {
				toPlay = &track
			} else {
				queue.Add(track)
			}
		},
		func(playlist lavalink.Playlist) {
			_, _ = b.Session.InteractionResponseEdit(event.Interaction, &discordgo.WebhookEdit{
				Content: omit.Ptr(fmt.Sprintf("Loaded playlist: `%s` with `%d` tracks", playlist.Info.Name, len(playlist.Tracks))),
			})
			if player.Track == nil {
				toPlay = &playlist.Tracks[0]
				queue.Add(playlist.Tracks[1:]...)
			} else {
				queue.Add(playlist.Tracks...)
			}
		},
		func(tracks []lavalink.Track) {

			progressBar := "▱▱▱▱▱▱▱▱▱▱"

			_, _ = b.Session.InteractionResponseEdit(event.Interaction, &discordgo.WebhookEdit{

				Embeds: &[]*discordgo.MessageEmbed{
					{
						Title: "🎶 GenieMusic Player",

						Description: fmt.Sprintf(
							"## [%s](%s)\n\n%s `%s / %s`",
							tracks[0].Info.Title,
							*tracks[0].Info.URI,
							progressBar,
							"0:00",
							formatPosition(tracks[0].Info.Length),
						),

						Color: 0x5865F2,

						Thumbnail: &discordgo.MessageEmbedThumbnail{
							URL: *tracks[0].Info.ArtworkURL,
						},

						Fields: []*discordgo.MessageEmbedField{
							{
								Name:   "🎤 Author",
								Value:  tracks[0].Info.Author,
								Inline: true,
							},
							{
								Name:   "⏱ Duration",
								Value:  formatPosition(tracks[0].Info.Length),
								Inline: true,
							},
							{
								Name:   "📋 Queue",
								Value:  fmt.Sprintf("%d songs", len(queue.Tracks)),
								Inline: true,
							},
							{
								Name:   "🔊 Volume",
								Value:  "100%",
								Inline: true,
							},
							{
								Name:   "🎵 Status",
								Value:  "▶️ Playing",
								Inline: true,
							},
							{
								Name:   "🔁 Mode",
								Value:  string(queue.Type),
								Inline: true,
							},
						},

						Footer: &discordgo.MessageEmbedFooter{
							Text: "geniemetrix.com • High Quality Audio",
						},

						Timestamp: time.Now().Format(time.RFC3339),
					},
				},

				Components: &[]discordgo.MessageComponent{
					discordgo.ActionsRow{
						Components: []discordgo.MessageComponent{

							discordgo.Button{
								Label:    "Pause",
								Style:    discordgo.SecondaryButton,
								CustomID: "pause_button",
								Emoji: &discordgo.ComponentEmoji{
									Name: "⏸️",
								},
							},

							discordgo.Button{
								Label:    "Skip",
								Style:    discordgo.SecondaryButton,
								CustomID: "skip_button",
								Emoji: &discordgo.ComponentEmoji{
									Name: "⏭️",
								},
							},

							discordgo.Button{
								Label:    "Queue",
								Style:    discordgo.SecondaryButton,
								CustomID: "playlist_button",
								Emoji: &discordgo.ComponentEmoji{
									Name: "📋",
								},
							},
						},
					},
					discordgo.ActionsRow{
						Components: []discordgo.MessageComponent{

							discordgo.Button{
								Label:    "Stop",
								Style:    discordgo.DangerButton,
								CustomID: "stop_button",
								Emoji: &discordgo.ComponentEmoji{
									Name: "⏹️",
								},
							},
						},
					},
					discordgo.ActionsRow{
						Components: []discordgo.MessageComponent{

							discordgo.Button{
								Label:    "Vol -",
								Style:    discordgo.PrimaryButton,
								CustomID: "vol_down_button",
								Emoji: &discordgo.ComponentEmoji{
									Name: "🔉",
								},
							},

							discordgo.Button{
								Label:    "Vol +",
								Style:    discordgo.PrimaryButton,
								CustomID: "vol_up_button",
								Emoji: &discordgo.ComponentEmoji{
									Name: "🔊",
								},
							},
						},
					},
				},
			})

			if player.Track == nil {
				toPlay = &tracks[0]
			} else {
				queue.Add(tracks[0])
			}
		},
		func() {
			_, _ = b.Session.InteractionResponseEdit(event.Interaction, &discordgo.WebhookEdit{
				Content: omit.Ptr(fmt.Sprintf("Nothing found for: `%s`", identifier)),
			})
		},
		func(err error) {
			_, _ = b.Session.InteractionResponseEdit(event.Interaction, &discordgo.WebhookEdit{
				Content: omit.Ptr(fmt.Sprintf("Error while looking up query: `%s`", err)),
			})
		},
	))
	if toPlay == nil {
		return nil
	}

	voice, _ := b.Session.State.VoiceState(event.GuildID, b.Session.State.User.ID)

	if voice == nil || voice.ChannelID != voiceState.ChannelID {

		if err = b.Session.ChannelVoiceJoinManual(
			event.GuildID,
			voiceState.ChannelID,
			false,
			false,
		); err != nil {
			return err
		}
	}

	return player.Update(context.TODO(), disgolink.WithTrack(*toPlay))
}
