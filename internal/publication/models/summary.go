package models

import (
	"errors"

	"github.com/google/uuid"
)

var ErrSummaryExpired = errors.New("summary parts expired and cannot be delivered")

type SummaryPart struct {
	EditionSlotID  uuid.UUID
	PartIndex      int
	Text           string
	Status         string
	GroupMessageID *int64
}

type GetSummaryPartsFilters struct {
	EditionSlotID *uuid.UUID
}
