package grpc

import (
	"context"

	"github.com/hl-ticketon/booking-service/internal/application/booking"
	"github.com/hl-ticketon/booking-service/internal/domain/event"
	"github.com/hl-ticketon/common/entities"
	pb "github.com/hl-ticketon/common/proto/booking"
	"github.com/hl-ticketon/common/utils"
	"google.golang.org/protobuf/types/known/emptypb"
)

type BookingServer struct {
	service *booking.Service
	pb.UnimplementedBookingServiceServer
}

func NewBookingServer(service *booking.Service) *BookingServer {
	return &BookingServer{
		service: service,
	}
}

func (s *BookingServer) StartSellingEventTickets(ctx context.Context, req *pb.StartSellingEventTicketsRequest) (*emptypb.Empty, error) {
	if err := req.ValidateAll(); err != nil {
		return nil, err
	}
	if err := s.service.StartSellingEventTickets(ctx, booking.StartSellingEventTicketsReq{
		Event: event.Event{
			ID:             entities.NewIDFromStringMust(req.Event.Id),
			Name:           req.Event.Name,
			Description:    req.Event.Description,
			LocationID:     entities.NewIDFromStringMust(req.Event.LocationId),
			OrganizationID: entities.NewIDFromStringMust(req.Event.OrganizationId),
			ImageURLs:      req.Event.ImageUrls,
			EventSessions: func() []event.EventSession {
				sessions := make([]event.EventSession, len(req.Event.EventSessions))
				for i, es := range req.Event.EventSessions {
					sessions[i] = event.EventSession{
						ID:        entities.NewIDFromStringMust(es.Id),
						StartTime: es.StartTime.AsTime(),
						EndTime:   es.EndTime.AsTime(),
						SeatGroups: func() []event.SeatGroup {
							seatGroups := make([]event.SeatGroup, len(es.SeatGroups))
							for j, sg := range es.SeatGroups {
								seatGroups[j] = event.SeatGroup{
									Name:        sg.Name,
									PriceInTiyn: sg.PriceInTiyn,
									Seats: func() []event.Seat {
										seats := make([]event.Seat, len(sg.Seats))
										for k, s := range sg.Seats {
											seats[k] = event.Seat{
												ID:     entities.NewIDFromStringMust(s.Id),
												Row:    s.Row,
												Number: s.Number,
												Type:   event.SeatType(s.Type),
												Name:   s.Name,
											}
										}
										return seats
									}(),
								}
							}
							return seatGroups
						}(),
					}
				}
				return sessions
			}(),
		},
	}); err != nil {
		return nil, err.GRPC().Err()
	}
	return &emptypb.Empty{}, nil
}
func (s *BookingServer) PauseSellingEventSessionTickets(ctx context.Context, req *pb.PauseSellingEventSessionTicketsRequest) (*emptypb.Empty, error) {
	if err := req.ValidateAll(); err != nil {
		return nil, err
	}
	if err := s.service.PauseSellingEventSessionTickets(ctx, entities.NewIDFromStringMust(req.EventId)); err != nil {
		return nil, err.GRPC().Err()
	}
	return &emptypb.Empty{}, nil
}
func (s *BookingServer) UnpauseSellingEventSessionTickets(ctx context.Context, req *pb.UnpauseSellingEventSessionTicketsRequest) (*emptypb.Empty, error) {
	if err := req.ValidateAll(); err != nil {
		return nil, err
	}
	if err := s.service.UnpauseSellingEventSessionTickets(ctx, entities.NewIDFromStringMust(req.EventId)); err != nil {
		return nil, err.GRPC().Err()
	}
	return &emptypb.Empty{}, nil
}
func (s *BookingServer) GetEventSessionAvailableSeats(ctx context.Context, req *pb.GetEventSessionAvailableSeatsRequest) (*pb.GetEventSessionAvailableSeatsResponse, error) {
	if err := req.ValidateAll(); err != nil {
		return nil, err
	}

	resp, err := s.service.GetEventSessionAvailableSeats(ctx, entities.NewIDFromStringMust(req.EventSessionId))
	if err != nil {
		return nil, err.GRPC().Err()
	}

	return &pb.GetEventSessionAvailableSeatsResponse{
		SeatStateMap: func() map[string]string {
			m := make(map[string]string)
			for k, v := range *resp {
				m[k.String()] = string(v)
			}
			return m
		}(),
	}, nil
}
func (s *BookingServer) ReserveEventSessionSeats(ctx context.Context, req *pb.ReserveEventSessionSeatsRequest) (*pb.ReserveEventSessionSeatsResponse, error) {
	if err := req.ValidateAll(); err != nil {
		return nil, err
	}

	id, err := s.service.ReserveEventSessionSeats(ctx, booking.ReserveEventSessionSeatsReq{
		EventSessionID: entities.NewIDFromStringMust(req.EventSessionId),
		OwnerID:        entities.NewIDFromStringMust(req.OwnerId),
		SeatIDs: func() []entities.ID {
			ids := make([]entities.ID, len(req.SeatIds))
			for i, id := range req.SeatIds {
				ids[i] = entities.NewIDFromStringMust(id)
			}
			return ids
		}(),
	})
	if err != nil {
		return nil, err.GRPC().Err()
	}
	return &pb.ReserveEventSessionSeatsResponse{
		ReservationId: id.String(),
	}, nil
}
func (s *BookingServer) GetUserReservations(ctx context.Context, req *pb.GetUserReservationsRequest) (*pb.GetUserReservationsResponse, error) {
	if err := req.ValidateAll(); err != nil {
		return nil, err
	}

	resp, err := s.service.GetUserReservations(ctx, entities.NewIDFromStringMust(req.UserId))
	if err != nil {
		return nil, err.GRPC().Err()
	}
	return &pb.GetUserReservationsResponse{
		Reservations: func() []*pb.GetUserReservationsResponse_Reservation {
			reservations := make([]*pb.GetUserReservationsResponse_Reservation, len(resp))
			for i, r := range resp {
				reservations[i] = &pb.GetUserReservationsResponse_Reservation{
					Id:      r.ID.String(),
					OwnerId: r.OwnerID.String(),
					SeatIds: func() []string {
						ids := make([]string, len(r.SeatIDs))
						for j, id := range r.SeatIDs {
							ids[j] = id.String()
						}
						return ids
					}(),
					EventSessionId: r.EventSessionID.String(),
				}
			}
			return reservations
		}(),
	}, nil
}
func (s *BookingServer) InitReservationPayment(ctx context.Context, req *pb.InitReservationPaymentRequest) (*pb.InitReservationPaymentResponse, error) {
	if err := req.ValidateAll(); err != nil {
		return nil, err
	}

	url, err := s.service.InitReservationPayment(ctx, entities.NewIDFromStringMust(req.ReservationId), entities.NewIDFromStringMust(req.UserId))
	if err != nil {
		return nil, err.GRPC().Err()
	}
	return &pb.InitReservationPaymentResponse{
		PaymentUrl: *url,
	}, nil
}

func (s *BookingServer) HandleStripeWebhook(ctx context.Context, req *pb.HandleStripeWebhookRequest) (*emptypb.Empty, error) {
	if err := req.ValidateAll(); err != nil {
		return nil, err
	}

	if err := s.service.HandleStripeWebhook(ctx, booking.HandleStripeWebhookReq{
		EventType: req.EventType,
		EventData: req.EventData,
	}); err != nil {
		return nil, err.GRPC().Err()
	}

	return &emptypb.Empty{}, nil
}

func (s *BookingServer) ListUserTickets(ctx context.Context, req *pb.ListUserTicketsRequest) (*pb.ListUserTicketsResponse, error) {
	if err := req.ValidateAll(); err != nil {
		return nil, err
	}

	resp, err := s.service.ListUserTickets(ctx, booking.ListUserTicketsReq{
		UserID:     entities.NewIDFromStringMust(req.UserId),
		PageSize:   req.PageSize,
		PageNumber: req.PageNumber,
		ActorID:    entities.NewIDFromStringMust(req.ActorId),
	})
	if err != nil {
		return nil, err
	}
	return &pb.ListUserTicketsResponse{
		Tickets: func() []*pb.Ticket {
			tickets := make([]*pb.Ticket, len(resp.Tickets))
			for i, t := range resp.Tickets {
				seats := make([]*pb.Ticket_Seat, len(t.Seats))
				for j, seat := range t.Seats {
					seats[j] = &pb.Ticket_Seat{
						Id:     seat.ID.String(),
						Row:    seat.Row,
						Number: seat.Number,
						Type:   pb.Ticket_Seat_SeatType(pb.Ticket_Seat_SeatType_value[string(seat.Type)]),
						Name:   seat.Name,
					}
				}

				seatIds := make([]string, len(t.SeatIDs))
				for j, seatID := range t.SeatIDs {
					seatIds[j] = seatID.String()
				}

				tickets[i] = &pb.Ticket{
					Id:              t.ID.String(),
					EventSessionId:  t.EventSessionID.String(),
					OwnerId:         t.OwnerID.String(),
					PriceInTiyn:     int64(t.PriceInTiyn),
					StripeSessionId: t.StripeSessionID,
					Seats:           seats,
					SeatIds:         seatIds,
					PurchasedAt:     utils.TimeToTimestampPtr(&t.PurchasedAt),
					CheckedInAt:     utils.TimeToTimestampPtr(t.CheckedInAt),
					CreatedAt:       utils.TimeToTimestampPtr(&t.CreatedAt),
				}
			}
			return tickets
		}(),
		TotalCount: resp.TotalCount,
	}, nil
}
func (s *BookingServer) GetTicket(ctx context.Context, req *pb.GetTicketRequest) (*pb.Ticket, error) {
	if err := req.ValidateAll(); err != nil {
		return nil, err
	}

	resp, err := s.service.GetTicketByID(ctx, entities.NewIDFromStringMust(req.TicketId), entities.NewIDFromStringMust(req.ActorId))
	if err != nil {
		return nil, err
	}

	seats := make([]*pb.Ticket_Seat, len(resp.Seats))
	for i, seat := range resp.Seats {
		seats[i] = &pb.Ticket_Seat{
			Id:     seat.ID.String(),
			Row:    seat.Row,
			Number: seat.Number,
			Type:   pb.Ticket_Seat_SeatType(pb.Ticket_Seat_SeatType_value[string(seat.Type)]),
			Name:   seat.Name,
		}
	}

	seatIds := make([]string, len(resp.SeatIDs))
	for i, seat := range resp.SeatIDs {
		seatIds[i] = seat.String()
	}

	return &pb.Ticket{
		Id:              resp.ID.String(),
		EventSessionId:  resp.EventSessionID.String(),
		OwnerId:         resp.OwnerID.String(),
		PriceInTiyn:     int64(resp.PriceInTiyn),
		StripeSessionId: resp.StripeSessionID,
		Seats:           seats,
		SeatIds:         seatIds,
		PurchasedAt:     utils.TimeToTimestampPtr(&resp.PurchasedAt),
		CheckedInAt:     utils.TimeToTimestampPtr(resp.CheckedInAt),
		CreatedAt:       utils.TimeToTimestampPtr(&resp.CreatedAt),
	}, nil
}
func (s *BookingServer) CheckInTicket(ctx context.Context, req *pb.CheckInTicketRequest) (*emptypb.Empty, error) {
	if err := req.ValidateAll(); err != nil {
		return nil, err
	}

	if err := s.service.CheckInTicket(ctx, entities.NewIDFromStringMust(req.TicketId), entities.NewIDFromStringMust(req.ActorId)); err != nil {
		return nil, err
	}

	return &emptypb.Empty{}, nil
}
