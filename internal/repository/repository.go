package repository

import (
	"context"
	"core-manager-api/internal/provider"
	"core-manager-api/model/entity"

	"github.com/jackc/pgx/v5/pgxpool"
)

// Repository mengelola persistensi akun WhatsApp, kontak, tag, dan segmen.
type Repository interface {
	// Accounts (public.whatsapp_accounts)
	CreateAccount(ctx context.Context, account *entity.Account) error
	GetAccount(ctx context.Context, id string) (*entity.Account, error)
	ListAccounts(ctx context.Context, userID string) ([]entity.Account, error)
	UpdateAccount(ctx context.Context, account *entity.Account) error
	DeleteAccount(ctx context.Context, id string) error

	// Contacts (public.contacts)
	CreateContact(ctx context.Context, contact *entity.Contact) error
	GetContact(ctx context.Context, id string) (*entity.Contact, error)
	ListContacts(ctx context.Context, accountID string) ([]entity.Contact, error)
	UpdateContact(ctx context.Context, contact *entity.Contact) error
	DeleteContact(ctx context.Context, id string) error

	// Tags (public.tags)
	CreateTag(ctx context.Context, tag *entity.Tag) error
	GetTag(ctx context.Context, id string) (*entity.Tag, error)
	ListTags(ctx context.Context, userID string) ([]entity.Tag, error)
	UpdateTag(ctx context.Context, tag *entity.Tag) error
	DeleteTag(ctx context.Context, id string) error

	// Contact-Tag associations (public.contact_tags)
	ListContactTags(ctx context.Context, contactID string) ([]entity.Tag, error)
	AssignTagToContact(ctx context.Context, contactID, tagID string) error
	UnassignTagFromContact(ctx context.Context, contactID, tagID string) error

	// Segments (public.segments)
	CreateSegment(ctx context.Context, segment *entity.Segment) error
	GetSegment(ctx context.Context, id string) (*entity.Segment, error)
	ListSegments(ctx context.Context, userID string) ([]entity.Segment, error)
	UpdateSegment(ctx context.Context, segment *entity.Segment) error
	DeleteSegment(ctx context.Context, id string) error
	CountSegmentMembers(ctx context.Context, userID string, conditions entity.SegmentConditions) (int64, error)
}

type repo struct {
	logger provider.ILogger
	pool   *pgxpool.Pool
}

func NewRepository(logger provider.ILogger, pool *pgxpool.Pool) Repository {
	return &repo{
		logger: logger,
		pool:   pool,
	}
}
