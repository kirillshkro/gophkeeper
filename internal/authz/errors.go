package authz

import "errors"

// ErrUnauthorized is returned when the caller cannot be identified at all.
var ErrUnauthorized = errors.New("unauthorized: no caller identified")

// ErrNotOwner is returned when the caller is not the owner of the resource.
var ErrNotOwner = errors.New("not the owner of the resource")

// ErrInsufficientAccess is returned when the caller lacks the required access.
var ErrInsufficientAccess = errors.New("insufficient access for the action")

