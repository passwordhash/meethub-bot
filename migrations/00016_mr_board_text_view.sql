-- +goose Up
ALTER TABLE channels ADD COLUMN IF NOT EXISTS board_text_view BOOLEAN NOT NULL DEFAULT FALSE;

-- +goose Down
ALTER TABLE channels DROP COLUMN IF EXISTS board_text_view;
