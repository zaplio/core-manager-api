package repository

import (
	"context"
	"core-manager-api/internal/provider"
	"core-manager-api/model/entity"
	"fmt"
	"time"

	"github.com/jackc/pgx/v5"
)

const tagColumns = `tag_id, user_id, name, color, created_at, created_by, updated_at, deleted_at`

const (
	insertTagQuery = `
		INSERT INTO tags
			(tag_id, user_id, name, color, created_at, created_by)
		VALUES (@tag_id, @user_id, @name, @color, @created_at, @created_by)`

	getTagQuery = `
		SELECT ` + tagColumns + `
		FROM tags
		WHERE tag_id = @tag_id AND deleted_at IS NULL`

	listTagsByUserQuery = `
		SELECT ` + tagColumns + `
		FROM tags
		WHERE deleted_at IS NULL AND user_id = @user_id
		ORDER BY created_at DESC`

	updateTagQuery = `
		UPDATE tags
		SET name = @name, color = @color, updated_at = @updated_at
		WHERE tag_id = @tag_id AND deleted_at IS NULL`

	deleteTagQuery = `
		UPDATE tags
		SET deleted_at = @deleted_at, updated_at = @deleted_at
		WHERE tag_id = @tag_id AND deleted_at IS NULL`

	listContactTagsQuery = `
		SELECT t.` + tagColumns + `
		FROM tags t
		INNER JOIN contact_tags ct ON ct.tag_id = t.tag_id
		WHERE ct.contact_id = @contact_id AND t.deleted_at IS NULL
		ORDER BY t.created_at DESC`

	assignTagToContactQuery = `
		INSERT INTO contact_tags (contact_id, tag_id, created_at)
		VALUES (@contact_id, @tag_id, @created_at)
		ON CONFLICT DO NOTHING`

	unassignTagFromContactQuery = `
		DELETE FROM contact_tags
		WHERE contact_id = @contact_id AND tag_id = @tag_id`
)

func scanTag(row pgx.Row) (*entity.Tag, error) {
	var t entity.Tag
	err := row.Scan(
		&t.TagID,
		&t.UserID,
		&t.Name,
		&t.Color,
		&t.CreatedAt,
		&t.CreatedBy,
		&t.UpdatedAt,
		&t.DeletedAt,
	)
	if err != nil {
		return nil, err
	}
	return &t, nil
}

func (r *repo) CreateTag(ctx context.Context, tag *entity.Tag) error {
	r.logger.Infofctx(provider.AppLog, ctx, "DB CreateTag: tag_id=%s", tag.TagID)

	args := pgx.NamedArgs{
		"tag_id":     tag.TagID,
		"user_id":    tag.UserID,
		"name":       tag.Name,
		"color":      tag.Color,
		"created_at": tag.CreatedAt,
		"created_by": tag.CreatedBy,
	}

	if _, err := r.pool.Exec(ctx, insertTagQuery, args); err != nil {
		r.logger.Errorfctx(provider.AppLog, ctx, false, "DB CreateTag error: %v", err)
		return fmt.Errorf("failed to insert tag: %w", err)
	}
	return nil
}

func (r *repo) GetTag(ctx context.Context, id string) (*entity.Tag, error) {
	r.logger.Infofctx(provider.AppLog, ctx, "DB GetTag: tag_id=%s", id)

	row := r.pool.QueryRow(ctx, getTagQuery, pgx.NamedArgs{"tag_id": id})
	tag, err := scanTag(row)
	if err != nil {
		if err == pgx.ErrNoRows {
			return nil, ErrTagNotFound
		}
		r.logger.Errorfctx(provider.AppLog, ctx, false, "DB GetTag error: %v", err)
		return nil, fmt.Errorf("failed to scan tag: %w", err)
	}
	return tag, nil
}

func (r *repo) ListTags(ctx context.Context, userID string) ([]entity.Tag, error) {
	r.logger.Infofctx(provider.AppLog, ctx, "DB ListTags: user_id=%s", userID)

	rows, err := r.pool.Query(ctx, listTagsByUserQuery, pgx.NamedArgs{"user_id": userID})
	if err != nil {
		r.logger.Errorfctx(provider.AppLog, ctx, false, "DB ListTags error: %v", err)
		return nil, fmt.Errorf("failed to query tags: %w", err)
	}
	defer rows.Close()

	tags := make([]entity.Tag, 0)
	for rows.Next() {
		tag, err := scanTag(rows)
		if err != nil {
			return nil, fmt.Errorf("failed to scan tag: %w", err)
		}
		tags = append(tags, *tag)
	}
	if err := rows.Err(); err != nil {
		return nil, fmt.Errorf("failed to iterate tags: %w", err)
	}
	return tags, nil
}

func (r *repo) UpdateTag(ctx context.Context, tag *entity.Tag) error {
	r.logger.Infofctx(provider.AppLog, ctx, "DB UpdateTag: tag_id=%s", tag.TagID)

	args := pgx.NamedArgs{
		"tag_id":     tag.TagID,
		"name":       tag.Name,
		"color":      tag.Color,
		"updated_at": tag.UpdatedAt,
	}

	result, err := r.pool.Exec(ctx, updateTagQuery, args)
	if err != nil {
		r.logger.Errorfctx(provider.AppLog, ctx, false, "DB UpdateTag error: %v", err)
		return fmt.Errorf("failed to update tag: %w", err)
	}
	if result.RowsAffected() == 0 {
		return ErrTagNotFound
	}
	return nil
}

func (r *repo) DeleteTag(ctx context.Context, id string) error {
	r.logger.Infofctx(provider.AppLog, ctx, "DB DeleteTag: tag_id=%s", id)

	result, err := r.pool.Exec(ctx, deleteTagQuery, pgx.NamedArgs{
		"tag_id":     id,
		"deleted_at": time.Now().UTC(),
	})
	if err != nil {
		r.logger.Errorfctx(provider.AppLog, ctx, false, "DB DeleteTag error: %v", err)
		return fmt.Errorf("failed to delete tag: %w", err)
	}
	if result.RowsAffected() == 0 {
		return ErrTagNotFound
	}
	return nil
}

func (r *repo) ListContactTags(ctx context.Context, contactID string) ([]entity.Tag, error) {
	r.logger.Infofctx(provider.AppLog, ctx, "DB ListContactTags: contact_id=%s", contactID)

	rows, err := r.pool.Query(ctx, listContactTagsQuery, pgx.NamedArgs{"contact_id": contactID})
	if err != nil {
		r.logger.Errorfctx(provider.AppLog, ctx, false, "DB ListContactTags error: %v", err)
		return nil, fmt.Errorf("failed to query contact tags: %w", err)
	}
	defer rows.Close()

	tags := make([]entity.Tag, 0)
	for rows.Next() {
		tag, err := scanTag(rows)
		if err != nil {
			return nil, fmt.Errorf("failed to scan tag: %w", err)
		}
		tags = append(tags, *tag)
	}
	if err := rows.Err(); err != nil {
		return nil, fmt.Errorf("failed to iterate contact tags: %w", err)
	}
	return tags, nil
}

func (r *repo) AssignTagToContact(ctx context.Context, contactID, tagID string) error {
	r.logger.Infofctx(provider.AppLog, ctx, "DB AssignTagToContact: contact_id=%s, tag_id=%s", contactID, tagID)

	args := pgx.NamedArgs{
		"contact_id": contactID,
		"tag_id":     tagID,
		"created_at": time.Now().UTC(),
	}

	if _, err := r.pool.Exec(ctx, assignTagToContactQuery, args); err != nil {
		r.logger.Errorfctx(provider.AppLog, ctx, false, "DB AssignTagToContact error: %v", err)
		return fmt.Errorf("failed to assign tag to contact: %w", err)
	}
	return nil
}

func (r *repo) UnassignTagFromContact(ctx context.Context, contactID, tagID string) error {
	r.logger.Infofctx(provider.AppLog, ctx, "DB UnassignTagFromContact: contact_id=%s, tag_id=%s", contactID, tagID)

	if _, err := r.pool.Exec(ctx, unassignTagFromContactQuery, pgx.NamedArgs{
		"contact_id": contactID,
		"tag_id":     tagID,
	}); err != nil {
		r.logger.Errorfctx(provider.AppLog, ctx, false, "DB UnassignTagFromContact error: %v", err)
		return fmt.Errorf("failed to unassign tag from contact: %w", err)
	}
	return nil
}
