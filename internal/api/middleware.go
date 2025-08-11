package api

import (
	"context"
	"net/http"
	"strings"

	"github.com/mhndakbar/cms-discovery/internal/domain"
)

type ctxKey int

const userCtxKey ctxKey = 1

type UserCtx struct {
	ID   int64
	Role domain.UserRole
}

func withUser(ctx context.Context, u UserCtx) context.Context {
	return context.WithValue(ctx, userCtxKey, u)
}

func UserFromContext(ctx context.Context) (UserCtx, bool) {
	v := ctx.Value(userCtxKey)
	if v == nil {
		return UserCtx{}, false
	}
	u, ok := v.(UserCtx)
	return u, ok
}

type AuthMiddleware struct {
	tokens domain.TokenService
}

func NewAuthMiddleware(tokens domain.TokenService) *AuthMiddleware {
	return &AuthMiddleware{tokens: tokens}
}

// Require checks Authorization: Bearer <token>, parses it via TokenService.ParseToken,
// and injects {userID, role} into the request context.
func (mw *AuthMiddleware) Require(next http.Handler) http.Handler {
	return http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		token := r.Header.Get("Authorization")
		if token == "" {
			http.Error(w, "missing Authorization header", http.StatusUnauthorized)
			return
		}

		extractedToken := strings.SplitN(token, " ", 2)
		if len(extractedToken) != 2 || strings.ToLower(extractedToken[0]) != "bearer" {
			http.Error(w, "invalid Authorization header", http.StatusUnauthorized)
			return
		}

		userID, role, err := mw.tokens.ParseToken(extractedToken[1])
		if err != nil {
			http.Error(w, "invalid or expired token", http.StatusUnauthorized)
			return
		}

		ctx := withUser(r.Context(), UserCtx{ID: userID, Role: role})
		next.ServeHTTP(w, r.WithContext(ctx))
	})
}
