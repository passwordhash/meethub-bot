package boards

import (
	"context"
	"errors"
	"testing"

	channelmodels "github.com/passwordhash/cascade-hub-bot/internal/channel/models"
	"github.com/passwordhash/cascade-hub-bot/internal/mrboard/models"
	"github.com/passwordhash/cascade-hub-bot/internal/mrboard/repository/postgres/boardv2"
)

func TestBoardV2Postgres(t *testing.T) {
	ctx := context.Background()
	db := isolatedDatabase(t)
	applyMigrations(t, ctx, db, 1, 18)
	if _, err := db.Exec(ctx, `INSERT INTO channels (channel_id, linked_chat_id) VALUES (-1, -11), (-2, -12)`); err != nil {
		t.Fatal(err)
	}
	repository := boardv2.New(db)
	if err := repository.SetBoardChat(ctx, -1, -11); !errors.Is(err, models.ErrBoardChatUnavailable) {
		t.Fatalf("binding a discussion group: %v", err)
	}
	if err := repository.SetBoardChat(ctx, -1, -20); err != nil {
		t.Fatal(err)
	}
	if err := repository.SetBoardChat(ctx, -2, -20); !errors.Is(err, models.ErrBoardChatUnavailable) {
		t.Fatalf("reusing a bound chat: %v", err)
	}
	if _, err := db.Exec(ctx, `UPDATE channels SET board_view = 2, board_text_view = TRUE, board_notification_title = TRUE WHERE channel_id = -1`); err != nil {
		t.Fatal(err)
	}
	targets, err := repository.GetTargets(ctx)
	if err != nil || len(targets) != 1 || targets[0].Snapshot != nil {
		t.Fatalf("first targets = %+v, %v", targets, err)
	}
	target := targets[0]
	if target.BoardView != channelmodels.BoardViewReviewer || !target.TextView || !target.NotificationTitle {
		t.Fatalf("board presentation = %v, text = %t, notification title = %t", target.BoardView, target.TextView, target.NotificationTitle)
	}
	snapshot := models.BoardSnapshot{Reviewers: []models.ReviewerTrack{{ProjectID: 1, IID: 2, Username: "reviewer", State: models.StateUnreviewed}}}
	if advanced, err := repository.SaveObservation(ctx, target, snapshot, nil); err != nil || !advanced {
		t.Fatalf("initial observation = %t, %v", advanced, err)
	}
	if advanced, err := repository.SaveObservation(ctx, target, snapshot, []string{"stale"}); err != nil || advanced {
		t.Fatalf("stale observation = %t, %v", advanced, err)
	}
	targets, err = repository.GetTargets(ctx)
	if err != nil || len(targets) != 1 || targets[0].Snapshot == nil || len(targets[0].Snapshot.Reviewers) != 1 {
		t.Fatalf("saved targets = %+v, %v", targets, err)
	}
	target = targets[0]
	if advanced, err := repository.SaveObservation(ctx, target, snapshot, []string{"review notification"}); err != nil || !advanced {
		t.Fatalf("transition observation = %t, %v", advanced, err)
	}
	notifications, err := repository.GetNotifications(ctx, target.ID)
	if err != nil || len(notifications) != 1 || notifications[0].Message != "review notification" {
		t.Fatalf("queued notifications = %+v, %v", notifications, err)
	}
	if err := repository.SetBoardChat(ctx, -1, -21); err != nil {
		t.Fatal(err)
	}
	targets, err = repository.GetTargets(ctx)
	if err != nil || len(targets) != 1 || targets[0].Snapshot != nil || targets[0].ID == target.ID {
		t.Fatalf("moved targets = %+v, %v", targets, err)
	}
	if notifications, err := repository.GetNotifications(ctx, target.ID); err != nil || len(notifications) != 0 {
		t.Fatalf("old notifications = %+v, %v", notifications, err)
	}
}
