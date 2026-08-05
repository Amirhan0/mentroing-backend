package middleware

import (
	"net/http"

	"github.com/rs/zerolog/log"
)

func LoggerMiddleware(next http.Handler) http.Handler {
	fn := func(w http.ResponseWriter, r *http.Request) {
		ww := WriterWrapper(w)
		next.ServeHTTP(ww, r.WithContext(r.Context()))

		log.Info().
			Str("proto", "http").
			Int("code", ww.Code()).
			Str("method", r.Method).
			Str("path", ExtractPath(r.Context())).
			Send()
	}

	return http.HandlerFunc(fn)
}
