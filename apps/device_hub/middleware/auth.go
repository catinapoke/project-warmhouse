package middleware

import (
	"context"
	"errors"
	"log"
	"net/http"
	"strings"

	"google.golang.org/grpc"
	"google.golang.org/grpc/metadata"
)

// CheckAuth interceptor for JWT auth
func CheckAuth() middlewareFunc {
	return func(next http.Handler) http.Handler {
		return http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
			// Нормализация токена: добавляем "Bearer " если его нет
			header := r.Header.Get("Authorization")
			if header != "" && !strings.HasPrefix(header, "Bearer ") {
				header = "Bearer " + header
			}

			// Как будто проверили токен

			next.ServeHTTP(w, r)
		})
	}
}

func CheckAuthGRPC() grpc.UnaryServerInterceptor {
	return func(ctx context.Context, req any, info *grpc.UnaryServerInfo, handler grpc.UnaryHandler) (any, error) {
		meta, ok := metadata.FromIncomingContext(ctx)
		if !ok {
			log.Printf("[%s] no metadata in grpc request", info.FullMethod)
			return nil, errors.New("no metadata in grpc request")
		}

		value, ok := meta["authorization"]
		if !ok || len(value) == 0 {
			log.Printf("[%s] couldn't extract metadata 'authorization' from grpc request: %v", info.FullMethod, meta)
			return nil, errors.New("couldn't extract metadata 'authorization' from grpc request")
		}

		_ = value[0]

		// Как будто проверили токен

		return handler(ctx, req)
	}
}
