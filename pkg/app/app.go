package app

import (
	"fmt"

	"github.com/bwmarrin/discordgo"
	"github.com/kpango/glg"
)

const BotName = "DiscoBookshelf"

type App struct {
	discordClient *discordgo.Session
}

// New creates a new app instance. (*App).Close is supposed to be called for each instance when it is no longer needed.
func New(token string) (result *App, err error) {
	glg.Info("Welcome to DiscoBookshelf Discord<->AudioBookshelf integration bot.")
	glg.Info("Setting up...")
	result = &App{}
	result.discordClient, err = discordgo.New(fmt.Sprintf("%s %s", BotName, token))
	if err != nil {
		return nil, fmt.Errorf("creating discord client: %w", err)
	}

	return result, nil
}

func (a *App) Run() error {
	glg.Info("Running...")
	// actually connect to discord
	glg.Debug("Trying to connect to discord")
	if err := a.discordClient.Open(); err != nil {
		return fmt.Errorf("connecting to discord: %w", err)
	}

	return nil
}

func (a *App) Close() error {
	glg.Infof("Closing the app...")
	if err := a.discordClient.Close(); err != nil {
		return fmt.Errorf("closing discord client: %w", err)
	}
	return nil
}
