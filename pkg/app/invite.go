package app

import (
	"fmt"

	"github.com/kpango/glg"
)

// ref: https://discordjs.guide/legacy/preparations/adding-your-app
func (a *App) createInvitationLink() {
	botID := a.discordClient.State.Ready.User.ID
	url := fmt.Sprintf("https://discord.com/oauth2/authorize?client_id=%s", botID)
	glg.Infof("Invite link: %s", url)
}
