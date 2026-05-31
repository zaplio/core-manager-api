package entity

import "time"

// SegmentRule merepresentasikan satu aturan dalam kondisi segmen.
type SegmentRule struct {
	Field    string `json:"field"`
	Operator string `json:"operator"`
	Value    string `json:"value"`
}

// SegmentConditions merepresentasikan kondisi segmen yang disimpan sebagai jsonb.
type SegmentConditions struct {
	Match string        `json:"match"` // "all" atau "any"
	Rules []SegmentRule `json:"rules"`
}

// Segment merepresentasikan tabel public.segments.
type Segment struct {
	SegmentID   string            `json:"segment_id" db:"segment_id"`
	UserID      string            `json:"user_id" db:"user_id"`
	Name        string            `json:"name" db:"name"`
	Description *string           `json:"description,omitempty" db:"description"`
	Conditions  SegmentConditions `json:"conditions" db:"conditions"`
	MemberCount int64             `json:"member_count"`
	CreatedAt   time.Time         `json:"created_at" db:"created_at"`
	CreatedBy   *string           `json:"created_by,omitempty" db:"created_by"`
	UpdatedAt   *time.Time        `json:"updated_at,omitempty" db:"updated_at"`
	DeletedAt   *time.Time        `json:"deleted_at,omitempty" db:"deleted_at"`
}

// CreateSegmentRequest payload untuk membuat segmen baru.
type CreateSegmentRequest struct {
	UserID      string             `json:"user_id" validate:"required"`
	Name        string             `json:"name" validate:"required"`
	Description *string            `json:"description,omitempty"`
	Conditions  *SegmentConditions `json:"conditions,omitempty"`
}

// UpdateSegmentRequest payload untuk memperbarui segmen.
type UpdateSegmentRequest struct {
	Name        *string            `json:"name,omitempty"`
	Description *string            `json:"description,omitempty"`
	Conditions  *SegmentConditions `json:"conditions,omitempty"`
}

// PreviewSegmentRequest payload untuk preview jumlah kontak yang sesuai kondisi.
type PreviewSegmentRequest struct {
	UserID     string            `json:"user_id" validate:"required"`
	Conditions SegmentConditions `json:"conditions"`
}

// PreviewSegmentResponse jumlah kontak yang sesuai kondisi.
type PreviewSegmentResponse struct {
	Count int64 `json:"count"`
}
