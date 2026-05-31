package service

import (
	"context"
	"core-manager-api/internal/provider"
	"core-manager-api/model/entity"
	"time"

	"github.com/google/uuid"
)

const (
	defaultConnectStatus = "disconnected"
	defaultCreatedBy     = "system"
)

func (s *service) CreateAccount(ctx context.Context, req *entity.CreateAccountRequest) (*entity.Account, error) {
	if req.UserID == "" {
		return nil, ErrUserIDEmpty
	}
	if req.AccountName == "" {
		return nil, ErrAccountNameEmpty
	}

	// created_by NOT NULL di tabel whatsapp_accounts → beri default bila kosong.
	createdBy := defaultCreatedBy
	if req.CreatedBy != nil && *req.CreatedBy != "" {
		createdBy = *req.CreatedBy
	}

	now := time.Now().UTC()
	account := &entity.Account{
		AccountID:     uuid.NewString(),
		UserID:        req.UserID,
		AccountName:   req.AccountName,
		AccountAlias:  req.AccountAlias,
		PhoneNumber:   req.PhoneNumber,
		ConnectStatus: defaultConnectStatus,
		IsActive:      true,
		CreatedAt:     now,
		CreatedBy:     &createdBy,
	}

	s.logger.Infofctx(provider.AppLog, ctx, "CreateAccount: account_id=%s, user_id=%s", account.AccountID, account.UserID)

	if err := s.repo.CreateAccount(ctx, account); err != nil {
		return nil, mapRepoError(err, ErrAccountNotFound)
	}
	return account, nil
}

func (s *service) GetAccount(ctx context.Context, id string) (*entity.Account, error) {
	account, err := s.repo.GetAccount(ctx, id)
	if err != nil {
		return nil, mapRepoError(err, ErrAccountNotFound)
	}
	return account, nil
}

func (s *service) ListAccounts(ctx context.Context, userID string) ([]entity.Account, error) {
	accounts, err := s.repo.ListAccounts(ctx, userID)
	if err != nil {
		return nil, mapRepoError(err, ErrAccountNotFound)
	}
	return accounts, nil
}

func (s *service) UpdateAccount(ctx context.Context, id string, req *entity.UpdateAccountRequest) (*entity.Account, error) {
	account, err := s.repo.GetAccount(ctx, id)
	if err != nil {
		return nil, mapRepoError(err, ErrAccountNotFound)
	}

	if req.AccountName != nil {
		account.AccountName = *req.AccountName
	}
	if req.AccountAlias != nil {
		account.AccountAlias = req.AccountAlias
	}
	if req.PhoneNumber != nil {
		account.PhoneNumber = req.PhoneNumber
	}
	now := time.Now().UTC()
	account.UpdatedAt = &now

	s.logger.Infofctx(provider.AppLog, ctx, "UpdateAccount: account_id=%s", id)

	if err := s.repo.UpdateAccount(ctx, account); err != nil {
		return nil, mapRepoError(err, ErrAccountNotFound)
	}
	return account, nil
}

func (s *service) DeleteAccount(ctx context.Context, id string) error {
	s.logger.Infofctx(provider.AppLog, ctx, "DeleteAccount: account_id=%s", id)
	if err := s.repo.DeleteAccount(ctx, id); err != nil {
		return mapRepoError(err, ErrAccountNotFound)
	}
	return nil
}
