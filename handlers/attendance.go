package handlers

import (
	"encoding/json"
	"net/http"
	"sort"
	"strconv"
	"strings"
	"sync"
	"time"

	"school-management/auth"
)

// Attendance - দৈনিক হাজিরা
// attendance["2026-12-01"][studentID] = "present" / "late" / "absent"
const attendanceFile = "data/attendance.json"

var attendance = map[string]map[int]string{}
var attendanceMu sync.Mutex

func LoadAttendance() error {
	err := loadFromFile(attendanceFile, &attendance)
	if attendance == nil {
		attendance = map[string]map[int]string{}
	}
	return err
}

// শুক্রবার আর শনিবার স্কুল ছুটি
func isWeekend(date string) bool {
	d, err := time.Parse("2006-01-02", date)
	if err != nil {
		return false
	}
	return d.Weekday() == time.Friday || d.Weekday() == time.Saturday
}

// তারিখ ঠিক আছে কিনা (আর ভবিষ্যতের তারিখ না)
func isValidDate(date string) bool {
	_, err := time.Parse("2006-01-02", date)
	if err != nil {
		return false
	}
	return date <= today()
}

type AttendanceSummary struct {
	Date      string `json:"date"`
	Weekend   bool   `json:"weekend"`
	Total     int    `json:"total"`
	Present   int    `json:"present"`
	Late      int    `json:"late"`
	Absent    int    `json:"absent"`
	NotMarked int    `json:"notMarked"`
	Percent   int    `json:"percent"`
}

// getAttendanceSummary - একটা দিনে কতজন present/late/absent
func getAttendanceSummary(date string) AttendanceSummary {
	allStudents := getAllStudents()

	summary := AttendanceSummary{
		Date:    date,
		Weekend: isWeekend(date),
		Total:   len(allStudents),
	}

	attendanceMu.Lock()
	defer attendanceMu.Unlock()

	for _, s := range allStudents {
		status := attendance[date][s.ID]

		if status == "present" {
			summary.Present++
		} else if status == "late" {
			summary.Late++
		} else if status == "absent" {
			summary.Absent++
		} else {
			summary.NotMarked++
		}
	}

	if summary.Total > 0 {
		summary.Percent = (summary.Present + summary.Late) * 100 / summary.Total
	}
	return summary
}

type attendanceRecord struct {
	StudentID int    `json:"studentId"`
	Name      string `json:"name"`
	Roll      int    `json:"roll"`
	Class     string `json:"class"`
	Section   string `json:"section"`
	Status    string `json:"status"`
}

// GET /api/attendance?date=2026-12-01&class=Class Six
func GetAttendance(w http.ResponseWriter, r *http.Request) {
	sess, _ := auth.CurrentSession(r)

	date := r.URL.Query().Get("date")
	if date == "" {
		date = today()
	}
	if !isValidDate(date) {
		http.Error(w, "Use a date like 2026-12-01 (not in the future)", http.StatusBadRequest)
		return
	}

	class := r.URL.Query().Get("class")
	section := r.URL.Query().Get("section")
	allStudents := getAllStudents()

	attendanceMu.Lock()
	defer attendanceMu.Unlock()

	records := []attendanceRecord{}
	for _, s := range allStudents {
		// student শুধু নিজেরটা দেখবে
		if sess.Role != auth.RoleAdmin && s.ID != sess.StudentID {
			continue
		}
		// teacher শুধু নিজের class-এর (যেখানে সে class teacher) student দেখবে
		if sess.Role == auth.RoleAdmin && !sess.Owner && !isClassTeacherOf(sess.Username, s.Class, s.Section) {
			continue
		}
		// class বাছাই করলে শুধু সেই class
		if class != "" && !strings.EqualFold(s.Class, class) {
			continue
		}
		// section বাছাই করলে শুধু সেই section
		if section != "" && !strings.EqualFold(s.Section, section) {
			continue
		}

		records = append(records, attendanceRecord{
			StudentID: s.ID,
			Name:      s.Name,
			Roll:      s.Roll,
			Class:     s.Class,
			Section:   s.Section,
			Status:    attendance[date][s.ID],
		})
	}

	writeJSON(w, http.StatusOK, map[string]interface{}{
		"date":    date,
		"weekend": isWeekend(date),
		"holiday": holidayOn(date), // notice থেকে ছুটির নাম
		"records": records,
	})
}

// POST /api/attendance (admin)
// body: {"date":"2026-12-01","records":[{"studentId":1,"status":"present"}]}
func SaveAttendance(w http.ResponseWriter, r *http.Request) {
	sess, _ := auth.CurrentSession(r)

	var input struct {
		Date    string             `json:"date"`
		Records []attendanceRecord `json:"records"`
	}

	// একসাথে অনেক student আসতে পারে, তাই readJSON (8KB) না দিয়ে 1MB পর্যন্ত নেই
	r.Body = http.MaxBytesReader(w, r.Body, 1024*1024)
	err := json.NewDecoder(r.Body).Decode(&input)
	if err != nil {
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

	// সব record আগে check করি
	for _, rec := range input.Records {
		student, found := findStudent(rec.StudentID)
		if !found {
			http.Error(w, "Student "+strconv.Itoa(rec.StudentID)+" not found", http.StatusBadRequest)
			return
		}
		// শুধু class teacher (আর main admin) হাজিরা নিতে পারবে
		if !sess.Owner && !isClassTeacherOf(sess.Username, student.Class, student.Section) {
			http.Error(w, "Only the class teacher of "+student.Class+" ("+student.Section+") can take this attendance", http.StatusForbidden)
			return
		}
		if rec.Status != "present" && rec.Status != "late" && rec.Status != "absent" && rec.Status != "" {
			http.Error(w, "Status must be present, late or absent", http.StatusBadRequest)
			return
		}
	}

	attendanceMu.Lock()
	if attendance[input.Date] == nil {
		attendance[input.Date] = map[int]string{}
	}
	for _, rec := range input.Records {
		if rec.Status == "" {
			delete(attendance[input.Date], rec.StudentID)
		} else {
			attendance[input.Date][rec.StudentID] = rec.Status
		}
	}
	saveToFile(attendanceFile, attendance)
	attendanceMu.Unlock()

	writeJSON(w, http.StatusOK, getAttendanceSummary(input.Date))
}

// ---------- Student-এর সব দিনের হাজিরা ----------
// GET /api/my-attendance-all          -> student নিজেরটা
// GET /api/my-attendance-all?id=5     -> admin/teacher যেকোনো student-এর

type attendanceDay struct {
	Date   string `json:"date"`
	Day    string `json:"day"` // Sunday, Monday ...
	Status string `json:"status"`
}

func GetAllMyAttendance(w http.ResponseWriter, r *http.Request) {
	sess, _ := auth.CurrentSession(r)

	studentID := sess.StudentID
	if sess.Role == auth.RoleAdmin {
		id, err := strconv.Atoi(r.URL.Query().Get("id"))
		if err != nil {
			http.Error(w, "Student id is required", http.StatusBadRequest)
			return
		}
		studentID = id
	}

	if _, found := findStudent(studentID); !found {
		http.Error(w, "Student not found", http.StatusNotFound)
		return
	}

	attendanceMu.Lock()
	defer attendanceMu.Unlock()

	days := []attendanceDay{}
	present, late, absent := 0, 0, 0

	for date, marks := range attendance {
		status := marks[studentID]
		if status == "" {
			continue // সেদিন হাজিরা নেওয়া হয়নি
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

	total := present + late + absent
	percent := 0
	if total > 0 {
		percent = (present + late) * 100 / total
	}

	writeJSON(w, http.StatusOK, map[string]interface{}{
		"present": present,
		"late":    late,
		"absent":  absent,
		"total":   total,
		"percent": percent,
		"days":    days,
	})
}
