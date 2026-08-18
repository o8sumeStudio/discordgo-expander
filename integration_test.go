package expander

import (
	"os"
	"testing"

	"github.com/bwmarrin/discordgo"
)

var testBotToken = os.Getenv("TEST_DISCORD_BOT_TOKEN")

const (
	expectedMessageContent = "expander-test"
	expectedGuildID        = "1529470733808566375"
	expectedChannelID      = "1538547382168461312"
	expectedMessageID      = "1538547455636013148"
	expectedJumpURL        = expectedURL
	expectedUserID         = "1529460131647983782"
)

func newSession() (*discordgo.Session, error) {

	session, err := discordgo.New("Bot " + testBotToken)
	if err != nil {
		return nil, err
	}

	return session, nil
}

func newTestSession(t *testing.T) *discordgo.Session {
	t.Helper()

	if testBotToken == "" {
		t.Skip("TEST_DISCORD_BOT_TOKEN is not set")
	}

	session, err := newSession()
	if err != nil {
		t.Fatal(err)
	}

	return session
}

func TestGetChannelMessage(t *testing.T) {

	session := newTestSession(t)

	parsedURL, err := ParseMessageURL(expectedURL)
	if err != nil {
		t.Fatal(err)
	}

	message, err := getChannelMessage(session, parsedURL)
	if err != nil {
		t.Fatal(err)
	}

	if message.Content != expectedMessageContent {
		t.Fatalf("expected: %s, got: %s", expectedMessageContent, message.Content)
	}

}

func TestFetchMessage(t *testing.T) {

	session := newTestSession(t)

	message, err := FetchMessage(session, expectedURL)
	if err != nil {
		t.Fatal(err)
	}

	if message.Content != expectedMessageContent {
		t.Fatalf("expected: %s, got: %s", expectedMessageContent, message.Content)
	}
}

func TestFetchMessageFromParsed(t *testing.T) {

	session := newTestSession(t)

	parsedURL, err := ParseMessageURL(expectedURL)
	if err != nil {
		t.Fatal(err)
	}

	message, err := FetchMessageFromParsed(session, parsedURL)
	if err != nil {
		t.Fatal(err)
	}

	if message.Content != expectedMessageContent {
		t.Fatalf("expected: %s, got: %s", expectedMessageContent, message.Content)
	}
}

func TestExpand(t *testing.T) {

	session := newTestSession(t)

	expanded, err := Expand(session, expectedURL)
	if err != nil {
		t.Fatal(err)
	}

	if expanded.Guild.ID != expectedGuildID {
		t.Fatalf("expected: %s, got: %s", expectedGuildID, expanded.Guild.ID)
	}

	if expanded.GuildID != expectedGuildID {
		t.Fatalf("expected: %s, got: %s", expectedGuildID, expanded.GuildID)
	}

	if expanded.ChannelID != expectedChannelID {
		t.Fatalf("expected: %s, got: %s", expectedChannelID, expanded.ChannelID)
	}

	if expanded.MessageID != expectedMessageID {
		t.Fatalf("expected: %s, got: %s", expectedMessageID, expanded.MessageID)
	}

	if expanded.Content != expectedMessageContent {
		t.Fatalf("expected: %s, got: %s", expectedMessageContent, expanded.Content)
	}

	if expanded.JumpURL != expectedJumpURL {
		t.Fatalf("expected: %s, got: %s", expectedJumpURL, expanded.JumpURL)
	}

	if expanded.Author == nil {
		t.Fatal("expected author, got nil")
	}

	if expanded.Author.ID != expectedUserID {
		t.Fatalf("expected: %s, got: %s", expectedUserID, expanded.Author.ID)
	}

	if expanded.Timestamp.IsZero() {
		t.Fatalf("expected non-zero timestamp")
	}

	if len(expanded.Attachments) != 0 {
		t.Fatal("expected no attachments")
	}

	if len(expanded.Embeds) != 0 {
		t.Fatal("expected no embeds")
	}
}

func TestExpandFromParsed(t *testing.T) {

	session := newTestSession(t)

	parsedURL, err := ParseMessageURL(expectedURL)
	if err != nil {
		t.Fatal(err)
	}

	expanded, err := ExpandFromParsed(session, parsedURL)
	if err != nil {
		t.Fatal(err)
	}

	if expanded.MessageID != expectedMessageID {
		t.Fatalf("expected: %s, got: %s", expectedMessageID, expanded.MessageID)
	}

	if expanded.Content != expectedMessageContent {
		t.Fatalf("expected: %s, got: %s", expectedMessageContent, expanded.Content)
	}

	if expanded.Author == nil {
		t.Fatal("expected author, got nil")
	}

	if expanded.Author.ID != expectedUserID {
		t.Fatalf("expected: %s, got: %s", expectedUserID, expanded.Author.ID)
	}
}
