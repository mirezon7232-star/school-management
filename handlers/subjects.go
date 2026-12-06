package handlers

import (
	"net/http"
	"strings"
)

// subjects.go - কোন class-এ কোন subject
// একই class-এর সব section-এ একই subject
const subjectsFile = "data/subjects.json"

type Subject struct {
	ID        int    `json:"id"`
	Class     string `json:"class"`
	Name      string `json:"name"`
	Code      string `json:"code"`
	FullMarks int    `json:"fullMarks"` // সাধারণত 100
	Optional  bool   `json:"optional"`  // 4th subject
	Group     string `json:"group"`     // খালি = সব group, নইলে শুধু সেই group (যেমন Science)
}

var subjects []Subject
var subjectNextID = 1

type subjectsFileData struct {
	NextID   int       `json:"nextId"`
	Subjects []Subject `json:"subjects"`
}

func LoadSubjects() error {
	var saved subjectsFileData
	err := loadFromFile(subjectsFile, &saved)
	if err != nil {
		return err
	}
	subjects = saved.Subjects
	if saved.NextID > 0 {
		subjectNextID = saved.NextID
	}
	return nil
}

func saveSubjects() {
	saveToFile(subjectsFile, subjectsFileData{NextID: subjectNextID, Subjects: subjects})
}

// subjectsOfClass - একটা class-এর সব subject (examMu ধরা অবস্থায়)
func subjectsOfClass(class string) []Subject {
	result := []Subject{}
	for _, s := range subjects {
		if strings.EqualFold(s.Class, class) {
			result = append(result, s)
		}
	}
	return result
}

// subjectsForStudent - student-এর class আর group অনুযায়ী subject (examMu ধরা অবস্থায়)
// group খালি এমন subject সবার জন্য; group দেওয়া subject শুধু সেই group-এর student-দের
func subjectsForStudent(class string, group string) []Subject {
	result := []Subject{}
	for _, s := range subjectsOfClass(class) {
		if s.Group == "" || strings.EqualFold(s.Group, group) {
			result = append(result, s)
		}
	}
	return result
}

// findSubject - examMu ধরা অবস্থায়
func findSubject(id int) (Subject, bool) {
	for _, s := range subjects {
		if s.ID == id {
			return s, true
		}
	}
	return Subject{}, false
}

// GET /api/subjects?class=Class Six
func GetSubjects(w http.ResponseWriter, r *http.Request) {
	class := strings.TrimSpace(r.URL.Query().Get("class"))

	examMu.Lock()
	defer examMu.Unlock()

	if class == "" {
		result := []Subject{}
		result = append(result, subjects...)
		writeJSON(w, http.StatusOK, result)
		return
	}

	writeJSON(w, http.StatusOK, subjectsOfClass(class))
}

// POST /api/subjects (admin)
// body: {"class":"Class Six","name":"Mathematics","code":"109","fullMarks":100,"optional":false}
func CreateSubject(w http.ResponseWriter, r *http.Request) {
	var s Subject
	if !readJSON(w, r, &s) {
		return
	}

	s.Class = strings.TrimSpace(s.Class)
	s.Name = strings.TrimSpace(s.Name)
	s.Code = strings.TrimSpace(s.Code)
	s.Group = strings.TrimSpace(s.Group)

	if s.Class == "" || s.Name == "" {
		http.Error(w, "Class and subject name are required", http.StatusBadRequest)
		return
	}
	if len(s.Class) > 50 || len(s.Name) > 60 || len(s.Code) > 10 || len(s.Group) > 30 {
		http.Error(w, "One of the fields is too long", http.StatusBadRequest)
		return
	}
	if s.FullMarks == 0 {
		s.FullMarks = 100
	}
	if s.FullMarks < 1 || s.FullMarks > 1000 {
		http.Error(w, "Full marks must be between 1 and 1000", http.StatusBadRequest)
		return
	}

	examMu.Lock()
	defer examMu.Unlock()

	optionalCount := 0
	for _, old := range subjectsOfClass(s.Class) {
		// একই নাম অন্য group-এ থাকতে পারে
		if strings.EqualFold(old.Name, s.Name) && strings.EqualFold(old.Group, s.Group) {
			http.Error(w, "This subject already exists in "+old.Class, http.StatusConflict)
			return
		}
		// 4th subject প্রতিটা group-এ একটা (group খালি হলে সবার জন্য একটা)
		if old.Optional && (old.Group == "" || s.Group == "" || strings.EqualFold(old.Group, s.Group)) {
			optionalCount++
		}
	}
	if s.Optional && optionalCount > 0 {
		http.Error(w, "A class can have only one optional (4th) subject", http.StatusConflict)
		return
	}

	s.ID = subjectNextID
	subjectNextID++
	subjects = append(subjects, s)
	saveSubjects()

	writeJSON(w, http.StatusCreated, s)
}

// DELETE /api/subjects?id=3 (admin) - subject আর তার marks মুছে যায়
func DeleteSubject(w http.ResponseWriter, r *http.Request) {
	id, ok := getIDFromURL(r)
	if !ok {
		http.Error(w, "Valid subject ID is required", http.StatusBadRequest)
		return
	}

	examMu.Lock()
	defer examMu.Unlock()

	for i, s := range subjects {
		if s.ID == id {
			subjects = append(subjects[:i], subjects[i+1:]...)
			saveSubjects()

			// সব exam থেকে এই subject-এর marks মুছি
			for _, byStudent := range marks {
				for _, bySubject := range byStudent {
					delete(bySubject, id)
				}
			}
			saveMarks()

			w.WriteHeader(http.StatusNoContent)
			return
		}
	}

	http.Error(w, "Subject not found", http.StatusNotFound)
}
