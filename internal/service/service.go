package service

import (
	"context"
	"core-manager-api/internal/provider"
	"core-manager-api/internal/repository"
	"core-manager-api/model/entity"
)

// Service berisi logika bisnis untuk akun WhatsApp, kontak, tag, dan segmen.
type Service interface {
	// Accounts
	CreateAccount(ctx context.Context, req *entity.CreateAccountRequest) (*entity.Account, error)
	GetAccount(ctx context.Context, id string) (*entity.Account, error)
	ListAccounts(ctx context.Context, userID string) ([]entity.Account, error)
	UpdateAccount(ctx context.Context, id string, req *entity.UpdateAccountRequest) (*entity.Account, error)
	DeleteAccount(ctx context.Context, id string) error

	// Contacts
	CreateContact(ctx context.Context, req *entity.CreateContactRequest) (*entity.Contact, error)
	GetContact(ctx context.Context, id string) (*entity.Contact, error)
	ListContacts(ctx context.Context, accountID string) ([]entity.Contact, error)
	UpdateContact(ctx context.Context, id string, req *entity.UpdateContactRequest) (*entity.Contact, error)
	DeleteContact(ctx context.Context, id string) error

	// Tags
	CreateTag(ctx context.Context, req *entity.CreateTagRequest) (*entity.Tag, error)
	GetTag(ctx context.Context, id string) (*entity.Tag, error)
	ListTags(ctx context.Context, userID string) ([]entity.Tag, error)
	UpdateTag(ctx context.Context, id string, req *entity.UpdateTagRequest) (*entity.Tag, error)
	DeleteTag(ctx context.Context, id string) error

	// Contact-Tag associations
	ListContactTags(ctx context.Context, contactID string) ([]entity.Tag, error)
	AssignTagToContact(ctx context.Context, contactID string, req *entity.AssignTagRequest) error
	UnassignTagFromContact(ctx context.Context, contactID, tagID string) error

	// Segments
	CreateSegment(ctx context.Context, req *entity.CreateSegmentRequest) (*entity.Segment, error)
	GetSegment(ctx context.Context, id string) (*entity.Segment, error)
	ListSegments(ctx context.Context, userID string) ([]entity.Segment, error)
	UpdateSegment(ctx context.Context, id string, req *entity.UpdateSegmentRequest) (*entity.Segment, error)
	DeleteSegment(ctx context.Context, id string) error
	PreviewSegment(ctx context.Context, req *entity.PreviewSegmentRequest) (*entity.PreviewSegmentResponse, error)
}

type service struct {
	repo   repository.Repository
	logger provider.ILogger
}

func NewService(repo repository.Repository, logger provider.ILogger) Service {
	return &service{
		repo:   repo,
		logger: logger,
	}
}

// mapRepoError menerjemahkan error repository ke ServiceError.
func mapRepoError(err error, notFound *ServiceError) error {
	switch err {
	case repository.ErrAccountNotFound, repository.ErrContactNotFound,
		repository.ErrTagNotFound, repository.ErrSegmentNotFound:
		return notFound
	default:
		return &ServiceError{Type: OtherError, Message: err.Error()}
	}
}
