package core_http_server

import (
	"net/http"

	core_http_middleware "github.com/compositemannn/GoMarket/internal/core/transport/http/middleware"
)

type Route struct { // хранит необходимую информацие о маршруте, чтобы зарегистрировать в mux
	Method      string
	Path        string
	Handler     http.HandlerFunc
	Middlewares []core_http_middleware.Middleware
}

func NewRoute(
	method, path string,
	handler http.HandlerFunc,
	middlewares ...core_http_middleware.Middleware,
) Route {
	return Route{
		Method:      method,
		Path:        path,
		Handler:     handler,
		Middlewares: middlewares,
	}
}
