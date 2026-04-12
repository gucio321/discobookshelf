package app

import (
	"bytes"
	_ "embed"
	"fmt"
	"time"

	"github.com/bwmarrin/discordgo"
	"github.com/kpango/glg"
	"github.com/pion/opus/pkg/oggreader"
)

//go:embed maciek.opus
var data []byte

func (a *App) registerCommands() error {
	commands := map[string]struct {
		cmd     *discordgo.ApplicationCommand
		handler func(s *discordgo.Session, i *discordgo.InteractionCreate)
	}{
		"ping": {
			cmd: &discordgo.ApplicationCommand{
				Name:        "ping",
				Description: "Check if the bot is alive!",
			},
			handler: a.ping,
		},
		"debug": {
			cmd: &discordgo.ApplicationCommand{
				Name:        "debug",
				Description: "Debug is debug. You can't really tell what it does.",
				Options:     []*discordgo.ApplicationCommandOption{
					/*
						{
							Name: "book name",
						},
					*/
				},
			},
			handler: a.debug,
		},
	}

	registeredCommands := make([]*discordgo.ApplicationCommand, 0)
	for name, v := range commands {
		glg.Debugf("Registering command: %s", name)
		cmd, err := a.discordClient.ApplicationCommandCreate(a.discordClient.State.User.ID, "", v.cmd)
		if err != nil {
			return fmt.Errorf("command %s registration: %w", name, err)
		}
		registeredCommands = append(registeredCommands, cmd)
	}

	glg.Debug("Adding command handler")
	a.discordClient.AddHandler(func(s *discordgo.Session, i *discordgo.InteractionCreate) {
		glg.Debugf("Command Received: %s", i.ApplicationCommandData().Name)
		if v, ok := commands[i.ApplicationCommandData().Name]; ok {
			if handler := v.handler; handler != nil {
				handler(s, i)
			} else {
				glg.Errorf("No handler for command: %s", i.ApplicationCommandData().Name)
			}
		}
	})

	return nil
}

func (a *App) ping(s *discordgo.Session, i *discordgo.InteractionCreate) {
	s.InteractionRespond(i.Interaction, &discordgo.InteractionResponse{
		Type: discordgo.InteractionResponseChannelMessageWithSource,
		Data: &discordgo.InteractionResponseData{
			Content: "Pong!",
		},
	})
}

func (a *App) debug(s *discordgo.Session, i *discordgo.InteractionCreate) {
	guildID := i.GuildID
	userID := i.Member.User.ID
	guild, err := s.State.Guild(guildID)
	if err != nil {
		glg.Errorf("Failed to get guild from state: %v", err)
		return // TODO: handle this with dc response if possible
	}

	// find userID in guild VCs
	var vcID string
	for _, vc := range guild.VoiceStates {
		if vc.UserID == userID {
			vcID = vc.ChannelID
		}
	}

	glg.Debugf("User %s is in VC: %s", userID, vcID)

	// We only really care about receiving voice state updates.
	s.Identify.Intents = discordgo.MakeIntent(discordgo.IntentsGuildVoiceStates)

	vc, err := s.ChannelVoiceJoin(guildID, vcID, false, false)
	if err != nil {
		glg.Errorf("Failed to join voice channel: %v", err)
		return // TODO: handle this with dc response if possible
	}

	for x := false; x; x = vc.Ready {
		time.Sleep(100 * time.Millisecond)
	}

	reader := bytes.NewReader(data) // TODO: put some actual data here - from bookshelf

	// use an ogg reader lib
	oggReader, _, err := oggreader.NewWith(reader)
	if err != nil {
		glg.Errorf("Failed to create Ogg reader: %v", err)
		return
	}

	if err = vc.Speaking(true); err != nil {
		glg.Errorf("Failed to start speaking: %v", err)
		return
	}

	for {
		packet, _, err := oggReader.ParseNextPage()
		if err != nil {
			break
		}

		for _, d := range packet {
			vc.OpusSend <- d
			time.Sleep(20 * time.Millisecond)
		}
	}

	// vc.OpusSend <- data[:1000]

	s.InteractionRespond(i.Interaction, &discordgo.InteractionResponse{
		Type: discordgo.InteractionResponseChannelMessageWithSource,
		Data: &discordgo.InteractionResponseData{
			Content: "Debug command executed!",
		},
	})
}
