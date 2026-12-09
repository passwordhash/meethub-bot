package domain

import (
	"fmt"
	"path"
	"strings"

	"github.com/passwordhash/cascade-hub-bot/internal/mrboard/models"
)

func ReviewNotifications(mrs []models.MergeRequest, previous []models.ReviewerTrack, labels map[string]string, showTitle bool) []string {
	states := make(map[trackKey]models.ReviewerState, len(previous))
	for _, track := range previous {
		states[trackKey{track.ProjectID, track.IID, track.Username}] = track.State
	}
	var messages []string
	for _, mr := range mrs {
		if !IsTeam(mr, labels) {
			continue
		}
		linkText := mr.Reference
		if showTitle {
			linkText = notificationLinkText(mr)
		}
		for _, reviewer := range mr.Reviewers {
			key := trackKey{mr.ProjectID, mr.IID, reviewer.Username}
			state, existed := states[key]
			if state == reviewer.State || (!existed && reviewer.State != models.StateUnreviewed) {
				continue
			}
			recipient := mr.Author
			var action string
			switch reviewer.State {
			case models.StateUnreviewed:
				recipient = reviewer.Username
				action = "👀 На ревью"
				if existed {
					action = "🔄 На повторное ревью"
				}
			case models.StateRequestedChanges:
				action = "✏️ Нужны правки"
			case models.StateApproved:
				action = "✔️ Ревью одобрено"
			default:
				continue
			}
			mention := labels[strings.ToLower(recipient)]
			if mention == "" {
				mention = recipient
			}
			messages = append(messages, fmt.Sprintf("%s · %s\n%s\n%s", action, mention, linkText, mr.WebURL))
		}
	}
	return messages
}

// Keep the MR link compact on mobile while leaving room for both names.
func notificationLinkText(mr models.MergeRequest) string {
	const maxLinkLength = 30
	const maxServiceLength = 14
	const separator = " | "

	project, _, _ := strings.Cut(mr.Reference, "!")
	service := strings.Join(strings.Fields(path.Base(project)), " ")
	if service == "." || service == "/" || service == "" {
		service = "MR"
	}
	title := strings.Join(strings.Fields(mr.Title), " ")
	if title == "" {
		return ellipsize(service, maxLinkLength)
	}
	service = ellipsize(service, maxServiceLength)
	remaining := maxLinkLength - len([]rune(service+separator))
	return service + separator + ellipsize(title, remaining)
}

func ellipsize(value string, limit int) string {
	chars := []rune(value)
	if len(chars) <= limit {
		return value
	}
	return string(chars[:limit-1]) + "…"
}
