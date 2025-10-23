package presentation

import (
	"encoding/json"
	"net/http"
	"strconv"
	"user/presentation/schema"

	"github.com/go-chi/chi/v5"
)

func (d *Presenter) GetByIDUser(w http.ResponseWriter, r *http.Request) {
	idStr := chi.URLParam(r, "id")
	id, err := strconv.Atoi(idStr)
	if err != nil {
		responseBody, e := json.Marshal(schema.Error{
			Message: err.Error(),
		})
		if e != nil {
			w.WriteHeader(http.StatusInternalServerError)
			return
		}

		w.Header().Set("Content-Type", "application/json")
		w.WriteHeader(http.StatusBadRequest)
		w.Write(responseBody)
		return
	}

	user, err := d.userService.GetByIDUser(r.Context(), id)
	if err != nil {
		responseBody, e := json.Marshal(schema.Error{
			Message: err.Error(),
		})
		if e != nil {
			w.WriteHeader(http.StatusInternalServerError)
			return
		}

		w.Header().Set("Content-Type", "application/json")
		w.WriteHeader(http.StatusInternalServerError)
		w.Write(responseBody)
		return
	}

	responseBody, e := json.Marshal(user)
	if e != nil {
		w.WriteHeader(http.StatusInternalServerError)
		return
	}

	w.Header().Set("Content-Type", "application/json")
	w.WriteHeader(http.StatusOK)
	w.Write(responseBody)
}
