package bot

import (
	"encoding/json"
	"testing"
)

func TestCaptionKeyboardPreservesDownload(t *testing.T) {
	selection := CallbackButtonData{
		ID: "abcdefghijklmnopqrstuv", LinkKey: 123, Mode: CallbackButtonDataModeFile,
	}
	buttons := captionKeyboard(selection).InlineKeyboard[0]
	if len(buttons) != 2 {
		t.Fatalf("expected two caption choices, got %d", len(buttons))
	}
	for i, button := range buttons {
		if len(button.CallbackData) > 64 {
			t.Fatalf("callback exceeds Telegram's size limit: %s", button.CallbackData)
		}
		var got CallbackButtonData
		if err := json.Unmarshal([]byte(button.CallbackData), &got); err != nil {
			t.Fatal(err)
		}
		if got.WithCaption == nil || *got.WithCaption != (i == 0) {
			t.Fatalf("unexpected caption choice for %q", button.Text)
		}
		got.WithCaption = nil
		if got != selection {
			t.Fatalf("download selection changed for %q", button.Text)
		}
	}
}
