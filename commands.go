package main

import (
	"log/slog"

	"github.com/bwmarrin/discordgo"
	"github.com/disgoorg/log"
)

var commands = []*discordgo.ApplicationCommand{
	{
		Name:        "play",
		Description: "Plays a song",
		Options: []*discordgo.ApplicationCommandOption{
			{
				Type:        discordgo.ApplicationCommandOptionString,
				Name:        "identifier",
				Description: "The song link or search query",
				Required:    true,
			},
		},
	},
}

func registerCommands(s *discordgo.Session) {
	guildID := ""

	if _, err := s.ApplicationCommandBulkOverwrite(s.State.User.ID, guildID, commands); err != nil {
		log.Warn("Failed to register commands", slog.Any("err", err))
	} else {
		log.Info("Commands Registered Successfully")
	}
}
