package domain

import (
	"fmt"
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
		reference, titleLine := mr.Reference, ""
		if showTitle {
			reference = reference[strings.LastIndex(reference, "/")+1:]
			if title := strings.Join(strings.Fields(mr.Title), " "); title != "" {
				titleLine = "\n" + title
			}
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
			messages = append(messages, fmt.Sprintf("%s · %s\n%s\n%s", action, mention, reference, mr.WebURL+titleLine))
		}
	}
	return messages
}
