package handlers

import (
	"net/http"
	"strings"
	"sync"

	"school-management/auth"
	"school-management/models"
)

// Admission - ভর্তির আবেদন
// বাইরের যে কেউ website থেকে আবেদন করবে (login লাগবে না),
// তারপর admin approve করলে সে student হয়ে যাবে
const admissionsFile = "data/admissions.json"

type Application struct {
	ID             int                 `json:"id"`
	Name           string              `json:"name"`
	Class          string              `json:"class"` // কোন class-এ ভর্তি হতে চায়
	Gender         string              `json:"gender"`
	DateOfBirth    string              `json:"dateOfBirth"`
	Phone          string              `json:"phone"`
	Address        string              `json:"address"`
	PreviousSchool string              `json:"previousSchool"`
	GuardianName   string              `json:"guardianName"`
	GuardianInfo   models.GuardianInfo `json:"guardianInfo"`

	Status    string `json:"status"` // pending, approved, rejected
	AppliedOn string `json:"appliedOn"`
	StudentID int    `json:"studentId,omitempty"` // approve হলে নতুন student-এর id
}

var applications []Application
var applicationNextID = 1
var admissionMu sync.Mutex

type admissionsFileData struct {
	NextID       int           `json:"nextId"`
	Applications []Application `json:"applications"`
}

func LoadAdmissions() error {
	var saved admissionsFileData

	err := loadFromFile(admissionsFile, &saved)
	if err != nil {
		return err
	}

	applications = saved.Applications
	if saved.NextID > 0 {
		applicationNextID = saved.NextID
	}
	return nil
}

func saveAdmissions() {
	saveToFile(admissionsFile, admissionsFileData{NextID: applicationNextID, Applications: applications})
}

// POST /api/admission/apply - login ছাড়াই আবেদন
func ApplyForAdmission(w http.ResponseWriter, r *http.Request) {
	var app Application
	if !readJSON(w, r, &app) {
		return
	}

	app.Name = strings.TrimSpace(app.Name)
	app.Class = strings.TrimSpace(app.Class)
	app.PreviousSchool = strings.TrimSpace(app.PreviousSchool)
	app.GuardianName = strings.TrimSpace(app.GuardianName)

	if app.Name == "" || app.Class == "" || app.GuardianName == "" {
		http.Error(w, "Name, class and guardian name are required", http.StatusBadRequest)
		return
	}
	if len(app.Name) > 100 || len(app.Class) > 50 || len(app.PreviousSchool) > 100 || len(app.GuardianName) > 100 {
		http.Error(w, "One of the fields is too long", http.StatusBadRequest)
		return
	}

	// বাকি field গুলো student-এর নিয়মেই check করি
	temp := models.Student{
		Gender:       app.Gender,
		DateOfBirth:  app.DateOfBirth,
		Phone:        app.Phone,
		Address:      app.Address,
		GuardianInfo: app.GuardianInfo,
	}
	if msg := validateStudentDetails(&temp); msg != "" {
		http.Error(w, msg, http.StatusBadRequest)
		return
	}
	app.Gender = temp.Gender
	app.DateOfBirth = temp.DateOfBirth
	app.Phone = temp.Phone
	app.Address = temp.Address
	app.GuardianInfo = temp.GuardianInfo

	if app.GuardianInfo.Phone == "" {
		http.Error(w, "Guardian phone number is required", http.StatusBadRequest)
		return
	}

	admissionMu.Lock()
	defer admissionMu.Unlock()

	// কেউ যেন হাজার হাজার ভুয়া আবেদন দিয়ে disk ভরে না ফেলে
	pending := 0
	for _, a := range applications {
		if a.Status == "pending" {
			pending++
		}
	}
	if pending >= 500 {
		http.Error(w, "Too many applications are waiting. Please try again later", http.StatusServiceUnavailable)
		return
	}

	app.ID = applicationNextID
	applicationNextID++
	app.Status = "pending"
	app.AppliedOn = today()
	app.StudentID = 0

	applications = append(applications, app)
	saveAdmissions()

	writeJSON(w, http.StatusCreated, map[string]int{"applicationId": app.ID})
}

// GET /api/admissions?status=pending (admin)
func GetAdmissions(w http.ResponseWriter, r *http.Request) {
	status := r.URL.Query().Get("status")

	admissionMu.Lock()
	defer admissionMu.Unlock()

	result := []Application{}

	// আবেদন আগে
	for i := len(applications) - 1; i >= 0; i-- {
		if status == "" || applications[i].Status == status {
			result = append(result, applications[i])
		}
	}

	writeJSON(w, http.StatusOK, result)
}

// POST /api/admission/approve?id=5 (admin)
// body: {"roll": 12, "section": "A"}
// আবেদনকারী student হয়ে যায়, আর login তৈরি হয়
func ApproveAdmission(w http.ResponseWriter, r *http.Request) {
	sess, _ := auth.CurrentSession(r)

	id, ok := getIDFromURL(r)
	if !ok {
		http.Error(w, "Valid application ID is required", http.StatusBadRequest)
		return
	}

	var input struct {
		Roll    int    `json:"roll"`
		Section string `json:"section"`
		RegNo   string `json:"regNo"`
	}
	if !readJSON(w, r, &input) {
		return
	}

	admissionMu.Lock()
	defer admissionMu.Unlock()

	// আবেদনটা খুঁজি
	index := -1
	for i := range applications {
		if applications[i].ID == id {
			index = i
		}
	}
	if index == -1 {
		http.Error(w, "Application not found", http.StatusNotFound)
		return
	}
	if applications[index].Status != "pending" {
		http.Error(w, "This application is already "+applications[index].Status, http.StatusConflict)
		return
	}

	app := applications[index]

	student := models.Student{
		Name:         app.Name,
		Roll:         input.Roll,
		Class:        app.Class,
		Section:      input.Section,
		RegNo:        input.RegNo,
		Guardian:     app.GuardianName,
		Gender:       app.Gender,
		DateOfBirth:  app.DateOfBirth,
		Phone:        app.Phone,
		Address:      app.Address,
		GuardianInfo: app.GuardianInfo,
	}
	if msg := validateStudent(&student); msg != "" {
		http.Error(w, msg, http.StatusBadRequest)
		return
	}

	// student যোগ করা (CreateStudent-এর মতোই)
	studentsMu.Lock()

	if rollExists(student.Roll, student.Class, student.Section, 0) {
		studentsMu.Unlock()
		http.Error(w, "This roll already exists in this class", http.StatusConflict)
		return
	}
	if regNoExists(student.RegNo, 0) {
		studentsMu.Unlock()
		http.Error(w, "This registration number is already used", http.StatusConflict)
		return
	}
	// section-এ জায়গা আছে কিনা
	if sectionIsFull(student.Class, student.Section, 0) {
		studentsMu.Unlock()
		http.Error(w, "This section is full", http.StatusConflict)
		return
	}

	username, err := auth.AddStudentAccount(nextID, student.Name, student.RegNo)
	if err != nil {
		studentsMu.Unlock()
		http.Error(w, "Could not create the student login", http.StatusInternalServerError)
		return
	}

	student.ID = nextID
	student.Username = username
	student.AdmissionDate = today()
	nextID++

	students = append(students, student)
	saveStudents()

	studentsMu.Unlock()

	addClassIfNew(student.Class)

	// আবেদনের অবস্থা বদলাই
	applications[index].Status = "approved"
	applications[index].StudentID = student.ID
	saveAdmissions()

	// password শুধু এই একবারই দেখানো হয়
	writeJSON(w, http.StatusCreated, models.CreatedStudent{
		StudentView: viewFor(student, sess),
		Password:    student.RegNo,
	})
}

// POST /api/admission/reject?id=5 (admin)
func RejectAdmission(w http.ResponseWriter, r *http.Request) {
	id, ok := getIDFromURL(r)
	if !ok {
		http.Error(w, "Valid application ID is required", http.StatusBadRequest)
		return
	}

	admissionMu.Lock()
	defer admissionMu.Unlock()

	for i := range applications {
		if applications[i].ID == id {
			if applications[i].Status != "pending" {
				http.Error(w, "This application is already "+applications[i].Status, http.StatusConflict)
				return
			}

			applications[i].Status = "rejected"
			saveAdmissions()

			w.WriteHeader(http.StatusNoContent)
			return
		}
	}

	http.Error(w, "Application not found", http.StatusNotFound)
}

// GET /api/admission/classes - login ছাড়াই শুধু class-এর নামগুলো
// (admission form-এর dropdown-এ লাগে)
func GetAdmissionClasses(w http.ResponseWriter, r *http.Request) {
	// শুধু Class 6-10 (school_classes.go)
	writeJSON(w, http.StatusOK, SchoolClasses)
}
