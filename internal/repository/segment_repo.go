package repository

import (
	"context"
	"core-manager-api/internal/provider"
	"core-manager-api/model/entity"
	"encoding/json"
	"fmt"
	"strings"
	"time"

	"github.com/jackc/pgx/v5"
)

const segmentColumns = `segment_id, user_id, name, description, conditions, created_at, created_by, updated_at, deleted_at`

const (
	insertSegmentQuery = `
		INSERT INTO segments
			(segment_id, user_id, name, description, conditions, created_at, created_by)
		VALUES (@segment_id, @user_id, @name, @description, @conditions, @created_at, @created_by)`

	getSegmentQuery = `
		SELECT ` + segmentColumns + `
		FROM segments
		WHERE segment_id = @segment_id AND deleted_at IS NULL`

	listSegmentsByUserQuery = `
		SELECT ` + segmentColumns + `
		FROM segments
		WHERE deleted_at IS NULL AND user_id = @user_id
		ORDER BY created_at DESC`

	updateSegmentQuery = `
		UPDATE segments
		SET name = @name, description = @description, conditions = @conditions, updated_at = @updated_at
		WHERE segment_id = @segment_id AND deleted_at IS NULL`

	deleteSegmentQuery = `
		UPDATE segments
		SET deleted_at = @deleted_at, updated_at = @deleted_at
		WHERE segment_id = @segment_id AND deleted_at IS NULL`
)

// allowedFields memetakan nama field dari kondisi ke kolom tabel contacts.
var allowedFields = map[string]string{
	"name":         "name",
	"phone_number": "phone_number",
	"email":        "email",
}

// allowedOperators mendaftarkan operator yang valid untuk field teks.
var allowedOperators = map[string]bool{
	"eq":       true,
	"contains": true,
}

func scanSegment(row pgx.Row) (*entity.Segment, error) {
	var s entity.Segment
	var conditionsRaw []byte
	err := row.Scan(
		&s.SegmentID,
		&s.UserID,
		&s.Name,
		&s.Description,
		&conditionsRaw,
		&s.CreatedAt,
		&s.CreatedBy,
		&s.UpdatedAt,
		&s.DeletedAt,
	)
	if err != nil {
		return nil, err
	}
	if err := json.Unmarshal(conditionsRaw, &s.Conditions); err != nil {
		return nil, fmt.Errorf("failed to unmarshal conditions: %w", err)
	}
	return &s, nil
}

func (r *repo) CreateSegment(ctx context.Context, segment *entity.Segment) error {
	r.logger.Infofctx(provider.AppLog, ctx, "DB CreateSegment: segment_id=%s", segment.SegmentID)

	conditionsJSON, err := json.Marshal(segment.Conditions)
	if err != nil {
		return fmt.Errorf("failed to marshal conditions: %w", err)
	}

	args := pgx.NamedArgs{
		"segment_id":  segment.SegmentID,
		"user_id":     segment.UserID,
		"name":        segment.Name,
		"description": segment.Description,
		"conditions":  conditionsJSON,
		"created_at":  segment.CreatedAt,
		"created_by":  segment.CreatedBy,
	}

	if _, err := r.pool.Exec(ctx, insertSegmentQuery, args); err != nil {
		r.logger.Errorfctx(provider.AppLog, ctx, false, "DB CreateSegment error: %v", err)
		return fmt.Errorf("failed to insert segment: %w", err)
	}
	return nil
}

func (r *repo) GetSegment(ctx context.Context, id string) (*entity.Segment, error) {
	r.logger.Infofctx(provider.AppLog, ctx, "DB GetSegment: segment_id=%s", id)

	row := r.pool.QueryRow(ctx, getSegmentQuery, pgx.NamedArgs{"segment_id": id})
	segment, err := scanSegment(row)
	if err != nil {
		if err == pgx.ErrNoRows {
			return nil, ErrSegmentNotFound
		}
		r.logger.Errorfctx(provider.AppLog, ctx, false, "DB GetSegment error: %v", err)
		return nil, fmt.Errorf("failed to scan segment: %w", err)
	}
	return segment, nil
}

func (r *repo) ListSegments(ctx context.Context, userID string) ([]entity.Segment, error) {
	r.logger.Infofctx(provider.AppLog, ctx, "DB ListSegments: user_id=%s", userID)

	rows, err := r.pool.Query(ctx, listSegmentsByUserQuery, pgx.NamedArgs{"user_id": userID})
	if err != nil {
		r.logger.Errorfctx(provider.AppLog, ctx, false, "DB ListSegments error: %v", err)
		return nil, fmt.Errorf("failed to query segments: %w", err)
	}
	defer rows.Close()

	segments := make([]entity.Segment, 0)
	for rows.Next() {
		segment, err := scanSegment(rows)
		if err != nil {
			return nil, fmt.Errorf("failed to scan segment: %w", err)
		}
		segments = append(segments, *segment)
	}
	if err := rows.Err(); err != nil {
		return nil, fmt.Errorf("failed to iterate segments: %w", err)
	}
	return segments, nil
}

func (r *repo) UpdateSegment(ctx context.Context, segment *entity.Segment) error {
	r.logger.Infofctx(provider.AppLog, ctx, "DB UpdateSegment: segment_id=%s", segment.SegmentID)

	conditionsJSON, err := json.Marshal(segment.Conditions)
	if err != nil {
		return fmt.Errorf("failed to marshal conditions: %w", err)
	}

	args := pgx.NamedArgs{
		"segment_id":  segment.SegmentID,
		"name":        segment.Name,
		"description": segment.Description,
		"conditions":  conditionsJSON,
		"updated_at":  segment.UpdatedAt,
	}

	result, err := r.pool.Exec(ctx, updateSegmentQuery, args)
	if err != nil {
		r.logger.Errorfctx(provider.AppLog, ctx, false, "DB UpdateSegment error: %v", err)
		return fmt.Errorf("failed to update segment: %w", err)
	}
	if result.RowsAffected() == 0 {
		return ErrSegmentNotFound
	}
	return nil
}

func (r *repo) DeleteSegment(ctx context.Context, id string) error {
	r.logger.Infofctx(provider.AppLog, ctx, "DB DeleteSegment: segment_id=%s", id)

	result, err := r.pool.Exec(ctx, deleteSegmentQuery, pgx.NamedArgs{
		"segment_id": id,
		"deleted_at": time.Now().UTC(),
	})
	if err != nil {
		r.logger.Errorfctx(provider.AppLog, ctx, false, "DB DeleteSegment error: %v", err)
		return fmt.Errorf("failed to delete segment: %w", err)
	}
	if result.RowsAffected() == 0 {
		return ErrSegmentNotFound
	}
	return nil
}

// CountSegmentMembers menghitung kontak yang sesuai dengan kondisi segmen.
// Menggunakan query parameterized dengan whitelist field & operator untuk mencegah SQL injection.
func (r *repo) CountSegmentMembers(ctx context.Context, userID string, conditions entity.SegmentConditions) (int64, error) {
	r.logger.Infofctx(provider.AppLog, ctx, "DB CountSegmentMembers: user_id=%s", userID)

	// Kumpulkan argumen positional; $1 adalah user_id.
	args := []any{userID}
	var ruleClauses []string

	for _, rule := range conditions.Rules {
		if rule.Field == "tag" {
			// field tag hanya mendukung operator "has"
			if rule.Operator != "has" {
				return 0, fmt.Errorf("operator %q tidak valid untuk field tag (hanya \"has\" yang didukung)", rule.Operator)
			}
			args = append(args, rule.Value)
			idx := len(args)
			ruleClauses = append(ruleClauses,
				fmt.Sprintf("EXISTS (SELECT 1 FROM contact_tags ct WHERE ct.contact_id = c.contact_id AND ct.tag_id = $%d)", idx))
			continue
		}

		col, ok := allowedFields[rule.Field]
		if !ok {
			return 0, fmt.Errorf("field %q tidak dikenali", rule.Field)
		}
		if !allowedOperators[rule.Operator] {
			return 0, fmt.Errorf("operator %q tidak valid untuk field %q", rule.Operator, rule.Field)
		}

		args = append(args, rule.Value)
		idx := len(args)
		switch rule.Operator {
		case "eq":
			ruleClauses = append(ruleClauses, fmt.Sprintf("c.%s = $%d", col, idx))
		case "contains":
			// Nilai sudah disimpan di args; ILIKE digabungkan di query agar nilai tidak perlu dimodifikasi.
			// Ganti args terakhir dengan nilai yang sudah dibungkus wildcard.
			args[idx-1] = "%" + rule.Value + "%"
			ruleClauses = append(ruleClauses, fmt.Sprintf("c.%s ILIKE $%d", col, idx))
		}
	}

	// Bangun klausa WHERE untuk rules; bila kosong berarti cocok dengan semua kontak.
	var rulesWhere string
	if len(ruleClauses) > 0 {
		joiner := " AND "
		if strings.EqualFold(conditions.Match, "any") {
			joiner = " OR "
		}
		rulesWhere = " AND (" + strings.Join(ruleClauses, joiner) + ")"
	}

	query := `SELECT COUNT(DISTINCT c.contact_id) FROM contacts c WHERE c.user_id = $1 AND c.deleted_at IS NULL` + rulesWhere

	var count int64
	if err := r.pool.QueryRow(ctx, query, args...).Scan(&count); err != nil {
		r.logger.Errorfctx(provider.AppLog, ctx, false, "DB CountSegmentMembers error: %v", err)
		return 0, fmt.Errorf("failed to count segment members: %w", err)
	}
	return count, nil
}
