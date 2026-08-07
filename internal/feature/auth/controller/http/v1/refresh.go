package v1

import (
	"net/http"

	"github.com/Amirhan0/mentoring-backend/internal/feature/auth/dto"
	"github.com/Amirhan0/mentoring-backend/internal/infrastructure/render"
)

func (h *Handlers) Refresh(w http.ResponseWriter, r *http.Request) {
	cookie, err := r.Cookie("refresh_token")
	if err != nil {
		render.Error(w, err, http.StatusUnauthorized, "refresh token cookie is missing")
		return
	}

	input := dto.RefreshInput{
		RefreshToken: cookie.Value,
		UserAgent:    r.UserAgent(),
		UserIP:       r.RemoteAddr,
	}

	output, refreshToken, err := h.usecase.Refresh(r.Context(), input)
	if err != nil {
		render.Error(w, err, http.StatusUnauthorized, "error")
		return
	}

	http.SetCookie(w, &http.Cookie{
		Name:     "refresh_token",
		Value:    refreshToken,
		Path:     "/api/v1/auth",
		MaxAge:   60 * 60 * 24 * 30, // 30 дней
		HttpOnly: true,
		Secure:   true, // В продакшене true, в dev - false
		SameSite: http.SameSiteLaxMode,
	})

	render.JSON(w, output, http.StatusOK)

}
