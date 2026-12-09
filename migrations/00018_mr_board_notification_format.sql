-- +goose Up
ALTER TABLE channels ADD COLUMN board_notification_title BOOLEAN NOT NULL DEFAULT FALSE;

-- +goose Down
ALTER TABLE channels DROP COLUMN board_notification_title;
