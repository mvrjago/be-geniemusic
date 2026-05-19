package commands

import (
	"github.com/bwmarrin/discordgo"

	"geniemusic/models"
	"geniemusic/utils"
)

// Loop handles slash command /loop
func Loop(bot *models.Bot, event *discordgo.InteractionCreate, data discordgo.ApplicationCommandInteractionData) error {
	utils.LogCommand(event.Member.User.ID, event.Member.User.Username, "loop", event.GuildID)

	queue := bot.Queues.Get(event.GuildID)
	if queue == nil {
		return bot.Session.InteractionRespond(event.Interaction, &discordgo.InteractionResponse{
			Type: discordgo.InteractionResponseChannelMessageWithSource,
			Data: &discordgo.InteractionResponseData{
				Content: "❌ No queue found. Play a song first!",
				Flags:   discordgo.MessageFlagsEphemeral,
			},
		})
	}

	// Get loop type from option (if provided)
	var loopType string
	if len(data.Options) > 0 {
		loopType = data.Options[0].StringValue()
	}

	var response string

	switch loopType {
	case "off":
		queue.Type = models.QueueTypeNormal
		response = "🔁 **Loop mode: OFF** - Playlist will play normally."
		utils.LogInfo("Loop mode changed to Normal for guild %s", event.GuildID)

	case "track":
		queue.Type = models.QueueTypeRepeatTrack
		response = "🔁 **Loop mode: SINGLE TRACK** - Current track will repeat indefinitely."
		utils.LogInfo("Loop mode changed to Repeat Track for guild %s", event.GuildID)

	case "queue":
		queue.Type = models.QueueTypeRepeatQueue
		response = "🔁 **Loop mode: FULL QUEUE** - Entire queue will repeat."
		utils.LogInfo("Loop mode changed to Repeat Queue for guild %s", event.GuildID)

	default:
		// Toggle mode if no option provided
		switch queue.Type {
		case models.QueueTypeNormal:
			queue.Type = models.QueueTypeRepeatTrack
			response = "🔁 **Loop mode: SINGLE TRACK** - Current track will repeat indefinitely."
			utils.LogInfo("Loop mode toggled to Repeat Track for guild %s", event.GuildID)

		case models.QueueTypeRepeatTrack:
			queue.Type = models.QueueTypeRepeatQueue
			response = "🔁 **Loop mode: FULL QUEUE** - Entire queue will repeat."
			utils.LogInfo("Loop mode toggled to Repeat Queue for guild %s", event.GuildID)

		case models.QueueTypeRepeatQueue:
			queue.Type = models.QueueTypeNormal
			response = "🔁 **Loop mode: OFF** - Normal playback."
			utils.LogInfo("Loop mode toggled to Normal for guild %s", event.GuildID)

		default:
			queue.Type = models.QueueTypeNormal
			response = "🔁 **Loop mode: OFF** - Normal playback."
		}
	}

	return bot.Session.InteractionRespond(event.Interaction, &discordgo.InteractionResponse{
		Type: discordgo.InteractionResponseChannelMessageWithSource,
		Data: &discordgo.InteractionResponseData{
			Content: response,
			Flags:   discordgo.MessageFlagsEphemeral,
		},
	})
}

// LoopButton handles loop button click (toggle mode)
func LoopButton(bot *models.Bot, event *discordgo.InteractionCreate) {
	utils.LogCommand(event.Member.User.ID, event.Member.User.Username, "button:loop", event.GuildID)

	queue := bot.Queues.Get(event.GuildID)
	if queue == nil {
		bot.Session.InteractionRespond(event.Interaction, &discordgo.InteractionResponse{
			Type: discordgo.InteractionResponseChannelMessageWithSource,
			Data: &discordgo.InteractionResponseData{
				Content: "❌ No queue found. Play a song first!",
				Flags:   discordgo.MessageFlagsEphemeral,
			},
		})
		return
	}

	var response string

	// Toggle loop mode
	switch queue.Type {
	case models.QueueTypeNormal:
		queue.Type = models.QueueTypeRepeatTrack
		response = "🔁 **Loop mode: SINGLE TRACK** - Current track will repeat."
		utils.LogInfo("Loop mode toggled to Repeat Track for guild %s", event.GuildID)

	case models.QueueTypeRepeatTrack:
		queue.Type = models.QueueTypeRepeatQueue
		response = "🔁 **Loop mode: FULL QUEUE** - Entire queue will repeat."
		utils.LogInfo("Loop mode toggled to Repeat Queue for guild %s", event.GuildID)

	case models.QueueTypeRepeatQueue:
		queue.Type = models.QueueTypeNormal
		response = "🔁 **Loop mode: OFF** - Normal playback."
		utils.LogInfo("Loop mode toggled to Normal for guild %s", event.GuildID)

	default:
		queue.Type = models.QueueTypeNormal
		response = "🔁 **Loop mode: OFF** - Normal playback."
	}

	bot.Session.InteractionRespond(event.Interaction, &discordgo.InteractionResponse{
		Type: discordgo.InteractionResponseChannelMessageWithSource,
		Data: &discordgo.InteractionResponseData{
			Content: response,
			Flags:   discordgo.MessageFlagsEphemeral,
		},
	})
}
