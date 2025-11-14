package postgres

import (
	"context"
	"time"

	"github.com/google/uuid"
	"github.com/hl-ticketon/common/connections"
	"github.com/hl-ticketon/common/entities"
	"github.com/hl-ticketon/common/utils"
	"github.com/hl-ticketon/user-service/internal/domain/user"
)

type userRepository struct {
	db *connections.Postgres
}

func NewUserRepository(db *connections.Postgres) *userRepository {
	return &userRepository{
		db: db,
	}
}

func (r *userRepository) CreateUser(ctx context.Context, email entities.Email, phoneNumber *entities.Phone, firstName string, lastName string, dateOfBirth *time.Time, gender *entities.Gender, passwordHash []byte) (*entities.ID, error) {
	tx, err := r.db.Pool.Begin(ctx)
	if err != nil {
		return nil, err
	}
	defer tx.Rollback(ctx)

	var userID uuid.UUID

	query := `
		INSERT INTO users (email, phone_number, first_name, last_name, date_of_birth, gender, password_hash, role_id)
		VALUES ($1, $2, $3, $4, $5, $6, $7, (SELECT id FROM user_roles WHERE name = 'user'))
		RETURNING id;
	`

	if err := tx.QueryRow(ctx, query, email, phoneNumber, firstName, lastName, dateOfBirth, gender, passwordHash).Scan(&userID); err != nil {
		return nil, err
	}

	if err := tx.Commit(ctx); err != nil {
		return nil, err
	}

	return utils.Ptr(entities.ID(userID)), nil
}

func (r *userRepository) GetUserByID(ctx context.Context, userID entities.ID) (*user.User, error) {
	tx, err := r.db.Pool.Begin(ctx)
	if err != nil {
		return nil, err
	}
	defer tx.Rollback(ctx)

	var usr user.User

	query := `
		SELECT 
			u.id, u.email, u.email_verified, u.phone_number, u.phone_verified, u.first_name, u.last_name, u.date_of_birth, u.gender, u.password_hash, ur.name, u.created_at, u.updated_at, u.deleted_at
		FROM users as u
		JOIN user_roles as ur ON u.role_id = ur.id
		WHERE u.id = $1;
	`

	if err := tx.QueryRow(ctx, query, userID).Scan(
		&usr.ID,
		&usr.Email,
		&usr.EmailVerified,
		&usr.PhoneNumber,
		&usr.PhoneVerified,
		&usr.FirstName,
		&usr.LastName,
		&usr.DateOfBirth,
		&usr.Gender,
		&usr.PasswordHash,
		&usr.Role,
		&usr.CreatedAt,
		&usr.UpdatedAt,
		&usr.DeletedAt,
	); err != nil {
		return nil, err
	}

	if err := tx.Commit(ctx); err != nil {
		return nil, err
	}

	return &usr, nil
}

func (r *userRepository) UpdateUser(ctx context.Context, userID entities.ID, phoneVerified *bool, emailVerified *bool, firstName *string, lastName *string, dateOfBirth *time.Time, gender *entities.Gender, phoneNumber *entities.Phone) error {
	tx, err := r.db.Pool.Begin(ctx)
	if err != nil {
		return err
	}
	defer tx.Rollback(ctx)

	query := `
		UPDATE users
		SET 
			phone_verified = COALESCE($2, phone_verified),
			email_verified = COALESCE($3, email_verified),
			first_name = COALESCE($4, first_name),
			last_name = COALESCE($5, last_name),
			date_of_birth = COALESCE($6, date_of_birth),
			gender = COALESCE($7, gender),
			phone_number = COALESCE($8, phone_number)
		WHERE id = $1
	`

	if _, err := tx.Exec(ctx, query, userID, phoneVerified, emailVerified, firstName, lastName, dateOfBirth, gender, phoneNumber); err != nil {
		return err
	}

	return tx.Commit(ctx)
}

func (r *userRepository) GetUserByEmail(ctx context.Context, email entities.Email) (*user.User, error) {
	tx, err := r.db.Pool.Begin(ctx)
	if err != nil {
		return nil, err
	}
	defer tx.Rollback(ctx)

	var usr user.User

	query := `
		SELECT 
			u.id, u.email, u.email_verified, u.phone_number, u.phone_verified, u.first_name, u.last_name, u.date_of_birth, u.gender, u.password_hash, ur.name, u.created_at, u.updated_at, u.deleted_at
		FROM users as u
		JOIN user_roles as ur ON u.role_id = ur.id
		WHERE u.email = $1;
	`

	if err := tx.QueryRow(ctx, query, email).Scan(
		&usr.ID,
		&usr.Email,
		&usr.EmailVerified,
		&usr.PhoneNumber,
		&usr.PhoneVerified,
		&usr.FirstName,
		&usr.LastName,
		&usr.DateOfBirth,
		&usr.Gender,
		&usr.PasswordHash,
		&usr.Role,
		&usr.CreatedAt,
		&usr.UpdatedAt,
		&usr.DeletedAt,
	); err != nil {
		return nil, err
	}

	if err := tx.Commit(ctx); err != nil {
		return nil, err
	}

	return &usr, nil
}

func (r *userRepository) GetUserByPhoneNumber(ctx context.Context, phoneNumber entities.Phone) (*user.User, error) {
	tx, err := r.db.Pool.Begin(ctx)
	if err != nil {
		return nil, err
	}
	defer tx.Rollback(ctx)

	var usr user.User

	query := `
		SELECT 
			u.id, u.email, u.email_verified, u.phone_number, u.phone_verified, u.first_name, u.last_name, u.date_of_birth, u.gender, u.password_hash, ur.name, u.created_at, u.updated_at, u.deleted_at
		FROM users as u
		JOIN user_roles as ur ON u.role_id = ur.id
		WHERE u.phone_number = $1;
	`

	if err := tx.QueryRow(ctx, query, phoneNumber).Scan(
		&usr.ID,
		&usr.Email,
		&usr.EmailVerified,
		&usr.PhoneNumber,
		&usr.PhoneVerified,
		&usr.FirstName,
		&usr.LastName,
		&usr.DateOfBirth,
		&usr.Gender,
		&usr.PasswordHash,
		&usr.Role,
		&usr.CreatedAt,
		&usr.UpdatedAt,
		&usr.DeletedAt,
	); err != nil {
		return nil, err
	}

	if err := tx.Commit(ctx); err != nil {
		return nil, err
	}

	return &usr, nil
}

func (r *userRepository) DeleteUser(ctx context.Context, userID entities.ID) error {
	tx, err := r.db.Pool.Begin(ctx)
	if err != nil {
		return err
	}
	defer tx.Rollback(ctx)

	query := `
		UPDATE users
		SET 
			deleted_at = NOW()
		WHERE id = $1
	`

	if _, err := tx.Exec(ctx, query, userID); err != nil {
		return err
	}

	return tx.Commit(ctx)
}
