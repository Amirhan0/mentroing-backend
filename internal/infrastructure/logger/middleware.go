package logger

import (
	"context"
	"net/http"

	"github.com/Amirhan0/mentoring-backend/internal/infrastructure/http/router"
	"github.com/rs/zerolog"
	"github.com/rs/zerolog/log"
	"go.opentelemetry.io/otel/trace"
)

type contextErrKey struct{}

func MiddleWare(next http.Handler) http.Handler {
	fn := func(w http.ResponseWriter, r *http.Request) {
		var err error
		ctx := context.WithValue(r.Context(), contextErrKey{}, &err)

		ww := router.WriterWrapper(w)
		next.ServeHTTP(ww, r.WithContext(ctx))

		var event *zerolog.Event

		switch {
		case ww.Code() >= http.StatusInternalServerError:
			event = log.Error()
		case ww.Code() >= http.StatusBadRequest:
			event = log.Warn()
		default:
			event = log.Info()
		}

		if err != nil  {
			event = event.Err(err)
		}

		event.
			Int("code", ww.Code()).
			Str("method", r.Method).
			Str("path", router.ExtractPath(r.Context())).
			Str("trace_id", trace.SpanContextFromContext(r.Context()).TraceID().String()).
			Send()
	}

	return http.HandlerFunc(fn)
}
