package handlers

import (
	"net/http"
	"strings"
)

// একজন teacher-এর পুরো profile
type TeacherProfile struct {
	Username string         `json:"username"`
	Name     string         `json:"name"`
	Subject  string         `json:"subject"`
	Details  TeacherDetails `json:"details"`
	Schedule []Period       `json:"schedule"`
}

// GET /api/teacher/profile?username=karim (admin)
func GetTeacherProfile(w http.ResponseWriter, r *http.Request) {
	username := strings.ToLower(strings.TrimSpace(r.URL.Query().Get("username")))

	teacher, found := findTeacher(username)
	if !found {
		http.Error(w, "Teacher not found", http.StatusNotFound)
		return
	}

	var profile TeacherProfile
	profile.Username = teacher.Username
	profile.Name = teacher.Name
	profile.Subject = teacher.Subject
	profile.Details = getTeacherDetails(username)
	profile.Schedule = getScheduleOf(username)

	writeJSON(w, http.StatusOK, profile)
}
