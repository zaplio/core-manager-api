package entity

import "time"

// Contact merepresentasikan tabel public.contacts.
type Contact struct {
	ContactID   string     `json:"contact_id" db:"contact_id"`
	AccountID   string     `json:"account_id" db:"account_id"`
	UserID      string     `json:"user_id" db:"user_id"`
	Name        string     `json:"name" db:"name"`
	PhoneNumber string     `json:"phone_number" db:"phone_number"`
	Email       *string    `json:"email,omitempty" db:"email"`
	Notes       *string    `json:"notes,omitempty" db:"notes"`
	IsActive    bool       `json:"is_active" db:"is_active"`
	CreatedAt   time.Time  `json:"created_at" db:"created_at"`
	CreatedBy   *string    `json:"created_by,omitempty" db:"created_by"`
	UpdatedAt   *time.Time `json:"updated_at,omitempty" db:"updated_at"`
	DeletedAt   *time.Time `json:"deleted_at,omitempty" db:"deleted_at"`
}

// CreateContactRequest payload untuk membuat kontak baru.
// Field yang bisa diisi: account_id, user_id, name, phone_number.
type CreateContactRequest struct {
	AccountID   string  `json:"account_id" validate:"required"`
	UserID      string  `json:"user_id" validate:"required"`
	Name        string  `json:"name" validate:"required"`
	PhoneNumber string  `json:"phone_number" validate:"required"`
	Email       *string `json:"email,omitempty" validate:"omitempty,email"`
	Notes       *string `json:"notes,omitempty"`
	CreatedBy   *string `json:"created_by,omitempty"`
}

// UpdateContactRequest payload untuk memperbarui kontak.
type UpdateContactRequest struct {
	Name        *string `json:"name,omitempty"`
	PhoneNumber *string `json:"phone_number,omitempty"`
	Email       *string `json:"email,omitempty" validate:"omitempty,email"`
	Notes       *string `json:"notes,omitempty"`
}
