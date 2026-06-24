package middleware

import (
	"context"
	"net/http"

	"github.com/DemoLiang/mclaw/internal/config"
	"github.com/DemoLiang/mclaw/pkg/errors"
	"github.com/DemoLiang/mclaw/pkg/jwtutil"
	"github.com/zeromicro/go-zero/rest/httpx"
)

func JWTAuth(secret string) func(next http.HandlerFunc) http.HandlerFunc {
	return func(next http.HandlerFunc) http.HandlerFunc {
		return func(w http.ResponseWriter, r *http.Request) {
			token := r.Header.Get("Authorization")
			if len(token) > 7 && token[:7] == "Bearer " {
				token = token[7:]
			}
			claims, err := jwtutil.Parse(secret, token)
			if err != nil {
				httpx.Error(w, errors.New("err.auth.unauthorized", "unauthorized"))
				return
			}
			r = r.WithContext(context.WithValue(r.Context(), config.UserIDKey, claims.UserID))
			next(w, r)
		}
	}
}
