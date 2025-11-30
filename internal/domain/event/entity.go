package event

import (
	"time"

	"github.com/hl-ticketon/common/entities"
)

type Event struct {
	ID             entities.ID
	Name           string
	Description    string
	LocationID     entities.ID
	OrganizationID entities.ID
	ImageURLs      []string
	EventSessions  []EventSession
	CreatedAt      time.Time
	UpdatedAt      time.Time
	DeletedAt      *time.Time
}

type EventSession struct {
	ID         entities.ID
	StartTime  time.Time
	EndTime    time.Time
	SeatGroups []SeatGroup
	CreatedAt  time.Time
	UpdatedAt  time.Time
	DeletedAt  *time.Time
}

type SeatGroup struct {
	Name        string
	PriceInTiyn int64
	Seats       []Seat
}

type Seat struct {
	ID        entities.ID
	Type      SeatType
	Name      string
	Row       *int32
	Number    *int32
	CreatedAt time.Time
	UpdatedAt time.Time
	DeletedAt *time.Time
}

type SeatType string

const (
	SeatTypeROW    SeatType = "ROW"
	SeatTypeSECTOR SeatType = "SECTOR"
	SeatTypeFREE   SeatType = "FREE"
)
