package middleware

import "net/http"

type middlewareFunc func(http.Handler) http.Handler

func (mw middlewareFunc) Middleware(handler http.Handler) http.Handler {
	return mw(handler)
}

func Handler(mw ...middlewareFunc) http.Handler {
	var handler http.Handler

	for i := 0; i < len(mw); i++ {
		handler = mw[i].Middleware(handler)
	}

	return handler
}
