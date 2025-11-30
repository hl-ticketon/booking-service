package postgres

import (
	"context"
	"time"

	"github.com/Masterminds/squirrel"
	"github.com/hl-ticketon/booking-service/internal/config"
	"github.com/hl-ticketon/booking-service/internal/domain/booking"
	"github.com/hl-ticketon/booking-service/internal/domain/ticket"
	"github.com/hl-ticketon/common/connections"
	"github.com/hl-ticketon/common/entities"
	"github.com/jackc/pgx/v5"
)

type bookingRepository struct {
	db  *connections.Postgres
	cfg *config.Config
}

func NewBookingRepository(db *connections.Postgres, cfg *config.Config) *bookingRepository {
	return &bookingRepository{
		db:  db,
		cfg: cfg,
	}
}

func (r *bookingRepository) InsertEventSessionSeats(ctx context.Context, seats []booking.EventSessionSeat) error {
	tx, err := r.db.Pool.Begin(ctx)
	if err != nil {
		return err
	}
	defer tx.Rollback(ctx)

	sqrl := r.db.Builder.Insert("event_session_seats").Columns("event_session_id", "seat_id", "state", "name", "price_in_tiyn", "image_links")
	for _, seat := range seats {
		sqrl = sqrl.Values(seat.EventSessionID, seat.SeatID, seat.State, seat.Name, seat.PriceInTiyn, seat.ImageLinks)
	}
	sql, args, err := sqrl.ToSql()
	if err != nil {
		return err
	}

	if _, err := tx.Exec(ctx, sql, args...); err != nil {
		return err
	}

	return tx.Commit(ctx)
}

func (r *bookingRepository) ChangeEventSessionState(ctx context.Context, eventSessionID entities.ID, state booking.EventSessionState) error {
	tx, err := r.db.Pool.Begin(ctx)
	if err != nil {
		return err
	}
	defer tx.Rollback(ctx)

	sqrl := r.db.Builder.Update("event_session_seats").Set("state", state).
		Where(squirrel.Eq{"event_session_id": eventSessionID})

	sql, args, err := sqrl.ToSql()
	if err != nil {
		return err
	}

	if _, err := tx.Exec(ctx, sql, args...); err != nil {
		return err
	}

	return tx.Commit(ctx)
}

func (r *bookingRepository) GetEventSessionSeat(ctx context.Context, outerTx pgx.Tx, eventID, seatID entities.ID) (*booking.EventSessionSeat, error) {
	var tx pgx.Tx
	if outerTx == nil {
		tx, err := r.db.Pool.Begin(ctx)
		if err != nil {
			return nil, err
		}

		defer tx.Rollback(ctx)
	} else {
		tx = outerTx
	}

	var res booking.EventSessionSeat

	query := `
		SELECT
		event_session_id,
		seat_id,
		state,
		owner_id,
		name,
		price_in_tiyn,
		image_links,
		created_at,
		updated_at
		FROM
			event_session_seats
		WHERE
			event_session_id = $1 AND seat_id = $2
	`

	if err := tx.QueryRow(ctx, query, eventID, seatID).Scan(
		&res.EventSessionID,
		&res.SeatID,
		&res.State,
		&res.OwnerID,
		&res.Name,
		&res.PriceInTiyn,
		&res.ImageLinks,
		&res.CreatedAt,
		&res.UpdatedAt,
	); err != nil {
		return nil, err
	}

	if outerTx == nil {
		if err := tx.Commit(ctx); err != nil {
			return nil, err
		}
	}

	return &res, nil
}

func (r *bookingRepository) GetEventSessionSeatsByIDs(ctx context.Context, eventSessionSeatIDs []entities.ID) ([]booking.EventSessionSeat, error) {
	tx, err := r.db.Pool.Begin(ctx)
	if err != nil {
		return nil, err
	}
	defer tx.Rollback(ctx)

	query := `
		SELECT
		event_session_id,
		seat_id,
		state,
		owner_id,
		name,
		price_in_tiyn,
		image_links,
		created_at,
		updated_at
		FROM
			event_session_seats
		WHERE
			id = ANY($1)
	`

	rows, err := tx.Query(ctx, query, eventSessionSeatIDs)
	if err != nil {
		return nil, err
	}
	defer rows.Close()

	res := make([]booking.EventSessionSeat, 0)

	for rows.Next() {
		var seat booking.EventSessionSeat
		if err := rows.Scan(
			&seat.EventSessionID,
			&seat.SeatID,
			&seat.State,
			&seat.OwnerID,
			&seat.Name,
			&seat.PriceInTiyn,
			&seat.ImageLinks,
			&seat.CreatedAt,
			&seat.UpdatedAt,
		); err != nil {
			return nil, err
		}
		res = append(res, seat)
	}

	if len(res) != len(eventSessionSeatIDs) {
		return nil, pgx.ErrNoRows
	}

	if err := tx.Commit(ctx); err != nil {
		return nil, err
	}
	return res, nil
}

func (r *bookingRepository) GetEventSessionSeatStates(ctx context.Context, id entities.ID) (booking.EventSessionSeatStateMap, error) {
	tx, err := r.db.Pool.Begin(ctx)
	if err != nil {
		return nil, err
	}
	defer tx.Rollback(ctx)

	query := `
	SELECT seat_id, state FROM event_session_seats WHERE event_session_id = $1
	`

	rows, err := tx.Query(ctx, query, id)
	if err != nil {
		return nil, err
	}
	defer rows.Close()

	res := make(booking.EventSessionSeatStateMap)

	for rows.Next() {
		var seatID entities.ID
		var state booking.SeatState
		if err := rows.Scan(&seatID, &state); err != nil {
			return nil, err
		}
		res[seatID] = state
	}

	if err := tx.Commit(ctx); err != nil {
		return nil, err
	}
	return res, nil
}

func (r *bookingRepository) ReserveEventSessionSeats(ctx context.Context, eventSessionID entities.ID, ownerID entities.ID, seatIDs []entities.ID) (*entities.ID, error) {
	tx, err := r.db.Pool.Begin(ctx)
	if err != nil {
		return nil, err
	}
	defer tx.Rollback(ctx)

	sql := `
		UPDATE event_session_seats
		SET
			state = $1,
			owner_id = $2
		WHERE
			event_session_id = $3 AND seat_id = ANY($4) AND state = $5
		RETURNING id
	`

	rows, err := tx.Query(ctx, sql, booking.SeatStateReserved, ownerID, eventSessionID, seatIDs, booking.SeatStateAvailable)
	if err != nil {
		return nil, err
	}
	defer rows.Close()

	var eventSessionSeatIDs []entities.ID
	for rows.Next() {
		var eventSessionSeatID entities.ID
		if err := rows.Scan(&eventSessionSeatID); err != nil {
			return nil, err
		}
		eventSessionSeatIDs = append(eventSessionSeatIDs, eventSessionSeatID)
	}
	if rows.Err() != nil {
		return nil, rows.Err()
	}

	var reserveID entities.ID
	reserveSql := `
		INSERT INTO reservations (event_session_id, owner_id)
		VALUES ($1, $2)
		RETURNING id
	`

	if err := tx.QueryRow(ctx, reserveSql, eventSessionID, ownerID).Scan(&reserveID); err != nil {
		return nil, err
	}

	sqrl := r.db.Builder.Insert("reservation_seats").Columns("reservation_id", "event_session_seat_id")
	for _, eventSessionSeatID := range eventSessionSeatIDs {
		sqrl = sqrl.Values(reserveID, eventSessionSeatID)
	}
	reserveSeatsSql, args, err := sqrl.ToSql()
	if err != nil {
		return nil, err
	}

	if _, err := tx.Exec(ctx, reserveSeatsSql, args...); err != nil {
		return nil, err
	}

	if err := tx.Commit(ctx); err != nil {
		return nil, err
	}
	return &reserveID, nil
}

func (r *bookingRepository) DeleteExpiredBookings(ctx context.Context, expiryTime time.Duration) error {
	tx, err := r.db.Pool.Begin(ctx)
	if err != nil {
		return err
	}
	defer tx.Rollback(ctx)

	sql := `
		UPDATE event_session_seats
		SET
			state = $1
		UNSET
			owner_id
		WHERE
			state = $2
	`

	if _, err := tx.Exec(ctx, sql, booking.SeatStateAvailable, booking.SeatStateReserved); err != nil {
		return err
	}

	sql = `
		DELETE FROM reservation_seats
		WHERE reservation_id IN (
			SELECT id FROM reservations
			WHERE created_at < NOW() - INTERVAL '$1'
		)
	`

	if _, err := tx.Exec(ctx, sql, expiryTime); err != nil {
		return err
	}

	sql = `
		DELETE FROM reservations
		WHERE
			created_at < NOW() - INTERVAL '$1'
	`

	if _, err := tx.Exec(ctx, sql, expiryTime); err != nil {
		return err
	}

	return tx.Commit(ctx)
}

func (r *bookingRepository) GetUserReservations(ctx context.Context, userID entities.ID) ([]*booking.Reservation, error) {
	query := `
        SELECT id, event_session_id, owner_id, created_at
        FROM reservations
        WHERE owner_id = $1
          AND created_at >= NOW() - $2::INTERVAL
        ORDER BY id
    `

	rows, err := r.db.Pool.Query(ctx, query, userID, r.cfg.BookingExpiry)
	if err != nil {
		return nil, err
	}
	defer rows.Close()

	reservations := make([]*booking.Reservation, 0)
	reservationIDs := make([]entities.ID, 0)

	for rows.Next() {
		var reservation booking.Reservation
		if err := rows.Scan(
			&reservation.ID,
			&reservation.EventSessionID,
			&reservation.OwnerID,
			&reservation.CreatedAt,
		); err != nil {
			return nil, err
		}
		reservation.SeatIDs = make([]entities.ID, 0)
		reservations = append(reservations, &reservation)
		reservationIDs = append(reservationIDs, reservation.ID)
	}
	rows.Close()

	if err := rows.Err(); err != nil {
		return nil, err
	}

	if len(reservationIDs) == 0 {
		return reservations, nil
	}

	seatsQuery := `
        SELECT reservation_id, event_session_seat_id
        FROM reservation_seats
        WHERE reservation_id = ANY($1)
        ORDER BY reservation_id, event_session_seat_id
    `

	seatsRows, err := r.db.Pool.Query(ctx, seatsQuery, reservationIDs)
	if err != nil {
		return nil, err
	}
	defer seatsRows.Close()

	reservationMap := make(map[entities.ID]*booking.Reservation)
	for _, res := range reservations {
		reservationMap[res.ID] = res
	}

	for seatsRows.Next() {
		var reservationID, seatID entities.ID
		if err := seatsRows.Scan(&reservationID, &seatID); err != nil {
			return nil, err
		}

		if res, exists := reservationMap[reservationID]; exists {
			res.SeatIDs = append(res.SeatIDs, seatID)
		}
	}

	if err := seatsRows.Err(); err != nil {
		return nil, err
	}

	return reservations, nil
}

func (r *bookingRepository) GetReservation(ctx context.Context, id entities.ID) (*booking.Reservation, error) {
	tx, err := r.db.Pool.Begin(ctx)
	if err != nil {
		return nil, err
	}
	defer tx.Rollback(ctx)

	query := `
		SELECT
			id,
			event_session_id,
			owner_id,
			created_at
		FROM
			reservations
		WHERE
			id = $1
			AND created_at >= NOW() - $2::INTERVAL
	`

	var reservation booking.Reservation
	if err := tx.QueryRow(ctx, query, id, r.cfg.BookingExpiry).Scan(
		&reservation.ID,
		&reservation.EventSessionID,
		&reservation.OwnerID,
		&reservation.CreatedAt,
	); err != nil {
		return nil, err
	}

	query = `
			SELECT event_session_seat_id
			FROM reservation_seats
			WHERE reservation_id = $1
		`

	rows, err := tx.Query(ctx, query, reservation.ID)
	if err != nil {
		return nil, err
	}
	defer rows.Close()

	var eventSessionSeatIDs []entities.ID
	for rows.Next() {
		var eventSessionSeatID entities.ID
		if err := rows.Scan(
			&eventSessionSeatID,
		); err != nil {
			return nil, err
		}
		eventSessionSeatIDs = append(eventSessionSeatIDs, eventSessionSeatID)
	}
	if rows.Err() != nil {
		return nil, rows.Err()
	}
	reservation.SeatIDs = eventSessionSeatIDs

	if err := tx.Commit(ctx); err != nil {
		return nil, err
	}

	return &reservation, nil
}

func (r *bookingRepository) GetReservationPayment(ctx context.Context, sessionID string) (*booking.ReservationPayment, error) {
	tx, err := r.db.Pool.Begin(ctx)
	if err != nil {
		return nil, err
	}
	defer tx.Rollback(ctx)

	query := `
		SELECT
			id,
			reservation_id,
			stripe_session_id,
			amount_in_tiyn,
			currency,
			status,
			expires_at,
			created_at
		FROM
			reservation_payments
		WHERE
			stripe_session_id = $1
	`

	var reservationPayment booking.ReservationPayment
	if err := tx.QueryRow(ctx, query, sessionID).Scan(
		&reservationPayment.ID,
		&reservationPayment.ReservationID,
		&reservationPayment.StripeSessionID,
		&reservationPayment.AmountInTiyn,
		&reservationPayment.Currency,
		&reservationPayment.Status,
		&reservationPayment.ExpiresAt,
		&reservationPayment.CreatedAt,
	); err != nil {
		return nil, err
	}

	if err := tx.Commit(ctx); err != nil {
		return nil, err
	}

	return &reservationPayment, nil
}

func (r *bookingRepository) InsertReservationPayment(ctx context.Context, reservation_id entities.ID, stripe_session_id string, amount_in_tiyn uint64, currency string, status string, expiresAt time.Time) error {
	tx, err := r.db.Pool.Begin(ctx)
	if err != nil {
		return err
	}
	defer tx.Rollback(ctx)

	query := `
		INSERT INTO reservation_payments (reservation_id, stripe_session_id, amount_in_tiyn, currency, status, expires_at)
		VALUES ($1, $2, $3, $4, $5, $6)
	`

	if _, err := tx.Exec(ctx, query, reservation_id, stripe_session_id, amount_in_tiyn, currency, status, expiresAt); err != nil {
		return err
	}

	return tx.Commit(ctx)
}

func (r *bookingRepository) CreateTicketFromReservation(ctx context.Context, reservationID entities.ID) error {
	tx, err := r.db.Pool.Begin(ctx)
	if err != nil {
		return err
	}
	defer tx.Rollback(ctx)

	var eventSessionID, ownerID entities.ID
	var totalPrice uint64
	var stripeSessionID string
	if err := tx.QueryRow(ctx, `
		SELECT r.event_session_id, r.owner_id, rp.stripe_session_id,
			   rp.amount_in_tiyn
		FROM reservations r
		JOIN reservation_payments rp ON rp.reservation_id = r.id
		WHERE r.id = $1
	`, reservationID).Scan(&eventSessionID, &ownerID, &stripeSessionID, &totalPrice); err != nil {
		return err
	}

	if _, err := tx.Exec(ctx, `
		UPDATE event_session_seats
		SET state = 'SOLD'
		WHERE id IN (
			SELECT event_session_seat_id
			FROM reservation_seats
			WHERE reservation_id = $1
		)
	`, reservationID); err != nil {
		return err
	}

	var ticketID entities.ID
	if err := tx.QueryRow(ctx, `
		INSERT INTO tickets (event_session_id, owner_id, price_in_tiyn, stripe_session_id)
		VALUES ($1, $2, $3, $4)
		RETURNING id
	`, eventSessionID, ownerID, totalPrice, stripeSessionID).Scan(&ticketID); err != nil {
		return err
	}

	if _, err := tx.Exec(ctx, `
		INSERT INTO ticket_seats (ticket_id, event_session_seat_id)
		SELECT $1, event_session_seat_id
		FROM reservation_seats
		WHERE reservation_id = $2
	`, ticketID, reservationID); err != nil {
		return err
	}

	if _, err := tx.Exec(ctx, `
		DELETE FROM reservations WHERE id = $1;
	`, reservationID); err != nil {
		return err
	}

	return tx.Commit(ctx)
}

func (r *bookingRepository) ListUserTickets(ctx context.Context, userID entities.ID, pageSize int64, pageNumber int64) ([]ticket.Ticket, *int64, error) {
	tx, err := r.db.Pool.Begin(ctx)
	if err != nil {
		return nil, nil, err
	}
	defer tx.Rollback(ctx)

	query := `
		SELECT
			id,
			event_session_id,
			owner_id,
			price_in_tiyn,
			stripe_session_id,
			purchased_at,
			checked_in_at,
			created_at
		FROM
			tickets
		WHERE
			owner_id = $1
		LIMIT $2 OFFSET $3
	`
	rows, err := tx.Query(ctx, query, userID, pageSize, (pageNumber-1)*pageSize)
	if err != nil {
		return nil, nil, err
	}
	defer rows.Close()

	var res []ticket.Ticket
	for rows.Next() {
		var t ticket.Ticket
		if err := rows.Scan(
			&t.ID,
			&t.EventSessionID,
			&t.OwnerID,
			&t.PriceInTiyn,
			&t.StripeSessionID,
			&t.PurchasedAt,
			&t.CheckedInAt,
			&t.CreatedAt,
		); err != nil {
			return nil, nil, err
		}
		res = append(res, t)
	}
	if rows.Err() != nil {
		return nil, nil, rows.Err()
	}

	var count int64
	countQuery := `
		SELECT COUNT(*)
		FROM tickets
		WHERE owner_id = $1
	`
	if err := tx.QueryRow(ctx, countQuery, userID).Scan(&count); err != nil {
		return nil, nil, err
	}

	if err := tx.Commit(ctx); err != nil {
		return nil, nil, err
	}

	return res, &count, nil
}

func (r *bookingRepository) GetTicketByID(ctx context.Context, id entities.ID) (*ticket.Ticket, error) {
	tx, err := r.db.Pool.Begin(ctx)
	if err != nil {
		return nil, err
	}
	defer tx.Rollback(ctx)

	var res ticket.Ticket
	query := `
		SELECT
			id,
			event_session_id,
			owner_id,
			price_in_tiyn,
			stripe_session_id,
			purchased_at,
			checked_in_at,
			created_at
		FROM
			tickets
		WHERE
			id = $1
	`
	if err := tx.QueryRow(ctx, query, id).Scan(
		&res.ID,
		&res.EventSessionID,
		&res.OwnerID,
		&res.PriceInTiyn,
		&res.StripeSessionID,
		&res.PurchasedAt,
		&res.CheckedInAt,
		&res.CreatedAt,
	); err != nil {
		return nil, err
	}

	query = `
			SELECT event_session_seat_id
			FROM ticket_seats
			WHERE ticket_id = $1
		`

	rows, err := tx.Query(ctx, query, res.ID)
	if err != nil {
		return nil, err
	}
	defer rows.Close()

	for rows.Next() {
		var eventSessionSeatID entities.ID
		if err := rows.Scan(
			&eventSessionSeatID,
		); err != nil {
			return nil, err
		}
		res.SeatIDs = append(res.SeatIDs, eventSessionSeatID)
	}
	if rows.Err() != nil {
		return nil, rows.Err()
	}

	if err := tx.Commit(ctx); err != nil {
		return nil, err
	}

	return &res, nil
}

func (r *bookingRepository) CheckInTicket(ctx context.Context, id entities.ID) error {
	tx, err := r.db.Pool.Begin(ctx)
	if err != nil {
		return err
	}
	defer tx.Rollback(ctx)

	query := `
		UPDATE tickets
		SET checked_in_at = NOW()
		WHERE id = $1
	`

	if _, err := tx.Exec(ctx, query, id); err != nil {
		return err
	}

	return tx.Commit(ctx)
}
