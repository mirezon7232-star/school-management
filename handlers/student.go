package handlers

import (
	"encoding/json"
	"net/http"
	"regexp"
	"strconv"
	"strings"
	"sync"

	"school-management/auth"
	"school-management/models"
)

var (
	students   = make([]models.Student, 0)
	nextID     = 1
	studentsMu sync.RWMutex
)

func writeJSON(w http.ResponseWriter, status int, data interface{}) {
	w.Header().Set("Content-Type", "application/json")
	w.WriteHeader(status)
	json.NewEncoder(w).Encode(data)
}

func readJSON(w http.ResponseWriter, r *http.Request, dst interface{}) bool {
	r.Body = http.MaxBytesReader(w, r.Body, 8192)
	if err := json.NewDecoder(r.Body).Decode(dst); err != nil {
		http.Error(w, "Invalid JSON", http.StatusBadRequest)
		return false
	}
	return true
}

func getIDFromURL(r *http.Request) (int, bool) {
	id, err := strconv.Atoi(r.URL.Query().Get("id"))
	if err != nil || id <= 0 {
		return 0, false
	}
	return id, true
}

func validateStudent(s *models.Student) string {
	s.Name = strings.TrimSpace(s.Name)
	s.Class = strings.TrimSpace(s.Class)
	s.Guardian = strings.TrimSpace(s.Guardian)
	s.RegNo = strings.TrimSpace(s.RegNo)

	if s.Name == "" {
		return "Name is required"
	}
	if !regNoRe.MatchString(s.RegNo) {
		return "Registration number is required (3-30 letters or numbers)"
	}
	if s.Roll <= 0 {
		return "Roll must be a positive number"
	}
	if s.Class == "" {
		return "Class is required"
	}

	// শুধু Class 6-10 আর Section A, B, C (school_classes.go)
	class, ok := fixClassName(s.Class)
	if !ok {
		return "Class must be Class 6, 7, 8, 9 or 10"
	}
	s.Class = class

	section, ok := fixSection(s.Section)
	if !ok {
		return "Section must be A, B or C"
	}
	s.Section = section
	if len(s.Name) > 100 || len(s.Class) > 50 || len(s.Guardian) > 100 {
		return "One of the fields is too long"
	}

	// বাকি তথ্য check (student_details.go তে আছে)
	if msg := validateStudentDetails(s); msg != "" {
		return msg
	}
	return ""
}

var regNoRe = regexp.MustCompile(`^[A-Za-z0-9/-]{3,30}$`)

// একই reg no দুইজনের হতে পারবে না
func regNoExists(regNo string, excludeID int) bool {
	for _, s := range students {
		if s.ID != excludeID && strings.EqualFold(s.RegNo, regNo) {
			return true
		}
	}
	return false
}

// section-ও দেখি - Class Six (A) আর Class Six (B) তে একই roll থাকতে পারে
func rollExists(roll int, class string, section string, excludeID int) bool {
	for _, s := range students {
		if s.ID != excludeID && s.Roll == roll && strings.EqualFold(s.Class, class) && strings.EqualFold(s.Section, section) {
			return true
		}
	}
	return false
}

func viewFor(s models.Student, sess auth.Session) models.StudentView {
	full := models.StudentView{
		ID: s.ID, Name: s.Name, Roll: s.Roll,
		Class: s.Class, Guardian: s.Guardian, Username: s.Username,
		RegNo: s.RegNo,
	}
	full.NameBangla = s.NameBangla
	full.Religion = s.Religion

	// বাকি তথ্য full view-তে যোগ
	full.Section = s.Section
	full.Gender = s.Gender
	full.DateOfBirth = s.DateOfBirth
	full.BloodGroup = s.BloodGroup
	full.Phone = s.Phone
	full.Address = s.Address
	full.AdmissionDate = s.AdmissionDate
	full.Group = s.Group
	guardianInfo := s.GuardianInfo
	full.GuardianInfo = &guardianInfo

	if sess.Role == auth.RoleAdmin {
		return full
	}
	if sess.StudentID == s.ID {
		full.Own = true
		return full
	}
	return models.StudentView{ID: s.ID, Name: s.Name, Roll: s.Roll}
}

func GetStudents(w http.ResponseWriter, r *http.Request) {
	sess, ok := auth.CurrentSession(r)
	if !ok {
		http.Error(w, "Please log in", http.StatusUnauthorized)
		return
	}

	studentsMu.RLock()
	defer studentsMu.RUnlock()

	out := make([]models.StudentView, 0, len(students))
	for _, s := range students {
		out = append(out, viewFor(s, sess))
	}
	writeJSON(w, http.StatusOK, out)
}

func CreateStudent(w http.ResponseWriter, r *http.Request) {
	sess, ok := auth.CurrentSession(r)
	if !ok {
		http.Error(w, "Please log in", http.StatusUnauthorized)
		return
	}

	var student models.Student
	if !readJSON(w, r, &student) {
		return
	}

	if msg := validateStudent(&student); msg != "" {
		http.Error(w, msg, http.StatusBadRequest)
		return
	}

	studentsMu.Lock()
	defer studentsMu.Unlock()

	if rollExists(student.Roll, student.Class, student.Section, 0) {
		http.Error(w, "This roll already exists in this class", http.StatusConflict)
		return
	}
	if regNoExists(student.RegNo, 0) {
		http.Error(w, "This registration number is already used", http.StatusConflict)
		return
	}
	// section-এ জায়গা আছে কিনা
	if sectionIsFull(student.Class, student.Section, 0) {
		http.Error(w, "Section "+student.Section+" of "+student.Class+" is full", http.StatusConflict)
		return
	}

	// login: username = নাম, password = reg no
	username, err := auth.AddStudentAccount(nextID, student.Name, student.RegNo)
	if err != nil {
		http.Error(w, "Could not create the student login", http.StatusInternalServerError)
		return
	}

	student.ID = nextID
	student.Username = username
	nextID++
	students = append(students, student)
	saveStudents()
	addClassIfNew(student.Class)

	writeJSON(w, http.StatusCreated, models.CreatedStudent{
		StudentView: viewFor(student, sess),
		Password:    student.RegNo,
	})
}

func GetStudentByID(w http.ResponseWriter, r *http.Request) {
	sess, ok := auth.CurrentSession(r)
	if !ok {
		http.Error(w, "Please log in", http.StatusUnauthorized)
		return
	}

	id, ok := getIDFromURL(r)
	if !ok {
		http.Error(w, "Valid student ID is required", http.StatusBadRequest)
		return
	}

	studentsMu.RLock()
	defer studentsMu.RUnlock()

	for _, student := range students {
		if student.ID == id {
			writeJSON(w, http.StatusOK, viewFor(student, sess))
			return
		}
	}

	http.Error(w, "Student not found", http.StatusNotFound)
}

func UpdateStudent(w http.ResponseWriter, r *http.Request) {
	sess, ok := auth.CurrentSession(r)
	if !ok {
		http.Error(w, "Please log in", http.StatusUnauthorized)
		return
	}

	id, ok := getIDFromURL(r)
	if !ok {
		http.Error(w, "Valid student ID is required", http.StatusBadRequest)
		return
	}

	var updated models.Student
	if !readJSON(w, r, &updated) {
		return
	}

	if msg := validateStudent(&updated); msg != "" {
		http.Error(w, msg, http.StatusBadRequest)
		return
	}

	studentsMu.Lock()
	defer studentsMu.Unlock()

	for i, student := range students {
		if student.ID == id {
			if rollExists(updated.Roll, updated.Class, updated.Section, id) {
				http.Error(w, "This roll already exists in this class", http.StatusConflict)
				return
			}
			if regNoExists(updated.RegNo, id) {
				http.Error(w, "This registration number is already used", http.StatusConflict)
				return
			}
			// অন্য section-এ নিলে সেখানে জায়গা আছে কিনা
			if sectionIsFull(updated.Class, updated.Section, id) {
				http.Error(w, "Section "+updated.Section+" of "+updated.Class+" is full", http.StatusConflict)
				return
			}

			updated.ID = id
			updated.Username = student.Username // login নাম browser থেকে বদলানো যাবে না
			if updated.AdmissionDate == "" {
				updated.AdmissionDate = student.AdmissionDate // আগের তারিখ রাখি
			}
			students[i] = updated
			auth.RenameUser(updated.Username, updated.Name)

			// reg no বদলালে password-ও নতুন reg no
			if updated.RegNo != student.RegNo {
				auth.SetPassword(updated.Username, updated.RegNo)
			}
			saveStudents()
			addClassIfNew(updated.Class)

			writeJSON(w, http.StatusOK, viewFor(updated, sess))
			return
		}
	}

	http.Error(w, "Student not found", http.StatusNotFound)
}

// DELETE /api/student?id=1 : Student Delete করা (admin only), login ও মুছে যায়
func DeleteStudent(w http.ResponseWriter, r *http.Request) {
	id, ok := getIDFromURL(r)
	if !ok {
		http.Error(w, "Valid student ID is required", http.StatusBadRequest)
		return
	}

	studentsMu.Lock()
	defer studentsMu.Unlock()

	for i, student := range students {
		if student.ID == id {
			students = append(students[:i], students[i+1:]...)
			auth.RemoveUser(student.Username)
			saveStudents()
			w.WriteHeader(http.StatusNoContent)
			return
		}
	}

	http.Error(w, "Student not found", http.StatusNotFound)
}
