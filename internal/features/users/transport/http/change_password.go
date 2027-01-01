package users_transport_http

import (
	"net/http"

	core_auth_jwt "github.com/compositemannn/GoMarket/internal/core/auth"
	core_errors "github.com/compositemannn/GoMarket/internal/core/errors"
	core_logger "github.com/compositemannn/GoMarket/internal/core/logger"
	core_http_request "github.com/compositemannn/GoMarket/internal/core/transport/http/request"
	core_http_response "github.com/compositemannn/GoMarket/internal/core/transport/http/response"
	users_service "github.com/compositemannn/GoMarket/internal/features/users/service"
)

type ChangePasswordRequest struct {
	OldPassword string `json:"old_password" validate:"required"`
	NewPassword string `json:"new_password" validate:"required,min=8"`
}

func (h *UsersHTTPHandler) ChangePassword(w http.ResponseWriter, r *http.Request) {
	ctx := r.Context()
	log := core_logger.FromContext(ctx)
	responseHandler := core_http_response.NewHTTPResponseHandler(log, w)

	var request ChangePasswordRequest

	if err := core_http_request.DecodeAndValidate(r, &request); err != nil { // декодируем запрос в структуру и валидируем
		responseHandler.ErrorResponse(err, "failed to decode and validate HTTP request")
		return
	}

	userID, ok := core_auth_jwt.UserIDFromContext(ctx)
	if !ok {
		responseHandler.ErrorResponse(
			core_errors.ErrUnauthorized,
			"Not found userID",
		)
		return
	}

	input := ChangePasswordInputFromDTO(request)

	err := h.usersService.ChangePassword(ctx, userID, input)

	if err != nil {
		responseHandler.ErrorResponse(err, "failed to change password")
		return
	}

	w.WriteHeader(http.StatusNoContent)
}

func ChangePasswordInputFromDTO(dto ChangePasswordRequest) users_service.ChangePasswordInput {
	return users_service.ChangePasswordInput{
		OldPassword: dto.OldPassword,
		NewPassword: dto.NewPassword,
	}
}
