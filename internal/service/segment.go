package service

import (
	"context"
	"core-manager-api/internal/provider"
	"core-manager-api/model/entity"
	"time"

	"github.com/google/uuid"
)

func (s *service) CreateSegment(ctx context.Context, req *entity.CreateSegmentRequest) (*entity.Segment, error) {
	if req.UserID == "" {
		return nil, ErrUserIDEmpty
	}
	if req.Name == "" {
		return nil, ErrSegmentNameEmpty
	}

	// Gunakan kondisi kosong (match=all, rules=[]) bila tidak disertakan.
	conditions := entity.SegmentConditions{Match: "all", Rules: []entity.SegmentRule{}}
	if req.Conditions != nil {
		conditions = *req.Conditions
	}

	// created_by defaults to "system".
	createdBy := defaultCreatedBy
	segment := &entity.Segment{
		SegmentID:   uuid.NewString(),
		UserID:      req.UserID,
		Name:        req.Name,
		Description: req.Description,
		Conditions:  conditions,
		CreatedAt:   time.Now().UTC(),
		CreatedBy:   &createdBy,
	}

	s.logger.Infofctx(provider.AppLog, ctx, "CreateSegment: segment_id=%s, user_id=%s", segment.SegmentID, segment.UserID)

	if err := s.repo.CreateSegment(ctx, segment); err != nil {
		return nil, mapRepoError(err, ErrSegmentNotFound)
	}

	// Hitung member_count setelah insert agar response langsung akurat.
	count, err := s.repo.CountSegmentMembers(ctx, segment.UserID, segment.Conditions)
	if err != nil {
		// Gagal menghitung member_count tidak bersifat fatal; log dan kembalikan 0.
		s.logger.Errorfctx(provider.AppLog, ctx, false, "CreateSegment member count error: %v", err)
	}
	segment.MemberCount = count

	return segment, nil
}

func (s *service) GetSegment(ctx context.Context, id string) (*entity.Segment, error) {
	segment, err := s.repo.GetSegment(ctx, id)
	if err != nil {
		return nil, mapRepoError(err, ErrSegmentNotFound)
	}

	count, err := s.repo.CountSegmentMembers(ctx, segment.UserID, segment.Conditions)
	if err != nil {
		s.logger.Errorfctx(provider.AppLog, ctx, false, "GetSegment member count error: %v", err)
	}
	segment.MemberCount = count

	return segment, nil
}

func (s *service) ListSegments(ctx context.Context, userID string) ([]entity.Segment, error) {
	segments, err := s.repo.ListSegments(ctx, userID)
	if err != nil {
		return nil, mapRepoError(err, ErrSegmentNotFound)
	}

	// Hitung member_count untuk setiap segmen.
	for i := range segments {
		count, err := s.repo.CountSegmentMembers(ctx, segments[i].UserID, segments[i].Conditions)
		if err != nil {
			s.logger.Errorfctx(provider.AppLog, ctx, false, "ListSegments member count error (segment_id=%s): %v", segments[i].SegmentID, err)
			continue
		}
		segments[i].MemberCount = count
	}

	return segments, nil
}

func (s *service) UpdateSegment(ctx context.Context, id string, req *entity.UpdateSegmentRequest) (*entity.Segment, error) {
	segment, err := s.repo.GetSegment(ctx, id)
	if err != nil {
		return nil, mapRepoError(err, ErrSegmentNotFound)
	}

	if req.Name != nil {
		segment.Name = *req.Name
	}
	if req.Description != nil {
		segment.Description = req.Description
	}
	if req.Conditions != nil {
		segment.Conditions = *req.Conditions
	}
	now := time.Now().UTC()
	segment.UpdatedAt = &now

	s.logger.Infofctx(provider.AppLog, ctx, "UpdateSegment: segment_id=%s", id)

	if err := s.repo.UpdateSegment(ctx, segment); err != nil {
		return nil, mapRepoError(err, ErrSegmentNotFound)
	}

	count, err := s.repo.CountSegmentMembers(ctx, segment.UserID, segment.Conditions)
	if err != nil {
		s.logger.Errorfctx(provider.AppLog, ctx, false, "UpdateSegment member count error: %v", err)
	}
	segment.MemberCount = count

	return segment, nil
}

func (s *service) DeleteSegment(ctx context.Context, id string) error {
	s.logger.Infofctx(provider.AppLog, ctx, "DeleteSegment: segment_id=%s", id)
	if err := s.repo.DeleteSegment(ctx, id); err != nil {
		return mapRepoError(err, ErrSegmentNotFound)
	}
	return nil
}

func (s *service) PreviewSegment(ctx context.Context, req *entity.PreviewSegmentRequest) (*entity.PreviewSegmentResponse, error) {
	if req.UserID == "" {
		return nil, ErrUserIDEmpty
	}

	s.logger.Infofctx(provider.AppLog, ctx, "PreviewSegment: user_id=%s", req.UserID)

	count, err := s.repo.CountSegmentMembers(ctx, req.UserID, req.Conditions)
	if err != nil {
		// CountSegmentMembers dapat mengembalikan ValidationError dari pengecekan field/operator.
		return nil, &ServiceError{Type: OtherError, Message: err.Error()}
	}
	return &entity.PreviewSegmentResponse{Count: count}, nil
}
