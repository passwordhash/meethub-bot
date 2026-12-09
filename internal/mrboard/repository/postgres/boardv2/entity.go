package boardv2

import (
	channelmodels "github.com/passwordhash/cascade-hub-bot/internal/channel/models"
	"github.com/passwordhash/cascade-hub-bot/internal/mrboard/models"
)

type targetEntity struct {
	ID                int64                   `db:"id"`
	ChannelID         int64                   `db:"channel_id"`
	ChatID            int64                   `db:"chat_id"`
	Revision          int64                   `db:"revision"`
	Snapshot          *models.BoardSnapshot   `db:"snapshot"`
	MessageID         int64                   `db:"message_id"`
	Body              string                  `db:"body"`
	BoardView         channelmodels.BoardView `db:"board_view"`
	TextView          bool                    `db:"board_text_view"`
	NotificationTitle bool                    `db:"board_notification_title"`
}

type notificationEntity struct {
	ID      int64  `db:"id"`
	Message string `db:"message"`
}
