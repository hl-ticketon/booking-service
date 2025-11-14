package grpc

import (
	"context"

	"github.com/hl-ticketon/common/entities"
	pb "github.com/hl-ticketon/common/proto/organization"
	"github.com/hl-ticketon/common/utils"

	"github.com/hl-ticketon/user-service/internal/application/organization"
)

type OrganizationServer struct {
	service *organization.Service
	pb.UnimplementedOrganizationServiceServer
}

func NewOrganizationServer(service *organization.Service) *OrganizationServer {
	return &OrganizationServer{
		service: service,
	}
}

func (s *OrganizationServer) CreateOrganization(ctx context.Context, req *pb.CreateOrganizationRequest) (*pb.CreateOrganizationResponse, error) {
	if err := req.ValidateAll(); err != nil {
		return nil, err
	}

	id, err := s.service.CreateOrganization(ctx, &organization.CreateOrganizationReq{
		OwnerId:      entities.NewIDFromStringMust(req.OwnerId),
		Name:         req.Name,
		Address:      req.Address,
		PhoneNumbers: utils.SliceFromEntity(req.PhoneNumbers, entities.NewPhoneFromString),
		Emails:       utils.SliceFromEntity(req.Emails, entities.NewEmailFromString),
	})
	if err != nil {
		return nil, err.GRPC().Err()
	}

	return &pb.CreateOrganizationResponse{Id: id.String()}, nil
}
func (s *OrganizationServer) GetOrganizationByID(ctx context.Context, req *pb.GetOrganizationByIDRequest) (*pb.GetOrganizationByIDResponse, error) {
	if err := req.ValidateAll(); err != nil {
		return nil, err
	}
	res, err := s.service.GetOrganizationByID(ctx, entities.NewIDFromStringMust(req.Id))
	if err != nil {
		return nil, err.GRPC().Err()
	}

	return &pb.GetOrganizationByIDResponse{
		Organization: &pb.Organization{
			Id:      res.ID.String(),
			Name:    res.Name,
			Address: res.Address,
			PhoneNumbers: utils.SliceFromEntity(res.PhoneNumbers, func(a entities.Phone) string {
				return a.String()
			}),
			Emails: utils.SliceFromEntity(res.Emails, func(a entities.Email) string {
				return a.String()
			}),
			CreatedAt: utils.TimeToTimestampPtr(&res.CreatedAt),
			UpdatedAt: utils.TimeToTimestampPtr(&res.UpdatedAt),
			DeletedAt: utils.TimeToTimestampPtr(res.DeletedAt),
		},
	}, nil
}

func (s *OrganizationServer) GetOrganizations(ctx context.Context, req *pb.GetOrganizationsRequest) (*pb.GetOrganizationsResponse, error) {
	if err := req.ValidateAll(); err != nil {
		return nil, err
	}
	res, err := s.service.GetOrganizations(ctx, organization.GetOrganizationsReq{
		Filters: entities.FilterParams{
			Limit: req.Filter.Limit,
			Page:  req.Filter.Page,
			Order: &req.Filter.Order,
		},
	})
	if err != nil {
		return nil, err.GRPC().Err()
	}

	organizations := make([]*pb.Organization, 0, len(res))
	for _, org := range res {
		organizations = append(organizations, &pb.Organization{
			Id:           org.ID.String(),
			Name:         org.Name,
			Address:      org.Address,
			PhoneNumbers: utils.SliceFromEntity(org.PhoneNumbers, func(a entities.Phone) string { return a.String() }),
			Emails:       utils.SliceFromEntity(org.Emails, func(a entities.Email) string { return a.String() }),
			CreatedAt:    utils.TimeToTimestampPtr(&org.CreatedAt),
			UpdatedAt:    utils.TimeToTimestampPtr(&org.UpdatedAt),
			DeletedAt:    utils.TimeToTimestampPtr(org.DeletedAt),
		})
	}

	return &pb.GetOrganizationsResponse{Organizations: organizations}, nil
}

func (s *OrganizationServer) DeleteOrganization(ctx context.Context, req *pb.DeleteOrganizationRequest) (*pb.DeleteOrganizationResponse, error) {
	if err := req.ValidateAll(); err != nil {
		return nil, err
	}
	if err := s.service.DeleteOrganization(ctx, entities.NewIDFromStringMust(req.Id)); err != nil {
		return nil, err.GRPC().Err()
	}

	return &pb.DeleteOrganizationResponse{}, nil
}

func (s *OrganizationServer) AddUserToOrganization(ctx context.Context, req *pb.AddUserToOrganizationRequest) (*pb.AddUserToOrganizationResponse, error) {
	if err := req.ValidateAll(); err != nil {
		return nil, err
	}
	if err := s.service.AddUserToOrganization(ctx, &organization.AddUserToOrganizationReq{
		OrganizationId: entities.NewIDFromStringMust(req.OrganizationId),
		UserId:         entities.NewIDFromStringMust(req.UserId),
	}); err != nil {
		return nil, err.GRPC().Err()
	}

	return &pb.AddUserToOrganizationResponse{}, nil
}

func (s *OrganizationServer) RemoveUserFromOrganization(ctx context.Context, req *pb.RemoveUserFromOrganizationRequest) (*pb.RemoveUserFromOrganizationResponse, error) {
	if err := req.ValidateAll(); err != nil {
		return nil, err
	}
	if err := s.service.RemoveUserFromOrganization(ctx, organization.RemoveUserFromOrganizationReq{
		OrganizationId: entities.NewIDFromStringMust(req.OrganizationId),
		UserId:         entities.NewIDFromStringMust(req.UserId),
	}); err != nil {
		return nil, err.GRPC().Err()
	}

	return &pb.RemoveUserFromOrganizationResponse{}, nil
}

func (s *OrganizationServer) GetOrganizationUsers(ctx context.Context, req *pb.GetOrganizationUsersRequest) (*pb.GetOrganizationUsersResponse, error) {
	if err := req.ValidateAll(); err != nil {
		return nil, err
	}

	users, err := s.service.GetOrganizationUsers(ctx, entities.NewIDFromStringMust(req.OrganizationId))
	if err != nil {
		return nil, err
	}

	orgUsers := make([]*pb.GetOrganizationUsersResponse_OrganizationUser, 0, len(users))
	for _, user := range users {
		orgUsers = append(orgUsers, &pb.GetOrganizationUsersResponse_OrganizationUser{
			Id:            user.ID.String(),
			Email:         user.Email.String(),
			PhoneNumber:   utils.PtrFromEntity(user.PhoneNumber, func(p entities.Phone) string { return p.String() }),
			FirstName:     user.FirstName,
			LastName:      user.LastName,
			DateOfBirth:   utils.TimeToTimestampPtr(user.DateOfBirth),
			Gender:        utils.PtrFromEntity(user.Gender, func(p entities.Gender) string { return p.String() }),
			EmailVerified: user.EmailVerified,
			PhoneVerified: user.PhoneVerified,
			Role:          user.Role.String(),
		})
	}

	return &pb.GetOrganizationUsersResponse{Users: orgUsers}, nil
}

func (s *OrganizationServer) GetUserRoleInOrganization(ctx context.Context, req *pb.GetUserRoleInOrganizationRequest) (*pb.GetUserRoleInOrganizationResponse, error) {
	if err := req.ValidateAll(); err != nil {
		return nil, err
	}

	role, err := s.service.GetUserRoleInOrganization(ctx, organization.GetUserRoleInOrganizationReq{
		OrganizationId: entities.NewIDFromStringMust(req.OrganizationId),
		UserId:         entities.NewIDFromStringMust(req.UserId),
	})
	if err != nil {
		return nil, err
	}

	return &pb.GetUserRoleInOrganizationResponse{Role: role}, nil
}
