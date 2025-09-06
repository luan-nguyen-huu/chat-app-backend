package middlewares

import (
	"context"
	"fmt"
	"net/http"
	"strings"

	"github.com/luan-nguyen-huu/chat-app-backend/internal/utils/jwt"
	response "github.com/luan-nguyen-huu/chat-app-backend/internal/utils/response"
)

type contextKey string

const AuthKey contextKey = "auth_claims"

func GetAuthMiddleware(tokenMaker *utils.JWTMaker) func(http.Handler) http.Handler {
	return func(next http.Handler) http.Handler {
		return http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
			claims, err := verifyClaimsFromAuthHeader(r, tokenMaker)
			if err != nil {
				response.ErrorResponse(w, http.StatusUnauthorized, "Unauthorized: "+err.Error())
				return
			}
			ctx := context.WithValue(r.Context(), AuthKey, claims)
			next.ServeHTTP(w, r.WithContext(ctx))
		})
	}
}

func verifyClaimsFromAuthHeader(r *http.Request, tokenMaker *utils.JWTMaker) (*utils.UserClaims, error) {

	authHeader := r.Header.Get("Authorization")
	if authHeader != "" {
		fields := strings.Fields(authHeader)
		if len(fields) == 2 && fields[0] == "Bearer" {
			token := fields[1]
			return tokenMaker.VerifyAccessToken(token)
		}
	}
	cookie, err := r.Cookie("access_token")
	if err != nil {
		return nil, fmt.Errorf("missing token: %w", err)
	}

	return tokenMaker.VerifyAccessToken(cookie.Value)
}

func GetUserClaims(ctx context.Context) (*utils.UserClaims, bool) {
	claims, ok := ctx.Value(AuthKey).(*utils.UserClaims)
	return claims, ok
}

func GetUserID(ctx context.Context) (string, bool) {
	claims, ok := GetUserClaims(ctx)
	if !ok {
		return "", false
	}
	return claims.UserID.String(), true
}
