package utils

import (
	"github.com/bwmarrin/discordgo"
)

// GetMusicButtons returns the standard music control buttons
func GetMusicButtons(loopLabel string) []discordgo.MessageComponent {
	return []discordgo.MessageComponent{
		discordgo.ActionsRow{
			Components: []discordgo.MessageComponent{
				discordgo.Button{Label: "Pause", Style: discordgo.SecondaryButton, CustomID: "pause_button"},
				discordgo.Button{Label: "Resume", Style: discordgo.SuccessButton, CustomID: "resume_button"},
				discordgo.Button{Label: "Skip", Style: discordgo.SecondaryButton, CustomID: "skip_button"},
				discordgo.Button{Label: "Stop", Style: discordgo.DangerButton, CustomID: "stop_button"},
			},
		},
		discordgo.ActionsRow{
			Components: []discordgo.MessageComponent{
				discordgo.Button{Label: "Queue", Style: discordgo.SecondaryButton, CustomID: "playlist_button"},
				discordgo.Button{Label: "Shuffle", Style: discordgo.SecondaryButton, CustomID: "shuffle_button"},
				discordgo.Button{Label: loopLabel, Style: discordgo.PrimaryButton, CustomID: "loop_button"},
				discordgo.Button{Label: "Clear", Style: discordgo.SecondaryButton, CustomID: "clear_button"},
			},
		},
		discordgo.ActionsRow{
			Components: []discordgo.MessageComponent{
				discordgo.Button{Label: "Vol -", Style: discordgo.PrimaryButton, CustomID: "vol_down_button"},
				discordgo.Button{Label: "Vol +", Style: discordgo.PrimaryButton, CustomID: "vol_up_button"},
			},
		},
	}
}
