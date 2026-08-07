package v1

import (
	"net/http"

	"github.com/Amirhan0/mentoring-backend/internal/infrastructure/render"
	"github.com/rs/zerolog/log"
)

func (h *Handlers) Logout(w http.ResponseWriter, r *http.Request) {
	cookie, err := r.Cookie("refresh_token")
	if err != nil {
		render.Error(w, err, http.StatusUnauthorized, "refresh token cookie is missing")
		return
	}

	err = h.usecase.Logout(r.Context(), cookie.Value)
	if err != nil {
		log.Error().Err(err).Msg("usecase.Logout")
		render.Error(w, err, http.StatusInternalServerError, "please, try later")
		return
	}

	http.SetCookie(w, &http.Cookie{
		Name:     "refresh_token",
		Value:    cookie.Value,
		Path:     "/api/v1/auth",
		MaxAge:   -1, // обнуляем токен
		HttpOnly: true,
		Secure:   true, // В продакшене true, в dev - false
		SameSite: http.SameSiteLaxMode,
	})

	render.JSON(w, map[string]string{"message": "logged out"}, http.StatusOK)

}
