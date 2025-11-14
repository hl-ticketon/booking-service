package user

import (
	"time"

	"github.com/hl-ticketon/common/entities"
)

type User struct {
	ID            entities.ID
	Email         entities.Email
	EmailVerified bool
	PhoneNumber   *entities.Phone
	PhoneVerified bool
	FirstName     string
	LastName      string
	DateOfBirth   *time.Time
	Gender        *entities.Gender
	PasswordHash  string
	Role          entities.UserRole
	CreatedAt     time.Time
	UpdatedAt     time.Time
	DeletedAt     *time.Time
}

func (e *User) IsValid() bool {
	if !e.Email.IsValid() || !e.Role.IsValid() {
		return false
	}

	// TODO: validate

	return true
}
