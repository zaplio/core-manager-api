package repository

import (
	"context"
	"core-manager-api/internal/provider"
	"core-manager-api/model/entity"
	"fmt"
	"time"

	"github.com/jackc/pgx/v5"
)

const contactColumns = `contact_id, account_id, user_id, name, phone_number, email, notes,
	is_active, created_at, created_by, updated_at, deleted_at`

const (
	insertContactQuery = `
		INSERT INTO contacts
			(contact_id, account_id, user_id, name, phone_number, email, notes, is_active, created_at, created_by)
		VALUES (@contact_id, @account_id, @user_id, @name, @phone_number, @email, @notes, @is_active, @created_at, @created_by)`

	getContactQuery = `
		SELECT ` + contactColumns + `
		FROM contacts
		WHERE contact_id = @contact_id AND deleted_at IS NULL`

	listContactsQuery = `
		SELECT ` + contactColumns + `
		FROM contacts
		WHERE deleted_at IS NULL
		ORDER BY created_at DESC`

	listContactsByAccountQuery = `
		SELECT ` + contactColumns + `
		FROM contacts
		WHERE deleted_at IS NULL AND account_id = @account_id
		ORDER BY created_at DESC`

	updateContactQuery = `
		UPDATE contacts
		SET name = @name, phone_number = @phone_number, email = @email, notes = @notes, updated_at = @updated_at
		WHERE contact_id = @contact_id AND deleted_at IS NULL`

	deleteContactQuery = `
		UPDATE contacts
		SET deleted_at = @deleted_at, is_active = false, updated_at = @deleted_at
		WHERE contact_id = @contact_id AND deleted_at IS NULL`
)

func scanContact(row pgx.Row) (*entity.Contact, error) {
	var c entity.Contact
	err := row.Scan(
		&c.ContactID,
		&c.AccountID,
		&c.UserID,
		&c.Name,
		&c.PhoneNumber,
		&c.Email,
		&c.Notes,
		&c.IsActive,
		&c.CreatedAt,
		&c.CreatedBy,
		&c.UpdatedAt,
		&c.DeletedAt,
	)
	if err != nil {
		return nil, err
	}
	return &c, nil
}

func (r *repo) CreateContact(ctx context.Context, contact *entity.Contact) error {
	r.logger.Infofctx(provider.AppLog, ctx, "DB CreateContact: contact_id=%s", contact.ContactID)

	args := pgx.NamedArgs{
		"contact_id":   contact.ContactID,
		"account_id":   contact.AccountID,
		"user_id":      contact.UserID,
		"name":         contact.Name,
		"phone_number": contact.PhoneNumber,
		"email":        contact.Email,
		"notes":        contact.Notes,
		"is_active":    contact.IsActive,
		"created_at":   contact.CreatedAt,
		"created_by":   contact.CreatedBy,
	}

	if _, err := r.pool.Exec(ctx, insertContactQuery, args); err != nil {
		r.logger.Errorfctx(provider.AppLog, ctx, false, "DB CreateContact error: %v", err)
		return fmt.Errorf("failed to insert contact: %w", err)
	}
	return nil
}

func (r *repo) GetContact(ctx context.Context, id string) (*entity.Contact, error) {
	r.logger.Infofctx(provider.AppLog, ctx, "DB GetContact: contact_id=%s", id)

	row := r.pool.QueryRow(ctx, getContactQuery, pgx.NamedArgs{"contact_id": id})
	contact, err := scanContact(row)
	if err != nil {
		if err == pgx.ErrNoRows {
			return nil, ErrContactNotFound
		}
		r.logger.Errorfctx(provider.AppLog, ctx, false, "DB GetContact error: %v", err)
		return nil, fmt.Errorf("failed to scan contact: %w", err)
	}
	return contact, nil
}

func (r *repo) ListContacts(ctx context.Context, accountID string) ([]entity.Contact, error) {
	r.logger.Infofctx(provider.AppLog, ctx, "DB ListContacts: account_id=%s", accountID)

	query := listContactsQuery
	args := pgx.NamedArgs{}
	if accountID != "" {
		query = listContactsByAccountQuery
		args["account_id"] = accountID
	}

	rows, err := r.pool.Query(ctx, query, args)
	if err != nil {
		r.logger.Errorfctx(provider.AppLog, ctx, false, "DB ListContacts error: %v", err)
		return nil, fmt.Errorf("failed to query contacts: %w", err)
	}
	defer rows.Close()

	contacts := make([]entity.Contact, 0)
	for rows.Next() {
		contact, err := scanContact(rows)
		if err != nil {
			return nil, fmt.Errorf("failed to scan contact: %w", err)
		}
		contacts = append(contacts, *contact)
	}
	if err := rows.Err(); err != nil {
		return nil, fmt.Errorf("failed to iterate contacts: %w", err)
	}
	return contacts, nil
}

func (r *repo) UpdateContact(ctx context.Context, contact *entity.Contact) error {
	r.logger.Infofctx(provider.AppLog, ctx, "DB UpdateContact: contact_id=%s", contact.ContactID)

	args := pgx.NamedArgs{
		"contact_id":   contact.ContactID,
		"name":         contact.Name,
		"phone_number": contact.PhoneNumber,
		"email":        contact.Email,
		"notes":        contact.Notes,
		"updated_at":   contact.UpdatedAt,
	}

	tag, err := r.pool.Exec(ctx, updateContactQuery, args)
	if err != nil {
		r.logger.Errorfctx(provider.AppLog, ctx, false, "DB UpdateContact error: %v", err)
		return fmt.Errorf("failed to update contact: %w", err)
	}
	if tag.RowsAffected() == 0 {
		return ErrContactNotFound
	}
	return nil
}

func (r *repo) DeleteContact(ctx context.Context, id string) error {
	r.logger.Infofctx(provider.AppLog, ctx, "DB DeleteContact: contact_id=%s", id)

	tag, err := r.pool.Exec(ctx, deleteContactQuery, pgx.NamedArgs{
		"contact_id": id,
		"deleted_at": time.Now().UTC(),
	})
	if err != nil {
		r.logger.Errorfctx(provider.AppLog, ctx, false, "DB DeleteContact error: %v", err)
		return fmt.Errorf("failed to delete contact: %w", err)
	}
	if tag.RowsAffected() == 0 {
		return ErrContactNotFound
	}
	return nil
}
