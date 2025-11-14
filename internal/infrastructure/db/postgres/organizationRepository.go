package postgres

import (
	"context"

	"github.com/hl-ticketon/common/apperrs"
	"github.com/hl-ticketon/common/connections"
	"github.com/hl-ticketon/common/entities"
	"github.com/hl-ticketon/user-service/internal/domain/organization"
	"github.com/jackc/pgx/v5"
)

type organizationRepository struct {
	db *connections.Postgres
}

func NewOrganizationRepository(db *connections.Postgres) *organizationRepository {
	return &organizationRepository{
		db: db,
	}
}

func (r *organizationRepository) CreateOrganization(ctx context.Context, ownerId entities.ID, name string, address *string, phoneNumbers []entities.Phone, emails []entities.Email) (*entities.ID, error) {
	tx, err := r.db.Pool.Begin(ctx)
	if err != nil {
		return nil, err
	}
	defer tx.Rollback(ctx)

	var orgID entities.ID
	query := `INSERT INTO organizations (name, address, phone_numbers, emails) VALUES ($1, $2, $3, $4) RETURNING id`
	if err := tx.QueryRow(ctx, query, name, address, phoneNumbers, emails).Scan(&orgID); err != nil {
		return nil, err
	}

	query = `INSERT INTO organization_users (organization_id, user_id, role) VALUES ($1, $2, $3)`
	if _, err := tx.Exec(ctx, query, orgID, ownerId, "owner"); err != nil {
		return nil, err
	}

	if err := tx.Commit(ctx); err != nil {
		return nil, err
	}
	return &orgID, nil
}

func (r *organizationRepository) GetOrganizationByID(ctx context.Context, id entities.ID) (*organization.Organization, error) {
	tx, err := r.db.Pool.Begin(ctx)
	if err != nil {
		return nil, err
	}
	defer tx.Rollback(ctx)

	var org organization.Organization
	query := `SELECT id, name, address, phone_numbers, emails, created_at, updated_at FROM organizations WHERE id = $1`
	if err := tx.QueryRow(ctx, query, id).Scan(&org.ID, &org.Name, &org.Address, &org.PhoneNumbers, &org.Emails, &org.CreatedAt, &org.UpdatedAt); err != nil {
		return nil, err
	}

	if err := tx.Commit(ctx); err != nil {
		return nil, err
	}
	return &org, nil
}

func (r *organizationRepository) GetOrganizations(ctx context.Context, filter entities.FilterParams) ([]organization.Organization, error) {
	tx, err := r.db.Pool.Begin(ctx)
	if err != nil {
		return nil, err
	}
	defer tx.Rollback(ctx)

	query := `SELECT id, name, address, phone_numbers, emails, created_at, updated_at FROM organizations WHERE deleted_at IS NULL ORDER BY created_at DESC LIMIT $1 OFFSET $2`

	var orgs []organization.Organization
	offset := int32(0)
	limit := int32(10)
	if filter.Limit != nil && *filter.Limit > 0 && *filter.Limit <= 100 {
		limit = *filter.Limit
	}
	if filter.Page != nil && *filter.Page > 0 {
		offset = (*filter.Page - 1) * limit
	}

	rows, err := tx.Query(ctx, query, limit, offset)
	if err != nil {
		return nil, err
	}
	defer rows.Close()

	for rows.Next() {
		var org organization.Organization
		if err := rows.Scan(&org.ID, &org.Name, &org.Address, &org.PhoneNumbers, &org.Emails, &org.CreatedAt, &org.UpdatedAt); err != nil {
			return nil, err
		}
		orgs = append(orgs, org)
	}
	if err := rows.Err(); err != nil {
		return nil, err
	}
	if err := tx.Commit(ctx); err != nil {
		return nil, err
	}
	return orgs, nil
}

func (r *organizationRepository) DeleteOrganization(ctx context.Context, id entities.ID) error {
	tx, err := r.db.Pool.Begin(ctx)
	if err != nil {
		return err
	}
	defer tx.Rollback(ctx)

	query := `UPDATE organizations SET deleted_at = NOW() WHERE id = $1 AND deleted_at IS NULL`
	if _, err := tx.Exec(ctx, query, id); err != nil {
		return err
	}

	return tx.Commit(ctx)
}

func (r *organizationRepository) AddUserToOrganization(ctx context.Context, orgID, userID entities.ID) error {
	tx, err := r.db.Pool.Begin(ctx)
	if err != nil {
		return err
	}
	defer tx.Rollback(ctx)

	query := `INSERT INTO organization_users (organization_id, user_id) VALUES ($1, $2)`
	if _, err := tx.Exec(ctx, query, orgID, userID); err != nil {
		return err
	}

	return tx.Commit(ctx)
}

func (r *organizationRepository) RemoveUserFromOrganization(ctx context.Context, orgID, userID entities.ID) error {
	tx, err := r.db.Pool.Begin(ctx)
	if err != nil {
		return err
	}
	defer tx.Rollback(ctx)
	query := `DELETE FROM organization_users WHERE organization_id = $1 AND user_id = $2`
	if _, err := tx.Exec(ctx, query, orgID, userID); err != nil {
		return err
	}

	return tx.Commit(ctx)
}

func (r *organizationRepository) GetOrganizationUsers(ctx context.Context, orgID entities.ID) ([]organization.OrganizationUser, error) {
	tx, err := r.db.Pool.Begin(ctx)
	if err != nil {
		return nil, err
	}
	defer tx.Rollback(ctx)

	query := `SELECT u.id, u.email, u.email_verified, u.phone_number, u.phone_verified, u.first_name, u.last_name, u.date_of_birth, u.gender, u.password_hash, ur.name, ou.role, u.created_at, u.updated_at, u.deleted_at
			  FROM users u
			  JOIN organization_users ou ON u.id = ou.user_id
			  JOIN user_roles ur ON u.role_id = ur.id
			  WHERE ou.organization_id = $1`

	var users []organization.OrganizationUser

	rows, err := tx.Query(ctx, query, orgID)
	if err != nil {
		return nil, err
	}
	defer rows.Close()

	for rows.Next() {
		var user organization.OrganizationUser
		if err := rows.Scan(&user.ID, &user.Email, &user.EmailVerified, &user.PhoneNumber, &user.PhoneVerified, &user.FirstName, &user.LastName, &user.DateOfBirth, &user.Gender, &user.PasswordHash, &user.Role, &user.OrganizationRole, &user.CreatedAt, &user.UpdatedAt, &user.DeletedAt); err != nil {
			return nil, err
		}
		users = append(users, user)
	}
	if err := rows.Err(); err != nil {
		return nil, err
	}

	if err := tx.Commit(ctx); err != nil {
		return nil, err
	}

	return users, nil
}

func (r *organizationRepository) GetUserOrganizations(ctx context.Context, userID entities.ID) ([]organization.UserOrganization, error) {
	tx, err := r.db.Pool.Begin(ctx)
	if err != nil {
		return nil, err
	}
	defer tx.Rollback(ctx)

	query := `SELECT o.id, o.name, o.address, o.phone_numbers, o.emails, ou.roles, o.created_at, o.updated_at
			  FROM organizations o
			  JOIN organization_users ou ON o.id = ou.organization_id
			  WHERE ou.user_id = $1`

	var orgs []organization.UserOrganization

	rows, err := tx.Query(ctx, query, userID)
	if err != nil {
		return nil, err
	}
	defer rows.Close()

	for rows.Next() {
		var org organization.UserOrganization
		if err := rows.Scan(&org.ID, &org.Name, &org.Address, &org.PhoneNumbers, &org.Emails, &org.Role, &org.CreatedAt, &org.UpdatedAt); err != nil {
			return nil, err
		}
		orgs = append(orgs, org)
	}
	if err := rows.Err(); err != nil {
		return nil, err
	}

	if err := tx.Commit(ctx); err != nil {
		return nil, err
	}

	return orgs, nil
}

func (r *organizationRepository) GetUserRoleInOrganization(ctx context.Context, orgID, userID entities.ID) (string, error) {
	tx, err := r.db.Pool.Begin(ctx)
	if err != nil {
		return "", err
	}
	defer tx.Rollback(ctx)

	query := `SELECT role
			  FROM organization_users
			  WHERE user_id = $1 AND organization_id = $2`

	var role string
	if err := tx.QueryRow(ctx, query, userID, orgID).Scan(&role); err != nil {
		if err == pgx.ErrNoRows {
			return "", apperrs.New(apperrs.ErrCodeNotFound, "user is not a member of the organization", err, nil)
		}
		return "", err
	}

	if err := tx.Commit(ctx); err != nil {
		return "", err
	}

	return role, nil
}
