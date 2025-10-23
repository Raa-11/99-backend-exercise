package presentation

import (
	"encoding/json"
	"net/http"
	"user/presentation/schema"
)

func (d *Presenter) CreateUser(w http.ResponseWriter, r *http.Request) {
	var payload schema.CreateUserRequest

	// Decode JSON body
	err := json.NewDecoder(r.Body).Decode(&payload)
	if err != nil {
		responseBody, e := json.Marshal(schema.Error{
			Message: err.Error(),
		})
		if e != nil {
			w.WriteHeader(http.StatusBadRequest)
			return
		}

		w.Header().Set("Content-Type", "application/json")
		w.WriteHeader(http.StatusBadRequest)
		w.Write(responseBody)
		return
	}

	user, err := d.userService.Create(r.Context(), payload.Name)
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
