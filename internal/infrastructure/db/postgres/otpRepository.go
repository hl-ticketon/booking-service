package postgres

import (
	"context"
	"time"

	"github.com/hl-ticketon/common/connections"
	"github.com/hl-ticketon/common/entities"
)

type otpRepository struct {
	db *connections.Postgres
}

func NewOTPRepository(db *connections.Postgres) *otpRepository {
	return &otpRepository{
		db: db,
	}
}

func (r *otpRepository) InsertOTP(ctx context.Context, userID entities.ID, otp string, otpType string, expiresAt time.Time) error {
	tx, err := r.db.Pool.Begin(ctx)
	if err != nil {
		return err
	}
	defer tx.Rollback(ctx)

	query := `
		INSERT INTO otps (user_id, otp, otp_type, expires_at)
		VALUES ($1, $2, $3, $4);
	`

	if _, err := tx.Exec(ctx, query, userID, otp, otpType, expiresAt); err != nil {
		return err
	}

	return tx.Commit(ctx)
}

func (r *otpRepository) GetOTP(ctx context.Context, userID entities.ID, otpType string) (string, error) {
	tx, err := r.db.Pool.Begin(ctx)
	if err != nil {
		return "", err
	}
	defer tx.Rollback(ctx)

	var otp string

	query := `
		SELECT otp
		FROM valid_otps
		WHERE user_id = $1 AND otp_type = $2;
	`

	if err := tx.QueryRow(ctx, query, userID, otpType).Scan(&otp); err != nil {
		return "", err
	}

	if err := tx.Commit(ctx); err != nil {
		return "", err
	}

	return otp, nil
}

func (r *otpRepository) DeleteOTP(ctx context.Context, userID entities.ID, otpType string) error {
	tx, err := r.db.Pool.Begin(ctx)
	if err != nil {
		return err
	}
	defer tx.Rollback(ctx)

	query := `
		DELETE FROM otps
		WHERE user_id = $1 AND otp_type = $2;
	`

	if _, err := tx.Exec(ctx, query, userID, otpType); err != nil {
		return err
	}

	return tx.Commit(ctx)
}
