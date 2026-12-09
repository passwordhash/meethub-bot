package channels

import "time"

type channelEntity struct {
	ChannelID    int64 `db:"channel_id"`
	GroupID      int64 `db:"linked_chat_id"`
	BoardView    int16 `db:"board_view"`
	BoardPinLast bool  `db:"board_pin_last"`
}

type scheduleEntity struct {
	ChannelID              int64      `db:"channel_id"`
	PostOffsetMinutes      int        `db:"post_offset_minutes"`
	LeadEnabled            bool       `db:"daily_lead_enabled"`
	FixedLeadUsername      string     `db:"daily_fixed_lead_username"`
	ResetPending           bool       `db:"schedule_reset_pending"`
	CheckedAt              *time.Time `db:"schedule_checked_at"`
	BoardView              int16      `db:"board_view"`
	BoardPinLast           bool       `db:"board_pin_last"`
	BoardTextView          bool       `db:"board_text_view"`
	BoardNotificationTitle bool       `db:"board_notification_title"`
}

type dailyTimeEntity struct {
	ChannelID       int64 `db:"channel_id"`
	Weekday         int16 `db:"weekday"`
	StartsAtMinutes int   `db:"starts_at_minutes"`
}

type ignoredUserEntity struct {
	ChannelID int64 `db:"channel_id"`
	UserID    int64 `db:"user_id"`
}

type participantEntity struct {
	ChannelID      int64  `db:"channel_id"`
	GitLabUsername string `db:"gitlab_username"`
	TelegramLabel  string `db:"telegram_label"`
}
