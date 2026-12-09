package domain

import (
	"testing"
	"time"

	"github.com/passwordhash/cascade-hub-bot/internal/mrboard/models"
)

func TestObserveBoardKeepsOtherGroupAndBootstrapsWithoutNotifications(t *testing.T) {
	groups := []string{"money-mania", "alpha-bet"}
	mainMR := models.MergeRequest{ProjectID: 1, IID: 78, Author: "author", Reviewers: reviewers("reviewer", "unreviewed"), TelegramLabels: map[string]string{"reviewer": "@reviewer", "author": "@author"}}
	secondMR := mainMR
	secondMR.ProjectID = 2
	legacy := &models.BoardSnapshot{Reviewers: []models.ReviewerTrack{{ProjectID: 1, IID: 78, Username: "reviewer", State: models.StateUnreviewed}}}

	first, items, _, notifications, ready := ObserveBoard(groups, groups[0], legacy, map[string][]models.MergeRequest{groups[0]: {mainMR}, groups[1]: {secondMR}}, now, false)
	if !ready || len(items) != 2 || len(notifications) != 0 {
		t.Fatalf("bootstrapped = %t, items = %d, notifications = %q", ready, len(items), notifications)
	}

	mainMR.Reviewers = reviewers("reviewer", "approved")
	next, items, _, notifications, ready := ObserveBoard(groups, groups[0], &first, map[string][]models.MergeRequest{groups[0]: {mainMR}}, now.Add(time.Minute), false)
	if !ready || len(items) != 2 || len(next.Groups[groups[1]]) != 1 || len(notifications) != 1 {
		t.Fatalf("partial poll: ready = %t, items = %d, notifications = %q", ready, len(items), notifications)
	}

	_, items, _, notifications, ready = ObserveBoard(groups, groups[0], &next, map[string][]models.MergeRequest{groups[1]: {}}, now.Add(2*time.Minute), false)
	if !ready || len(items) != 1 || len(notifications) != 0 {
		t.Fatalf("empty successful poll: ready = %t, items = %d, notifications = %q", ready, len(items), notifications)
	}
}
