package telegram

import (
	"context"
	"encoding/json"
	"net/http"
	"net/http/httptest"
	"strings"
	"testing"
)

func TestBoardNotificationUsesStandardEmojiWithoutPreview(t *testing.T) {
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
			!strings.Contains(message.Text, " · @reviewer\n<a href=\"https://gitlab.example/project/-/merge_requests/3\">project!3</a>") {
			t.Errorf("unexpected payload: %+v", message)
		}
		if !strings.HasPrefix(message.Text, "<b>👀 На ревью</b>") {
			t.Errorf("expected ordinary emoji, got %q", message.Text)
		}
		_, _ = w.Write([]byte(`{"ok":true,"result":{}}`))
	}))
	defer server.Close()
	client := New("token")
	client.endpoint = server.URL
	if err := client.SendBoardNotification(context.Background(), -1, "👀 На ревью · @reviewer\nproject!3\nhttps://gitlab.example/project/-/merge_requests/3"); err != nil {
		t.Fatal(err)
	}
	if requests != 1 {
		t.Fatalf("requests = %d, want 1", requests)
	}
}
