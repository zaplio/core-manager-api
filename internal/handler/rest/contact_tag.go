package rest

import (
	"core-manager-api/model/entity"
	"net/http"

	"github.com/gin-gonic/gin"
)

func (rs *Rest) ListContactTags(c *gin.Context) {
	contactID := c.Param("id")

	tags, err := rs.service.ListContactTags(c.Request.Context(), contactID)
	if err != nil {
		rs.handleServiceError(c, err)
		return
	}
	rs.successResponse(c, http.StatusOK, "Contact tags retrieved successfully", tags)
}

func (rs *Rest) AssignTagToContact(c *gin.Context) {
	contactID := c.Param("id")

	var req entity.AssignTagRequest
	if err := rs.bindAndValidate(c, &req); err != nil {
		return
	}

	if err := rs.service.AssignTagToContact(c.Request.Context(), contactID, &req); err != nil {
		rs.handleServiceError(c, err)
		return
	}
	rs.successResponse(c, http.StatusOK, "Tag assigned to contact successfully", nil)
}

func (rs *Rest) UnassignTagFromContact(c *gin.Context) {
	contactID := c.Param("id")
	tagID := c.Param("tagId")

	if err := rs.service.UnassignTagFromContact(c.Request.Context(), contactID, tagID); err != nil {
		rs.handleServiceError(c, err)
		return
	}
	rs.successResponse(c, http.StatusOK, "Tag unassigned from contact successfully", nil)
}
