package grpc

import (
	"context"

	"google.golang.org/protobuf/types/known/emptypb"

	"github.com/hl-ticketon/common/entities"
	pb "github.com/hl-ticketon/common/proto/user"
	"github.com/hl-ticketon/common/utils"

	"github.com/hl-ticketon/user-service/internal/application/user"
)

type UserServer struct {
	service *user.Service
	pb.UnimplementedUserServiceServer
}

func NewUserServer(service *user.Service) *UserServer {
	return &UserServer{
		service: service,
	}
}

func (s *UserServer) CreateUser(ctx context.Context, req *pb.CreateUserRequest) (*pb.CreateUserResponse, error) {
	if err := req.ValidateAll(); err != nil {
		return nil, err
	}
	resp, err := s.service.CreateUser(ctx, user.CreateUserReq{
		Email:       entities.NewEmailFromString(req.Email),
		PhoneNumber: entities.NewPhonePtrFromStringPtr(req.PhoneNumber),
		FirstName:   req.FirstName,
		LastName:    req.LastName,
		DateOfBirth: utils.TimestampPtrToTimePtr(req.DateOfBirth),
		Gender:      entities.NewGenderPtrFromStringPtr(req.Gender),
		Password:    req.Password,
	})
	if err != nil {
		return nil, err.GRPC().Err()
	}
	return &pb.CreateUserResponse{
		Id: resp.String(),
	}, nil
}

func (s *UserServer) SendPhoneVerification(ctx context.Context, req *pb.VerificationRequest) (*emptypb.Empty, error) {
	if err := req.ValidateAll(); err != nil {
		return nil, err
	}
	if err := s.service.SendPhoneVerification(ctx, entities.NewIDFromStringMust(req.Id)); err != nil {
		return nil, err.GRPC().Err()
	}

	return &emptypb.Empty{}, nil
}

func (s *UserServer) SendEmailVerification(ctx context.Context, req *pb.VerificationRequest) (*emptypb.Empty, error) {
	if err := req.ValidateAll(); err != nil {
		return nil, err
	}
	if err := s.service.SendEmailVerification(ctx, entities.NewIDFromStringMust(req.Id)); err != nil {
		return nil, err.GRPC().Err()
	}

	return &emptypb.Empty{}, nil
}

func (s *UserServer) ResendPhoneVerification(ctx context.Context, req *pb.VerificationRequest) (*emptypb.Empty, error) {
	if err := req.ValidateAll(); err != nil {
		return nil, err
	}
	if err := s.service.ResendPhoneVerification(ctx, entities.NewIDFromStringMust(req.Id)); err != nil {
		return nil, err.GRPC().Err()
	}

	return &emptypb.Empty{}, nil
}

func (s *UserServer) ResendEmailVerification(ctx context.Context, req *pb.VerificationRequest) (*emptypb.Empty, error) {
	if err := req.ValidateAll(); err != nil {
		return nil, err
	}
	if err := s.service.ResendEmailVerification(ctx, entities.NewIDFromStringMust(req.Id)); err != nil {
		return nil, err.GRPC().Err()
	}

	return &emptypb.Empty{}, nil
}

func (s *UserServer) VerifyPhone(ctx context.Context, req *pb.VerifyRequest) (*emptypb.Empty, error) {
	if err := req.ValidateAll(); err != nil {
		return nil, err
	}
	if err := s.service.VerifyPhone(ctx, user.VerifyRequest{
		UserID: entities.NewIDFromStringMust(req.Id),
		Code:   req.Code,
	}); err != nil {
		return nil, err.GRPC().Err()
	}

	return &emptypb.Empty{}, nil
}

func (s *UserServer) VerifyEmail(ctx context.Context, req *pb.VerifyRequest) (*emptypb.Empty, error) {
	if err := req.ValidateAll(); err != nil {
		return nil, err
	}
	if err := s.service.VerifyEmail(ctx, user.VerifyRequest{
		UserID: entities.NewIDFromStringMust(req.Id),
		Code:   req.Code,
	}); err != nil {
		return nil, err.GRPC().Err()
	}

	return &emptypb.Empty{}, nil
}

func (s *UserServer) CheckCredentials(ctx context.Context, req *pb.CheckCredentialsRequest) (*pb.CheckCredentialsResponse, error) {
	if err := req.ValidateAll(); err != nil {
		return nil, err
	}
	id, err := s.service.CheckCredentials(ctx, user.CheckCredentialsRequest{
		Email:       entities.NewEmailPtrFromStringPtr(req.Email),
		PhoneNumber: entities.NewPhonePtrFromStringPtr(req.PhoneNumber),
		Password:    req.Password,
	})
	if err != nil {
		return nil, err.GRPC().Err()
	}

	return &pb.CheckCredentialsResponse{
		Id: id.String(),
	}, nil
}

func (s *UserServer) UpdateUser(ctx context.Context, req *pb.UpdateUserRequest) (*emptypb.Empty, error) {
	if err := req.ValidateAll(); err != nil {
		return nil, err
	}
	if err := s.service.UpdateUser(ctx, user.UpdateUserRequest{
		ID:          entities.NewIDFromStringMust(req.Id),
		FirstName:   req.FirstName,
		LastName:    req.LastName,
		DateOfBirth: utils.TimestampPtrToTimePtr(req.DateOfBirth),
		Gender:      entities.NewGenderPtrFromStringPtr(req.Gender),
	}); err != nil {
		return nil, err.GRPC().Err()
	}

	return &emptypb.Empty{}, nil
}

func (s *UserServer) GetUser(ctx context.Context, req *pb.GetUserRequest) (*pb.User, error) {
	if err := req.ValidateAll(); err != nil {
		return nil, err
	}
	res, err := s.service.GetUser(ctx, entities.NewIDFromStringMust(req.Id))
	if err != nil {
		return nil, err.GRPC().Err()
	}

	return &pb.User{
		Id:    res.ID.String(),
		Email: res.Email.String(),
		PhoneNumber: utils.PtrFromEntity(res.PhoneNumber, func(a entities.Phone) string {
			return a.String()
		}),
		FirstName:   res.FirstName,
		LastName:    res.LastName,
		DateOfBirth: utils.TimeToTimestampPtr(res.DateOfBirth),
		Gender: utils.PtrFromEntity(res.Gender, func(a entities.Gender) string {
			return a.String()
		}),
		EmailVerified: res.EmailVerified,
		PhoneVerified: res.PhoneVerified,
	}, nil
}

func (s *UserServer) DeleteUser(ctx context.Context, req *pb.DeleteUserRequest) (*emptypb.Empty, error) {
	if err := req.ValidateAll(); err != nil {
		return nil, err
	}

	if err := s.service.DeleteUser(ctx, entities.NewIDFromStringMust(req.Id)); err != nil {
		return nil, err.GRPC().Err()
	}

	return &emptypb.Empty{}, nil
}

func (s *UserServer) GetUserOrganizations(ctx context.Context, req *pb.GetUserOrganizationsRequest) (*pb.GetUserOrganizationsResponse, error) {
	if err := req.ValidateAll(); err != nil {
		return nil, err
	}
	res, err := s.service.GetUserOrganizations(ctx, entities.NewIDFromStringMust(req.Id))
	if err != nil {
		return nil, err.GRPC().Err()
	}
	return &pb.GetUserOrganizationsResponse{
		Organizations: func() []*pb.UserOrganization {
			orgs := make([]*pb.UserOrganization, 0, len(res))
			for _, org := range res {
				orgs = append(orgs, &pb.UserOrganization{
					Id:      org.ID.String(),
					Name:    org.Name,
					Address: org.Address,
					PhoneNumbers: utils.SliceFromEntity(org.PhoneNumbers, func(a entities.Phone) string {
						return a.String()
					}),
					Emails: utils.SliceFromEntity(org.Emails, func(a entities.Email) string {
						return a.String()
					}),
					CreatedAt: utils.TimeToTimestampPtr(&org.CreatedAt),
					UpdatedAt: utils.TimeToTimestampPtr(&org.UpdatedAt),
					DeletedAt: utils.TimeToTimestampPtr(org.DeletedAt),
					Role:      "",
				})
			}
			return orgs
		}(),
	}, nil
}
