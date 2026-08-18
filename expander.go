package expander

import (
	"errors"
	"regexp"
	"time"

	"github.com/bwmarrin/discordgo"
)

// MessageURL はDiscord Message URLと各IDを保持
type MessageURL struct {
	URL       string
	GuildID   string
	ChannelID string
	MessageID string
}

// ExpandedMessage はDiscord Message URLの展開結果を保持
type ExpandedMessage struct {
	Guild       *discordgo.Guild
	GuildID     string
	ChannelID   string
	MessageID   string
	Content     string
	Author      *discordgo.User
	Timestamp   time.Time
	Attachments []*discordgo.MessageAttachment
	Embeds      []*discordgo.MessageEmbed
	JumpURL     string
}

// GuildID/ChannelID/MessageID
// Discord Snowflakeは17〜19桁を想定し、将来の桁数増加を考慮して20桁まで許容
var messageURLRegex = regexp.MustCompile(`https://discord\.com/channels/([0-9]{17,20})/([0-9]{17,20})/([0-9]{17,20})`)
var validMessageURLRegex = regexp.MustCompile(`^https://discord\.com/channels/([0-9]{17,20})/([0-9]{17,20})/([0-9]{17,20})$`)

// Expand はDiscord Message URLからMessageを展開して返す
func Expand(session *discordgo.Session, url string) (*ExpandedMessage, error) {

	parsedURL, err := ParseMessageURL(url)
	if err != nil {
		return nil, err
	}

	expandedMessage, err := ExpandFromParsed(session, parsedURL)

	return expandedMessage, err
}

// ExpandFromParsed はParse済みMessageURLからMessageを展開して返す
func ExpandFromParsed(session *discordgo.Session, parsedURL MessageURL) (*ExpandedMessage, error) {

	message, err := FetchMessageFromParsed(session, parsedURL)
	if err != nil {
		return nil, err
	}

	guild, err := getGuild(session, parsedURL.GuildID)
	if err != nil {
		return nil, err
	}

	expandedMessage := &ExpandedMessage{
		Guild:       guild,
		GuildID:     parsedURL.GuildID,
		ChannelID:   parsedURL.ChannelID,
		MessageID:   parsedURL.MessageID,
		Content:     message.Content,
		Author:      message.Author,
		Timestamp:   message.Timestamp,
		Attachments: message.Attachments,
		Embeds:      message.Embeds,
		JumpURL:     parsedURL.URL,
	}

	return expandedMessage, nil
}

// ExtractMessageURL はDiscord Message URLのみを抽出して返す
// https://discord.com/channels/123456789123456789/123456789123456789/123456789123456789
func ExtractMessageURL(message string) string {

	messageURL := messageURLRegex.FindString(message)
	if messageURL == "" {
		return ""
	}

	return messageURL
}

// ParseMessageURL はDiscord Message URLを解析し、URL・GuildID・ChannelID・MessageIDを返す
func ParseMessageURL(url string) (MessageURL, error) {

	matches := validMessageURLRegex.FindStringSubmatch(url)
	if matches == nil {
		return MessageURL{}, errors.New("failed to parse the message URL")
	}

	messageURL := MessageURL{
		URL:       matches[0],
		GuildID:   matches[1],
		ChannelID: matches[2],
		MessageID: matches[3],
	}

	return messageURL, nil
}

// FetchMessage はDiscord Message URLから*discordgo.Messageを取得して返す
func FetchMessage(session *discordgo.Session, url string) (*discordgo.Message, error) {

	parsedURL, err := ParseMessageURL(url)
	if err != nil {
		return nil, err
	}

	message, err := getChannelMessage(session, parsedURL)

	return message, err
}

// FetchMessageFromParsed はParse済みのMessageURLから*discordgo.Messageを取得して返す
func FetchMessageFromParsed(session *discordgo.Session, parsedURL MessageURL) (*discordgo.Message, error) {

	message, err := getChannelMessage(session, parsedURL)

	return message, err
}

// getGuild はGuildIDから*discordgo.Guildを取得して返す
func getGuild(session *discordgo.Session, guildID string) (*discordgo.Guild, error) {

	guild, err := session.Guild(guildID)
	if err != nil {
		return nil, err
	}

	return guild, nil
}

// getChannelMessage はMessageURLから*discordgo.Messageを取得して返す
func getChannelMessage(session *discordgo.Session, parsedURL MessageURL) (*discordgo.Message, error) {

	message, err := session.ChannelMessage(parsedURL.ChannelID, parsedURL.MessageID)

	return message, err
}
