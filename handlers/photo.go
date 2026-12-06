package handlers

// Profile photo
// GET  /api/photo?user=rahim   -> ছবি দেখায়
// POST /api/photo              -> নিজের ছবি upload (form field: "photo")
// POST /api/photo?user=rahim   -> admin অন্য কারো ছবি upload করতে পারে
// ছবি থাকে data/photos/<username>.img

import (
	"io"
	"net/http"
	"os"
	"regexp"

	"school-management/auth"
)

const photoFolder = "data/photos"
const maxPhotoSize = 2 << 20 // 2 MB

var photoNameRe = regexp.MustCompile(`^[a-z0-9._-]{3,30}$`)

func PhotoHandler(w http.ResponseWriter, r *http.Request) {
	sess, ok := auth.CurrentSession(r)
	if !ok {
		http.Error(w, "Please log in", http.StatusUnauthorized)
		return
	}

	// কার ছবি? না দিলে নিজের
	user := r.URL.Query().Get("user")
	if user == "" {
		user = sess.Username
	}

	if !photoNameRe.MatchString(user) {
		http.Error(w, "Wrong username", http.StatusBadRequest)
		return
	}

	// student শুধু নিজের ছবি দেখতে আর বদলাতে পারবে
	if sess.Role != auth.RoleAdmin && user != sess.Username {
		http.Error(w, "You can only use your own photo", http.StatusForbidden)
		return
	}

	file := photoFolder + "/" + user + ".img"

	if r.Method == http.MethodGet {
		data, err := os.ReadFile(file)
		if err != nil {
			http.NotFound(w, r)
			return
		}
		w.Header().Set("Content-Type", http.DetectContentType(data))
		w.Header().Set("Cache-Control", "no-store")
		w.Write(data)
		return
	}

	if r.Method != http.MethodPost {
		http.Error(w, "Method not allowed", http.StatusMethodNotAllowed)
		return
	}

	r.Body = http.MaxBytesReader(w, r.Body, maxPhotoSize+4096)

	upload, _, err := r.FormFile("photo")
	if err != nil {
		http.Error(w, "Please choose a photo (max 2 MB)", http.StatusBadRequest)
		return
	}
	defer upload.Close()

	data, err := io.ReadAll(upload)
	if err != nil || len(data) > maxPhotoSize {
		http.Error(w, "Photo must be smaller than 2 MB", http.StatusBadRequest)
		return
	}

	// শুধু jpg, png আর webp নেব
	kind := http.DetectContentType(data)
	if kind != "image/jpeg" && kind != "image/png" && kind != "image/webp" {
		http.Error(w, "Only JPG, PNG or WEBP photo", http.StatusBadRequest)
		return
	}

	os.MkdirAll(photoFolder, 0755)

	if err := os.WriteFile(file, data, 0644); err != nil {
		http.Error(w, "Could not save the photo", http.StatusInternalServerError)
		return
	}

	w.WriteHeader(http.StatusNoContent)
}
