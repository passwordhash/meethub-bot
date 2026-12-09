package domain

import (
	"slices"
	"testing"

	"github.com/passwordhash/cascade-hub-bot/internal/mrboard/models"
)

func TestReviewNotifications(t *testing.T) {
	labels := map[string]string{"author": "@author", "reviewer": "@reviewer"}
	tests := []struct {
		name     string
		previous models.ReviewerState
		next     models.ReviewerState
		want     string
	}{
		{name: "first request", next: models.StateUnreviewed, want: "👀 На ревью · @reviewer"},
		{name: "repeat request", previous: models.StateRequestedChanges, next: models.StateUnreviewed, want: "🔄 На повторное ревью · @reviewer"},
		{name: "requested changes", previous: models.StateUnreviewed, next: models.StateRequestedChanges, want: "✏️ Нужны правки · @author"},
		{name: "approval", previous: models.StateUnreviewed, next: models.StateApproved, want: "✔️ Ревью одобрено · @author"},
		{name: "unchanged", previous: models.StateApproved, next: models.StateApproved},
		{name: "commented", previous: models.StateUnreviewed, next: models.StateReviewed},
		{name: "first observed already approved", next: models.StateApproved},
	}
	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			mr := models.MergeRequest{ProjectID: 1, IID: 2, Reference: "team/project!2", WebURL: "https://gitlab.example/team/project/-/merge_requests/2", Author: "author", Reviewers: []models.Reviewer{{Username: "reviewer", State: tt.next}}}
			var tracks []models.ReviewerTrack
			if tt.previous != "" {
				tracks = []models.ReviewerTrack{{ProjectID: 1, IID: 2, Username: "reviewer", State: tt.previous}}
			}
			var want []string
			if tt.want != "" {
				want = []string{tt.want + "\n" + mr.Reference + "\n" + mr.WebURL}
			}
			if got := ReviewNotifications([]models.MergeRequest{mr}, tracks, labels, false); !slices.Equal(got, want) {
				t.Fatalf("got %q, want %q", got, want)
			}
		})
	}
}

func TestReviewNotificationsWithServiceAndTitle(t *testing.T) {
	mr := models.MergeRequest{
		ProjectID: 1, IID: 2, Reference: "team/service-cascade-admin-frontend!2",
		Title:     "Исправить\n расчёт лимита и проверить правила",
		WebURL:    "https://gitlab.example/team/service-cascade-admin-frontend/-/merge_requests/2",
		Reviewers: []models.Reviewer{{Username: "reviewer", State: models.StateUnreviewed}},
	}
	got := ReviewNotifications([]models.MergeRequest{mr}, nil, map[string]string{"reviewer": "@reviewer"}, true)
	want := []string{"👀 На ревью · @reviewer\nservice-cascade-admin-frontend!2\n" + mr.WebURL + "\nИсправить расчёт лимита и проверить правила"}
	if !slices.Equal(got, want) {
		t.Fatalf("got %q, want %q", got, want)
	}
}
