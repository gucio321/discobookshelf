package app

import (
	"fmt"
	"os"
	"os/signal"

	"github.com/bwmarrin/discordgo"
	"github.com/kpango/glg"
)

// TokenPrefix is according to discordgo.New "Bog" for bot tokens. This might be made  more flexible in  the future.
const TokenPrefix = "Bot"

type App struct {
	discordClient *discordgo.Session
}

// New creates a new app instance. (*App).Close is supposed to be called for each instance when it is no longer needed.
func New(token string) (result *App, err error) {
	glg.Info("Welcome to DiscoBookshelf Discord<->AudioBookshelf integration bot.")
	glg.Info("Setting up...")
	result = &App{}
	result.discordClient, err = discordgo.New(fmt.Sprintf("%s %s", TokenPrefix, token))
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

	glg.Debug("Creating invitation link in case you need to add the bot...")
	a.createInvitationLink()

	glg.Debug("Registering slash commands for the bot...")
	if err := a.registerCommands(); err != nil {
		return fmt.Errorf("registering commands: %w", err)
	}

	glg.Info("You're all set! Listening for events. Press Ctrl+C to exit.")
	stop := make(chan os.Signal, 1)
	signal.Notify(stop, os.Interrupt)
	<-stop

	return nil
}

func (a *App) Close() error {
	glg.Infof("Closing the app...")
	if err := a.discordClient.Close(); err != nil {
		return fmt.Errorf("closing discord client: %w", err)
	}
	return nil
}
