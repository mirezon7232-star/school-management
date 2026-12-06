package handlers

import (
	"net/http"
	"strings"
	"sync"

	"school-management/auth"
)

// sections.go - Section management
// একটা class-এ কয়েকটা section (A, B ...), প্রতিটার আসন সংখ্যা, রুম আর class teacher
const sectionsFile = "data/sections.json"

type Section struct {
	ID           int    `json:"id"`
	Class        string `json:"class"`
	Name         string `json:"name"`         // যেমন "A"
	Capacity     int    `json:"capacity"`     // কতজন বসতে পারে (0 = সীমা নেই)
	Room         string `json:"room"`         // যেমন "204"
	ClassTeacher string `json:"classTeacher"` // teacher-এর username
}

var sections []Section
var sectionNextID = 1
var sectionMu sync.Mutex

type sectionsFileData struct {
	NextID   int       `json:"nextId"`
	Sections []Section `json:"sections"`
}

func LoadSections() error {
	var saved sectionsFileData
	err := loadFromFile(sectionsFile, &saved)
	if err != nil {
		return err
	}
	sections = saved.Sections
	if saved.NextID > 0 {
		sectionNextID = saved.NextID
	}
	return nil
}

func saveSections() {
	saveToFile(sectionsFile, sectionsFileData{NextID: sectionNextID, Sections: sections})
}

// sectionIsFull - এই section-এ আর জায়গা আছে কিনা
// studentsMu ধরা অবস্থায় call করতে হবে (students সরাসরি পড়ে)
// excludeID = যে student-কে edit করা হচ্ছে (তাকে গুনব না)
func sectionIsFull(class string, section string, excludeID int) bool {
	sectionMu.Lock()
	capacity := 0
	for _, s := range sections {
		if strings.EqualFold(s.Class, class) && strings.EqualFold(s.Name, section) {
			capacity = s.Capacity
		}
	}
	sectionMu.Unlock()

	if capacity == 0 {
		return false // সীমা নেই
	}

	count := 0
	for _, s := range students {
		if s.ID != excludeID && strings.EqualFold(s.Class, class) && strings.EqualFold(s.Section, section) {
			count++
		}
	}
	return count >= capacity
}

// GET /api/sections?class=Class Six - section, কতজন student, class teacher-এর নাম সহ
func GetSections(w http.ResponseWriter, r *http.Request) {
	class := strings.TrimSpace(r.URL.Query().Get("class"))
	allStudents := getAllStudents()
	allTeachers := auth.Teachers()

	type sectionRow struct {
		Section
		Students    int    `json:"students"`
		TeacherName string `json:"teacherName"`
	}

	sectionMu.Lock()
	defer sectionMu.Unlock()

	result := []sectionRow{}
	for _, sec := range sections {
		if class != "" && !strings.EqualFold(sec.Class, class) {
			continue
		}

		row := sectionRow{Section: sec}
		for _, s := range allStudents {
			if strings.EqualFold(s.Class, sec.Class) && strings.EqualFold(s.Section, sec.Name) {
				row.Students++
			}
		}
		for _, t := range allTeachers {
			if t.Username == sec.ClassTeacher {
				row.TeacherName = t.Name
			}
		}
		result = append(result, row)
	}

	writeJSON(w, http.StatusOK, result)
}

// POST /api/sections (admin)
// body: {"class":"Class Six","name":"A","capacity":40,"room":"101","classTeacher":"shahana"}
func CreateSection(w http.ResponseWriter, r *http.Request) {
	var sec Section
	if !readJSON(w, r, &sec) {
		return
	}

	sec.Class = strings.TrimSpace(sec.Class)
	sec.Name = strings.TrimSpace(sec.Name)
	sec.Room = strings.TrimSpace(sec.Room)
	sec.ClassTeacher = strings.ToLower(strings.TrimSpace(sec.ClassTeacher))

	if sec.Class == "" || sec.Name == "" {
		http.Error(w, "Class and section name are required", http.StatusBadRequest)
		return
	}
	if len(sec.Name) > 20 || len(sec.Room) > 30 {
		http.Error(w, "One of the fields is too long", http.StatusBadRequest)
		return
	}
	if sec.Capacity < 0 || sec.Capacity > 500 {
		http.Error(w, "Capacity must be between 0 and 500", http.StatusBadRequest)
		return
	}
	if sec.ClassTeacher != "" {
		_, found := findTeacher(sec.ClassTeacher)
		if !found {
			http.Error(w, "Class teacher not found", http.StatusBadRequest)
			return
		}
	}

	sectionMu.Lock()
	defer sectionMu.Unlock()

	for _, old := range sections {
		if strings.EqualFold(old.Class, sec.Class) && strings.EqualFold(old.Name, sec.Name) {
			http.Error(w, "This section already exists", http.StatusConflict)
			return
		}
	}

	sec.ID = sectionNextID
	sectionNextID++
	sections = append(sections, sec)
	saveSections()

	addClassIfNew(sec.Class)
	writeJSON(w, http.StatusCreated, sec)
}

// DELETE /api/sections?id=3 (admin) - student থাকলে মোছা যাবে না
func DeleteSection(w http.ResponseWriter, r *http.Request) {
	id, ok := getIDFromURL(r)
	if !ok {
		http.Error(w, "Valid section ID is required", http.StatusBadRequest)
		return
	}

	allStudents := getAllStudents()

	sectionMu.Lock()
	defer sectionMu.Unlock()

	for i, sec := range sections {
		if sec.ID != id {
			continue
		}

		for _, s := range allStudents {
			if strings.EqualFold(s.Class, sec.Class) && strings.EqualFold(s.Section, sec.Name) {
				http.Error(w, "This section still has students. Move them first", http.StatusConflict)
				return
			}
		}

		sections = append(sections[:i], sections[i+1:]...)
		saveSections()

		w.WriteHeader(http.StatusNoContent)
		return
	}

	http.Error(w, "Section not found", http.StatusNotFound)
}

// ---------- Class teacher ----------

// isClassTeacherOf - এই teacher কি এই class আর section-এর class teacher
func isClassTeacherOf(username string, class string, section string) bool {
	sectionMu.Lock()
	defer sectionMu.Unlock()

	for _, s := range sections {
		if s.ClassTeacher == username && strings.EqualFold(s.Class, class) && strings.EqualFold(s.Name, section) {
			return true
		}
	}
	return false
}

// GET /api/my-sections - যে section গুলোর হাজিরা নেওয়া যাবে
// teacher: শুধু যেগুলোর class teacher; main admin: সব section
func GetMySections(w http.ResponseWriter, r *http.Request) {
	sess, _ := auth.CurrentSession(r)

	sectionMu.Lock()
	defer sectionMu.Unlock()

	list := []Section{}
	for _, s := range sections {
		if sess.Owner || s.ClassTeacher == sess.Username {
			list = append(list, s)
		}
	}

	writeJSON(w, http.StatusOK, list)
}
