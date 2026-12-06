package handlers

// teacher_attendance.go - teacher-দের হাজিরা
// শুধু main admin (rezon, faisal) হাজিরা নেয়
// teacher শুধু নিজের হাজিরা দেখে
//
// teacherAttendance["2026-12-01"]["t002"] = "present" / "late" / "absent"

import (
	"encoding/json"
	"net/http"
	"sort"
	"sync"
	"time"

	"school-management/auth"
)

const teacherAttendanceFile = "data/teacher_attendance.json"

var teacherAttendance = map[string]map[string]string{}
var teacherAttendanceMu sync.Mutex

func LoadTeacherAttendance() error {
	err := loadFromFile(teacherAttendanceFile, &teacherAttendance)
	if teacherAttendance == nil {
		teacherAttendance = map[string]map[string]string{}
	}
	return err
}

// একজন teacher-এর একদিনের হাজিরা
type teacherAttendanceRow struct {
	Username string `json:"username"`
	Name     string `json:"name"`
	Subject  string `json:"subject"`
	Status   string `json:"status"`
}

// GET /api/teacher-attendance?date=2026-12-01 (main admin) - সব teacher-এর সেদিনের হাজিরা
func GetTeacherAttendance(w http.ResponseWriter, r *http.Request) {
	date := r.URL.Query().Get("date")
	if date == "" {
		date = today()
	}
	if !isValidDate(date) {
		http.Error(w, "Use a date like 2026-12-01 (not in the future)", http.StatusBadRequest)
		return
	}

	teachersList := auth.Teachers()

	// নাম অনুযায়ী সাজানো
	sort.Slice(teachersList, func(i, j int) bool {
		return teachersList[i].Username < teachersList[j].Username
	})

	teacherAttendanceMu.Lock()
	defer teacherAttendanceMu.Unlock()

	rows := []teacherAttendanceRow{}
	for _, t := range teachersList {
		rows = append(rows, teacherAttendanceRow{
			Username: t.Username,
			Name:     t.Name,
			Subject:  t.Subject,
			Status:   teacherAttendance[date][t.Username],
		})
	}

	writeJSON(w, http.StatusOK, map[string]interface{}{
		"date":    date,
		"weekend": isWeekend(date),
		"records": rows,
	})
}

// POST /api/teacher-attendance (main admin)
// body: {"date":"2026-12-01","records":[{"username":"t002","status":"present"}]}
func SaveTeacherAttendance(w http.ResponseWriter, r *http.Request) {
	var input struct {
		Date    string                 `json:"date"`
		Records []teacherAttendanceRow `json:"records"`
	}

	r.Body = http.MaxBytesReader(w, r.Body, 1024*1024)
	if err := json.NewDecoder(r.Body).Decode(&input); err != nil {
		http.Error(w, "Invalid JSON", http.StatusBadRequest)
		return
	}

	if input.Date == "" {
		input.Date = today()
	}
	if !isValidDate(input.Date) {
		http.Error(w, "Use a date like 2026-12-01 (not in the future)", http.StatusBadRequest)
		return
	}

	// আগে সব check
	for _, rec := range input.Records {
		if _, found := findTeacher(rec.Username); !found {
			http.Error(w, "Teacher "+rec.Username+" not found", http.StatusBadRequest)
			return
		}
		if rec.Status != "present" && rec.Status != "late" && rec.Status != "absent" && rec.Status != "" {
			http.Error(w, "Status must be present, late or absent", http.StatusBadRequest)
			return
		}
	}

	teacherAttendanceMu.Lock()
	if teacherAttendance[input.Date] == nil {
		teacherAttendance[input.Date] = map[string]string{}
	}
	for _, rec := range input.Records {
		if rec.Status == "" {
			delete(teacherAttendance[input.Date], rec.Username)
		} else {
			teacherAttendance[input.Date][rec.Username] = rec.Status
		}
	}
	saveToFile(teacherAttendanceFile, teacherAttendance)
	teacherAttendanceMu.Unlock()

	w.WriteHeader(http.StatusNoContent)
}

// GET /api/my-teacher-attendance (teacher) - নিজের সব দিনের হাজিরা, নতুন দিন আগে
func GetMyTeacherAttendance(w http.ResponseWriter, r *http.Request) {
	sess, _ := auth.CurrentSession(r)

	teacherAttendanceMu.Lock()
	defer teacherAttendanceMu.Unlock()

	days := []attendanceDay{} // attendance.go-তে আছে: date, day, status
	present, late, absent := 0, 0, 0

	for date, marks := range teacherAttendance {
		status := marks[sess.Username]
		if status == "" {
			continue
		}

		dayName := ""
		d, err := time.Parse("2006-01-02", date)
		if err == nil {
			dayName = d.Weekday().String()
		}
		days = append(days, attendanceDay{Date: date, Day: dayName, Status: status})

		if status == "present" {
			present++
		} else if status == "late" {
			late++
		} else if status == "absent" {
			absent++
		}
	}

	// নতুন তারিখ আগে
	sort.Slice(days, func(i, j int) bool {
		return days[i].Date > days[j].Date
	})

	percent := 0
	if present+late+absent > 0 {
		percent = (present + late) * 100 / (present + late + absent)
	}

	writeJSON(w, http.StatusOK, map[string]interface{}{
		"present": present,
		"late":    late,
		"absent":  absent,
		"percent": percent,
		"days":    days,
	})
}
