# discordgo-expander
Discord Message URL extraction, parsing, fetching, and expansion library for [discordgo](https://github.com/bwmarrin/discordgo).

[discordgo](https://github.com/bwmarrin/discordgo)向けのDiscord Message URL抽出・解析・取得・展開ライブラリです。

## Preview / プレビュー

![discordgo-expander preview](./assets/preview.png)

## Features / 機能
- URL extraction / URL抽出
- URL parsing / URL解析
- Message fetching / メッセージ取得
- Message expansion / メッセージ展開

## Installation / インストール
```bash
go get github.com/o8sumeStudio/discordgo-expander@v0.1.0
```

## Usage / 使い方
### Expand

```go
package main

import (
	"fmt"

	"github.com/bwmarrin/discordgo"
	expander "github.com/o8sumeStudio/discordgo-expander"
)

func handler(session *discordgo.Session, message *discordgo.MessageCreate) {
	messageURL := expander.ExtractMessageURL(message.Content)
	if messageURL == "" {
		return
	}

	expandedMessage, err := expander.Expand(session, messageURL)
	if err != nil {
		return
	}

	fmt.Println(expandedMessage.Guild.Name)
	fmt.Println(expandedMessage.Content)
	fmt.Println(expandedMessage.Author.DisplayName())
}
```

## API
### High-level API / 高レベルAPI
- `Expand`
  - Parses, fetches, and expands a Discord Message URL into an `ExpandedMessage`.
  - Discord Message URLを解析・取得し、`ExpandedMessage`として展開します。
- `ExpandFromParsed`
  - Expands an already parsed `MessageURL`.
  - 解析済みの`MessageURL`を展開します。

### Low-level API / 低レベルAPI
- `ExtractMessageURL`
  - Extracts the first Discord Message URL from text.
  - テキストから最初のDiscord Message URLを抽出します。
- `ParseMessageURL`
  - Parses a Discord Message URL into `MessageURL`.
  - Discord Message URLを`MessageURL`に解析します。
- `FetchMessage`
  - Fetches the referenced `*discordgo.Message` from a Discord Message URL.
  - Discord Message URLから参照先の`*discordgo.Message`を取得します。
- `FetchMessageFromParsed`
  - Fetches the referenced message from an already parsed `MessageURL`.
  - 解析済みの`MessageURL` から参照先メッセージを取得します。

## Requirements / 要件
- Go
- [discordgo](https://github.com/bwmarrin/discordgo)

A bot session with access to the target Guild/Channel is required.

対象のGuild/ChannelへアクセスできるBot Sessionが必要です。

## Version / バージョン
The API may change before v1.0.0.

v1.0.0まではAPIが変更される可能性があります。

## License / ライセンス
MIT License. See LICENSE for details.