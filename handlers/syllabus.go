package handlers

import (
	"net/http"
	"strconv"
	"strings"
	"sync"

	"school-management/auth"
)

// syllabus.go - কোন class-এ কোন subject-এ কী পড়ানো হবে (exam অনুযায়ী)
const syllabusFile = "data/syllabus.json"

type SyllabusItem struct {
	ID       int    `json:"id"`
	Class    string `json:"class"`
	Subject  string `json:"subject"`
	ExamID   int    `json:"examId"`   // 0 = পুরো বছরের জন্য
	ExamName string `json:"examName"` // দেখানোর জন্য
	Topics   string `json:"topics"`   // অধ্যায়/বিষয়, প্রতি লাইনে একটা
	AddedOn  string `json:"addedOn"`
	AddedBy  string `json:"addedBy"`
}

var syllabus []SyllabusItem
var syllabusNextID = 1
var syllabusMu sync.Mutex

type syllabusFileData struct {
	NextID int            `json:"nextId"`
	Items  []SyllabusItem `json:"items"`
}

func LoadSyllabus() error {
	var saved syllabusFileData
	err := loadFromFile(syllabusFile, &saved)
	if err != nil {
		return err
	}
	syllabus = saved.Items
	if saved.NextID > 0 {
		syllabusNextID = saved.NextID
	}
	return nil
}

func saveSyllabus() {
	saveToFile(syllabusFile, syllabusFileData{NextID: syllabusNextID, Items: syllabus})
}

// GET /api/syllabus?class=Class Six
// student হলে সবসময় নিজের class-এর
func GetSyllabus(w http.ResponseWriter, r *http.Request) {
	sess, _ := auth.CurrentSession(r)
	class := strings.TrimSpace(r.URL.Query().Get("class"))

	if sess.Role != auth.RoleAdmin {
		student, found := findStudent(sess.StudentID)
		if !found {
			writeJSON(w, http.StatusOK, []SyllabusItem{})
			return
		}
		class = student.Class
	}

	syllabusMu.Lock()
	defer syllabusMu.Unlock()

	result := []SyllabusItem{}
	for _, item := range syllabus {
		if class == "" || strings.EqualFold(item.Class, class) {
			result = append(result, item)
		}
	}
	writeJSON(w, http.StatusOK, result)
}

// POST /api/syllabus (admin)
// body: {"class":"Class Six","subject":"Mathematics","examId":1,"topics":"Chapter 1: ...\nChapter 2: ..."}
func CreateSyllabus(w http.ResponseWriter, r *http.Request) {
	sess, _ := auth.CurrentSession(r)

	var item SyllabusItem
	if !readJSON(w, r, &item) {
		return
	}

	item.Class = strings.TrimSpace(item.Class)
	item.Subject = strings.TrimSpace(item.Subject)
	item.Topics = strings.TrimSpace(item.Topics)

	if item.Class == "" || item.Subject == "" || item.Topics == "" {
		http.Error(w, "Class, subject and topics are required", http.StatusBadRequest)
		return
	}
	if len(item.Subject) > 60 || len(item.Topics) > 4000 {
		http.Error(w, "Topics are too long (max 4000 characters)", http.StatusBadRequest)
		return
	}

	item.ExamName = "Whole year"
	if item.ExamID != 0 {
		found := false
		for _, e := range allExams() {
			if e.ID == item.ExamID {
				item.ExamName = e.Name + " " + strconv.Itoa(e.Year)
				found = true
			}
		}
		if !found {
			http.Error(w, "Exam not found", http.StatusBadRequest)
			return
		}
	}

	item.AddedOn = today()
	item.AddedBy = sess.Name

	syllabusMu.Lock()
	defer syllabusMu.Unlock()

	// একই class, subject আর exam-এর syllabus আগে থাকলে নতুনটা দিয়ে বদলে দেই
	for i := range syllabus {
		if strings.EqualFold(syllabus[i].Class, item.Class) && strings.EqualFold(syllabus[i].Subject, item.Subject) &&
			syllabus[i].ExamID == item.ExamID {
			item.ID = syllabus[i].ID
			syllabus[i] = item
			saveSyllabus()
			writeJSON(w, http.StatusOK, item)
			return
		}
	}

	item.ID = syllabusNextID
	syllabusNextID++
	syllabus = append(syllabus, item)
	saveSyllabus()

	writeJSON(w, http.StatusCreated, item)
}

// DELETE /api/syllabus?id=3 (admin)
func DeleteSyllabus(w http.ResponseWriter, r *http.Request) {
	id, ok := getIDFromURL(r)
	if !ok {
		http.Error(w, "Valid syllabus ID is required", http.StatusBadRequest)
		return
	}

	syllabusMu.Lock()
	defer syllabusMu.Unlock()

	for i, item := range syllabus {
		if item.ID == id {
			syllabus = append(syllabus[:i], syllabus[i+1:]...)
			saveSyllabus()
			w.WriteHeader(http.StatusNoContent)
			return
		}
	}

	http.Error(w, "Syllabus not found", http.StatusNotFound)
}
