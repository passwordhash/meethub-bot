package boardv2

import (
	"context"
	"errors"
	"fmt"

	"github.com/jackc/pgx/v5"
	"github.com/jackc/pgx/v5/pgconn"
	"github.com/jackc/pgx/v5/pgxpool"
	"github.com/passwordhash/cascade-hub-bot/internal/mrboard/models"
)

type Repository struct {
	pool *pgxpool.Pool
}

func New(pool *pgxpool.Pool) *Repository {
	return &Repository{pool: pool}
}

func (r *Repository) BoardChat(ctx context.Context, channelID int64) (int64, error) {
	return readChat(ctx, r.pool, channelID)
}

type chatQuerier interface {
	Query(context.Context, string, ...any) (pgx.Rows, error)
}

func readChat(ctx context.Context, db chatQuerier, channelID int64) (int64, error) {
	rows, err := db.Query(ctx, getChatQuery, pgx.NamedArgs{"channel_id": channelID})
	if err != nil {
		return 0, fmt.Errorf("load MR board destination: %w", err)
	}
	chatID, err := pgx.CollectOneRow(rows, pgx.RowTo[int64])
	if errors.Is(err, pgx.ErrNoRows) {
		return 0, nil
	}
	if err != nil {
		return 0, fmt.Errorf("read MR board destination: %w", err)
	}
	return chatID, nil
}

func (r *Repository) SetBoardChat(ctx context.Context, channelID, chatID int64) error {
	err := pgx.BeginFunc(ctx, r.pool, func(tx pgx.Tx) error {
		current, err := readChat(ctx, tx, channelID)
		if err != nil || current == chatID {
			return err
		}
		if chatID != 0 {
			var reserved int
			if err := tx.QueryRow(ctx, checkChatQuery, pgx.NamedArgs{"chat_id": chatID}).Scan(&reserved); err != nil {
				return err
			}
			if reserved != 0 {
				return models.ErrBoardChatUnavailable
			}
		}
		if _, err := tx.Exec(ctx, clearChatQuery, pgx.NamedArgs{"channel_id": channelID}); err != nil {
			return err
		}
		if chatID == 0 {
			return nil
		}
		_, err = tx.Exec(ctx, insertChatQuery, pgx.NamedArgs{"channel_id": channelID, "chat_id": chatID})
		return err
	})
	var dbErr *pgconn.PgError
	if errors.As(err, &dbErr) && dbErr.ConstraintName == "mr_board_v2_targets_chat_id_key" {
		return models.ErrBoardChatUnavailable
	}
	if err != nil {
		return fmt.Errorf("set MR board destination: %w", err)
	}
	return nil
}

func (r *Repository) GetTargets(ctx context.Context) ([]models.BoardTarget, error) {
	rows, err := r.pool.Query(ctx, getTargetsQuery)
	if err != nil {
		return nil, fmt.Errorf("list MR board destinations: %w", err)
	}
	targets, err := pgx.CollectRows(rows, func(row pgx.CollectableRow) (models.BoardTarget, error) {
		entity, err := pgx.RowToStructByNameLax[targetEntity](row)
		return targetToModel(entity), err
	})
	if err != nil {
		return nil, fmt.Errorf("read MR board destinations: %w", err)
	}
	return targets, nil
}

func (r *Repository) SaveObservation(ctx context.Context, target models.BoardTarget, snapshot models.BoardSnapshot, messages []string) (bool, error) {
	args := pgx.NamedArgs{"id": target.ID, "revision": target.Revision, "snapshot": snapshot, "messages": messages}
	var advanced int
	if err := r.pool.QueryRow(ctx, saveObservationQuery, args).Scan(&advanced); err != nil {
		return false, fmt.Errorf("save MR board observation: %w", err)
	}
	return advanced != 0, nil
}

func (r *Repository) SaveMessage(ctx context.Context, target models.BoardTarget) error {
	args := pgx.NamedArgs{"id": target.ID, "message_id": target.MessageID, "body": target.Body}
	if _, err := r.pool.Exec(ctx, saveMessageQuery, args); err != nil {
		return fmt.Errorf("save MR board message: %w", err)
	}
	return nil
}

func (r *Repository) GetNotifications(ctx context.Context, targetID int64) ([]models.BoardNotification, error) {
	rows, err := r.pool.Query(ctx, getNotificationsQuery, pgx.NamedArgs{"id": targetID})
	if err != nil {
		return nil, fmt.Errorf("list MR board notifications: %w", err)
	}
	notifications, err := pgx.CollectRows(rows, func(row pgx.CollectableRow) (models.BoardNotification, error) {
		entity, err := pgx.RowToStructByNameLax[notificationEntity](row)
		return notificationToModel(entity), err
	})
	if err != nil {
		return nil, fmt.Errorf("read MR board notifications: %w", err)
	}
	return notifications, nil
}

func (r *Repository) DeleteNotification(ctx context.Context, id int64) error {
	if _, err := r.pool.Exec(ctx, deleteNotificationQuery, pgx.NamedArgs{"id": id}); err != nil {
		return fmt.Errorf("acknowledge MR board notification: %w", err)
	}
	return nil
}
