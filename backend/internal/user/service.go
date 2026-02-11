package user

import (
	"context"
	"errors"
	"time"

	"habittracker/backend/internal/domain"
)

// Service handles user profile operations (e.g. nominee linking).
type Service struct {
	userRepo domain.UserRepository
}

// NewService returns a new user service.
func NewService(userRepo domain.UserRepository) *Service {
	return &Service{userRepo: userRepo}
}

// LinkNomineeInput is the input for linking a nominee.
type LinkNomineeInput struct {
	UserID    string  `json:"-"` // From auth context
	NomineeID *string `json:"nominee_id"` // Nil to unlink
}

// LinkNominee sets or clears the user's default nominee (must be an existing user).
func (s *Service) LinkNominee(ctx context.Context, in LinkNomineeInput) (*domain.User, error) {
	user, err := s.userRepo.GetByID(ctx, in.UserID)
	if err != nil {
		return nil, err
	}
	if in.NomineeID != nil {
		nominee, err := s.userRepo.GetByID(ctx, *in.NomineeID)
		if err != nil {
			if errors.Is(err, domain.ErrUserNotFound) {
				return nil, domain.ErrNomineeNotFound
			}
			return nil, err
		}
		_ = nominee // ensure nominee exists
		user.NomineeID = in.NomineeID
	} else {
		user.NomineeID = nil
	}
	user.UpdatedAt = time.Now()
	if err := s.userRepo.Update(ctx, user); err != nil {
		return nil, err
	}
	user.PasswordHash = ""
	return user, nil
}

// UpdateMode updates the user's mode.
func (s *Service) UpdateMode(ctx context.Context, userID, mode string) (*domain.User, error) {
	user, err := s.userRepo.GetByID(ctx, userID)
	if err != nil {
		return nil, err
	}
	user.Mode = mode
	user.UpdatedAt = time.Now()
	if err := s.userRepo.Update(ctx, user); err != nil {
		return nil, err
	}
	user.PasswordHash = ""
	return user, nil
}

// UpdateNominee updates the user's nominee details.
func (s *Service) UpdateNominee(ctx context.Context, userID, name, mobile, relation string) (*domain.User, error) {
	user, err := s.userRepo.GetByID(ctx, userID)
	if err != nil {
		return nil, err
	}
	user.NomineeName = name
	user.NomineeMobile = mobile
	user.NomineeRelation = relation
	user.UpdatedAt = time.Now()
	if err := s.userRepo.Update(ctx, user); err != nil {
		return nil, err
	}
	user.PasswordHash = ""
	return user, nil
}

// GetByID returns the user by ID (without password).
func (s *Service) GetByID(ctx context.Context, userID string) (*domain.User, error) {
	user, err := s.userRepo.GetByID(ctx, userID)
	if err != nil {
		return nil, err
	}
	user.PasswordHash = ""
	return user, nil
}
