package users_transport_http

import (
	"net/http"
	"time"

	core_auth_jwt "github.com/compositemannn/GoMarket/internal/core/auth"
	core_domain "github.com/compositemannn/GoMarket/internal/core/domain"
	core_errors "github.com/compositemannn/GoMarket/internal/core/errors"
	core_logger "github.com/compositemannn/GoMarket/internal/core/logger"
	core_http_request "github.com/compositemannn/GoMarket/internal/core/transport/http/request"
	core_http_response "github.com/compositemannn/GoMarket/internal/core/transport/http/response"
	users_service "github.com/compositemannn/GoMarket/internal/features/users/service"
)

type PatchUserRequest struct {
	Email       core_http_request.Nullable[string] `json:"email"`
	Password    string                             `json:"password" validate:"required"`
	PhoneNumber core_http_request.Nullable[string] `json:"phone"`
	Name        core_http_request.Nullable[string] `json:"name"`
}

type PatchUserResponse struct {
	ID          int64     `json:"id"`
	Role        string    `json:"role"`
	Name        string    `json:"name"`
	Email       string    `json:"email"`
	PhoneNumber *string   `json:"phone"`
	Status      string    `json:"status"`
	CreatedAt   time.Time `json:"created_at"`
}

func (h *UsersHTTPHandler) PatchUser(w http.ResponseWriter, r *http.Request) {
	ctx := r.Context()
	log := core_logger.FromContext(ctx)
	responseHandler := core_http_response.NewHTTPResponseHandler(log, w)

	var request PatchUserRequest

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

	input := PatchUserInputFromDTO(request)

	userDomain, err := h.usersService.PatchUser(ctx, userID, input)
	if err != nil {
		responseHandler.ErrorResponse(err, "failed to patch user")
		return
	}

	response := PatchUserResponseFromDomain(userDomain)
	responseHandler.JSONResponse(response, http.StatusOK)
}

func PatchUserInputFromDTO(dto PatchUserRequest) users_service.PatchUserInput {
	return users_service.PatchUserInput{
		Password:         dto.Password,
		Email:            dto.Email.Value,
		EmailIsSet:       dto.Email.IsSet,
		Name:             dto.Name.Value,
		NameIsSet:        dto.Name.IsSet,
		PhoneNumber:      dto.PhoneNumber.Value,
		PhoneNumberIsSet: dto.PhoneNumber.IsSet,
	}
}

func PatchUserResponseFromDomain(user core_domain.User) PatchUserResponse {
	return PatchUserResponse{
		ID:          user.ID,
		Role:        user.Role,
		Name:        user.Name,
		Email:       user.Email,
		PhoneNumber: user.PhoneNumber,
		Status:      user.Status,
		CreatedAt:   user.CreatedAt,
	}
}
