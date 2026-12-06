package handlers

import (
	"net/http"

	"school-management/auth"
	"school-management/models"
)

// একজন student-এর পুরো profile: তথ্য + হাজিরার হিসাব
type StudentProfile struct {
	Student    models.StudentView `json:"student"`
	Attendance attendanceCount    `json:"attendance"`
}

type attendanceCount struct {
	Present int `json:"present"`
	Late    int `json:"late"`
	Absent  int `json:"absent"`
	Days    int `json:"days"` // কতদিন হাজিরা নেওয়া হয়েছে
	Percent int `json:"percent"`
}

// countAttendance - একজন student মোট কতদিন present/late/absent
func countAttendance(studentID int) attendanceCount {
	var count attendanceCount

	attendanceMu.Lock()
	defer attendanceMu.Unlock()

	for _, day := range attendance {
		status := day[studentID]

		if status == "present" {
			count.Present++
		} else if status == "late" {
			count.Late++
		} else if status == "absent" {
			count.Absent++
		}
	}

	count.Days = count.Present + count.Late + count.Absent
	if count.Days > 0 {
		count.Percent = (count.Present + count.Late) * 100 / count.Days
	}
	return count
}

// GET /api/student/profile?id=3
// admin যেকোনো student দেখতে পারে, student শুধু নিজেরটা
func GetStudentProfile(w http.ResponseWriter, r *http.Request) {
	sess, _ := auth.CurrentSession(r)

	id, ok := getIDFromURL(r)
	if !ok {
		http.Error(w, "Valid student ID is required", http.StatusBadRequest)
		return
	}

	if sess.Role != auth.RoleAdmin && sess.StudentID != id {
		http.Error(w, "You can only see your own profile", http.StatusForbidden)
		return
	}

	student, found := findStudent(id)
	if !found {
		http.Error(w, "Student not found", http.StatusNotFound)
		return
	}

	var profile StudentProfile
	profile.Student = viewFor(student, sess)
	profile.Attendance = countAttendance(id)

	writeJSON(w, http.StatusOK, profile)
}
