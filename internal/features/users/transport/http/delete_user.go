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

type DeleteUserRequest struct {
	Password string `json:"password" validate:"required"`
}

func (h *UsersHTTPHandler) DeleteUser(w http.ResponseWriter, r *http.Request) {
	ctx := r.Context()
	log := core_logger.FromContext(ctx)
	responseHandler := core_http_response.NewHTTPResponseHandler(log, w)

	var request DeleteUserRequest

	if err := core_http_request.DecodeAndValidate(r, &request); err != nil {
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

	input := DeleteUserInputFromDTO(request)

	err := h.usersService.DeleteUser(
		ctx,
		userID,
		input,
	)
	if err != nil {
		responseHandler.ErrorResponse(err, "failed to delete user")
		return
	}

	w.WriteHeader(http.StatusNoContent)
}

func DeleteUserInputFromDTO(dto DeleteUserRequest) users_service.DeleteUserInput {
	return users_service.DeleteUserInput{
		Password: dto.Password,
	}
}
