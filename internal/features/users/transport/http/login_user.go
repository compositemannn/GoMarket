package users_transport_http

import (
	"net/http"

	core_logger "github.com/compositemannn/GoMarket/internal/core/logger"
	core_http_request "github.com/compositemannn/GoMarket/internal/core/transport/http/request"
	core_http_response "github.com/compositemannn/GoMarket/internal/core/transport/http/response"
	users_service "github.com/compositemannn/GoMarket/internal/features/users/service"
)

type LoginUserRequest struct {
	Login    string `json:"login" validate:"required"`
	Password string `json:"password" validate:"required"`
}

type LoginUserResponse struct {
	AccessToken string `json:"access_token"`
	TokenType   string `json:"token_type"`
}

func (h *UsersHTTPHandler) LoginUser(w http.ResponseWriter, r *http.Request) {
	ctx := r.Context()
	log := core_logger.FromContext(ctx)
	responseHandler := core_http_response.NewHTTPResponseHandler(log, w)

	var request LoginUserRequest
	if err := core_http_request.DecodeAndValidate(r, &request); err != nil {
		responseHandler.ErrorResponse(err, "failed to decode and validate HTTP request")
		return
	}

	userInput := inputFromLoginDTO(request)

	accessToken, err := h.usersService.LoginUser(ctx, userInput)
	if err != nil {
		responseHandler.ErrorResponse(err, "failed to login user")
		return
	}

	response := LoginUserResponseFromAccessToken(accessToken)
	responseHandler.JSONResponse(response, http.StatusOK)
}

func inputFromLoginDTO(dto LoginUserRequest) users_service.LoginUserInput {
	return users_service.LoginUserInput{
		Login:    dto.Login,
		Password: dto.Password,
	}
}

func LoginUserResponseFromAccessToken(accessToken string) LoginUserResponse {
	return LoginUserResponse{
		AccessToken: accessToken,
		TokenType:   "Bearer",
	}
}
