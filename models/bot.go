package models

import (
	"sync"
	"time"

	"github.com/bwmarrin/discordgo"
	"github.com/disgoorg/disgolink/v4/disgolink"
)

type Bot struct {
	Session            *discordgo.Session
	Lavalink           *disgolink.Client
	Handlers           map[string]func(event *discordgo.InteractionCreate, data discordgo.ApplicationCommandInteractionData) error
	Queues             *QueueManager
	Volumes            map[string]float64
	NowPlayingMessages map[string]*NowPlayingMessage
	ProgressUpdaters   map[string]chan bool
	LeaveTimers        map[string]*time.Timer // TAMBAHKAN INI
	Mu                 sync.RWMutex
}

type NowPlayingMessage struct {
	ChannelID string
	MessageID string
}
