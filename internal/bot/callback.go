package bot

import (
	"RedditDownloaderBot/pkg/util"
	"github.com/PaulSonOfLars/gotgbot/v2"
)

// CallbackButtonData is the data which is sent to us after user clicks on an inline button
// It might look dumb, but I use json to store in button query data
type CallbackButtonData struct {
	// The id to search the cache for it.
	// ID is the base64 of the uuid.UUID instead of hex
	ID string `json:"u"`
	// In the map of the data, CallbackDataCached.Links is the one we are looking for
	// We use this key to get the url of the media we are looking for
	LinkKey int `json:"l"`
	// Mode might be used for some medias to apply an option
	Mode CallbackButtonDataMode `json:"m,omitempty"`
	// Nil until the user chooses whether to include captions for this download.
	WithCaption *bool `json:"c,omitempty"`
}

// CallbackButtonDataMode specifies some options of callback data if needed
type CallbackButtonDataMode uint8

const (
	// CallbackButtonDataModePhoto means that we should use photo instead of file to send it to Telegram
	CallbackButtonDataModePhoto CallbackButtonDataMode = iota
	// CallbackButtonDataModeFile means that we should use file instead of photo to send it to Telegram
	CallbackButtonDataModeFile
)

// String returns the json format of CallbackButtonData
func (c CallbackButtonData) String() string {
	return util.ToJsonString(c)
}

func captionKeyboard(data CallbackButtonData) gotgbot.InlineKeyboardMarkup {
	button := func(text string, withCaption bool) gotgbot.InlineKeyboardButton {
		data.WithCaption = &withCaption
		return gotgbot.InlineKeyboardButton{Text: text, CallbackData: data.String()}
	}
	return gotgbot.InlineKeyboardMarkup{InlineKeyboard: [][]gotgbot.InlineKeyboardButton{{
		button("With caption", true), button("Without caption", false),
	}}}
}
