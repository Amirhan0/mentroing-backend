package middleware

import (
	"context"
	"strings"

	"github.com/go-chi/chi/v5"
)

func ExtractPath(ctx context.Context) string {
	chiCtx := chi.RouteContext(ctx)
	var path string

	if chiCtx != nil {
		path = strings.Join(chiCtx.RoutePatterns, "")
		path = strings.ReplaceAll(path, "/*/", "/")
	}

	return path
}
