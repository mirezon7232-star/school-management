package handlers

import (
	"net/http"
	"strings"

	"school-management/models"
)

// validateGuardian - অভিভাবকের তথ্য ঠিক আছে কিনা
func validateGuardian(g *models.GuardianInfo) string {
	g.FatherName = strings.TrimSpace(g.FatherName)
	g.MotherName = strings.TrimSpace(g.MotherName)
	g.Relation = strings.TrimSpace(g.Relation)
	g.Phone = strings.TrimSpace(g.Phone)
	g.Occupation = strings.TrimSpace(g.Occupation)

	if len(g.FatherName) > 100 || len(g.MotherName) > 100 || len(g.Relation) > 30 ||
		len(g.Phone) > 20 || len(g.Occupation) > 60 {
		return "One of the guardian fields is too long"
	}
	return ""
}

// একটা লাইন: কোন student-এর অভিভাবক কে
type guardianRow struct {
	StudentID    int                 `json:"studentId"`
	StudentName  string              `json:"studentName"`
	Class        string              `json:"class"`
	Section      string              `json:"section"`
	Roll         int                 `json:"roll"`
	GuardianName string              `json:"guardianName"`
	GuardianInfo models.GuardianInfo `json:"guardianInfo"`
}

// GET /api/guardians (admin) - সব অভিভাবকের তালিকা (ফোন নম্বরের খাতা)
func GetGuardians(w http.ResponseWriter, r *http.Request) {
	result := []guardianRow{}

	for _, s := range getAllStudents() {
		result = append(result, guardianRow{
			StudentID:    s.ID,
			StudentName:  s.Name,
			Class:        s.Class,
			Section:      s.Section,
			Roll:         s.Roll,
			GuardianName: s.Guardian,
			GuardianInfo: s.GuardianInfo,
		})
	}

	writeJSON(w, http.StatusOK, result)
}

// PUT /api/student/guardian?id=3 (admin) - শুধু অভিভাবকের তথ্য বদলানো
func UpdateGuardian(w http.ResponseWriter, r *http.Request) {
	id, ok := getIDFromURL(r)
	if !ok {
		http.Error(w, "Valid student ID is required", http.StatusBadRequest)
		return
	}

	var input struct {
		GuardianName string              `json:"guardianName"`
		GuardianInfo models.GuardianInfo `json:"guardianInfo"`
	}
	if !readJSON(w, r, &input) {
		return
	}

	input.GuardianName = strings.TrimSpace(input.GuardianName)
	if len(input.GuardianName) > 100 {
		http.Error(w, "Guardian name is too long", http.StatusBadRequest)
		return
	}
	if msg := validateGuardian(&input.GuardianInfo); msg != "" {
		http.Error(w, msg, http.StatusBadRequest)
		return
	}

	studentsMu.Lock()
	defer studentsMu.Unlock()

	for i := range students {
		if students[i].ID == id {
			students[i].Guardian = input.GuardianName
			students[i].GuardianInfo = input.GuardianInfo
			saveStudents()

			w.WriteHeader(http.StatusNoContent)
			return
		}
	}

	http.Error(w, "Student not found", http.StatusNotFound)
}
