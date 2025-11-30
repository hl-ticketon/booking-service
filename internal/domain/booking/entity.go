package booking

import (
	"time"

	"github.com/hl-ticketon/common/entities"
)

type SeatState string

const (
	SeatStateAvailable SeatState = "AVAILABLE"
	SeatStateReserved  SeatState = "RESERVED"
	SeatStateSold      SeatState = "SOLD"
	SeatStateBlocked   SeatState = "BLOCKED"
)

type EventSessionSeat struct {
	EventSessionID entities.ID
	SeatID         entities.ID
	State          SeatState
	PriceInTiyn    int64
	OwnerID        *entities.ID
	ImageLinks     []string
	Name           *string
	CreatedAt      time.Time
	UpdatedAt      time.Time
}

type EventSessionState string

const (
	EventSessionStatePreSelling EventSessionState = "PRE_SELLING"
	EventSessionStateSelling    EventSessionState = "SELLING"
	EventSessionStatePaused     EventSessionState = "PAUSED"
	EventSessionStateSoldOut    EventSessionState = "SOLD_OUT"
	EventSessionStateCanceled   EventSessionState = "CANCELED"
)

type EventSessionSeatStateMap map[entities.ID]SeatState

type Reservation struct {
	ID             entities.ID
	EventSessionID entities.ID
	OwnerID        entities.ID
	SeatIDs        []entities.ID
	CreatedAt      time.Time
}

type ReservationPayment struct {
	ID              entities.ID
	ReservationID   entities.ID
	StripeSessionID string
	AmountInTiyn    uint64
	Currency        string
	Status          string
	ExpiresAt       time.Time
	CreatedAt       time.Time
}

type Ticket struct {
	ID             entities.ID
	EventID        entities.ID
	EventSessionID entities.ID
	OwnerID        entities.ID
	SeatIDs        []entities.ID
	PriceInTiyn    uint64
	PurchasedAt    time.Time
	CreatedAt      time.Time
}
