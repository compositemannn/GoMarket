package users_transport_http

import (
	"net/http"
	"time"

	core_auth_jwt "github.com/compositemannn/GoMarket/internal/core/auth"
	core_domain "github.com/compositemannn/GoMarket/internal/core/domain"
	core_errors "github.com/compositemannn/GoMarket/internal/core/errors"
	core_logger "github.com/compositemannn/GoMarket/internal/core/logger"
	core_http_response "github.com/compositemannn/GoMarket/internal/core/transport/http/response"
)

type GetUserResponse struct {
	ID          int64     `json:"id"`
	Role        string    `json:"role"`
	Name        string    `json:"name"`
	Email       string    `json:"email"`
	PhoneNumber *string   `json:"phone"`
	Status      string    `json:"status"`
	CreatedAt   time.Time `json:"created_at"`
}

func (h *UsersHTTPHandler) GetUser(w http.ResponseWriter, r *http.Request) {
	ctx := r.Context()
	log := core_logger.FromContext(ctx)
	responseHandler := core_http_response.NewHTTPResponseHandler(log, w)

	userID, ok := core_auth_jwt.UserIDFromContext(ctx)
	if !ok {
		responseHandler.ErrorResponse(
			core_errors.ErrUnauthorized,
			"Not found userID",
		)
		return
	}

	userDomain, err := h.usersService.GetUser(ctx, userID)
	if err != nil {
		responseHandler.ErrorResponse(
			err,
			"Not found userID",
		)
		return
	}

	response := GetUserResponseFromDomain(userDomain)
	responseHandler.JSONResponse(response, http.StatusOK)
}

func GetUserResponseFromDomain(user core_domain.User) GetUserResponse {
	return GetUserResponse{
		ID:          user.ID,
		Role:        user.Role,
		Name:        user.Name,
		Email:       user.Email,
		PhoneNumber: user.PhoneNumber,
		Status:      user.Status,
		CreatedAt:   user.CreatedAt,
	}
}
