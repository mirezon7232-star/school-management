package handlers

import (
	"math"
	"net/http"
	"sort"
	"strconv"
	"strings"

	"school-management/auth"
	"school-management/models"
)

// result.go - GPA হিসাব, Merit list আর Report card
//
// GPA-র নিয়ম (বাংলাদেশের মতো):
//  1. প্রতিটা subject-এ নম্বর -> শতাংশ -> grade আর point
//  2. GPA = সাধারণ subject গুলোর point-এর গড়
//  3. optional (4th) subject-এ 2-এর বেশি যত point, সেটা বোনাস হিসেবে যোগ হয়
//  4. GPA কখনো 5-এর বেশি হবে না
//  5. কোনো সাধারণ subject-এ F (0 point) পেলে পুরো GPA = 0, grade = F
//  6. কোনো subject-এর নম্বর না দেওয়া থাকলে result "Incomplete"

type SubjectResult struct {
	SubjectID int     `json:"subjectId"`
	Name      string  `json:"name"`
	Code      string  `json:"code"`
	FullMarks int     `json:"fullMarks"`
	Marks     *int    `json:"marks"`
	Grade     string  `json:"grade"`
	Point     float64 `json:"point"`
	Optional  bool    `json:"optional"`
}

type StudentResult struct {
	StudentID      int             `json:"studentId"`
	Name           string          `json:"name"`
	Roll           int             `json:"roll"`
	Class          string          `json:"class"`
	Section        string          `json:"section"`
	Subjects       []SubjectResult `json:"subjects"`
	Total          int             `json:"total"`
	FullTotal      int             `json:"fullTotal"`
	GPA            float64         `json:"gpa"`
	GPAWithout4th  float64         `json:"gpaWithout4th"`
	Grade          string          `json:"grade"`
	Status         string          `json:"status"` // Passed, Failed, Incomplete
	FailedSubjects int             `json:"failedSubjects"`
	Missing        int             `json:"missing"`
	Position       int             `json:"position"`
}

// 4.333333 -> 4.33
func round2(x float64) float64 {
	return math.Round(x*100) / 100
}

// calculateResult - একজন student-এর একটা exam-এর result (examMu ধরা অবস্থায়)
func calculateResult(examID int, s models.Student) StudentResult {
	result := StudentResult{
		StudentID: s.ID,
		Name:      s.Name,
		Roll:      s.Roll,
		Class:     s.Class,
		Section:   s.Section,
		Subjects:  []SubjectResult{},
	}

	pointSum := 0.0
	mainCount := 0
	bonus := 0.0

	for _, sub := range subjectsForStudent(s.Class, s.Group) { // group অনুযায়ী subject
		sr := SubjectResult{
			SubjectID: sub.ID,
			Name:      sub.Name,
			Code:      sub.Code,
			FullMarks: sub.FullMarks,
			Optional:  sub.Optional,
		}
		result.FullTotal += sub.FullMarks

		value, found := getMark(examID, s.ID, sub.ID)
		if !found {
			result.Missing++
			sr.Grade = "-"
			result.Subjects = append(result.Subjects, sr)
			if !sub.Optional {
				mainCount++ // নম্বর না থাকলেও গড়ে ধরি (0 point)
			}
			continue
		}

		number := value
		sr.Marks = &number
		result.Total += value

		percent := float64(value) * 100 / float64(sub.FullMarks)
		sr.Grade, sr.Point = gradeFor(percent)

		if sub.Optional {
			// 4th subject: 2-এর বেশি point বোনাস
			if sr.Point > 2 {
				bonus += sr.Point - 2
			}
		} else {
			pointSum += sr.Point
			mainCount++
			if sr.Point == 0 {
				result.FailedSubjects++
			}
		}

		result.Subjects = append(result.Subjects, sr)
	}

	if mainCount > 0 {
		result.GPAWithout4th = round2(pointSum / float64(mainCount))
		result.GPA = round2((pointSum + bonus) / float64(mainCount))
	}
	if result.GPA > 5 {
		result.GPA = 5
	}

	if result.Missing > 0 {
		result.Status = "Incomplete"
	} else if result.FailedSubjects > 0 || mainCount == 0 {
		result.Status = "Failed"
	} else {
		result.Status = "Passed"
	}

	if result.Status != "Passed" {
		result.GPA = 0
		result.GPAWithout4th = 0
		result.Grade = "F"
		if result.Status == "Incomplete" {
			result.Grade = "-"
		}
	} else {
		result.Grade = gradeForGPA(result.GPA)
	}

	return result
}

// statusOrder - merit list-এ আগে Passed, তারপর Failed, শেষে Incomplete
func statusOrder(status string) int {
	if status == "Passed" {
		return 0
	}
	if status == "Failed" {
		return 1
	}
	return 2
}

// meritList - একটা class (আর section) এর সবার result, position সহ (examMu ধরা অবস্থায়)
// সাজানোর নিয়ম: আগে pass, তারপর GPA বেশি, তারপর মোট নম্বর বেশি, তারপর roll কম
func meritList(examID int, allStudents []models.Student, class string, section string) []StudentResult {
	results := []StudentResult{}

	for _, s := range allStudents {
		if matchesClass(s, class, section) {
			results = append(results, calculateResult(examID, s))
		}
	}

	sort.Slice(results, func(i, j int) bool {
		a := results[i]
		b := results[j]
		if statusOrder(a.Status) != statusOrder(b.Status) {
			return statusOrder(a.Status) < statusOrder(b.Status)
		}
		if a.GPA != b.GPA {
			return a.GPA > b.GPA
		}
		if a.Total != b.Total {
			return a.Total > b.Total
		}
		return a.Roll < b.Roll
	})

	for i := range results {
		results[i].Position = i + 1
	}
	return results
}

// GET /api/results?exam=1&class=Class Six&section=A (admin) - Merit list
func GetResults(w http.ResponseWriter, r *http.Request) {
	examID, _ := strconv.Atoi(r.URL.Query().Get("exam"))
	class := strings.TrimSpace(r.URL.Query().Get("class"))
	section := strings.TrimSpace(r.URL.Query().Get("section"))

	if class == "" {
		http.Error(w, "Choose a class", http.StatusBadRequest)
		return
	}

	allStudents := getAllStudents()

	examMu.Lock()
	defer examMu.Unlock()

	exam, found := findExam(examID)
	if !found {
		http.Error(w, "Exam not found", http.StatusNotFound)
		return
	}

	results := meritList(exam.ID, allStudents, class, section)

	// ছোট হিসাব
	passed := 0
	failed := 0
	incomplete := 0
	aPlus := 0
	for _, res := range results {
		if res.Status == "Passed" {
			passed++
		} else if res.Status == "Failed" {
			failed++
		} else {
			incomplete++
		}
		if res.Status == "Passed" && res.GPA == 5 {
			aPlus++
		}
	}

	passRate := 0
	if passed+failed > 0 {
		passRate = passed * 100 / (passed + failed)
	}

	writeJSON(w, http.StatusOK, map[string]interface{}{
		"exam":         exam,
		"subjectCount": len(subjectsOfClass(class)),
		"results":      results,
		"summary": map[string]int{
			"total":      len(results),
			"passed":     passed,
			"failed":     failed,
			"incomplete": incomplete,
			"aPlus":      aPlus,
			"passRate":   passRate,
		},
	})
}

// GET /api/report-card?exam=1&student=5
// student শুধু নিজেরটা, আর exam published হলে
func GetReportCard(w http.ResponseWriter, r *http.Request) {
	sess, _ := auth.CurrentSession(r)

	examID, _ := strconv.Atoi(r.URL.Query().Get("exam"))
	studentID, _ := strconv.Atoi(r.URL.Query().Get("student"))

	if sess.Role != auth.RoleAdmin {
		studentID = sess.StudentID
	}

	student, found := findStudent(studentID)
	if !found {
		http.Error(w, "Student not found", http.StatusNotFound)
		return
	}

	allStudents := getAllStudents()
	attendanceInfo := countAttendance(student.ID) // examMu ধরার আগে

	examMu.Lock()
	defer examMu.Unlock()

	exam, examFound := findExam(examID)
	if !examFound || (sess.Role != auth.RoleAdmin && !exam.Published) {
		http.Error(w, "This result is not published yet", http.StatusNotFound)
		return
	}

	// class আর section-এর merit list থেকে নিজের লাইন খুঁজি (position পেতে)
	list := meritList(exam.ID, allStudents, student.Class, student.Section)
	var mine StudentResult
	for _, res := range list {
		if res.StudentID == student.ID {
			mine = res
		}
	}

	writeJSON(w, http.StatusOK, map[string]interface{}{
		"exam":          exam,
		"result":        mine,
		"classSize":     len(list),
		"guardian":      student.Guardian,
		"fatherName":    student.GuardianInfo.FatherName,
		"admissionDate": student.AdmissionDate,
		"attendance":    attendanceInfo,
		"grades":        gradeRules,
	})
}
