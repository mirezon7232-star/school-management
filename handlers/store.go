package handlers

import (
	"encoding/json"
	"log"
	"os"
	"time"

	"school-management/models"
)

// loadFromFile - JSON file পড়ে v-এর মধ্যে বসায়
// file না থাকলে কিছু করে না (প্রথমবার চালালে file থাকে না)
func loadFromFile(fileName string, v interface{}) error {
	data, err := os.ReadFile(fileName)
	if err != nil {
		if os.IsNotExist(err) {
			return nil
		}
		return err
	}

	return json.Unmarshal(data, v)
}

// saveToFile - v কে JSON বানিয়ে file-এ লেখে
func saveToFile(fileName string, v interface{}) {
	data, err := json.MarshalIndent(v, "", "  ")
	if err != nil {
		log.Println("Could not save", fileName, err)
		return
	}

	os.MkdirAll("data", 0755)

	err = os.WriteFile(fileName, data, 0600)
	if err != nil {
		log.Println("Could not save", fileName, err)
	}
}

// আজকের তারিখ, যেমন 2026-12-01
func today() string {
	return time.Now().Format("2006-01-02")
}

// এই মাস, যেমন 2026-12
func thisMonth() string {
	return time.Now().Format("2006-01")
}

// getAllStudents - students list-এর একটা copy দেয়
// মনে রাখো: studentsMu ধরা অবস্থায় এটা call করা যাবে না
func getAllStudents() []models.Student {
	studentsMu.RLock()
	defer studentsMu.RUnlock()

	list := make([]models.Student, len(students))
	copy(list, students)
	return list
}

// findStudent - id দিয়ে একজন student খোঁজে
func findStudent(id int) (models.Student, bool) {
	for _, s := range getAllStudents() {
		if s.ID == id {
			return s, true
		}
	}
	return models.Student{}, false
}

// findStudentByUsername - login username দিয়ে student খোঁজে
func findStudentByUsername(username string) (models.Student, bool) {
	studentsMu.RLock()
	defer studentsMu.RUnlock()

	for _, s := range students {
		if s.Username == username {
			return s, true
		}
	}
	return models.Student{}, false
}
