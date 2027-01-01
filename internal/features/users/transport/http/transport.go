package users_transport_http

import (
	"context"
	"net/http"

	core_domain "github.com/compositemannn/GoMarket/internal/core/domain"
	core_http_middleware "github.com/compositemannn/GoMarket/internal/core/transport/http/middleware"
	core_http_server "github.com/compositemannn/GoMarket/internal/core/transport/http/server"
	users_service "github.com/compositemannn/GoMarket/internal/features/users/service"
)

type UsersHTTPHandler struct {
	usersService   UsersService
	authMiddleware core_http_middleware.Middleware
}

type UsersService interface {
	CreateUser(
		ctx context.Context,
		input users_service.CreateUserInput,
	) (core_domain.User, error)

	LoginUser(
		ctx context.Context,
		input users_service.LoginUserInput,
	) (string, error)

	GetUser(
		ctx context.Context,
		userID int64,
	) (core_domain.User, error)

	ChangePassword(
		ctx context.Context,
		userID int64,
		input users_service.ChangePasswordInput,
	) error

	PatchUser(
		ctx context.Context,
		userID int64,
		input users_service.PatchUserInput,
	) (core_domain.User, error)

	DeleteUser(
		ctx context.Context,
		userID int64,
		input users_service.DeleteUserInput,
	) error
}

func NewUsersHTTPHandler(
	usersService UsersService,
	authMiddleware core_http_middleware.Middleware,
) *UsersHTTPHandler {
	return &UsersHTTPHandler{
		usersService:   usersService,
		authMiddleware: authMiddleware,
	}
}

func (h *UsersHTTPHandler) Routes() []core_http_server.Route {
	return []core_http_server.Route{
		{
			Method:  http.MethodPost,
			Path:    "/auth/register",
			Handler: h.CreateUser,
		},
		{
			Method:  http.MethodPost,
			Path:    "/auth/login",
			Handler: h.LoginUser,
		},
		{
			Method:  http.MethodGet,
			Path:    "/users/me",
			Handler: h.GetUser,
			Middlewares: []core_http_middleware.Middleware{
				h.authMiddleware},
		},
		{
			Method:  http.MethodPatch,
			Path:    "/users/me/password",
			Handler: h.ChangePassword,
			Middlewares: []core_http_middleware.Middleware{
				h.authMiddleware},
		},
		{
			Method:  http.MethodPatch,
			Path:    "/users/me",
			Handler: h.PatchUser,
			Middlewares: []core_http_middleware.Middleware{
				h.authMiddleware,
			},
		},
		{
			Method:  http.MethodDelete,
			Path:    "/users/me",
			Handler: h.DeleteUser,
			Middlewares: []core_http_middleware.Middleware{
				h.authMiddleware,
			},
		},
	}
}
