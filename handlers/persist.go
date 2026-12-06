package handlers

import "school-management/models"

const studentsFile = "data/students.json"

// file-এ যা save হবে
type studentsFileData struct {
	NextID   int              `json:"nextId"`
	Students []models.Student `json:"students"`
}

// LoadStudents - server চালু হওয়ার সময় একবার call হয়
func LoadStudents() error {
	var saved studentsFileData

	err := loadFromFile(studentsFile, &saved)
	if err != nil {
		return err
	}

	if saved.Students != nil {
		students = saved.Students
	}
	if saved.NextID > 0 {
		nextID = saved.NextID
	}
	return nil
}

// saveStudents - student add/edit/delete এর পরে call হয়
// studentsMu.Lock() ধরা অবস্থায় call করতে হবে
func saveStudents() {
	saveToFile(studentsFile, studentsFileData{
		NextID:   nextID,
		Students: students,
	})
}
