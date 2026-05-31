package rest

import (
	"core-manager-api/model/entity"
	"net/http"

	"github.com/gin-gonic/gin"
)

func (rs *Rest) CreateAccount(c *gin.Context) {
	var req entity.CreateAccountRequest
	if err := rs.bindAndValidate(c, &req); err != nil {
		return
	}

	account, err := rs.service.CreateAccount(c.Request.Context(), &req)
	if err != nil {
		rs.handleServiceError(c, err)
		return
	}
	rs.successResponse(c, http.StatusCreated, "Account created successfully", account)
}

func (rs *Rest) ListAccounts(c *gin.Context) {
	userID := c.Query("user_id")

	accounts, err := rs.service.ListAccounts(c.Request.Context(), userID)
	if err != nil {
		rs.handleServiceError(c, err)
		return
	}
	rs.successResponse(c, http.StatusOK, "Accounts retrieved successfully", accounts)
}

func (rs *Rest) GetAccount(c *gin.Context) {
	id := c.Param("id")

	account, err := rs.service.GetAccount(c.Request.Context(), id)
	if err != nil {
		rs.handleServiceError(c, err)
		return
	}
	rs.successResponse(c, http.StatusOK, "Account retrieved successfully", account)
}

func (rs *Rest) UpdateAccount(c *gin.Context) {
	id := c.Param("id")

	var req entity.UpdateAccountRequest
	if err := rs.bindAndValidate(c, &req); err != nil {
		return
	}

	account, err := rs.service.UpdateAccount(c.Request.Context(), id, &req)
	if err != nil {
		rs.handleServiceError(c, err)
		return
	}
	rs.successResponse(c, http.StatusOK, "Account updated successfully", account)
}

func (rs *Rest) DeleteAccount(c *gin.Context) {
	id := c.Param("id")

	if err := rs.service.DeleteAccount(c.Request.Context(), id); err != nil {
		rs.handleServiceError(c, err)
		return
	}
	rs.successResponse(c, http.StatusOK, "Account deleted successfully", nil)
}
