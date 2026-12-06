package handlers

import (
	"net/http"
	"strings"
	"sync"
	"time"

	"school-management/auth"
)

// Teacher-এর বাড়তি তথ্য
// (নাম, subject, username আগের মতোই auth-এ থাকে; বাকিগুলো এখানে, username দিয়ে)
const teacherDetailsFile = "data/teacher_details.json"

type TeacherDetails struct {
	NameBangla    string `json:"nameBangla"`  // বাংলায় নাম
	Designation   string `json:"designation"` // Head Teacher, Assistant Teacher ...
	Phone         string `json:"phone"`
	Email         string `json:"email"`
	Gender        string `json:"gender"`
	DateOfBirth   string `json:"dateOfBirth"`
	BloodGroup    string `json:"bloodGroup"`
	Address       string `json:"address"`
	Qualification string `json:"qualification"` // যেমন M.Sc in Mathematics
	JoiningDate   string `json:"joiningDate"`
}

var teacherDetails = map[string]TeacherDetails{}
var teacherDetailsMu sync.Mutex

func LoadTeacherDetails() error {
	err := loadFromFile(teacherDetailsFile, &teacherDetails)
	if teacherDetails == nil {
		teacherDetails = map[string]TeacherDetails{}
	}
	return err
}

func getTeacherDetails(username string) TeacherDetails {
	teacherDetailsMu.Lock()
	defer teacherDetailsMu.Unlock()
	return teacherDetails[username]
}

func setTeacherDetails(username string, d TeacherDetails) {
	teacherDetailsMu.Lock()
	defer teacherDetailsMu.Unlock()

	teacherDetails[username] = d
	saveToFile(teacherDetailsFile, teacherDetails)
}

// findTeacher - username দিয়ে teacher খোঁজে
func findTeacher(username string) (auth.TeacherInfo, bool) {
	for _, t := range auth.Teachers() {
		if t.Username == username {
			return t, true
		}
	}
	return auth.TeacherInfo{}, false
}

// validateTeacherDetails - ভুল থাকলে error লেখা, ঠিক থাকলে ""
func validateTeacherDetails(d *TeacherDetails) string {
	d.Designation = strings.TrimSpace(d.Designation)
	d.NameBangla = strings.TrimSpace(d.NameBangla)
	if len(d.NameBangla) > 300 {
		return "Bangla name is too long"
	}
	d.Phone = strings.TrimSpace(d.Phone)
	d.Email = strings.TrimSpace(d.Email)
	d.Address = strings.TrimSpace(d.Address)
	d.Qualification = strings.TrimSpace(d.Qualification)

	if len(d.Designation) > 60 || len(d.Phone) > 20 || len(d.Email) > 100 ||
		len(d.Address) > 200 || len(d.Qualification) > 150 {
		return "One of the teacher fields is too long"
	}

	if d.Email != "" && !strings.Contains(d.Email, "@") {
		return "Email is not valid"
	}

	if d.Gender != "" && d.Gender != "Male" && d.Gender != "Female" && d.Gender != "Other" {
		return "Gender must be Male, Female or Other"
	}

	if d.DateOfBirth != "" {
		_, err := time.Parse("2006-01-02", d.DateOfBirth)
		if err != nil || d.DateOfBirth > today() {
			return "Date of birth is not valid"
		}
	}

	if d.JoiningDate != "" {
		_, err := time.Parse("2006-01-02", d.JoiningDate)
		if err != nil {
			return "Joining date is not valid"
		}
	}

	if d.BloodGroup != "" {
		validGroups := []string{"A+", "A-", "B+", "B-", "AB+", "AB-", "O+", "O-"}
		found := false
		for _, g := range validGroups {
			if d.BloodGroup == g {
				found = true
			}
		}
		if !found {
			return "Blood group is not valid"
		}
	}

	return ""
}

// PUT /api/teacher?username=karim (admin) - teacher-এর তথ্য বদলানো
func UpdateTeacherInfo(w http.ResponseWriter, r *http.Request) {
	username := strings.ToLower(strings.TrimSpace(r.URL.Query().Get("username")))

	var input struct {
		Name    string         `json:"name"`
		Subject string         `json:"subject"`
		Details TeacherDetails `json:"details"`
	}
	if !readJSON(w, r, &input) {
		return
	}

	input.Name = strings.TrimSpace(input.Name)
	input.Subject = strings.TrimSpace(input.Subject)

	if input.Name == "" || len(input.Name) > 100 || len(input.Subject) > 100 {
		http.Error(w, "Name is required (max 100 characters)", http.StatusBadRequest)
		return
	}
	if msg := validateTeacherDetails(&input.Details); msg != "" {
		http.Error(w, msg, http.StatusBadRequest)
		return
	}

	err := auth.UpdateTeacher(username, input.Name, input.Subject)
	if err != nil {
		http.Error(w, "Teacher not found", http.StatusNotFound)
		return
	}

	old := getTeacherDetails(username)

	// joining date খালি থাকলে আগেরটাই রাখি
	if input.Details.JoiningDate == "" {
		input.Details.JoiningDate = old.JoiningDate
	}
	setTeacherDetails(username, input.Details)

	w.WriteHeader(http.StatusNoContent)
}
