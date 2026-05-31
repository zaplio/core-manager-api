package entity

import "time"

// Account merepresentasikan tabel public.whatsapp_accounts.
type Account struct {
	AccountID      string     `json:"account_id" db:"account_id"`
	UserID         string     `json:"user_id" db:"user_id"`
	AccountName    string     `json:"account_name" db:"account_name"`
	AccountAlias   *string    `json:"account_alias,omitempty" db:"account_alias"`
	PhoneNumber    *string    `json:"phone_number,omitempty" db:"phone_number"`
	SenderJID      *string    `json:"sender_jid,omitempty" db:"sender_jid"`
	ConnectStatus  string     `json:"connect_status" db:"connect_status"`
	IsActive       bool       `json:"is_active" db:"is_active"`
	InitiatedAt    *time.Time `json:"initiated_at,omitempty" db:"initiated_at"`
	ConnectedAt    *time.Time `json:"connected_at,omitempty" db:"connected_at"`
	DisconnectedAt *time.Time `json:"disconnected_at,omitempty" db:"disconnected_at"`
	CreatedAt      time.Time  `json:"created_at" db:"created_at"`
	CreatedBy      *string    `json:"created_by,omitempty" db:"created_by"`
	UpdatedAt      *time.Time `json:"updated_at,omitempty" db:"updated_at"`
	DeletedAt      *time.Time `json:"deleted_at,omitempty" db:"deleted_at"`
}

// CreateAccountRequest payload untuk membuat akun WhatsApp baru.
// Field yang bisa diisi: user_id, account_name, account_alias, phone_number.
type CreateAccountRequest struct {
	UserID       string  `json:"user_id" validate:"required"`
	AccountName  string  `json:"account_name" validate:"required"`
	AccountAlias *string `json:"account_alias,omitempty"`
	PhoneNumber  *string `json:"phone_number,omitempty"`
	CreatedBy    *string `json:"created_by,omitempty"`
}

// UpdateAccountRequest payload untuk memperbarui akun WhatsApp.
type UpdateAccountRequest struct {
	AccountName  *string `json:"account_name,omitempty"`
	AccountAlias *string `json:"account_alias,omitempty"`
	PhoneNumber  *string `json:"phone_number,omitempty"`
}
