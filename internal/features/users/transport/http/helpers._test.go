package users_transport_http

import (
	"context"
	"net/http"

	core_logger "github.com/compositemannn/GoMarket/internal/core/logger"
	"go.uber.org/zap"
)

func withTestLogger(r *http.Request) *http.Request {
	log := &core_logger.Logger{
		Logger: zap.NewNop(),
	}

	ctx := context.WithValue(r.Context(), "log", log)

	return r.WithContext(ctx)
}
