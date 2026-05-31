package service

import (
	"context"
	"core-manager-api/internal/provider"
	"core-manager-api/model/entity"
	"time"

	"github.com/google/uuid"
)

func (s *service) CreateTag(ctx context.Context, req *entity.CreateTagRequest) (*entity.Tag, error) {
	if req.UserID == "" {
		return nil, ErrUserIDEmpty
	}
	if req.Name == "" {
		return nil, ErrTagNameEmpty
	}

	// created_by defaults to "system" when not provided.
	createdBy := defaultCreatedBy
	tag := &entity.Tag{
		TagID:     uuid.NewString(),
		UserID:    req.UserID,
		Name:      req.Name,
		Color:     req.Color,
		CreatedAt: time.Now().UTC(),
		CreatedBy: &createdBy,
	}

	s.logger.Infofctx(provider.AppLog, ctx, "CreateTag: tag_id=%s, user_id=%s", tag.TagID, tag.UserID)

	if err := s.repo.CreateTag(ctx, tag); err != nil {
		return nil, mapRepoError(err, ErrTagNotFound)
	}
	return tag, nil
}

func (s *service) GetTag(ctx context.Context, id string) (*entity.Tag, error) {
	tag, err := s.repo.GetTag(ctx, id)
	if err != nil {
		return nil, mapRepoError(err, ErrTagNotFound)
	}
	return tag, nil
}

func (s *service) ListTags(ctx context.Context, userID string) ([]entity.Tag, error) {
	tags, err := s.repo.ListTags(ctx, userID)
	if err != nil {
		return nil, mapRepoError(err, ErrTagNotFound)
	}
	return tags, nil
}

func (s *service) UpdateTag(ctx context.Context, id string, req *entity.UpdateTagRequest) (*entity.Tag, error) {
	tag, err := s.repo.GetTag(ctx, id)
	if err != nil {
		return nil, mapRepoError(err, ErrTagNotFound)
	}

	if req.Name != nil {
		tag.Name = *req.Name
	}
	if req.Color != nil {
		tag.Color = req.Color
	}
	now := time.Now().UTC()
	tag.UpdatedAt = &now

	s.logger.Infofctx(provider.AppLog, ctx, "UpdateTag: tag_id=%s", id)

	if err := s.repo.UpdateTag(ctx, tag); err != nil {
		return nil, mapRepoError(err, ErrTagNotFound)
	}
	return tag, nil
}

func (s *service) DeleteTag(ctx context.Context, id string) error {
	s.logger.Infofctx(provider.AppLog, ctx, "DeleteTag: tag_id=%s", id)
	if err := s.repo.DeleteTag(ctx, id); err != nil {
		return mapRepoError(err, ErrTagNotFound)
	}
	return nil
}

func (s *service) ListContactTags(ctx context.Context, contactID string) ([]entity.Tag, error) {
	tags, err := s.repo.ListContactTags(ctx, contactID)
	if err != nil {
		return nil, mapRepoError(err, ErrTagNotFound)
	}
	return tags, nil
}

func (s *service) AssignTagToContact(ctx context.Context, contactID string, req *entity.AssignTagRequest) error {
	if req.TagID == "" {
		return ErrTagIDEmpty
	}

	s.logger.Infofctx(provider.AppLog, ctx, "AssignTagToContact: contact_id=%s, tag_id=%s", contactID, req.TagID)

	if err := s.repo.AssignTagToContact(ctx, contactID, req.TagID); err != nil {
		return mapRepoError(err, ErrTagNotFound)
	}
	return nil
}

func (s *service) UnassignTagFromContact(ctx context.Context, contactID, tagID string) error {
	s.logger.Infofctx(provider.AppLog, ctx, "UnassignTagFromContact: contact_id=%s, tag_id=%s", contactID, tagID)
	if err := s.repo.UnassignTagFromContact(ctx, contactID, tagID); err != nil {
		return mapRepoError(err, ErrTagNotFound)
	}
	return nil
}
