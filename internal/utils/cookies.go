package utils

import (
	"net/http"
	"time"

	"github.com/luan-nguyen-huu/chat-app-backend/config"
)


func SetAuthCookies(w http.ResponseWriter, accessToken, refreshToken string) {
	http.SetCookie(w, &http.Cookie{
		Name:     "access_token",
		Value:    accessToken,
		Path:     "/",
		HttpOnly: true,
		Secure:   config.Cfg.Token.Secure,
		Expires:  time.Now().Add(config.Cfg.Token.AccessTTL),
		SameSite: http.SameSiteLaxMode,
	})

	http.SetCookie(w, &http.Cookie{
		Name:     "refresh_token",
		Value:    refreshToken,
		Path:     "/",
		HttpOnly: true,
		Secure:   config.Cfg.Token.Secure,
		Expires:  time.Now().Add(config.Cfg.Token.RefreshTTL),
		SameSite: http.SameSiteLaxMode,
	})
}
