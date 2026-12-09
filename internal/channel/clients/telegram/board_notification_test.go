package telegram

import (
	"context"
	"encoding/json"
	"net/http"
	"net/http/httptest"
	"testing"
)

func TestBoardNotificationUsesStandardEmojiWithoutPreview(t *testing.T) {
	const notification = "👀 На ревью · @reviewer\nproject!3\nhttps://gitlab.example/project/-/merge_requests/3"
	expected := []string{
		"<b>👀 На ревью</b> · @reviewer\n<a href=\"https://gitlab.example/project/-/merge_requests/3\">project!3</a>",
		"<b>👀 На ревью</b> · @reviewer\n\n<a href=\"https://gitlab.example/project/-/merge_requests/3\">project!3</a>\nFix &lt;status&gt; &amp; preserve all of the title",
	}
	requests := 0
	server := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		requests++
		var message struct {
			Text        string `json:"text"`
			ParseMode   string `json:"parse_mode"`
			LinkOptions struct {
				Disabled bool `json:"is_disabled"`
			} `json:"link_preview_options"`
		}
		if err := json.NewDecoder(r.Body).Decode(&message); err != nil {
			t.Error(err)
			w.WriteHeader(http.StatusInternalServerError)
			return
		}
		if message.ParseMode != "HTML" || !message.LinkOptions.Disabled ||
			requests > len(expected) || message.Text != expected[requests-1] {
			t.Errorf("unexpected payload: %+v", message)
		}
		_, _ = w.Write([]byte(`{"ok":true,"result":{}}`))
	}))
	defer server.Close()
	client := New("token")
	client.endpoint = server.URL
	for _, text := range []string{notification, notification + "\nFix <status> & preserve all of the title"} {
		if err := client.SendBoardNotification(context.Background(), -1, text); err != nil {
			t.Fatal(err)
		}
	}
	if requests != len(expected) {
		t.Fatalf("requests = %d, want %d", requests, len(expected))
	}
}
