package app

import (
	"fmt"

	"github.com/bwmarrin/discordgo"
	"github.com/kpango/glg"
)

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

func (a *App) ping(_ *discordgo.Session, _ *discordgo.InteractionCreate) {
	fmt.Println("Ping handler tirgiggered!!!")
}
