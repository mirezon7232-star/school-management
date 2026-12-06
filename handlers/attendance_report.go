package handlers

import (
	"net/http"
	"sort"
	"strings"
	"time"

	"school-management/auth"
	"school-management/models"
)

// attendance_report.go - student-দের হাজিরার Daily আর Monthly report
//
// শতাংশ কীভাবে হিসাব হয়:
//   Daily:   (present + late) / মোট জন x 100
//   Monthly: (present + late) / (present + late + absent) x 100
//   (ছুটির দিন আর হাজিরা না নেওয়া দিন monthly হিসাবে ধরা হয় না)

// report-এর একটা লাইন (একজন student)
type reportRow struct {
	ID            int    `json:"id"`
	Name          string `json:"name"`
	Roll          int    `json:"roll"`
	Class         string `json:"class"`
	Section       string `json:"section"`
	GuardianPhone string `json:"guardianPhone,omitempty"` // absent হলে ফোন করার জন্য

	Status string `json:"status,omitempty"` // daily report-এ

	Present int               `json:"present"`
	Late    int               `json:"late"`
	Absent  int               `json:"absent"`
	Percent int               `json:"percent"`
	Marks   map[string]string `json:"marks,omitempty"` // monthly: "05" -> "present"
}

// একটা class-এর মোট হিসাব (daily report-এ)
type classSummary struct {
	Class     string `json:"class"`
	Section   string `json:"section"`
	Total     int    `json:"total"`
	Present   int    `json:"present"`
	Late      int    `json:"late"`
	Absent    int    `json:"absent"`
	NotMarked int    `json:"notMarked"`
	Percent   int    `json:"percent"`
}

// class আর section মিলছে কিনা (class খালি = সব class, section খালি = সব section)
func matchesClass(s models.Student, class string, section string) bool {
	if class == "" {
		return true
	}
	if !strings.EqualFold(s.Class, class) {
		return false
	}
	if section == "" {
		return true
	}
	return strings.EqualFold(s.Section, section)
}

// monthly শতাংশ
func monthlyPercent(present, late, absent int) int {
	total := present + late + absent
	if total == 0 {
		return 0
	}
	return (present + late) * 100 / total
}

// একটা status গুনে summary-তে যোগ করা
func addToSummary(sum *classSummary, status string) {
	sum.Total++
	if status == "present" {
		sum.Present++
	} else if status == "late" {
		sum.Late++
	} else if status == "absent" {
		sum.Absent++
	} else {
		sum.NotMarked++
	}
}

func finishSummary(sum *classSummary) {
	if sum.Total > 0 {
		sum.Percent = (sum.Present + sum.Late) * 100 / sum.Total
	}
}

// student-দের class, section, roll অনুযায়ী সাজানো
func sortStudents(list []models.Student) {
	sort.Slice(list, func(i, j int) bool {
		if !strings.EqualFold(list[i].Class, list[j].Class) {
			return strings.ToLower(list[i].Class) < strings.ToLower(list[j].Class)
		}
		if !strings.EqualFold(list[i].Section, list[j].Section) {
			return strings.ToLower(list[i].Section) < strings.ToLower(list[j].Section)
		}
		return list[i].Roll < list[j].Roll
	})
}

// ---------- Daily report ----------

// GET /api/attendance/daily?date=2026-12-01&class=Class Six&section=A
func GetDailyReport(w http.ResponseWriter, r *http.Request) {
	date := r.URL.Query().Get("date")
	if date == "" {
		date = today()
	}
	if !isValidDate(date) {
		http.Error(w, "Use a date like 2026-12-01 (not in the future)", http.StatusBadRequest)
		return
	}

	class := strings.TrimSpace(r.URL.Query().Get("class"))
	section := strings.TrimSpace(r.URL.Query().Get("section"))

	allStudents := getAllStudents()
	sortStudents(allStudents)

	attendanceMu.Lock()
	day := attendance[date]
	attendanceMu.Unlock()

	total := classSummary{Class: "All"}
	rows := []reportRow{}
	byClass := []classSummary{}

	for _, s := range allStudents {
		if !matchesClass(s, class, section) {
			continue
		}

		attendanceMu.Lock()
		status := day[s.ID]
		attendanceMu.Unlock()

		addToSummary(&total, status)

		// এই class-এর summary খুঁজি, না থাকলে নতুন বানাই
		found := -1
		for i := range byClass {
			if strings.EqualFold(byClass[i].Class, s.Class) && strings.EqualFold(byClass[i].Section, s.Section) {
				found = i
			}
		}
		if found == -1 {
			byClass = append(byClass, classSummary{Class: s.Class, Section: s.Section})
			found = len(byClass) - 1
		}
		addToSummary(&byClass[found], status)

		rows = append(rows, reportRow{
			ID:            s.ID,
			Name:          s.Name,
			Roll:          s.Roll,
			Class:         s.Class,
			Section:       s.Section,
			GuardianPhone: s.GuardianInfo.Phone,
			Status:        status,
		})
	}

	for i := range byClass {
		finishSummary(&byClass[i])
	}
	finishSummary(&total)

	writeJSON(w, http.StatusOK, map[string]interface{}{
		"date":    date,
		"weekend": isWeekend(date),
		"total":   total,
		"byClass": byClass,
		"rows":    rows,
	})
}

// ---------- Monthly report ----------

// মাসে কতদিন (যেমন 2026-02 -> 28)
func daysInMonth(month string) int {
	t, err := time.Parse("2006-01", month)
	if err != nil {
		return 0
	}
	// পরের মাসের 0 তারিখ = এই মাসের শেষ দিন
	return time.Date(t.Year(), t.Month()+1, 0, 0, 0, 0, 0, time.UTC).Day()
}

// GET /api/attendance/monthly?month=2026-12&class=Class Six&section=A
// student login করলে শুধু নিজেরটা পায়
func GetMonthlyReport(w http.ResponseWriter, r *http.Request) {
	sess, _ := auth.CurrentSession(r)

	month := r.URL.Query().Get("month")
	if month == "" {
		month = thisMonth()
	}
	if daysInMonth(month) == 0 {
		http.Error(w, "Month must look like 2026-12", http.StatusBadRequest)
		return
	}

	isStudent := sess.Role != auth.RoleAdmin
	class := strings.TrimSpace(r.URL.Query().Get("class"))
	section := strings.TrimSpace(r.URL.Query().Get("section"))

	allStudents := getAllStudents()
	sortStudents(allStudents)

	// এই মাসে কতদিন হাজিরা নেওয়া হয়েছে
	workingDays := 0
	attendanceMu.Lock()
	for date, day := range attendance {
		if strings.HasPrefix(date, month) && len(day) > 0 {
			workingDays++
		}
	}
	attendanceMu.Unlock()

	rows := []reportRow{}

	for _, s := range allStudents {
		// student শুধু নিজেরটা দেখবে
		if isStudent && s.ID != sess.StudentID {
			continue
		}
		if !matchesClass(s, class, section) {
			continue
		}

		row := reportRow{
			ID:      s.ID,
			Name:    s.Name,
			Roll:    s.Roll,
			Class:   s.Class,
			Section: s.Section,
			Marks:   map[string]string{},
		}

		attendanceMu.Lock()
		for date, day := range attendance {
			if !strings.HasPrefix(date, month) {
				continue
			}
			status := day[s.ID]
			if status == "" {
				continue
			}

			row.Marks[date[8:10]] = status // "2026-12-05" -> "05"
			if status == "present" {
				row.Present++
			} else if status == "late" {
				row.Late++
			} else if status == "absent" {
				row.Absent++
			}
		}
		attendanceMu.Unlock()

		row.Percent = monthlyPercent(row.Present, row.Late, row.Absent)
		rows = append(rows, row)
	}

	writeJSON(w, http.StatusOK, map[string]interface{}{
		"month":       month,
		"daysInMonth": daysInMonth(month),
		"workingDays": workingDays,
		"rows":        rows,
	})
}
