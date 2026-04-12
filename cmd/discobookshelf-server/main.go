package main

import (
	"github.com/gucio321/discobookshelf/pkg/app"
	"github.com/kpango/glg"
)

func main() {
	a, err := app.New(DiscordToken)
	if err != nil {
		glg.Fatalf("Error creating app: %s", err)
	}

	if err := a.Run(); err != nil {
		glg.Fatalf("Error running the app: %s", err)
	}

	defer a.Close()
}
