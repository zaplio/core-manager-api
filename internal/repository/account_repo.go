package repository

import (
	"context"
	"core-manager-api/internal/provider"
	"core-manager-api/model/entity"
	"fmt"
	"time"

	"github.com/jackc/pgx/v5"
)

const accountColumns = `account_id, user_id, account_name, account_alias, phone_number, sender_jid,
	connect_status, is_active, initiated_at, connected_at, disconnected_at, created_at, created_by, updated_at, deleted_at`

const (
	insertAccountQuery = `
		INSERT INTO whatsapp_accounts
			(account_id, user_id, account_name, account_alias, phone_number, connect_status, is_active, created_at, created_by)
		VALUES (@account_id, @user_id, @account_name, @account_alias, @phone_number, @connect_status, @is_active, @created_at, @created_by)`

	getAccountQuery = `
		SELECT ` + accountColumns + `
		FROM whatsapp_accounts
		WHERE account_id = @account_id AND deleted_at IS NULL`

	listAccountsQuery = `
		SELECT ` + accountColumns + `
		FROM whatsapp_accounts
		WHERE deleted_at IS NULL
		ORDER BY created_at DESC`

	listAccountsByUserQuery = `
		SELECT ` + accountColumns + `
		FROM whatsapp_accounts
		WHERE deleted_at IS NULL AND user_id = @user_id
		ORDER BY created_at DESC`

	updateAccountQuery = `
		UPDATE whatsapp_accounts
		SET account_name = @account_name, account_alias = @account_alias, phone_number = @phone_number, updated_at = @updated_at
		WHERE account_id = @account_id AND deleted_at IS NULL`

	deleteAccountQuery = `
		UPDATE whatsapp_accounts
		SET deleted_at = @deleted_at, is_active = false, updated_at = @deleted_at
		WHERE account_id = @account_id AND deleted_at IS NULL`
)

func scanAccount(row pgx.Row) (*entity.Account, error) {
	var a entity.Account
	err := row.Scan(
		&a.AccountID,
		&a.UserID,
		&a.AccountName,
		&a.AccountAlias,
		&a.PhoneNumber,
		&a.SenderJID,
		&a.ConnectStatus,
		&a.IsActive,
		&a.InitiatedAt,
		&a.ConnectedAt,
		&a.DisconnectedAt,
		&a.CreatedAt,
		&a.CreatedBy,
		&a.UpdatedAt,
		&a.DeletedAt,
	)
	if err != nil {
		return nil, err
	}
	return &a, nil
}

func (r *repo) CreateAccount(ctx context.Context, account *entity.Account) error {
	r.logger.Infofctx(provider.AppLog, ctx, "DB CreateAccount: account_id=%s", account.AccountID)

	args := pgx.NamedArgs{
		"account_id":     account.AccountID,
		"user_id":        account.UserID,
		"account_name":   account.AccountName,
		"account_alias":  account.AccountAlias,
		"phone_number":   account.PhoneNumber,
		"connect_status": account.ConnectStatus,
		"is_active":      account.IsActive,
		"created_at":     account.CreatedAt,
		"created_by":     account.CreatedBy,
	}

	if _, err := r.pool.Exec(ctx, insertAccountQuery, args); err != nil {
		r.logger.Errorfctx(provider.AppLog, ctx, false, "DB CreateAccount error: %v", err)
		return fmt.Errorf("failed to insert account: %w", err)
	}
	return nil
}

func (r *repo) GetAccount(ctx context.Context, id string) (*entity.Account, error) {
	r.logger.Infofctx(provider.AppLog, ctx, "DB GetAccount: account_id=%s", id)

	row := r.pool.QueryRow(ctx, getAccountQuery, pgx.NamedArgs{"account_id": id})
	account, err := scanAccount(row)
	if err != nil {
		if err == pgx.ErrNoRows {
			return nil, ErrAccountNotFound
		}
		r.logger.Errorfctx(provider.AppLog, ctx, false, "DB GetAccount error: %v", err)
		return nil, fmt.Errorf("failed to scan account: %w", err)
	}
	return account, nil
}

func (r *repo) ListAccounts(ctx context.Context, userID string) ([]entity.Account, error) {
	r.logger.Infofctx(provider.AppLog, ctx, "DB ListAccounts: user_id=%s", userID)

	query := listAccountsQuery
	args := pgx.NamedArgs{}
	if userID != "" {
		query = listAccountsByUserQuery
		args["user_id"] = userID
	}

	rows, err := r.pool.Query(ctx, query, args)
	if err != nil {
		r.logger.Errorfctx(provider.AppLog, ctx, false, "DB ListAccounts error: %v", err)
		return nil, fmt.Errorf("failed to query accounts: %w", err)
	}
	defer rows.Close()

	accounts := make([]entity.Account, 0)
	for rows.Next() {
		account, err := scanAccount(rows)
		if err != nil {
			return nil, fmt.Errorf("failed to scan account: %w", err)
		}
		accounts = append(accounts, *account)
	}
	if err := rows.Err(); err != nil {
		return nil, fmt.Errorf("failed to iterate accounts: %w", err)
	}
	return accounts, nil
}

func (r *repo) UpdateAccount(ctx context.Context, account *entity.Account) error {
	r.logger.Infofctx(provider.AppLog, ctx, "DB UpdateAccount: account_id=%s", account.AccountID)

	args := pgx.NamedArgs{
		"account_id":    account.AccountID,
		"account_name":  account.AccountName,
		"account_alias": account.AccountAlias,
		"phone_number":  account.PhoneNumber,
		"updated_at":    account.UpdatedAt,
	}

	tag, err := r.pool.Exec(ctx, updateAccountQuery, args)
	if err != nil {
		r.logger.Errorfctx(provider.AppLog, ctx, false, "DB UpdateAccount error: %v", err)
		return fmt.Errorf("failed to update account: %w", err)
	}
	if tag.RowsAffected() == 0 {
		return ErrAccountNotFound
	}
	return nil
}

func (r *repo) DeleteAccount(ctx context.Context, id string) error {
	r.logger.Infofctx(provider.AppLog, ctx, "DB DeleteAccount: account_id=%s", id)

	tag, err := r.pool.Exec(ctx, deleteAccountQuery, pgx.NamedArgs{
		"account_id": id,
		"deleted_at": time.Now().UTC(),
	})
	if err != nil {
		r.logger.Errorfctx(provider.AppLog, ctx, false, "DB DeleteAccount error: %v", err)
		return fmt.Errorf("failed to delete account: %w", err)
	}
	if tag.RowsAffected() == 0 {
		return ErrAccountNotFound
	}
	return nil
}
