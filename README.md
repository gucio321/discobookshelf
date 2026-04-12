# Discobookshelf
**Discobookshelf** is meant to be a self-hosted discord bot for streaming audiobooks from audiobookshelf directly on discord voice chat.


## Resources
- discord API reference https://docs.discord.com/developers/intro
- golang integration: https://github.com/bwmarrin/discordgo
- discord applications dashboard: https://discord.com/developers/applications

## Project Status

- [ ] Discord
    - [X] Discord API authentication
    - [ ] Registering slash commands for bot communication
    - [ ] Joining voice chat
    - [ ] Streaming audio to the voice chat
- [ ] Audiobookshelf
    - [ ] API authentication
    - [ ] Fetching audiobook metadata
    - [ ] Streaming audiobooks
- [ ] Deployment
    - [ ] Containerization with Dockerfile
    - [ ] Deploying the docker image to some container registry (probably ghcr.io)
