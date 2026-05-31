package repository

import "errors"

var (
	ErrAccountNotFound = errors.New("account not found")
	ErrContactNotFound = errors.New("contact not found")
	ErrTagNotFound     = errors.New("tag not found")
	ErrSegmentNotFound = errors.New("segment not found")
)
