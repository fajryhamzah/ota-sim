package middlewares

import (
	"context"
	"net/http"

	"github.com/google/uuid"
)

type (
	traceIdKey struct{}
)

func Chain(h http.Handler, mws ...func(http.Handler) http.Handler) http.Handler {
	for i := len(mws) - 1; i >= 0; i-- {
		h = mws[i](h)
	}
	return h
}

func TracerMiddleware(next http.Handler) http.Handler {
	return http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		ctx := withTraceId(r.Context(), uuid.NewString())

		next.ServeHTTP(w, r.WithContext(ctx))
	})
}

func withTraceId(ctx context.Context, id string) context.Context {
	return context.WithValue(ctx, traceIdKey{}, id)
}

func GetTraceId(ctx context.Context) (string, bool) {
	id, ok := ctx.Value(traceIdKey{}).(string)
	return id, ok
}
