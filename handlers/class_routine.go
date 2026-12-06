package handlers

import (
	"net/http"
	"strings"

	"school-management/auth"
)

// class_routine.go - student নিজের class আর section-এর routine দেখবে
// (routine বানানো হয় Teacher schedule থেকে)

// GET /api/my-routine
func GetMyRoutine(w http.ResponseWriter, r *http.Request) {
	sess, _ := auth.CurrentSession(r)

	student, found := findStudent(sess.StudentID)
	if !found {
		writeJSON(w, http.StatusOK, []Period{})
		return
	}

	result := []Period{}
	for _, p := range getScheduleOf("") {
		if strings.EqualFold(p.Class, student.Class) && strings.EqualFold(p.Section, student.Section) {
			result = append(result, p)
		}
	}

	writeJSON(w, http.StatusOK, result)
}
