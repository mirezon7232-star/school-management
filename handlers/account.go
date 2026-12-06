package handlers

import (
	"errors"
	"net/http"

	"school-management/auth"
)

// POST /api/change-password - login করা user নিজের password বদলাবে
func ChangePassword(w http.ResponseWriter, r *http.Request) {
	sess, ok := auth.CurrentSession(r)
	if !ok {
		http.Error(w, "Please log in", http.StatusUnauthorized)
		return
	}

	var input struct {
		OldPassword string `json:"oldPassword"`
		NewPassword string `json:"newPassword"`
	}
	if !readJSON(w, r, &input) {
		return
	}

	err := auth.ChangePassword(sess.Username, input.OldPassword, input.NewPassword)

	var inputErr auth.InputError

	if err == nil {
		w.WriteHeader(http.StatusNoContent)
	} else if errors.Is(err, auth.ErrInvalidLogin) {
		http.Error(w, "Current password is incorrect", http.StatusBadRequest)
	} else if errors.Is(err, auth.ErrProtected) {
		http.Error(w, "Admin password is written in auth/auth.go (admins list)", http.StatusForbidden)
	} else if errors.As(err, &inputErr) {
		http.Error(w, inputErr.Error(), http.StatusBadRequest)
	} else {
		http.Error(w, "Could not change the password", http.StatusInternalServerError)
	}
}
