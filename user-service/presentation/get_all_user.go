package presentation

import (
	"encoding/json"
	"net/http"
	"strconv"
	"user/presentation/schema"
)

func (d *Presenter) GetAllUser(w http.ResponseWriter, r *http.Request) {
	page, _ := strconv.Atoi(r.URL.Query().Get("page_num"))
	size, _ := strconv.Atoi(r.URL.Query().Get("page_size"))

	users, err := d.userService.GetAll(r.Context(), page, size)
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

	responseBody, e := json.Marshal(users)
	if e != nil {
		w.WriteHeader(http.StatusInternalServerError)
		return
	}

	w.Header().Set("Content-Type", "application/json")
	w.WriteHeader(http.StatusOK)
	w.Write(responseBody)
}
