package telegram

import (
	"context"
	"html"
	"net/url"
	"strings"
)

func (c *Client) SendBoardNotification(ctx context.Context, chatID int64, text string) error {
	payload := map[string]any{
		"chat_id": chatID, "text": text,
		"link_preview_options": map[string]bool{"is_disabled": true},
	}
	lines := strings.SplitN(text, "\n", 4)
	if len(lines) < 3 {
		return c.call(ctx, "sendMessage", payload, nil)
	}
	link := html.EscapeString(lines[1])
	if target, err := url.Parse(lines[2]); err == nil && (target.Scheme == "https" || target.Scheme == "http") && target.Host != "" {
		link = `<a href="` + html.EscapeString(lines[2]) + `">` + link + "</a>"
	}
	if len(lines) == 4 && lines[3] != "" {
		link += " | " + html.EscapeString(lines[3])
	}
	action, recipient, _ := strings.Cut(lines[0], " · ")
	actionHTML := "<b>" + html.EscapeString(action) + "</b>"
	if recipient != "" {
		link = " · " + html.EscapeString(recipient) + "\n" + link
	} else {
		link = "\n" + link
	}
	payload["parse_mode"] = "HTML"
	payload["text"] = actionHTML + link
	return c.call(ctx, "sendMessage", payload, nil)
}
