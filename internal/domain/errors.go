package domain

import "errors"

var (
	ErrLinkNotFound     = errors.New("link not found")
	ErrShortCodeExists  = errors.New("short code already exists")
	ErrInvalidURL       = errors.New("invalid URL")
	ErrShortCodeTooLong = errors.New("short code must be at most 32 characters")
	ErrShortCodeInvalid = errors.New("short code must contain only alphanumeric characters, hyphens and underscores")
)
