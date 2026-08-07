package v1

import (
	"encoding/json"
	"net/http"
	"strings"

	"github.com/Amirhan0/mentoring-backend/internal/feature/auth/dto"
	"github.com/Amirhan0/mentoring-backend/internal/infrastructure/render"
)

func (h *Handlers) Login(w http.ResponseWriter, r *http.Request) {
	var input dto.LoginInput

	err := json.NewDecoder(r.Body).Decode(&input)
	if err != nil {
		render.Error(w, err, http.StatusBadRequest, "json decode error")
		return
	}

	input.UserAgent = r.UserAgent()
	input.UserIP = r.RemoteAddr
	if xff := r.Header.Get("X-forwarded-for"); xff != "" {
		input.UserIP = strings.TrimSpace(strings.Split(xff, ",")[0])
	}

	input.Sanitize()
	err = input.Validate()
	if err != nil {
		render.Error(w, err, http.StatusBadRequest, "invalid request body")
		return
	}

	output, refreshToken, err := h.usecase.Login(r.Context(), input)
	if err != nil {
		render.Error(w, err, http.StatusUnauthorized, "invalid email or password")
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
