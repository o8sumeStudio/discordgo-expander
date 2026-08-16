package expander

import (
	"testing"
)

const validMessageContent = "みてこれ！https://discord.com/channels/1529470733808566375/1538547382168461312/1538547455636013148"
const expectedURL = "https://discord.com/channels/1529470733808566375/1538547382168461312/1538547455636013148"

func TestExtractMessageURL(t *testing.T) {

	url := ExtractMessageURL(validMessageContent)

	if url != expectedURL {
		t.Fatalf("expected %s, got %s", expectedURL, url)
	}
}

func TestParseMessage(t *testing.T) {

	url := ExtractMessageURL(validMessageContent)
	message, err := ParseMessageURL(url)
	if err != nil {
		t.Fatal(err)
	}

	expectedMessageURL := MessageURL{
		URL:       expectedURL,
		GuildID:   "1529470733808566375",
		ChannelID: "1538547382168461312",
		MessageID: "1538547455636013148",
	}

	if message != expectedMessageURL {
		t.Fatalf("expected %v, got %v", expectedMessageURL, message)
	}
}
