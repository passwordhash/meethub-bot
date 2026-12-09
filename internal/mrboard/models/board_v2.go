package models

import (
	"errors"

	channelmodels "github.com/passwordhash/cascade-hub-bot/internal/channel/models"
)

var ErrBoardChatUnavailable = errors.New("chat is reserved for another board or connected channel")

type BoardTarget struct {
	ID                int64
	ChannelID         int64
	ChatID            int64
	Revision          int64
	Snapshot          *BoardSnapshot
	MessageID         int64
	Body              string
	BoardView         channelmodels.BoardView
	TextView          bool
	NotificationTitle bool
}

type BoardSnapshot struct {
	Groups    map[string][]MergeRequest `json:",omitempty"`
	Reviewers []ReviewerTrack
	Sections  []SectionTrack
}

type BoardNotification struct {
	ID      int64
	Message string
}
