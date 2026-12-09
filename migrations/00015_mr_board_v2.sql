-- +goose Up
CREATE TABLE IF NOT EXISTS mr_board_v2_targets (
    id BIGINT GENERATED ALWAYS AS IDENTITY PRIMARY KEY,
    channel_id BIGINT NOT NULL UNIQUE REFERENCES channels(channel_id),
    chat_id BIGINT NOT NULL UNIQUE CHECK (chat_id < 0),
    revision BIGINT NOT NULL DEFAULT 0,
    snapshot JSONB,
    message_id BIGINT NOT NULL DEFAULT 0,
    body TEXT NOT NULL DEFAULT '',
    CHECK (channel_id <> chat_id)
);

CREATE TABLE IF NOT EXISTS mr_board_v2_notifications (
    id BIGINT GENERATED ALWAYS AS IDENTITY PRIMARY KEY,
    target_id BIGINT NOT NULL REFERENCES mr_board_v2_targets(id) ON DELETE CASCADE,
    message TEXT NOT NULL
);

CREATE INDEX IF NOT EXISTS mr_board_v2_notifications_target_idx
    ON mr_board_v2_notifications (target_id, id);

-- +goose Down
DROP TABLE IF EXISTS mr_board_v2_notifications;
DROP TABLE IF EXISTS mr_board_v2_targets;
