package handlers

import (
	"net/http"

	"school-management/auth"
)

// GET /api/dashboard - dashboard-এর সংখ্যা গুলো একসাথে (teacher আর admin)
type DashboardData struct {
	TotalStudents int               `json:"totalStudents"`
	TotalTeachers int               `json:"totalTeachers"`
	TotalClasses  int               `json:"totalClasses"`
	Attendance    AttendanceSummary `json:"attendance"` // আজকের হাজিরা
	AcademicYear  string            `json:"academicYear"`
}

func GetDashboard(w http.ResponseWriter, r *http.Request) {
	var data DashboardData
	data.TotalStudents = len(getAllStudents())
	data.TotalTeachers = len(auth.Teachers())
	data.TotalClasses = countClasses()
	data.Attendance = getAttendanceSummary(today())
	data.AcademicYear = currentAcademicYear()

	writeJSON(w, http.StatusOK, data)
}
