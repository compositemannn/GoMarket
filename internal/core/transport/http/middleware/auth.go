package core_http_middleware

import (
	"net/http"
	"strings"

	core_auth_jwt "github.com/compositemannn/GoMarket/internal/core/auth"
	core_errors "github.com/compositemannn/GoMarket/internal/core/errors"
	core_logger "github.com/compositemannn/GoMarket/internal/core/logger"
	core_http_response "github.com/compositemannn/GoMarket/internal/core/transport/http/response"
)

func JWTMiddleware(validator TokenValidator) Middleware {
	return func(next http.Handler) http.Handler {
		return http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
			authHeader := r.Header.Get("Authorization")
			scheme, token, found := strings.Cut(authHeader, " ")
			log := core_logger.FromContext(r.Context())
			responseHandler := core_http_response.NewHTTPResponseHandler(log, w)
			if !found || !strings.EqualFold(scheme, "Bearer") || token == "" {
				responseHandler.ErrorResponse(
					core_errors.ErrUnauthorized,
					"invalid authorization header",
				)
				return
			}

			userID, err := validator.ValidateAccessToken(token)
			if err != nil {
				responseHandler.ErrorResponse(
					core_errors.ErrUnauthorized,
					"invalid access token",
				)
				return
			}

			ctx := core_auth_jwt.WithUserID(r.Context(), userID)

			next.ServeHTTP(w, r.WithContext(ctx))
		})
	}
}
