package v1

import (
	"net/http"

	"github.com/Amirhan0/mentoring-backend/internal/infrastructure/http/middleware"
	"github.com/Amirhan0/mentoring-backend/internal/infrastructure/render"
	"github.com/google/uuid"
)

func (h *Handlers) Profile(w http.ResponseWriter, r *http.Request) {
	userIDStr, ok := middleware.UserIDFromContext(r.Context())
	if !ok {
		render.Error(w, nil, http.StatusUnauthorized, "unauthorized")
		return
	}

	userID, err := uuid.Parse(userIDStr)
	if err != nil {
		render.Error(w, nil, http.StatusBadRequest, "invalid user id")
		return
	}

	userInfo, err := h.usecase.GetProfile(r.Context(), userID)
	if err != nil {
		render.Error(w, err, http.StatusNotFound, "user not found")
		return
	}

	render.JSON(w, userInfo, http.StatusOK)
}
