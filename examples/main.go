package main

import (
	"fmt"
	"log"
	"os"
	"os/signal"
	"syscall"
	"time"

	"github.com/bwmarrin/discordgo"

	"github.com/o8sumeStudio/discordgo-expander"
)

func main() {

	err := run()

	if err != nil {
		log.Fatal(err)
	}
}

func run() error {

	session, err := newSession()

	if err != nil {
		return err
	}

	defer func(session *discordgo.Session) {
		err := session.Close()
		if err != nil {
			log.Println(err)
		}
	}(session)

	err = session.Open()
	if err != nil {
		return err
	}

	sigs := make(chan os.Signal, 1)

	signal.Notify(
		sigs,
		os.Interrupt,
		syscall.SIGTERM,
	)
	<-sigs

	return nil
}

func newSession() (*discordgo.Session, error) {

	token := os.Getenv("DISCORD_BOT_TOKEN")
	if token == "" {
		return nil, fmt.Errorf("DISCORD_BOT_TOKEN not set")
	}

	session, err := discordgo.New("Bot " + token)
	if err != nil {
		return nil, err
	}

	session.Identify.Intents =
		discordgo.IntentsGuildMessages | discordgo.IntentMessageContent

	session.AddHandler(newOnMessageCreateHandler())

	return session, nil
}

func newOnMessageCreateHandler() func(*discordgo.Session, *discordgo.MessageCreate) {

	return func(session *discordgo.Session, message *discordgo.MessageCreate) {

		if message.WebhookID != "" {
			return
		}

		if message.Author == nil {
			log.Println("message.Author is nil")
			return
		}
		if message.Author.Bot {
			return
		}

		messageURL := expander.ExtractMessageURL(message.Content)
		if messageURL == "" {
			return
		}

		expandedMessage, err := expander.Expand(session, messageURL)
		if err != nil {
			log.Println(err)
			return
		}

		if expandedMessage.Author == nil {
			log.Println("expandedMessage.Author is nil")
			return
		}

		embed := &discordgo.MessageEmbed{
			Description: expandedMessage.Content,
			Timestamp:   expandedMessage.Timestamp.Format(time.RFC3339),
			Author: &discordgo.MessageEmbedAuthor{
				Name:    expandedMessage.Author.DisplayName(),
				IconURL: expandedMessage.Author.AvatarURL("16"),
			},
			Footer: &discordgo.MessageEmbedFooter{
				Text:    expandedMessage.Guild.Name,
				IconURL: expandedMessage.Guild.IconURL("16"),
			},
		}

		_, err = session.ChannelMessageSendEmbed(message.ChannelID, embed)
		if err != nil {
			log.Println(err)
			return
		}
	}
}
