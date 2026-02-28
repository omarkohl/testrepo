package testrepo

import (
	"encoding/json"
	"net/http"
	"strconv"
)

// UserHandler provides HTTP handlers for user operations.
type UserHandler struct {
	store *UserStore
}

// NewUserHandler creates a handler backed by the given store.
func NewUserHandler(store *UserStore) *UserHandler {
	return &UserHandler{store: store}
}

// HandleGet returns a user by ID.
func (h *UserHandler) HandleGet(w http.ResponseWriter, r *http.Request) {
	id, err := strconv.Atoi(r.PathValue("id"))
	if err != nil {
		http.Error(w, "invalid id", http.StatusBadRequest)
		return
	}
	user, err := h.store.Get(id)
	if err != nil {
		http.Error(w, err.Error(), http.StatusNotFound)
		return
	}
	json.NewEncoder(w).Encode(user)
}
