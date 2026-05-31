package rest

import (
	"core-manager-api/internal/service"
	"core-manager-api/model"
	"core-manager-api/model/constant"
	"net/http"
)

// mapError menerjemahkan error service ke HTTP status + envelope error.
func mapError(err error) (int, model.ApiResponse) {
	var code string
	var status int

	if serr, ok := err.(*service.ServiceError); ok {
		switch serr.Type {
		case service.ValidationError:
			code = constant.ValidationError
			status = http.StatusBadRequest
		case service.NotFoundError:
			code = constant.NotFoundError
			status = http.StatusNotFound
		default:
			code = constant.InternalError
			status = http.StatusInternalServerError
		}
	} else {
		code = constant.InternalError
		status = http.StatusInternalServerError
	}

	return status, model.ApiResponse{
		Status: false,
		Error: &model.Error{
			Code:    code,
			Message: err.Error(),
		},
	}
}
