package entity

import "time"

// Tag merepresentasikan tabel public.tags.
type Tag struct {
	TagID     string     `json:"tag_id" db:"tag_id"`
	UserID    string     `json:"user_id" db:"user_id"`
	Name      string     `json:"name" db:"name"`
	Color     *string    `json:"color,omitempty" db:"color"`
	CreatedAt time.Time  `json:"created_at" db:"created_at"`
	CreatedBy *string    `json:"created_by,omitempty" db:"created_by"`
	UpdatedAt *time.Time `json:"updated_at,omitempty" db:"updated_at"`
	DeletedAt *time.Time `json:"deleted_at,omitempty" db:"deleted_at"`
}

// CreateTagRequest payload untuk membuat tag baru.
type CreateTagRequest struct {
	UserID string  `json:"user_id" validate:"required"`
	Name   string  `json:"name" validate:"required"`
	Color  *string `json:"color,omitempty"`
}

// UpdateTagRequest payload untuk memperbarui tag.
type UpdateTagRequest struct {
	Name  *string `json:"name,omitempty"`
	Color *string `json:"color,omitempty"`
}

// AssignTagRequest payload untuk menambahkan tag ke kontak.
type AssignTagRequest struct {
	TagID string `json:"tag_id" validate:"required"`
}
