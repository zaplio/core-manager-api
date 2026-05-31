package rest

import (
	"core-manager-api/model/entity"
	"net/http"

	"github.com/gin-gonic/gin"
)

func (rs *Rest) CreateSegment(c *gin.Context) {
	var req entity.CreateSegmentRequest
	if err := rs.bindAndValidate(c, &req); err != nil {
		return
	}

	segment, err := rs.service.CreateSegment(c.Request.Context(), &req)
	if err != nil {
		rs.handleServiceError(c, err)
		return
	}
	rs.successResponse(c, http.StatusCreated, "Segment created successfully", segment)
}

func (rs *Rest) ListSegments(c *gin.Context) {
	userID := c.Query("user_id")

	segments, err := rs.service.ListSegments(c.Request.Context(), userID)
	if err != nil {
		rs.handleServiceError(c, err)
		return
	}
	rs.successResponse(c, http.StatusOK, "Segments retrieved successfully", segments)
}

func (rs *Rest) GetSegment(c *gin.Context) {
	id := c.Param("id")

	segment, err := rs.service.GetSegment(c.Request.Context(), id)
	if err != nil {
		rs.handleServiceError(c, err)
		return
	}
	rs.successResponse(c, http.StatusOK, "Segment retrieved successfully", segment)
}

func (rs *Rest) UpdateSegment(c *gin.Context) {
	id := c.Param("id")

	var req entity.UpdateSegmentRequest
	if err := rs.bindAndValidate(c, &req); err != nil {
		return
	}

	segment, err := rs.service.UpdateSegment(c.Request.Context(), id, &req)
	if err != nil {
		rs.handleServiceError(c, err)
		return
	}
	rs.successResponse(c, http.StatusOK, "Segment updated successfully", segment)
}

func (rs *Rest) DeleteSegment(c *gin.Context) {
	id := c.Param("id")

	if err := rs.service.DeleteSegment(c.Request.Context(), id); err != nil {
		rs.handleServiceError(c, err)
		return
	}
	rs.successResponse(c, http.StatusOK, "Segment deleted successfully", nil)
}

func (rs *Rest) PreviewSegment(c *gin.Context) {
	var req entity.PreviewSegmentRequest
	if err := rs.bindAndValidate(c, &req); err != nil {
		return
	}

	resp, err := rs.service.PreviewSegment(c.Request.Context(), &req)
	if err != nil {
		rs.handleServiceError(c, err)
		return
	}
	rs.successResponse(c, http.StatusOK, "Segment preview retrieved successfully", resp)
}
