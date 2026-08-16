package expander

import (
	"os"
	"testing"

	"github.com/bwmarrin/discordgo"
)

var token = os.Getenv("TEST_DISCORD_BOT_TOKEN")

const expectedMessageContent = "expander-test"

func newSession() (*discordgo.Session, error) {

	session, err := discordgo.New("Bot " + token)
	if err != nil {
		return nil, err
	}

	return session, nil
}

func newTestSession(t *testing.T) *discordgo.Session {
	t.Helper()

	if token == "" {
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
