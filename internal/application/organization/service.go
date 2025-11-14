package organization

import (
	"context"
	"log/slog"

	"github.com/hl-ticketon/common/apperrs"
	"github.com/hl-ticketon/common/entities"
	pb "github.com/hl-ticketon/common/proto/organization"
	"github.com/hl-ticketon/user-service/internal/domain/organization"
)

type Repository interface {
	CreateOrganization(ctx context.Context, ownerId entities.ID, name string, address *string, phoneNumbers []entities.Phone, emails []entities.Email) (*entities.ID, error)
	GetOrganizationByID(ctx context.Context, id entities.ID) (*organization.Organization, error)
	GetOrganizations(ctx context.Context, filter entities.FilterParams) ([]organization.Organization, error)
	DeleteOrganization(ctx context.Context, id entities.ID) error
	AddUserToOrganization(ctx context.Context, orgID, userID entities.ID) error
	RemoveUserFromOrganization(ctx context.Context, orgID, userID entities.ID) error
	GetOrganizationUsers(ctx context.Context, orgID entities.ID) ([]organization.OrganizationUser, error)
	GetUserRoleInOrganization(ctx context.Context, orgID, userID entities.ID) (string, error)
}

type Service struct {
	log  *slog.Logger
	repo Repository

	pb.UnimplementedOrganizationServiceServer
}

func NewService(log *slog.Logger, repo Repository) *Service {
	return &Service{
		log:  log,
		repo: repo,
	}
}

type CreateOrganizationReq struct {
	OwnerId      entities.ID
	Name         string
	Address      *string
	PhoneNumbers []entities.Phone
	Emails       []entities.Email
}

func (s *Service) CreateOrganization(ctx context.Context, req *CreateOrganizationReq) (*entities.ID, *apperrs.AppError) {
	res, err := s.repo.CreateOrganization(
		ctx,
		req.OwnerId,
		req.Name,
		req.Address,
		req.PhoneNumbers,
		req.Emails,
	)
	if err != nil {
		s.log.Error("error occurred while creating organization", slog.String("error", err.Error()))
		return nil, apperrs.New(apperrs.ErrCodeInternal, "error occurred while creating organization", err, nil)
	}
	return res, nil
}

func (s *Service) GetOrganizationByID(ctx context.Context, organizationID entities.ID) (*organization.Organization, *apperrs.AppError) {
	res, err := s.repo.GetOrganizationByID(ctx, organizationID)
	if err != nil {
		s.log.Error("error occurred while getting organization by ID", slog.String("error", err.Error()))
		return nil, apperrs.New(apperrs.ErrCodeInternal, "error occurred while getting organization by ID", err, nil)
	}
	return res, nil
}

type GetOrganizationsReq struct {
	Filters entities.FilterParams
}

func (s *Service) GetOrganizations(ctx context.Context, req GetOrganizationsReq) ([]organization.Organization, *apperrs.AppError) {
	res, err := s.repo.GetOrganizations(ctx, req.Filters)
	if err != nil {
		s.log.Error("error occurred while getting organizations", slog.String("error", err.Error()))
		return nil, apperrs.New(apperrs.ErrCodeInternal, "error occurred while getting organizations", err, nil)
	}

	return res, nil
}

func (s *Service) DeleteOrganization(ctx context.Context, id entities.ID) *apperrs.AppError {
	if err := s.repo.DeleteOrganization(ctx, id); err != nil {
		s.log.Error("error occurred while deleting organization", slog.String("error", err.Error()))
		return apperrs.New(apperrs.ErrCodeInternal, "error occurred while deleting organization", err, nil)
	}

	return nil
}

type AddUserToOrganizationReq struct {
	OrganizationId entities.ID
	UserId         entities.ID
}

func (s *Service) AddUserToOrganization(ctx context.Context, req *AddUserToOrganizationReq) *apperrs.AppError {
	if err := s.repo.AddUserToOrganization(ctx, req.OrganizationId, req.UserId); err != nil {
		s.log.Error("error occurred while adding user to organization", slog.String("error", err.Error()))
		return apperrs.New(apperrs.ErrCodeInternal, "error occurred while adding user to organization", err, nil)
	}

	return nil
}

type RemoveUserFromOrganizationReq struct {
	OrganizationId entities.ID
	UserId         entities.ID
}

func (s *Service) RemoveUserFromOrganization(ctx context.Context, req RemoveUserFromOrganizationReq) *apperrs.AppError {
	if err := s.repo.RemoveUserFromOrganization(ctx, req.OrganizationId, req.UserId); err != nil {
		s.log.Error("error occurred while removing user from organization", slog.String("error", err.Error()))
		return apperrs.New(apperrs.ErrCodeInternal, "error occurred while removing user from organization", err, nil)
	}

	return nil
}

func (s *Service) GetOrganizationUsers(ctx context.Context, id entities.ID) ([]organization.OrganizationUser, *apperrs.AppError) {
	users, err := s.repo.GetOrganizationUsers(ctx, id)
	if err != nil {
		s.log.Error("error occurred while getting organization users", slog.String("error", err.Error()))
		return nil, apperrs.New(apperrs.ErrCodeInternal, "error occurred while getting organization users", err, nil)
	}

	return users, nil
}

type GetUserRoleInOrganizationReq struct {
	OrganizationId entities.ID
	UserId         entities.ID
}

func (s *Service) GetUserRoleInOrganization(ctx context.Context, req GetUserRoleInOrganizationReq) (string, *apperrs.AppError) {
	role, err := s.repo.GetUserRoleInOrganization(ctx, req.OrganizationId, req.UserId)
	if err != nil {
		s.log.Error("error occurred while getting user role in organization", slog.String("error", err.Error()))
		return "", apperrs.New(apperrs.ErrCodeInternal, "error occurred while getting user role in organization", err, nil)
	}

	return role, nil
}
