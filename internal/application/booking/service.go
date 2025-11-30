package booking

import (
	"context"
	"encoding/json"
	"log/slog"
	"slices"
	"time"

	"github.com/stripe/stripe-go/v83"
	"github.com/stripe/stripe-go/v83/checkout/session"

	"github.com/hl-ticketon/common/apperrs"
	"github.com/hl-ticketon/common/entities"
	eventpb "github.com/hl-ticketon/common/proto/event"
	userpb "github.com/hl-ticketon/common/proto/user"
	"github.com/hl-ticketon/common/utils"

	"github.com/hl-ticketon/booking-service/internal/config"
	"github.com/hl-ticketon/booking-service/internal/domain/booking"
	"github.com/hl-ticketon/booking-service/internal/domain/event"
	"github.com/hl-ticketon/booking-service/internal/domain/ticket"
)

type Repository interface {
	// Reservations
	ReserveEventSessionSeats(ctx context.Context, eventID entities.ID, ownerID entities.ID, seatIDs []entities.ID) (*entities.ID, error)
	GetUserReservations(ctx context.Context, userID entities.ID) ([]*booking.Reservation, error)
	GetReservation(ctx context.Context, id entities.ID) (*booking.Reservation, error)
	GetReservationPayment(ctx context.Context, sessionID string) (*booking.ReservationPayment, error)
	InsertReservationPayment(ctx context.Context, reservation_id entities.ID, stripe_checkout_session_id string, amount_in_tiyn uint64, currency string, status string, expiresAt time.Time) error

	// Event
	InsertEventSessionSeats(ctx context.Context, seats []booking.EventSessionSeat) error
	ChangeEventSessionState(ctx context.Context, eventID entities.ID, state booking.EventSessionState) error
	GetEventSessionSeatsByIDs(ctx context.Context, EventSessionSeatIDs []entities.ID) ([]booking.EventSessionSeat, error)
	GetEventSessionSeatStates(ctx context.Context, id entities.ID) (booking.EventSessionSeatStateMap, error)

	// Tickets
	CreateTicketFromReservation(ctx context.Context, reservationID entities.ID) error
	ListUserTickets(ctx context.Context, userID entities.ID, pageSize int64, pageNumber int64) ([]ticket.Ticket, *int64, error)
	GetTicketByID(ctx context.Context, id entities.ID) (*ticket.Ticket, error)
	CheckInTicket(ctx context.Context, id entities.ID) error
}

type Service struct {
	cfg      *config.Config
	log      *slog.Logger
	repo     Repository
	userRPC  userpb.UserServiceClient
	eventRPC eventpb.EventServiceClient
}

func NewService(cfg *config.Config, log *slog.Logger, repo Repository, userRPC userpb.UserServiceClient, eventRPC eventpb.EventServiceClient) *Service {
	stripe.Key = cfg.Payment.StripeAPIKey
	return &Service{
		cfg:      cfg,
		log:      log,
		repo:     repo,
		userRPC:  userRPC,
		eventRPC: eventRPC,
	}
}

type StartSellingEventTicketsReq struct {
	Event event.Event
}

func (s *Service) StartSellingEventTickets(ctx context.Context, req StartSellingEventTicketsReq) *apperrs.AppError {
	eventSeats := make([]booking.EventSessionSeat, 0)

	for _, session := range req.Event.EventSessions {
		for _, seatGroup := range session.SeatGroups {
			for _, seat := range seatGroup.Seats {
				eventSeats = append(eventSeats, booking.EventSessionSeat{
					EventSessionID: session.ID,
					SeatID:         seat.ID,
					State:          booking.SeatStateAvailable,
					PriceInTiyn:    seatGroup.PriceInTiyn,
					ImageLinks:     req.Event.ImageURLs,
					Name:           &seat.Name,
				})
			}
		}
	}

	if err := s.repo.InsertEventSessionSeats(ctx, eventSeats); err != nil {
		s.log.Error("Could not insert event seats", "error", err)
		return apperrs.New(apperrs.ErrCodeInternal, "could not insert event seats", err, nil)
	}

	return nil
}

func (s *Service) PauseSellingEventSessionTickets(ctx context.Context, id entities.ID) *apperrs.AppError {
	if err := s.repo.ChangeEventSessionState(ctx, id, booking.EventSessionStatePaused); err != nil {
		s.log.Error("Could not pause event tickets", "error", err)
		return apperrs.New(apperrs.ErrCodeInternal, "Could not pause event tickets", err, nil)
	}
	return nil
}

func (s *Service) UnpauseSellingEventSessionTickets(ctx context.Context, id entities.ID) *apperrs.AppError {
	if err := s.repo.ChangeEventSessionState(ctx, id, booking.EventSessionStateSelling); err != nil {
		s.log.Error("Could not unpause event tickets", "error", err)
		return apperrs.New(apperrs.ErrCodeInternal, "Could not unpause event tickets", err, nil)
	}
	return nil
}

func (s *Service) GetEventSessionAvailableSeats(ctx context.Context, eventSessionID entities.ID) (*booking.EventSessionSeatStateMap, *apperrs.AppError) {
	// TODO: add caching

	res, err := s.repo.GetEventSessionSeatStates(ctx, eventSessionID)
	if err != nil {
		s.log.Error("Could not get event seat states", "error", err)
		return nil, apperrs.New(apperrs.ErrCodeInternal, "Could not get event seat states", err, nil)
	}

	return &res, nil
}

type ReserveEventSessionSeatsReq struct {
	EventSessionID entities.ID
	OwnerID        entities.ID
	SeatIDs        []entities.ID
}

func (s *Service) ReserveEventSessionSeats(ctx context.Context, req ReserveEventSessionSeatsReq) (*entities.ID, *apperrs.AppError) {
	/* TODO: add validations
	[ ] check if event is selling
	*/

	reservationID, err := s.repo.ReserveEventSessionSeats(ctx, req.EventSessionID, req.OwnerID, req.SeatIDs)
	if err != nil {
		s.log.Error("Could not reserve event seats", "error", err)
		return nil, apperrs.New(apperrs.ErrCodeInternal, "Could not reserve event seats", err, nil)
	}
	return reservationID, nil
}

func (s *Service) GetUserReservations(ctx context.Context, userID entities.ID) ([]*booking.Reservation, *apperrs.AppError) {
	reservations, err := s.repo.GetUserReservations(ctx, userID)
	if err != nil {
		s.log.Error("Could not get reservations", "error", err)
		return nil, apperrs.New(apperrs.ErrCodeInternal, "Could not get user reservations", err, nil)
	}

	return reservations, nil
}

func (s *Service) InitReservationPayment(ctx context.Context, reservationID entities.ID, userID entities.ID) (*string, *apperrs.AppError) {
	reservation, err := s.repo.GetReservation(ctx, reservationID)
	if err != nil {
		s.log.Error("Could not get reservation", "error", err)
		return nil, apperrs.New(apperrs.ErrCodeInternal, "Could not get reservation", err, nil)
	}

	if reservation.OwnerID != userID {
		s.log.Error("User does not own the reservation", "user_id", userID, "reservation_id", reservationID)
		return nil, apperrs.New(apperrs.ErrCodeUnauthorized, "user does not own the reservation", nil, nil)
	}

	if time.Since(reservation.CreatedAt) > s.cfg.BookingExpiry {
		s.log.Error("Reservation has expired", "reservation_id", reservationID)
		return nil, apperrs.New(apperrs.ErrCodeValidationError, "reservation has expired", nil, nil)
	}

	seats, err := s.repo.GetEventSessionSeatsByIDs(ctx, reservation.SeatIDs)
	if err != nil {
		s.log.Error("Could not get event seats", "error", err)
		return nil, apperrs.New(apperrs.ErrCodeInternal, "Could not get event seat states", err, nil)
	}

	lineItems := make([]*stripe.CheckoutSessionLineItemParams, 0)
	for _, seat := range seats {
		seatImages := ([]*string)(nil)
		if seat.ImageLinks != nil {
			seatImages = make([]*string, 0)
			for _, img := range seat.ImageLinks {
				seatImages = append(seatImages, &img)
			}
		}
		lineItems = append(lineItems, &stripe.CheckoutSessionLineItemParams{
			PriceData: &stripe.CheckoutSessionLineItemPriceDataParams{
				Currency: stripe.String(stripe.CurrencyKZT),
				ProductData: &stripe.CheckoutSessionLineItemPriceDataProductDataParams{
					Images: seatImages,
					Name:   seat.Name,
				},
				UnitAmount: stripe.Int64(int64(seat.PriceInTiyn)),
			},
			Quantity: stripe.Int64(1),
		})
	}

	ss, err := session.New(&stripe.CheckoutSessionParams{
		// CancelURL:  new(string), // TODO: add cancel URL
		// ReturnURL:  new(string), // TODO: add return URL
		SuccessURL: utils.Ptr("http://localhost:8081/success?session_id={CHECKOUT_SESSION_ID}"), // TODO: add success URL
		Currency:   stripe.String(stripe.CurrencyKZT),
		ExpiresAt:  utils.Ptr(reservation.CreatedAt.Add(s.cfg.BookingExpiry + 30*time.Minute).Unix()),
		Mode:       stripe.String(stripe.CheckoutSessionModePayment),
		UIMode:     stripe.String(stripe.CheckoutSessionUIModeHosted),
		LineItems:  lineItems,
	})
	if err != nil {
		s.log.Error("Could not create stripe session", "error", err)
		return nil, apperrs.New(apperrs.ErrCodeInternal, "Could not create stripe session", err, nil)
	}

	if err := s.repo.InsertReservationPayment(ctx, reservation.ID, ss.ID, uint64(ss.AmountTotal), string(ss.Currency), string(ss.PaymentStatus), reservation.CreatedAt.Add(s.cfg.BookingExpiry)); err != nil {
		s.log.Error("Could not insert reservation payment", "error", err)
		return nil, apperrs.New(apperrs.ErrCodeInternal, "Could not insert reservation payment", err, nil)
	}

	return &ss.URL, nil
}

type HandleStripeWebhookReq struct {
	EventType string
	EventData string
}

func (s *Service) HandleStripeWebhook(ctx context.Context, req HandleStripeWebhookReq) *apperrs.AppError {
	switch req.EventType {
	case "checkout.session.completed":
		var checkoutsession stripe.CheckoutSession
		err := json.Unmarshal([]byte(req.EventData), &checkoutsession)
		if err != nil {
			s.log.Error("Error parsing webhook JSON", slog.String("error", err.Error()))
			return apperrs.New(apperrs.ErrCodeBadRequest, "", err, nil)
		}
		return s.ReservationPaymentSucceeded(ctx, checkoutsession.ID, checkoutsession.AmountSubtotal)
	default:
		s.log.Warn("Unhandled event type", slog.String("event_type", string(req.EventType)))
	}
	return nil
}

func (s *Service) ReservationPaymentSucceeded(ctx context.Context, sessionId string, amountReceived int64) *apperrs.AppError {
	reservationPayment, err := s.repo.GetReservationPayment(ctx, sessionId)
	if err != nil {
		s.log.Error("Could not get reservation by session ID", "error", err)
		return apperrs.New(apperrs.ErrCodeInternal, "Could not get reservation by session ID", err, nil)
	}

	if reservationPayment.AmountInTiyn != uint64(amountReceived) {
		s.log.Error("Amount received does not match reservation payment amount", "session_id", sessionId)
		return apperrs.New(apperrs.ErrCodeValidationError, "amount received does not match reservation payment amount", nil, nil)
	}

	if err := s.repo.CreateTicketFromReservation(ctx, reservationPayment.ReservationID); err != nil {
		s.log.Error("Could not create ticket from reservation", "error", err)
		return apperrs.New(apperrs.ErrCodeInternal, "Could not create ticket from reservation", err, nil)
	}

	return nil
}

type ListUserTicketsReq struct {
	ActorID    entities.ID
	UserID     entities.ID
	PageSize   int64
	PageNumber int64
}

type ListUserTicketsResp struct {
	Tickets    []ticket.Ticket
	TotalCount int64
}

var ticketListACL = []string{
	userpb.User_ADMIN.String(),
	userpb.User_ORGANIZER.String(),
	userpb.User_KASSA.String(),
}

func (s *Service) ListUserTickets(ctx context.Context, req ListUserTicketsReq) (*ListUserTicketsResp, *apperrs.AppError) {
	if req.ActorID != req.UserID {
		actor, err := s.userRPC.GetUser(ctx, &userpb.GetUserRequest{
			Id: req.ActorID.String(),
		})
		if err != nil {
			s.log.Error("Could not get actor user", "error", err)
			return nil, apperrs.New(apperrs.ErrCodeInternal, "Could not get actor user", err, nil)
		}
		if !slices.Contains(ticketListACL, actor.Role.String()) {
			s.log.Error("User does not have permission to list tickets", "actor_id", req.ActorID)
			return nil, apperrs.New(apperrs.ErrCodeUnauthorized, "user does not have permission to list tickets", nil, nil)
		}
	}
	tickets, count, err := s.repo.ListUserTickets(ctx, req.UserID, req.PageSize, req.PageNumber)
	if err != nil {
		s.log.Error("Could not list user tickets", "error", err)
		return nil, apperrs.New(apperrs.ErrCodeInternal, "Could not list user tickets", err, nil)
	}

	return &ListUserTicketsResp{
		Tickets:    tickets,
		TotalCount: *count,
	}, nil
}

var getTicketByIDACL = []string{
	userpb.User_ADMIN.String(),
	userpb.User_ORGANIZER.String(),
	userpb.User_KASSA.String(),
}

func (s *Service) GetTicketByID(ctx context.Context, id entities.ID, actorID entities.ID) (*ticket.Ticket, *apperrs.AppError) {
	ticket, err := s.repo.GetTicketByID(ctx, id)
	if err != nil {
		s.log.Error("Could not get ticket by ID", "error", err)
		return nil, apperrs.New(apperrs.ErrCodeInternal, "Could not get ticket by ID", err, nil)
	}

	if ticket.OwnerID != actorID {
		actor, err := s.userRPC.GetUser(ctx, &userpb.GetUserRequest{
			Id: actorID.String(),
		})
		if err != nil {
			s.log.Error("Could not get actor user", "error", err)
			return nil, apperrs.New(apperrs.ErrCodeInternal, "Could not get actor user", err, nil)
		}
		if !slices.Contains(getTicketByIDACL, actor.Role.String()) {
			s.log.Error("User does not have permission to get ticket", "actor_id", actorID)
			return nil, apperrs.New(apperrs.ErrCodeUnauthorized, "user does not have permission to get ticket", nil, nil)
		}
	}

	return ticket, nil
}

var CheckInTicketACL = []string{
	userpb.User_ADMIN.String(),
	userpb.User_ORGANIZER.String(),
	userpb.User_KASSA.String(),
}

func (s *Service) CheckInTicket(ctx context.Context, id entities.ID, actorID entities.ID) *apperrs.AppError {
	user, err := s.userRPC.GetUser(ctx, &userpb.GetUserRequest{
		Id: actorID.String(),
	})
	if err != nil {
		s.log.Error("Could not get user", "error", err)
		return apperrs.New(apperrs.ErrCodeInternal, "Could not get user", err, nil)
	}

	if slices.Contains(CheckInTicketACL, user.Role.String()) == false {
		s.log.Error("User does not have permission to check in ticket", "user_id", actorID)
		return apperrs.New(apperrs.ErrCodeUnauthorized, "user does not have permission to check in ticket", nil, nil)
	}

	if err := s.repo.CheckInTicket(ctx, id); err != nil {
		s.log.Error("Could not check in ticket", "error", err)
		return apperrs.New(apperrs.ErrCodeInternal, "Could not check in ticket", err, nil)
	}

	return nil
}
