package v1

import (
	"encoding/json"
	"net/http"

	"github.com/Amirhan0/mentoring-backend/internal/feature/auth/dto"
	"github.com/Amirhan0/mentoring-backend/internal/infrastructure/render"
)

func (h *Handlers) Register(w http.ResponseWriter, r *http.Request) {
	var input dto.RegisterInput

	err := json.NewDecoder(r.Body).Decode(&input)
	if err != nil {
		render.Error(w, err, http.StatusBadRequest, "json decode error")
		return
	}

	input.Sanitize()
	err = input.Validate()
	if err != nil {
		render.Error(w, err, http.StatusBadRequest, "invalid request body")
		return
	}

	output, err := h.usecase.Register(r.Context(), input)

	render.JSON(w, output, http.StatusOK)
}
