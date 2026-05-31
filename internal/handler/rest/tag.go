package rest

import (
	"core-manager-api/model/entity"
	"net/http"

	"github.com/gin-gonic/gin"
)

func (rs *Rest) CreateTag(c *gin.Context) {
	var req entity.CreateTagRequest
	if err := rs.bindAndValidate(c, &req); err != nil {
		return
	}

	tag, err := rs.service.CreateTag(c.Request.Context(), &req)
	if err != nil {
		rs.handleServiceError(c, err)
		return
	}
	rs.successResponse(c, http.StatusCreated, "Tag created successfully", tag)
}

func (rs *Rest) ListTags(c *gin.Context) {
	userID := c.Query("user_id")

	tags, err := rs.service.ListTags(c.Request.Context(), userID)
	if err != nil {
		rs.handleServiceError(c, err)
		return
	}
	rs.successResponse(c, http.StatusOK, "Tags retrieved successfully", tags)
}

func (rs *Rest) GetTag(c *gin.Context) {
	id := c.Param("id")

	tag, err := rs.service.GetTag(c.Request.Context(), id)
	if err != nil {
		rs.handleServiceError(c, err)
		return
	}
	rs.successResponse(c, http.StatusOK, "Tag retrieved successfully", tag)
}

func (rs *Rest) UpdateTag(c *gin.Context) {
	id := c.Param("id")

	var req entity.UpdateTagRequest
	if err := rs.bindAndValidate(c, &req); err != nil {
		return
	}

	tag, err := rs.service.UpdateTag(c.Request.Context(), id, &req)
	if err != nil {
		rs.handleServiceError(c, err)
		return
	}
	rs.successResponse(c, http.StatusOK, "Tag updated successfully", tag)
}

func (rs *Rest) DeleteTag(c *gin.Context) {
	id := c.Param("id")

	if err := rs.service.DeleteTag(c.Request.Context(), id); err != nil {
		rs.handleServiceError(c, err)
		return
	}
	rs.successResponse(c, http.StatusOK, "Tag deleted successfully", nil)
}
