package handlers

import (
	"encoding/json"
	"net/http"
	"strconv"
	"strings"
)

// marks.go - Marks entry
// marks[examID][studentID][subjectID] = নম্বর
const marksFile = "data/marks.json"

var marks = map[int]map[int]map[int]int{}

func LoadMarks() error {
	err := loadFromFile(marksFile, &marks)
	if marks == nil {
		marks = map[int]map[int]map[int]int{}
	}
	return err
}

// examMu ধরা অবস্থায়
func saveMarks() {
	saveToFile(marksFile, marks)
}

// getMark - নম্বর আছে কিনা সহ (examMu ধরা অবস্থায়)
func getMark(examID, studentID, subjectID int) (int, bool) {
	value, found := marks[examID][studentID][subjectID]
	return value, found
}

type marksRow struct {
	StudentID int    `json:"studentId"`
	Roll      int    `json:"roll"`
	Name      string `json:"name"`
	Section   string `json:"section"`
	Group     string `json:"group"`
	Marks     *int   `json:"marks"` // null = এখনো দেওয়া হয়নি
}

// GET /api/marks?exam=1&subject=3&section=A
// subject-এর class-এর সব student আসে (section দিলে শুধু সেই section)
func GetMarks(w http.ResponseWriter, r *http.Request) {
	examID, _ := strconv.Atoi(r.URL.Query().Get("exam"))
	subjectID, _ := strconv.Atoi(r.URL.Query().Get("subject"))
	section := strings.TrimSpace(r.URL.Query().Get("section"))

	allStudents := getAllStudents()
	sortStudents(allStudents)

	examMu.Lock()
	defer examMu.Unlock()

	_, examFound := findExam(examID)
	subject, subjectFound := findSubject(subjectID)
	if !examFound || !subjectFound {
		http.Error(w, "Choose an exam and a subject", http.StatusBadRequest)
		return
	}

	rows := []marksRow{}
	for _, s := range allStudents {
		if !matchesClass(s, subject.Class, section) {
			continue
		}
		// group-এর subject হলে শুধু সেই group-এর student
		if subject.Group != "" && !strings.EqualFold(s.Group, subject.Group) {
			continue
		}

		row := marksRow{StudentID: s.ID, Roll: s.Roll, Name: s.Name, Section: s.Section, Group: s.Group}
		value, found := getMark(examID, s.ID, subjectID)
		if found {
			number := value
			row.Marks = &number
		}
		rows = append(rows, row)
	}

	writeJSON(w, http.StatusOK, map[string]interface{}{
		"subject": subject,
		"rows":    rows,
	})
}

// POST /api/marks (admin)
// body: {"exam":1,"subject":3,"records":[{"studentId":5,"marks":78},{"studentId":6,"marks":null}]}
func SaveMarks(w http.ResponseWriter, r *http.Request) {
	var input struct {
		Exam    int        `json:"exam"`
		Subject int        `json:"subject"`
		Records []marksRow `json:"records"`
	}

	// একসাথে অনেক student আসে, তাই 1MB পর্যন্ত নেই
	r.Body = http.MaxBytesReader(w, r.Body, 1024*1024)
	err := json.NewDecoder(r.Body).Decode(&input)
	if err != nil {
		http.Error(w, "Invalid JSON", http.StatusBadRequest)
		return
	}

	allStudents := getAllStudents()

	examMu.Lock()
	defer examMu.Unlock()

	exam, examFound := findExam(input.Exam)
	subject, subjectFound := findSubject(input.Subject)
	if !examFound || !subjectFound {
		http.Error(w, "Exam or subject not found", http.StatusBadRequest)
		return
	}

	// আগে সব check, তারপর save
	for _, rec := range input.Records {
		inClass := false
		for _, s := range allStudents {
			if s.ID == rec.StudentID && strings.EqualFold(s.Class, subject.Class) {
				// group-এর subject হলে group-ও মিলতে হবে
				if subject.Group == "" || strings.EqualFold(s.Group, subject.Group) {
					inClass = true
				}
			}
		}
		if !inClass {
			msg := "Student " + strconv.Itoa(rec.StudentID) + " is not in " + subject.Class
			if subject.Group != "" {
				msg = msg + " (" + subject.Group + " group)"
			}
			http.Error(w, msg, http.StatusBadRequest)
			return
		}

		if rec.Marks != nil && (*rec.Marks < 0 || *rec.Marks > subject.FullMarks) {
			http.Error(w, "Marks must be between 0 and "+strconv.Itoa(subject.FullMarks), http.StatusBadRequest)
			return
		}
	}

	if marks[exam.ID] == nil {
		marks[exam.ID] = map[int]map[int]int{}
	}

	saved := 0
	for _, rec := range input.Records {
		if marks[exam.ID][rec.StudentID] == nil {
			marks[exam.ID][rec.StudentID] = map[int]int{}
		}

		if rec.Marks == nil {
			delete(marks[exam.ID][rec.StudentID], subject.ID) // খালি = মুছে ফেলা
		} else {
			marks[exam.ID][rec.StudentID][subject.ID] = *rec.Marks
			saved++
		}
	}
	saveMarks()

	w.WriteHeader(http.StatusNoContent)
}
