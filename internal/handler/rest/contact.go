package rest

import (
	"core-manager-api/model/entity"
	"net/http"

	"github.com/gin-gonic/gin"
)

func (rs *Rest) CreateContact(c *gin.Context) {
	var req entity.CreateContactRequest
	if err := rs.bindAndValidate(c, &req); err != nil {
		return
	}

	contact, err := rs.service.CreateContact(c.Request.Context(), &req)
	if err != nil {
		rs.handleServiceError(c, err)
		return
	}
	rs.successResponse(c, http.StatusCreated, "Contact created successfully", contact)
}

func (rs *Rest) ListContacts(c *gin.Context) {
	accountID := c.Query("account_id")

	contacts, err := rs.service.ListContacts(c.Request.Context(), accountID)
	if err != nil {
		rs.handleServiceError(c, err)
		return
	}
	rs.successResponse(c, http.StatusOK, "Contacts retrieved successfully", contacts)
}

func (rs *Rest) GetContact(c *gin.Context) {
	id := c.Param("id")

	contact, err := rs.service.GetContact(c.Request.Context(), id)
	if err != nil {
		rs.handleServiceError(c, err)
		return
	}
	rs.successResponse(c, http.StatusOK, "Contact retrieved successfully", contact)
}

func (rs *Rest) UpdateContact(c *gin.Context) {
	id := c.Param("id")

	var req entity.UpdateContactRequest
	if err := rs.bindAndValidate(c, &req); err != nil {
		return
	}

	contact, err := rs.service.UpdateContact(c.Request.Context(), id, &req)
	if err != nil {
		rs.handleServiceError(c, err)
		return
	}
	rs.successResponse(c, http.StatusOK, "Contact updated successfully", contact)
}

func (rs *Rest) DeleteContact(c *gin.Context) {
	id := c.Param("id")

	if err := rs.service.DeleteContact(c.Request.Context(), id); err != nil {
		rs.handleServiceError(c, err)
		return
	}
	rs.successResponse(c, http.StatusOK, "Contact deleted successfully", nil)
}
