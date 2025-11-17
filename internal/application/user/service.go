package user

import (
	"context"
	"fmt"
	"log/slog"
	"time"

	"golang.org/x/crypto/bcrypt"

	"github.com/hl-ticketon/common/apperrs"
	"github.com/hl-ticketon/common/entities"
	"github.com/hl-ticketon/common/generators"
	pb "github.com/hl-ticketon/common/proto/user"
	"github.com/hl-ticketon/common/utils"
	"github.com/hl-ticketon/user-service/internal/domain/organization"
	"github.com/hl-ticketon/user-service/internal/domain/user"
	"github.com/hl-ticketon/user-service/internal/rpc"
)

type Repository interface {
	CreateUser(ctx context.Context, email entities.Email, phoneNumber *entities.Phone, firstName string, lastName string, dateOfBirth *time.Time, gender *entities.Gender, passwordHash []byte) (*entities.ID, error)
	GetUserByID(ctx context.Context, userID entities.ID) (*user.User, error)
	UpdateUser(ctx context.Context, userID entities.ID, phoneVerified *bool, emailVerified *bool, firstName *string, lastName *string, dateOfBirth *time.Time, gender *entities.Gender, phoneNumber *entities.Phone) error
	GetUserByEmail(ctx context.Context, email entities.Email) (*user.User, error)
	GetUserByPhoneNumber(ctx context.Context, phoneNumber entities.Phone) (*user.User, error)
	DeleteUser(ctx context.Context, userID entities.ID) error
}

type OrganizationRepository interface {
	GetUserOrganizations(ctx context.Context, userID entities.ID) ([]organization.UserOrganization, error)
}
type OTPRepository interface {
	InsertOTP(ctx context.Context, userID entities.ID, otp string, otpType string, expiresAt time.Time) error
	GetOTP(ctx context.Context, userID entities.ID, otpType string) (string, error)
	DeleteOTP(ctx context.Context, userID entities.ID, otpType string) error
}

type Service struct {
	log                    *slog.Logger
	repository             Repository
	otpRepository          OTPRepository
	organizationRepository OrganizationRepository

	notificationService rpc.NotificationServiceRPC

	pb.UnimplementedUserServiceServer
}

func NewService(log *slog.Logger, repository Repository, otpRepository OTPRepository, organizationRepository OrganizationRepository, notificationService rpc.NotificationServiceRPC) *Service {
	return &Service{
		log:                    log,
		repository:             repository,
		otpRepository:          otpRepository,
		organizationRepository: organizationRepository,
		notificationService:    notificationService,
	}
}

type CreateUserReq struct {
	Email       entities.Email
	PhoneNumber *entities.Phone
	FirstName   string
	LastName    string
	DateOfBirth *time.Time
	Gender      *entities.Gender
	Password    string
}

func (s *Service) CreateUser(ctx context.Context, req CreateUserReq) (*entities.ID, *apperrs.AppError) {
	passwordHash, err := bcrypt.GenerateFromPassword([]byte(req.Password), bcrypt.DefaultCost)
	if err != nil {
		s.log.Error("failed to hash password", slog.String("error", err.Error()))
		return nil, apperrs.New(apperrs.ErrCodeInternal, "failed to hash password", err, nil)
	}
	res, err := s.repository.CreateUser(ctx, req.Email, req.PhoneNumber, req.FirstName, req.LastName, req.DateOfBirth, req.Gender, passwordHash)
	if err != nil {
		s.log.Error("failed to create user", slog.String("error", err.Error()))
		return nil, apperrs.New(apperrs.ErrCodeInternal, "failed to create user", err, nil)
	}

	return res, nil
}

func (s *Service) SendPhoneVerification(ctx context.Context, userID entities.ID) *apperrs.AppError {
	user, err := s.repository.GetUserByID(ctx, userID)
	if err != nil {
		s.log.Error("failed to get user", slog.String("error", err.Error()))
		return apperrs.New(apperrs.ErrCodeInternal, "failed to get user", err, nil)
	}

	if user.PhoneVerified {
		return apperrs.New(apperrs.ErrCodeBadRequest, "phone number already verified", nil, nil)
	}
	if user.PhoneNumber == nil {
		return apperrs.New(apperrs.ErrCodeBadRequest, "phone number is not set", nil, nil)
	}

	otp := generators.GenerateOTP(6)
	err = s.otpRepository.InsertOTP(ctx, userID, otp, "phone_verification", time.Now().Add(5*time.Minute))
	if err != nil {
		s.log.Error("failed to insert OTP", slog.String("error", err.Error()))
		return apperrs.New(apperrs.ErrCodeInternal, "failed to insert OTP", err, nil)
	}

	if err := s.notificationService.SendSMS(user.PhoneNumber.String(), fmt.Sprintf("Your verification code is %s", otp)); err != nil {
		s.log.Error("failed to send SMS", slog.String("error", err.Error()))
		go func() {
			if err := s.otpRepository.DeleteOTP(context.Background(), userID, "phone_verification"); err != nil {
				s.log.Error("failed to delete OTP after SMS failure", slog.String("error", err.Error()))
			}
		}()
		return apperrs.New(apperrs.ErrCodeInternal, "failed to send SMS", err, nil)
	}

	return nil
}

func (s *Service) SendEmailVerification(ctx context.Context, userID entities.ID) *apperrs.AppError {
	user, err := s.repository.GetUserByID(ctx, userID)
	if err != nil {
		return apperrs.New(apperrs.ErrCodeInternal, "failed to get user", err, nil)
	}

	if user.EmailVerified {
		return apperrs.New(apperrs.ErrCodeBadRequest, "email already verified", nil, nil)
	}

	otp := generators.GenerateOTP(6)
	if err = s.otpRepository.InsertOTP(ctx, userID, otp, "email_verification", time.Now().Add(5*time.Minute)); err != nil {
		return apperrs.New(apperrs.ErrCodeInternal, "failed to insert OTP", err, nil)
	}

	if err := s.notificationService.SendEmail(user.Email.String(), fmt.Sprintf("Your verification code is %s", otp)); err != nil {
		s.otpRepository.DeleteOTP(ctx, userID, "email_verification")
		return apperrs.New(apperrs.ErrCodeInternal, "failed to send email", err, nil)
	}

	return nil
}

func (s *Service) ResendPhoneVerification(ctx context.Context, userID entities.ID) *apperrs.AppError {
	user, err := s.repository.GetUserByID(ctx, userID)
	if err != nil {
		return apperrs.New(apperrs.ErrCodeInternal, "failed to get user", err, nil)
	}

	if user.PhoneVerified {
		return apperrs.New(apperrs.ErrCodeBadRequest, "phone number already verified", nil, nil)
	}

	otp, err := s.otpRepository.GetOTP(ctx, userID, "phone_verification")
	if err != nil {
		return apperrs.New(apperrs.ErrCodeInternal, "failed to get OTP", err, nil)
	}

	if err := s.notificationService.SendSMS(user.PhoneNumber.String(), fmt.Sprintf("Your verification code is %s", otp)); err != nil {
		return apperrs.New(apperrs.ErrCodeInternal, "failed to send SMS", err, nil)
	}

	return nil
}

func (s *Service) ResendEmailVerification(ctx context.Context, userID entities.ID) *apperrs.AppError {

	user, err := s.repository.GetUserByID(ctx, userID)
	if err != nil {
		return apperrs.New(apperrs.ErrCodeInternal, "failed to get user", err, nil)
	}

	if user.EmailVerified {
		return apperrs.New(apperrs.ErrCodeBadRequest, "email already verified", nil, nil)
	}

	otp, err := s.otpRepository.GetOTP(ctx, userID, "email_verification")
	if err != nil {
		return apperrs.New(apperrs.ErrCodeInternal, "failed to get OTP", err, nil)
	}

	if err := s.notificationService.SendEmail(user.Email.String(), fmt.Sprintf("Your verification code is %s", otp)); err != nil {
		return apperrs.New(apperrs.ErrCodeInternal, "failed to send email", err, nil)
	}

	return nil
}

type VerifyRequest struct {
	UserID entities.ID
	Code   string
}

func (s *Service) VerifyPhone(ctx context.Context, req VerifyRequest) *apperrs.AppError {
	storedOTP, err := s.otpRepository.GetOTP(ctx, req.UserID, "phone_verification")
	if err != nil {
		return apperrs.New(apperrs.ErrCodeInternal, "failed to get OTP", err, nil)
	}

	if storedOTP != req.Code {
		return apperrs.New(apperrs.ErrCodeBadRequest, "invalid OTP", nil, nil)
	}

	if err := s.repository.UpdateUser(ctx, req.UserID, utils.Ptr(true), nil, nil, nil, nil, nil, nil); err != nil {
		return apperrs.New(apperrs.ErrCodeInternal, "failed to update user", err, nil)
	}

	if err := s.otpRepository.DeleteOTP(ctx, req.UserID, "phone_verification"); err != nil {
		return apperrs.New(apperrs.ErrCodeInternal, "failed to delete OTP", err, nil)
	}

	return nil
}

func (s *Service) VerifyEmail(ctx context.Context, req VerifyRequest) *apperrs.AppError {
	storedOTP, err := s.otpRepository.GetOTP(ctx, req.UserID, "email_verification")
	if err != nil {
		return apperrs.New(apperrs.ErrCodeInternal, "failed to get OTP", err, nil)
	}

	if storedOTP != req.Code {
		return apperrs.New(apperrs.ErrCodeBadRequest, "invalid OTP", nil, nil)
	}

	if err := s.repository.UpdateUser(ctx, req.UserID, nil, utils.Ptr(true), nil, nil, nil, nil, nil); err != nil {
		return apperrs.New(apperrs.ErrCodeInternal, "failed to update user", err, nil)
	}

	if err := s.otpRepository.DeleteOTP(ctx, req.UserID, "email_verification"); err != nil {
		return apperrs.New(apperrs.ErrCodeInternal, "failed to delete OTP", err, nil)
	}

	return nil
}

type CheckCredentialsRequest struct {
	Email       *entities.Email
	PhoneNumber *entities.Phone
	Password    string
}

func (s *Service) CheckCredentials(ctx context.Context, req CheckCredentialsRequest) (*entities.ID, *apperrs.AppError) {
	if req.Email == nil && req.PhoneNumber == nil {
		return nil, apperrs.New(apperrs.ErrCodeBadRequest, "email or phone number must be provided", nil, nil)
	}

	var user *user.User
	var err error

	if req.Email != nil && req.Email.IsValid() {
		user, err = s.repository.GetUserByEmail(ctx, *req.Email)
	} else if req.PhoneNumber != nil && req.PhoneNumber.IsValid() {
		user, err = s.repository.GetUserByPhoneNumber(ctx, *req.PhoneNumber)
	} else {
		return nil, apperrs.New(apperrs.ErrCodeBadRequest, "email or phone number must be provided", nil, nil)
	}

	if err != nil {
		return nil, apperrs.New(apperrs.ErrCodeInternal, "failed to get user", err, nil)
	}

	if user == nil {
		return nil, apperrs.New(apperrs.ErrCodeUnauthorized, "invalid credentials", nil, nil)
	}

	if !user.EmailVerified {
		return nil, apperrs.New(apperrs.ErrCodeForbidden, "needs to verify email", nil, nil)
	}
	if !user.IsValid() {
		return nil, apperrs.New(apperrs.ErrCodeUnauthorized, "user is not valid", nil, nil)
	}

	if err := bcrypt.CompareHashAndPassword([]byte(user.PasswordHash), []byte(req.Password)); err != nil {
		return nil, apperrs.New(apperrs.ErrCodeUnauthorized, "invalid credentials", nil, nil)
	}

	return &user.ID, nil
}

type UpdateUserRequest struct {
	ID          entities.ID
	FirstName   *string
	LastName    *string
	DateOfBirth *time.Time
	Gender      *entities.Gender
}

func (s *Service) UpdateUser(ctx context.Context, req UpdateUserRequest) *apperrs.AppError {
	if err := s.repository.UpdateUser(ctx, req.ID, nil, nil,
		req.FirstName,
		req.LastName,
		req.DateOfBirth,
		req.Gender,
		nil); err != nil {
		return apperrs.New(apperrs.ErrCodeInternal, "failed to update user", err, nil)
	}

	return nil
}

func (s *Service) GetUser(ctx context.Context, userID entities.ID) (*user.User, *apperrs.AppError) {
	user, err := s.repository.GetUserByID(ctx, userID)
	if err != nil {
		return nil, apperrs.New(apperrs.ErrCodeInternal, "failed to get user", err, nil)
	}

	return user, nil
}

func (s *Service) DeleteUser(ctx context.Context, userID entities.ID) *apperrs.AppError {
	if err := s.repository.DeleteUser(ctx, userID); err != nil {
		return apperrs.New(apperrs.ErrCodeInternal, "failed to delete user", err, nil)
	}

	return nil
}

func (s *Service) GetUserOrganizations(ctx context.Context, userID entities.ID) ([]organization.UserOrganization, *apperrs.AppError) {
	orgs, err := s.organizationRepository.GetUserOrganizations(ctx, userID)
	if err != nil {
		return nil, apperrs.New(apperrs.ErrCodeInternal, "failed to get user organizations", err, nil)
	}

	return orgs, nil
}
