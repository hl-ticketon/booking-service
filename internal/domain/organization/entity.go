package organization

import (
	"time"

	"github.com/hl-ticketon/common/entities"
	"github.com/hl-ticketon/user-service/internal/domain/user"
)

type Organization struct {
	ID           entities.ID
	Name         string
	Address      *string
	PhoneNumbers []entities.Phone
	Emails       []entities.Email
	CreatedAt    time.Time
	UpdatedAt    time.Time
	DeletedAt    *time.Time
}

func (e *Organization) IsValid() bool {
	// TODO: validate
	return true
}

type UserOrganization struct {
	Organization
	Role entities.UserRole
}

type OrganizationUser struct {
	user.User
	OrganizationRole entities.UserRole
}
