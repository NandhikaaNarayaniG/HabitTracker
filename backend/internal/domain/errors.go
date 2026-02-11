package domain

import "errors"

var (
	ErrUserNotFound       = errors.New("user not found")
	ErrUserAlreadyExists  = errors.New("user with this mobile number already exists")
	ErrInvalidCredentials = errors.New("invalid mobile number or password")
	ErrMobileNotVerified  = errors.New("mobile number not verified")
	ErrInvalidOTP         = errors.New("invalid or expired OTP")
	ErrValidation         = errors.New("validation failed")

	ErrSessionNotFound     = errors.New("session not found")
	ErrSessionNotActive    = errors.New("session is not active")
	ErrActiveSessionExists = errors.New("user already has an active focus session")

	ErrNomineeNotFound = errors.New("nominee user not found")
)

