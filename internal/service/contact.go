package service

import (
	"context"
	"core-manager-api/internal/provider"
	"core-manager-api/model/entity"
	"time"

	"github.com/google/uuid"
)

func (s *service) CreateContact(ctx context.Context, req *entity.CreateContactRequest) (*entity.Contact, error) {
	if req.AccountID == "" {
		return nil, ErrAccountIDEmpty
	}
	if req.UserID == "" {
		return nil, ErrUserIDEmpty
	}
	if req.Name == "" {
		return nil, ErrContactNameEmpty
	}
	if req.PhoneNumber == "" {
		return nil, ErrContactPhoneEmpty
	}

	now := time.Now().UTC()
	contact := &entity.Contact{
		ContactID:   uuid.NewString(),
		AccountID:   req.AccountID,
		UserID:      req.UserID,
		Name:        req.Name,
		PhoneNumber: req.PhoneNumber,
		Email:       req.Email,
		Notes:       req.Notes,
		IsActive:    true,
		CreatedAt:   now,
		CreatedBy:   req.CreatedBy,
	}

	s.logger.Infofctx(provider.AppLog, ctx, "CreateContact: contact_id=%s, account_id=%s", contact.ContactID, contact.AccountID)

	if err := s.repo.CreateContact(ctx, contact); err != nil {
		return nil, mapRepoError(err, ErrContactNotFound)
	}
	return contact, nil
}

func (s *service) GetContact(ctx context.Context, id string) (*entity.Contact, error) {
	contact, err := s.repo.GetContact(ctx, id)
	if err != nil {
		return nil, mapRepoError(err, ErrContactNotFound)
	}
	return contact, nil
}

func (s *service) ListContacts(ctx context.Context, accountID string) ([]entity.Contact, error) {
	contacts, err := s.repo.ListContacts(ctx, accountID)
	if err != nil {
		return nil, mapRepoError(err, ErrContactNotFound)
	}
	return contacts, nil
}

func (s *service) UpdateContact(ctx context.Context, id string, req *entity.UpdateContactRequest) (*entity.Contact, error) {
	contact, err := s.repo.GetContact(ctx, id)
	if err != nil {
		return nil, mapRepoError(err, ErrContactNotFound)
	}

	if req.Name != nil {
		contact.Name = *req.Name
	}
	if req.PhoneNumber != nil {
		contact.PhoneNumber = *req.PhoneNumber
	}
	if req.Email != nil {
		contact.Email = req.Email
	}
	if req.Notes != nil {
		contact.Notes = req.Notes
	}
	now := time.Now().UTC()
	contact.UpdatedAt = &now

	s.logger.Infofctx(provider.AppLog, ctx, "UpdateContact: contact_id=%s", id)

	if err := s.repo.UpdateContact(ctx, contact); err != nil {
		return nil, mapRepoError(err, ErrContactNotFound)
	}
	return contact, nil
}

func (s *service) DeleteContact(ctx context.Context, id string) error {
	s.logger.Infofctx(provider.AppLog, ctx, "DeleteContact: contact_id=%s", id)
	if err := s.repo.DeleteContact(ctx, id); err != nil {
		return mapRepoError(err, ErrContactNotFound)
	}
	return nil
}
