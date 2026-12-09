package domain

import (
	"slices"
	"time"

	"github.com/passwordhash/cascade-hub-bot/internal/mrboard/models"
)

func ObserveBoard(groups []string, legacyGroup string, previous *models.BoardSnapshot, observations map[string][]models.MergeRequest, now time.Time, notificationTitle bool) (models.BoardSnapshot, []Item, map[string]string, []string, bool) {
	var old models.BoardSnapshot
	if previous != nil {
		old = *previous
		if old.Groups == nil && slices.Contains(groups, legacyGroup) {
			if _, observed := observations[legacyGroup]; !observed {
				return models.BoardSnapshot{}, nil, nil, nil, false
			}
		}
	}
	next := models.BoardSnapshot{Groups: make(map[string][]models.MergeRequest, len(groups))}
	var mrs, changed []models.MergeRequest
	seen := make(map[trackKey]bool)
	seenChanged := make(map[trackKey]bool)
	labels := make(map[string]string)
	for _, group := range groups {
		current, observed := observations[group]
		saved, initialized := old.Groups[group]
		if !observed {
			if !initialized {
				continue
			}
			current = saved
		}
		next.Groups[group] = current
		for _, mr := range current {
			key := trackKey{projectID: mr.ProjectID, iid: mr.IID}
			if !seen[key] {
				mrs = append(mrs, mr)
				seen[key] = true
			}
			for username, label := range mr.TelegramLabels {
				labels[username] = label
			}
			legacy := previous != nil && old.Groups == nil && group == legacyGroup
			if observed && (initialized || legacy) && !seenChanged[key] {
				changed = append(changed, mr)
				seenChanged[key] = true
			}
		}
	}
	next.Reviewers, next.Sections = Track(mrs, old.Reviewers, old.Sections, now)
	items := Items(mrs, next.Reviewers, next.Sections, labels, now)
	return next, items, labels, ReviewNotifications(changed, old.Reviewers, labels, notificationTitle), true
}
