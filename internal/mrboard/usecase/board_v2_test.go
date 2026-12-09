package usecase

import (
	"context"
	"strings"
	"testing"
	"time"

	channelmodels "github.com/passwordhash/cascade-hub-bot/internal/channel/models"
	"github.com/passwordhash/cascade-hub-bot/internal/mrboard/domain"
	"github.com/passwordhash/cascade-hub-bot/internal/mrboard/models"
	"go.uber.org/mock/gomock"
)

func TestBoardV2InitialPollAndReviewRequest(t *testing.T) {
	ctrl := gomock.NewController(t)
	source := NewMockgitLabClient(ctrl)
	repository := NewMockboardV2Repository(ctrl)
	telegram := NewMockboardV2Client(ctrl)
	sources := []BoardSource{{Group: "team", Client: source, Interval: time.Minute}}
	board := NewBoardV2(sources, "team", repository, telegram)
	ctx := context.Background()
	target := models.BoardTarget{ID: 1, ChannelID: -10, ChatID: -20}
	mr := models.MergeRequest{ProjectID: 1, IID: 2, Reference: "project!2", WebURL: "https://gitlab.example/project/-/merge_requests/2", Author: "author", TelegramLabels: map[string]string{"reviewer": "@reviewer"}, Reviewers: []models.Reviewer{{Username: "reviewer", State: models.StateUnreviewed}}}

	repository.EXPECT().GetTargets(ctx).Return([]models.BoardTarget{target}, nil)
	source.EXPECT().OpenMergeRequests(ctx).Return([]models.MergeRequest{mr}, nil)
	repository.EXPECT().SaveObservation(ctx, target, gomock.Any(), []string(nil)).
		DoAndReturn(func(_ context.Context, _ models.BoardTarget, snapshot models.BoardSnapshot, _ []string) (bool, error) {
			target.Snapshot = &snapshot
			target.Revision++
			return true, nil
		})
	telegram.EXPECT().SendBoard(ctx, target.ChatID, gomock.Any()).Return(int64(42), nil)
	repository.EXPECT().SaveMessage(ctx, gomock.Any()).
		DoAndReturn(func(_ context.Context, updated models.BoardTarget) error {
			target.MessageID, target.Body = updated.MessageID, updated.Body
			return nil
		})
	telegram.EXPECT().PinBoard(ctx, target.ChatID, int64(42)).Return(nil)
	repository.EXPECT().GetNotifications(ctx, target.ID).Return(nil, nil)
	if err := board.poll(ctx, sources); err != nil {
		t.Fatal(err)
	}

	newMR := mr
	newMR.IID, newMR.Reference, newMR.WebURL = 3, "project!3", "https://gitlab.example/project/-/merge_requests/3"
	newMR.Title = "Исправить лимит"
	target.NotificationTitle = true
	message := "👀 На ревью · @reviewer\nproject!3\n" + newMR.WebURL + "\nИсправить лимит"
	repository.EXPECT().GetTargets(ctx).Return([]models.BoardTarget{target}, nil)
	source.EXPECT().OpenMergeRequests(ctx).Return([]models.MergeRequest{mr, newMR}, nil)
	repository.EXPECT().SaveObservation(ctx, target, gomock.Any(), []string{message}).Return(true, nil)
	telegram.EXPECT().EditBoard(ctx, target.ChatID, int64(42), gomock.Any()).Return(nil)
	repository.EXPECT().SaveMessage(ctx, gomock.Any()).Return(nil)
	telegram.EXPECT().PinnedMessageID(ctx, target.ChatID).Return(int64(42), nil)
	repository.EXPECT().GetNotifications(ctx, target.ID).Return([]models.BoardNotification{{ID: 1, Message: message}}, nil)
	telegram.EXPECT().SendBoardNotification(ctx, target.ChatID, message).Return(nil)
	repository.EXPECT().DeleteNotification(ctx, int64(1)).Return(nil)
	if err := board.poll(ctx, sources); err != nil {
		t.Fatal(err)
	}
}

func TestBoardV2EditsExistingMessageWhenDisplaySettingsChange(t *testing.T) {
	ctx := context.Background()
	now := time.Date(2026, 1, 1, 12, 0, 0, 0, time.UTC)
	sources := []BoardSource{{Group: "team"}}
	observations := map[string][]models.MergeRequest{"team": {{
		ProjectID: 1, IID: 2, Reference: "project!2",
		WebURL: "https://gitlab.example/project/-/merge_requests/2", Author: "author",
		TelegramLabels: map[string]string{"author": "@author"},
		Reviewers:      []models.Reviewer{{Username: "reviewer", State: models.StateUnreviewed}},
	}}}
	snapshot, items, labels, _, ready := domain.ObserveBoard([]string{"team"}, "team", nil, observations, now, false)
	if !ready || len(items) == 0 {
		t.Fatal("expected a populated board")
	}
	oldBody := domain.RenderBoardBody(items, labels, channelmodels.BoardViewBalls, false, now)

	for _, tc := range []struct {
		name     string
		view     channelmodels.BoardView
		textView bool
	}{
		{name: "change grouping", view: channelmodels.BoardViewProject},
		{name: "switch to text list", view: channelmodels.BoardViewBalls, textView: true},
	} {
		t.Run(tc.name, func(t *testing.T) {
			ctrl := gomock.NewController(t)
			repository := NewMockboardV2Repository(ctrl)
			telegram := NewMockboardV2Client(ctrl)
			board := NewBoardV2(sources, "team", repository, telegram)
			target := models.BoardTarget{
				ID: 1, ChatID: -20, MessageID: 42, Snapshot: &snapshot,
				Body: oldBody, BoardView: tc.view, TextView: tc.textView,
			}
			newBody := domain.RenderBoardBody(items, labels, tc.view, tc.textView, now)
			if newBody == oldBody || !strings.Contains(newBody, "project!2") {
				t.Fatalf("expected a reformatted board with the same MR, got %q", newBody)
			}
			updated := target
			updated.Body = newBody
			gomock.InOrder(
				repository.EXPECT().SaveObservation(ctx, target, gomock.Any(), []string(nil)).Return(true, nil),
				telegram.EXPECT().EditBoard(ctx, target.ChatID, target.MessageID, domain.Render(newBody, now)).Return(nil),
				repository.EXPECT().SaveMessage(ctx, updated).Return(nil),
				telegram.EXPECT().PinnedMessageID(ctx, target.ChatID).Return(target.MessageID, nil),
			)
			if err := board.applySnapshot(ctx, target, observations, now); err != nil {
				t.Fatal(err)
			}
		})
	}
}
