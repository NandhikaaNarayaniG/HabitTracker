package domain

import "context"

// UserRepository defines the contract for user persistence.
type UserRepository interface {
	Create(ctx context.Context, user *User) error
	GetByMobile(ctx context.Context, mobile string) (*User, error)
	GetByID(ctx context.Context, id string) (*User, error)
	Update(ctx context.Context, user *User) error
}
