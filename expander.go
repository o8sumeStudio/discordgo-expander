package expander

import (
	"fmt"
	"regexp"

	"github.com/bwmarrin/discordgo"
)

// MessageURL はDiscord Message URLを構成する各IDを保持
type MessageURL struct {
	URL       string
	GuildID   string
	ChannelID string
	MessageID string
}

// GuildID/ChannelID/MessageID
// IDは通常18桁(17~19桁) Old: 17 Basic: 18 New: 19
var messageURLRegex = regexp.MustCompile(`https://discord\.com/channels/([0-9]{17,20})/([0-9]{17,20})/([0-9]{17,20})`)

// ExtractMessageURL はDiscord Message URLのみを抽出して返す
// https://discord.com/channels/123456789123456789/123456789123456789/123456789123456789
func ExtractMessageURL(m string) string {

	messageURL := messageURLRegex.FindString(m)
	if messageURL == "" {
		return ""
	}

	return messageURL
}

// ParseMessageURL はDiscord Message URLを解析し、URL・GuildID・ChannelID・MessageIDを返す
func ParseMessageURL(u string) (MessageURL, error) {

	text := messageURLRegex.FindStringSubmatch(u)
	if text == nil {
		return MessageURL{}, fmt.Errorf("URL解析失敗")
	}

	structMessageURL := MessageURL{
		URL:       text[0],
		GuildID:   text[1],
		ChannelID: text[2],
		MessageID: text[3],
	}

	return structMessageURL, nil
}

// getChannelMessage はMessageURLから*discordgo.Messageを取得して返す
func getChannelMessage(s *discordgo.Session, parsedURL MessageURL) (*discordgo.Message, error) {

	message, err := s.ChannelMessage(parsedURL.ChannelID, parsedURL.MessageID)
	if err != nil {
		return nil, err
	}

	return message, nil
}

// FetchMessage はDiscord Message URLから*discordgo.Messageを取得して返す
func FetchMessage(s *discordgo.Session, u string) (*discordgo.Message, error) {

	parsedURL, err := ParseMessageURL(u)
	if err != nil {
		return nil, err
	}

	message, err := getChannelMessage(s, parsedURL)
	if err != nil {
		return message, err
	}

	return message, nil
}

// FetchMessageFromParsed はParse済みのChannelIDとMessageIDから*discordgo.Messageを取得して返す
func FetchMessageFromParsed(s *discordgo.Session, parsedURL MessageURL) (*discordgo.Message, error) {

	message, err := getChannelMessage(s, parsedURL)
	if err != nil {
		return message, err
	}

	return message, nil
}
