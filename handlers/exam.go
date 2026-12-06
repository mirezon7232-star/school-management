package handlers

import (
	"net/http"
	"sort"
	"strings"
	"sync"
	"time"

	"school-management/auth"
)

// exam.go - Exam setup আর Grade system
// exam, subject, marks, grade - সবগুলো একটা lock (examMu) দিয়ে পাহারা দেই
const examsFile = "data/exams.json"
const gradesFile = "data/grades.json"

type Exam struct {
	ID        int    `json:"id"`
	Name      string `json:"name"` // Half Yearly, Annual ...
	Year      int    `json:"year"`
	StartDate string `json:"startDate"`
	Published bool   `json:"published"` // true হলে student-রা result দেখতে পারবে
}

// Grade-এর একটা নিয়ম: MinPercent বা তার বেশি পেলে এই grade
type GradeRule struct {
	MinPercent int     `json:"minPercent"`
	Grade      string  `json:"grade"`
	Point      float64 `json:"point"`
}

var exams []Exam
var examNextID = 1
var gradeRules []GradeRule
var examMu sync.Mutex

// বাংলাদেশের স্কুলের grade
var defaultGrades = []GradeRule{
	{80, "A+", 5.00},
	{70, "A", 4.00},
	{60, "A-", 3.50},
	{50, "B", 3.00},
	{40, "C", 2.00},
	{33, "D", 1.00},
	{0, "F", 0.00},
}

type examsFileData struct {
	NextID int    `json:"nextId"`
	Exams  []Exam `json:"exams"`
}

func LoadExams() error {
	var saved examsFileData
	err := loadFromFile(examsFile, &saved)
	if err != nil {
		return err
	}
	exams = saved.Exams
	if saved.NextID > 0 {
		examNextID = saved.NextID
	}

	err = loadFromFile(gradesFile, &gradeRules)
	if err != nil {
		return err
	}
	if len(gradeRules) == 0 {
		gradeRules = defaultGrades
	}
	return nil
}

func saveExams() {
	saveToFile(examsFile, examsFileData{NextID: examNextID, Exams: exams})
}

// findExam - examMu ধরা অবস্থায় call করতে হবে
func findExam(id int) (Exam, bool) {
	for _, e := range exams {
		if e.ID == id {
			return e, true
		}
	}
	return Exam{}, false
}

// ---------- Exam ----------

// GET /api/exams - student শুধু published exam দেখবে
func GetExams(w http.ResponseWriter, r *http.Request) {
	sess, _ := auth.CurrentSession(r)

	examMu.Lock()
	defer examMu.Unlock()

	result := []Exam{}
	for i := len(exams) - 1; i >= 0; i-- { // নতুনটা আগে
		if sess.Role != auth.RoleAdmin && !exams[i].Published {
			continue
		}
		result = append(result, exams[i])
	}

	writeJSON(w, http.StatusOK, result)
}

// POST /api/exams (admin) body: {"name":"Annual","year":2026,"startDate":"2026-12-10"}
func CreateExam(w http.ResponseWriter, r *http.Request) {
	var e Exam
	if !readJSON(w, r, &e) {
		return
	}

	e.Name = strings.TrimSpace(e.Name)
	if e.Name == "" || len(e.Name) > 50 {
		http.Error(w, "Exam name is required (max 50 characters)", http.StatusBadRequest)
		return
	}
	if e.Year < 2000 || e.Year > 2100 {
		http.Error(w, "Year is not valid", http.StatusBadRequest)
		return
	}
	if e.StartDate != "" {
		_, err := time.Parse("2006-01-02", e.StartDate)
		if err != nil {
			http.Error(w, "Start date is not valid", http.StatusBadRequest)
			return
		}
	}

	examMu.Lock()
	defer examMu.Unlock()

	for _, old := range exams {
		if strings.EqualFold(old.Name, e.Name) && old.Year == e.Year {
			http.Error(w, "This exam already exists", http.StatusConflict)
			return
		}
	}

	e.ID = examNextID
	examNextID++
	e.Published = false
	exams = append(exams, e)
	saveExams()

	writeJSON(w, http.StatusCreated, e)
}

// POST /api/exam/publish?id=2 body: {"published":true}
func PublishExam(w http.ResponseWriter, r *http.Request) {
	id, ok := getIDFromURL(r)
	if !ok {
		http.Error(w, "Valid exam ID is required", http.StatusBadRequest)
		return
	}

	var input struct {
		Published bool `json:"published"`
	}
	if !readJSON(w, r, &input) {
		return
	}

	examMu.Lock()
	defer examMu.Unlock()

	for i := range exams {
		if exams[i].ID == id {
			exams[i].Published = input.Published
			saveExams()
			w.WriteHeader(http.StatusNoContent)
			return
		}
	}

	http.Error(w, "Exam not found", http.StatusNotFound)
}

// DELETE /api/exams?id=2 (admin) - exam আর তার সব marks মুছে যায়
func DeleteExam(w http.ResponseWriter, r *http.Request) {
	id, ok := getIDFromURL(r)
	if !ok {
		http.Error(w, "Valid exam ID is required", http.StatusBadRequest)
		return
	}

	examMu.Lock()
	defer examMu.Unlock()

	for i, e := range exams {
		if e.ID == id {
			exams = append(exams[:i], exams[i+1:]...)
			saveExams()

			delete(marks, id)
			saveMarks()

			w.WriteHeader(http.StatusNoContent)
			return
		}
	}

	http.Error(w, "Exam not found", http.StatusNotFound)
}

// ---------- Grade system ----------

// gradeFor - শতাংশ দিলে grade আর point দেয় (examMu ধরা অবস্থায়)
// gradeRules বড় থেকে ছোট সাজানো থাকে
func gradeFor(percent float64) (string, float64) {
	for _, rule := range gradeRules {
		if percent >= float64(rule.MinPercent) {
			return rule.Grade, rule.Point
		}
	}
	return "F", 0
}

// gradeForGPA - GPA দিলে letter grade দেয়, যেমন 4.25 -> A (examMu ধরা অবস্থায়)
func gradeForGPA(gpa float64) string {
	for _, rule := range gradeRules {
		if gpa >= rule.Point {
			return rule.Grade
		}
	}
	return "F"
}

// GET /api/grades
func GetGrades(w http.ResponseWriter, r *http.Request) {
	examMu.Lock()
	defer examMu.Unlock()
	writeJSON(w, http.StatusOK, gradeRules)
}

// PUT /api/grades (admin) - grade-এর নিয়ম বদলানো
func SaveGrades(w http.ResponseWriter, r *http.Request) {
	var rules []GradeRule
	if !readJSON(w, r, &rules) {
		return
	}

	if len(rules) < 2 || len(rules) > 12 {
		http.Error(w, "There must be 2 to 12 grades", http.StatusBadRequest)
		return
	}

	// বড় থেকে ছোট সাজাই
	sort.Slice(rules, func(i, j int) bool {
		return rules[i].MinPercent > rules[j].MinPercent
	})

	for i, rule := range rules {
		rules[i].Grade = strings.TrimSpace(rule.Grade)

		if rules[i].Grade == "" || len(rules[i].Grade) > 5 {
			http.Error(w, "Every grade needs a short name like A+", http.StatusBadRequest)
			return
		}
		if rule.MinPercent < 0 || rule.MinPercent > 100 {
			http.Error(w, "Marks must be between 0 and 100", http.StatusBadRequest)
			return
		}
		if rule.Point < 0 || rule.Point > 5 {
			http.Error(w, "Point must be between 0 and 5", http.StatusBadRequest)
			return
		}
		if i > 0 && rule.MinPercent == rules[i-1].MinPercent {
			http.Error(w, "Two grades cannot start at the same marks", http.StatusBadRequest)
			return
		}
		if i > 0 && rule.Point > rules[i-1].Point {
			http.Error(w, "A lower grade cannot have more points", http.StatusBadRequest)
			return
		}
	}

	// সবচেয়ে নিচের grade 0 থেকে শুরু আর 0 point (fail) হতে হবে
	last := rules[len(rules)-1]
	if last.MinPercent != 0 || last.Point != 0 {
		http.Error(w, "The last grade must start at 0 marks with 0 points (fail)", http.StatusBadRequest)
		return
	}

	examMu.Lock()
	gradeRules = rules
	saveToFile(gradesFile, gradeRules)
	examMu.Unlock()

	writeJSON(w, http.StatusOK, rules)
}

// allExams - exam-এর একটা copy (examMu ধরার জন্য আলাদা function)
func allExams() []Exam {
	examMu.Lock()
	defer examMu.Unlock()

	list := []Exam{}
	list = append(list, exams...)
	return list
}
