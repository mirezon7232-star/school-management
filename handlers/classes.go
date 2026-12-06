package handlers

import (
	"net/http"
	"strings"
	"sync"
)

// Class list - dashboard-এর "Total class" এখান থেকে আসে
const classesFile = "data/classes.json"

type ClassInfo struct {
	Name  string `json:"name"`
	Level string `json:"level"` // Pre-primary, Primary, Secondary, Higher Secondary, Other
}

var classList []ClassInfo
var classMu sync.Mutex

// প্রথমবার চালালে এই class গুলো দিয়ে শুরু হবে
var defaultClasses = []ClassInfo{
	{"Class Six", "Secondary"},
	{"Class Seven", "Secondary"},
	{"Class Eight", "Secondary"},
	{"Class Nine", "Secondary"},
	{"Class Ten", "Secondary"},
}

func LoadClasses() error {
	err := loadFromFile(classesFile, &classList)
	if err != nil {
		return err
	}

	// file ছিল না, তাই default list দিয়ে শুরু
	if classList == nil {
		classList = defaultClasses
		saveToFile(classesFile, classList)
	}
	return nil
}

func countClasses() int {
	classMu.Lock()
	defer classMu.Unlock()
	return len(classList)
}

// addClassIfNew - student-এর class list-এ না থাকলে যোগ করে
func addClassIfNew(name string) {
	name = strings.TrimSpace(name)
	if name == "" {
		return
	}

	classMu.Lock()
	defer classMu.Unlock()

	for _, c := range classList {
		if strings.EqualFold(c.Name, name) {
			return // আগে থেকেই আছে
		}
	}

	classList = append(classList, ClassInfo{Name: name, Level: "Other"})
	saveToFile(classesFile, classList)
}

// GET /api/classes - প্রতিটা class-এ কতজন student আছে সেটাও পাঠায়
func GetClasses(w http.ResponseWriter, r *http.Request) {
	type classRow struct {
		Name     string `json:"name"`
		Level    string `json:"level"`
		Students int    `json:"students"`
	}

	// আগে students নেই, তারপর classMu ধরি
	allStudents := getAllStudents()

	classMu.Lock()
	defer classMu.Unlock()

	result := []classRow{}
	for _, c := range classList {
		count := 0
		for _, s := range allStudents {
			if strings.EqualFold(s.Class, c.Name) {
				count++
			}
		}
		result = append(result, classRow{Name: c.Name, Level: c.Level, Students: count})
	}

	writeJSON(w, http.StatusOK, result)
}

// POST /api/classes (admin)
func CreateClass(w http.ResponseWriter, r *http.Request) {
	var newClass ClassInfo
	if !readJSON(w, r, &newClass) {
		return
	}

	newClass.Name = strings.TrimSpace(newClass.Name)
	if newClass.Level == "" {
		newClass.Level = "Other"
	}
	if newClass.Name == "" || len(newClass.Name) > 50 || len(newClass.Level) > 30 {
		http.Error(w, "Class name is required (max 50 characters)", http.StatusBadRequest)
		return
	}

	classMu.Lock()
	defer classMu.Unlock()

	for _, c := range classList {
		if strings.EqualFold(c.Name, newClass.Name) {
			http.Error(w, "This class already exists", http.StatusConflict)
			return
		}
	}

	classList = append(classList, newClass)
	saveToFile(classesFile, classList)

	writeJSON(w, http.StatusCreated, newClass)
}

// DELETE /api/classes?name=Class Six (admin)
// যে class-এ student আছে সেটা মুছতে দেই না
func DeleteClass(w http.ResponseWriter, r *http.Request) {
	name := strings.TrimSpace(r.URL.Query().Get("name"))

	for _, s := range getAllStudents() {
		if strings.EqualFold(s.Class, name) {
			http.Error(w, "This class still has students. Move or remove them first", http.StatusConflict)
			return
		}
	}

	classMu.Lock()
	defer classMu.Unlock()

	for i, c := range classList {
		if strings.EqualFold(c.Name, name) {
			classList = append(classList[:i], classList[i+1:]...)
			saveToFile(classesFile, classList)
			w.WriteHeader(http.StatusNoContent)
			return
		}
	}

	http.Error(w, "Class not found", http.StatusNotFound)
}
