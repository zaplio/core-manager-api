package service

type ServiceErrorType int

const (
	ValidationError ServiceErrorType = iota
	NotFoundError
	OtherError
)

type ServiceError struct {
	Type    ServiceErrorType
	Message string
}

func (e *ServiceError) Error() string {
	return e.Message
}

var (
	// Account
	ErrAccountNotFound  = &ServiceError{Type: NotFoundError, Message: "Account not found"}
	ErrUserIDEmpty      = &ServiceError{Type: ValidationError, Message: "user_id cannot be empty"}
	ErrAccountNameEmpty = &ServiceError{Type: ValidationError, Message: "account_name cannot be empty"}

	// Contact
	ErrContactNotFound   = &ServiceError{Type: NotFoundError, Message: "Contact not found"}
	ErrAccountIDEmpty    = &ServiceError{Type: ValidationError, Message: "account_id cannot be empty"}
	ErrContactNameEmpty  = &ServiceError{Type: ValidationError, Message: "name cannot be empty"}
	ErrContactPhoneEmpty = &ServiceError{Type: ValidationError, Message: "phone_number cannot be empty"}

	// Tag
	ErrTagNotFound  = &ServiceError{Type: NotFoundError, Message: "Tag not found"}
	ErrTagIDEmpty   = &ServiceError{Type: ValidationError, Message: "tag_id cannot be empty"}
	ErrTagNameEmpty = &ServiceError{Type: ValidationError, Message: "name cannot be empty"}

	// Segment
	ErrSegmentNotFound  = &ServiceError{Type: NotFoundError, Message: "Segment not found"}
	ErrSegmentNameEmpty = &ServiceError{Type: ValidationError, Message: "name cannot be empty"}
)
