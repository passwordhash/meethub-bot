package usecase

import (
	"context"
	"errors"
	"fmt"
	"log/slog"
	"time"

	channelmodels "github.com/passwordhash/cascade-hub-bot/internal/channel/models"
	"github.com/passwordhash/cascade-hub-bot/internal/mrboard/domain"
	"github.com/passwordhash/cascade-hub-bot/internal/mrboard/models"
)

type BoardSource struct {
	Group    string
	Client   gitLabClient
	Interval time.Duration
}

type BoardV2 struct {
	sources     []BoardSource
	legacyGroup string
	repo        boardV2Repository
	telegram    boardV2Client
}

func NewBoardV2(sources []BoardSource, legacyGroup string, repo boardV2Repository, telegram boardV2Client) *BoardV2 {
	return &BoardV2{sources: sources, legacyGroup: legacyGroup, repo: repo, telegram: telegram}
}

func (u *BoardV2) Run(ctx context.Context) error {
	nextPoll := make(map[string]time.Time, len(u.sources))
	for ctx.Err() == nil {
		now := time.Now()
		var due []BoardSource
		var wake time.Time
		for _, source := range u.sources {
			at := nextPoll[source.Group]
			if !at.After(now) {
				due = append(due, source)
				at = now.Add(source.Interval)
				nextPoll[source.Group] = at
			}
			if wake.IsZero() || at.Before(wake) {
				wake = at
			}
		}
		if err := u.poll(ctx, due); err != nil && ctx.Err() == nil {
			slog.Warn("MR board V2 poll failed; retrying", "error", err)
		}
		timer := time.NewTimer(time.Until(wake))
		select {
		case <-ctx.Done():
			timer.Stop()
			return nil
		case <-timer.C:
		}
	}
	return nil
}

func (u *BoardV2) poll(ctx context.Context, due []BoardSource) error {
	targets, err := u.repo.GetTargets(ctx)
	if err != nil || len(targets) == 0 {
		return err
	}
	observations := make(map[string][]models.MergeRequest, len(due))
	var failed error
	for _, source := range due {
		mrs, err := source.Client.OpenMergeRequests(ctx)
		if err != nil {
			failed = errors.Join(failed, fmt.Errorf("poll GitLab group %s: %w", source.Group, err))
			continue
		}
		observations[source.Group] = mrs
	}
	now := time.Now()
	for _, target := range targets {
		if len(observations) > 0 {
			if err := u.applySnapshot(ctx, target, observations, now); err != nil {
				failed = errors.Join(failed, fmt.Errorf("update board for channel %d: %w", target.ChannelID, err))
			}
		}
		if err := u.deliverNotifications(ctx, target); err != nil {
			failed = errors.Join(failed, fmt.Errorf("deliver board notifications for channel %d: %w", target.ChannelID, err))
		}
	}
	return failed
}

func (u *BoardV2) applySnapshot(ctx context.Context, target models.BoardTarget, observations map[string][]models.MergeRequest, now time.Time) error {
	groups := make([]string, 0, len(u.sources))
	for _, source := range u.sources {
		groups = append(groups, source.Group)
	}
	snapshot, items, labels, messages, ready := domain.ObserveBoard(groups, u.legacyGroup, target.Snapshot, observations, now, target.NotificationTitle)
	if !ready {
		return nil
	}
	saved, err := u.repo.SaveObservation(ctx, target, snapshot, messages)
	if err != nil || !saved {
		return err
	}
	body := domain.RenderBoardBody(items, labels, target.BoardView, target.TextView, now)
	return u.syncBoard(ctx, target, body, now)
}

func (u *BoardV2) syncBoard(ctx context.Context, target models.BoardTarget, body string, now time.Time) error {
	if target.MessageID == 0 {
		return u.createBoard(ctx, target, body, now)
	}
	if target.Body != body {
		err := u.telegram.EditBoard(ctx, target.ChatID, target.MessageID, domain.Render(body, now))
		if errors.Is(err, channelmodels.ErrBoardMessageMissing) {
			return u.createBoard(ctx, target, body, now)
		}
		if err != nil {
			return err
		}
		target.Body = body
		if err := u.repo.SaveMessage(ctx, target); err != nil {
			return err
		}
	}
	pinnedID, err := u.telegram.PinnedMessageID(ctx, target.ChatID)
	if err != nil || pinnedID == target.MessageID {
		return err
	}
	err = u.telegram.PinBoard(ctx, target.ChatID, target.MessageID)
	if errors.Is(err, channelmodels.ErrBoardMessageMissing) {
		return u.createBoard(ctx, target, body, now)
	}
	return err
}

func (u *BoardV2) createBoard(ctx context.Context, target models.BoardTarget, body string, now time.Time) error {
	messageID, err := u.telegram.SendBoard(ctx, target.ChatID, domain.Render(body, now))
	if err != nil {
		return err
	}
	target.MessageID, target.Body = messageID, body
	if err := u.repo.SaveMessage(ctx, target); err != nil {
		return err
	}
	return u.telegram.PinBoard(ctx, target.ChatID, messageID)
}

func (u *BoardV2) deliverNotifications(ctx context.Context, target models.BoardTarget) error {
	notifications, err := u.repo.GetNotifications(ctx, target.ID)
	if err != nil {
		return err
	}
	for _, notification := range notifications {
		if err := u.telegram.SendBoardNotification(ctx, target.ChatID, notification.Message); err != nil {
			return err
		}
		if err := u.repo.DeleteNotification(ctx, notification.ID); err != nil {
			return err
		}
	}
	return nil
}
