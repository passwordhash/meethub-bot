-- +goose Up
ALTER TABLE channels ADD COLUMN daily_fixed_lead_username TEXT NOT NULL DEFAULT ''
    CHECK (daily_fixed_lead_username = '' OR
        (daily_lead_enabled AND daily_fixed_lead_username ~ '^[A-Za-z][A-Za-z0-9_]{0,31}$'));
