package ticket

import (
	"time"

	"github.com/hl-ticketon/common/entities"
)

type Ticket struct {
	ID              entities.ID
	EventSessionID  entities.ID
	OwnerID         entities.ID
	PriceInTiyn     uint64
	StripeSessionID string
	Seats           []entities.Seat
	SeatIDs         []entities.ID
	PurchasedAt     time.Time
	CheckedInAt     *time.Time
	CreatedAt       time.Time
}
