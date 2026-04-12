package app

import (
	"fmt"

	"github.com/bwmarrin/discordgo"
	"github.com/kpango/glg"
)

func (a *App) registerCommands() error {
	commands := []*discordgo.ApplicationCommand{
		{
			Name:        "ping",
			Description: "Check if the bot is alive!",
		},
	}

	registeredCommands := make([]*discordgo.ApplicationCommand, 0)
	for _, v := range commands {
		glg.Debug("Registering command: %s", v.Name)
		cmd, err := a.discordClient.ApplicationCommandCreate(a.discordClient.State.User.ID, "", v)
		if err != nil {
			return fmt.Errorf("command %s registration: %w", v.Name, err)
		}
		registeredCommands = append(registeredCommands, cmd)
	}

	return nil
}
