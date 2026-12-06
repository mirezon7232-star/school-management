package main

import (
	"encoding/json"
	"errors"
	"html/template"
	"log"
	"net/http"
	"os"
	"strings"
	"time"

	"school-management/auth"
	"school-management/handlers"
)

type LoginRequest struct {
	Username string `json:"username"`
	Password string `json:"password"`
	Role     string `json:"role"` 
}

var pageTemplates *template.Template

func main() {
	if err := auth.Init(); err != nil {
		log.Fatal("Could not set up accounts: ", err)
	}
	if err := handlers.LoadStudents(); err != nil {
		log.Fatal("Could not load students: ", err)
	}

	// dashboard
	if err := handlers.LoadClasses(); err != nil {
		log.Fatal("Could not load classes: ", err)
	}
	if err := handlers.LoadAttendance(); err != nil {
		log.Fatal("Could not load attendance: ", err)
	}

	// student management data
	if err := handlers.LoadAdmissions(); err != nil {
		log.Fatal("Could not load admissions: ", err)
	}

	// teacher management data
	if err := handlers.LoadTeacherDetails(); err != nil {
		log.Fatal("Could not load teacher details: ", err)
	}
	if err := handlers.LoadTeacherAttendance(); err != nil {
		log.Fatal("Could not load teacher attendance: ", err)
	}
	if err := handlers.LoadSchedule(); err != nil {
		log.Fatal("Could not load schedule: ", err)
	}

	// exam and result data
	if err := handlers.LoadExams(); err != nil {
		log.Fatal("Could not load exams: ", err)
	}
	if err := handlers.LoadSubjects(); err != nil {
		log.Fatal("Could not load subjects: ", err)
	}
	if err := handlers.LoadMarks(); err != nil {
		log.Fatal("Could not load marks: ", err)
	}

	// class & academic, library, notice
	if err := handlers.LoadSections(); err != nil {
		log.Fatal("Could not load sections: ", err)
	}
	if err := handlers.LoadGroups(); err != nil {
		log.Fatal("Could not load groups: ", err)
	}
	if err := handlers.LoadAcademicYears(); err != nil {
		log.Fatal("Could not load academic years: ", err)
	}
	if err := handlers.LoadSyllabus(); err != nil {
		log.Fatal("Could not load syllabus: ", err)
	}
	if err := handlers.LoadLibrary(); err != nil {
		log.Fatal("Could not load library: ", err)
	}
	if err := handlers.LoadNotices(); err != nil {
		log.Fatal("Could not load notices: ", err)
	}

	var err error

	pageTemplates, err = template.ParseFiles("templates/index.html")
	if err != nil {
		log.Fatal("Could not load templates/index.html: ", err)
	}

	pageTemplates, err = pageTemplates.ParseGlob("templates/partials/*.html")
	if err != nil {
		log.Fatal("Could not load templates/partials: ", err)
	}

	http.HandleFunc("/", homeHandler)
	http.HandleFunc("/api/login", loginHandler)
	http.HandleFunc("/api/logout", logoutHandler)
	http.HandleFunc("/api/me", meHandler)

	http.HandleFunc("/api/token", tokenHandler)
	http.HandleFunc("/api/token/me", auth.RequireJWT(tokenMeHandler))

	http.HandleFunc("/api/students", auth.RequireLogin(studentsHandler))
	http.HandleFunc("/api/student", auth.RequireLogin(studentHandler))

	http.HandleFunc("/api/teachers", auth.RequireLogin(teachersHandler))
	http.HandleFunc("/api/teacher", auth.RequireAdmin(teacherHandler))
	http.HandleFunc("/api/reset-password", auth.RequireAdmin(resetPasswordHandler))
	http.HandleFunc("/api/change-password", auth.RequireLogin(changePasswordHandler))

	// Dashboard
	http.HandleFunc("/api/dashboard", auth.RequireAdmin(dashboardHandler))
	http.HandleFunc("/api/classes", auth.RequireLogin(classesHandler))
	http.HandleFunc("/api/attendance", auth.RequireLogin(attendanceHandler))

	// Student management
	http.HandleFunc("/api/student/profile", auth.RequireLogin(studentProfileHandler))
	http.HandleFunc("/api/student/guardian", auth.RequireAdmin(guardianUpdateHandler))
	http.HandleFunc("/api/guardians", auth.RequireAdmin(guardiansHandler))
	http.HandleFunc("/api/admission/apply", admissionApplyHandler)     // login লাগে না
	http.HandleFunc("/api/admission/classes", admissionClassesHandler) // login লাগে না
	http.HandleFunc("/api/admissions", auth.RequireAdmin(admissionsListHandler))
	http.HandleFunc("/api/admission/approve", auth.RequireAdmin(admissionApproveHandler))
	http.HandleFunc("/api/admission/reject", auth.RequireAdmin(admissionRejectHandler))

	// Teacher management
	http.HandleFunc("/api/teacher/profile", auth.RequireAdmin(teacherProfileHandler))
	http.HandleFunc("/api/teacher-attendance", auth.RequireOwner(teacherAttendanceHandler))           // শুধু main admin নেয়
	http.HandleFunc("/api/my-teacher-attendance", auth.RequireAdmin(handlers.GetMyTeacherAttendance)) // teacher নিজেরটা দেখে
	http.HandleFunc("/api/schedule", auth.RequireAdmin(scheduleHandler))
	http.HandleFunc("/api/my-schedule", auth.RequireAdmin(myScheduleHandler))

	// Attendance report
	http.HandleFunc("/api/attendance/daily", auth.RequireAdmin(dailyReportHandler))
	http.HandleFunc("/api/my-attendance-all", auth.RequireLogin(handlers.GetAllMyAttendance)) // student-এর সব দিনের হাজিরা
	http.HandleFunc("/api/attendance/monthly", auth.RequireLogin(monthlyReportHandler))       // student নিজেরটা দেখতে পারে

	// Exam & Result
	http.HandleFunc("/api/exams", auth.RequireLogin(examsHandler))
	http.HandleFunc("/api/exam/publish", auth.RequireAdmin(examPublishHandler))
	http.HandleFunc("/api/grades", auth.RequireLogin(gradesHandler))
	http.HandleFunc("/api/subjects", auth.RequireLogin(subjectsHandler))
	http.HandleFunc("/api/marks", auth.RequireAdmin(marksHandler))
	http.HandleFunc("/api/results", auth.RequireAdmin(resultsHandler))
	http.HandleFunc("/api/report-card", auth.RequireLogin(reportCardHandler))

	// Class & Academic
	http.HandleFunc("/api/my-sections", auth.RequireAdmin(handlers.GetMySections)) // কোন section-এর হাজিরা নেওয়া যাবে
	http.HandleFunc("/api/sections", auth.RequireLogin(sectionsHandler))
	http.HandleFunc("/api/groups", auth.RequireLogin(groupsHandler))
	http.HandleFunc("/api/academic-years", auth.RequireLogin(academicYearsHandler))
	http.HandleFunc("/api/academic-year/current", auth.RequireAdmin(academicYearCurrentHandler))
	http.HandleFunc("/api/syllabus", auth.RequireLogin(syllabusHandler))
	http.HandleFunc("/api/my-routine", auth.RequireLogin(myRoutineHandler))

	// Library
	http.HandleFunc("/api/books", auth.RequireLogin(booksHandler))
	http.HandleFunc("/api/library/settings", auth.RequireLogin(librarySettingsHandler))
	http.HandleFunc("/api/library/issues", auth.RequireAdmin(issuesHandler))
	http.HandleFunc("/api/library/issue", auth.RequireAdmin(issueBookHandler))
	http.HandleFunc("/api/library/return", auth.RequireAdmin(returnBookHandler))
	http.HandleFunc("/api/library/fine", auth.RequireAdmin(fineHandler))
	http.HandleFunc("/api/my-library", auth.RequireLogin(myLibraryHandler))

	// Notice
	http.HandleFunc("/api/notices", auth.RequireLogin(noticesHandler))
	http.HandleFunc("/api/public-notices", publicNoticesHandler) // login লাগে না

	//password
	http.HandleFunc("/api/passwords", auth.RequireOwner(passwordsHandler))

	http.HandleFunc("/api/photo", handlers.PhotoHandler)

	// static folder-এর css আর js file
	http.Handle("/static/", http.StripPrefix("/static/", http.FileServer(http.Dir("static"))))

	log.Println("School Management System running at http://localhost:8080")

	server := &http.Server{
		Addr:              ":8080",
		Handler:           securityHeaders(http.DefaultServeMux),
		ReadHeaderTimeout: 5 * time.Second,
	}

	log.Fatal(server.ListenAndServe())
}

func homeHandler(w http.ResponseWriter, r *http.Request) {
	if r.URL.Path != "/" {
		http.NotFound(w, r)
		return
	}

	if r.Method != http.MethodGet {
		http.Error(w, "Method not allowed", http.StatusMethodNotAllowed)
		return
	}

	w.Header().Set("Content-Type", "text/html; charset=utf-8")

	if err := pageTemplates.Execute(w, nil); err != nil {
		log.Println("Template error:", err)
	}
}

func loginHandler(w http.ResponseWriter, r *http.Request) {
	if r.Method != http.MethodPost {
		http.Error(w, "Method not allowed", http.StatusMethodNotAllowed)
		return
	}

	var input LoginRequest

	r.Body = http.MaxBytesReader(w, r.Body, 4096)

	if err := json.NewDecoder(r.Body).Decode(&input); err != nil {
		http.Error(w, "Invalid request body", http.StatusBadRequest)
		return
	}

	// Teacher tab: teacher নিজের নাম দিয়ে login করে
	if input.Role == "teacher" {
		if username, ok := auth.TeacherUsernameByName(input.Username); ok {
			input.Username = username
		}
	}

	token, user, err := auth.Login(input.Username, input.Password)

	switch {
	case err == nil:

	case errors.Is(err, auth.ErrInvalidLogin):
		http.Error(w, err.Error(), http.StatusUnauthorized)
		return
	default:
		http.Error(w, "Could not create session", http.StatusInternalServerError)
		return
	}

	// login page-এ যে tab বাছাই করা হয়েছে, account সেই ধরনের কিনা
	if msg := roleMismatch(input.Role, user); msg != "" {
		auth.Logout(token)
		http.Error(w, msg, http.StatusForbidden)
		return
	}

	http.SetCookie(w, &http.Cookie{
		Name:     auth.CookieName,
		Value:    token,
		Path:     "/",
		HttpOnly: true,
		SameSite: http.SameSiteLaxMode,
		Secure:   os.Getenv("HTTPS") == "1", // HTTPS দিয়ে চালালে HTTPS=1 দিতে হবে
		MaxAge:   int(auth.SessionTTL / time.Second),
	})

	writeJSON(w, http.StatusOK, user)
}

// POST /api/token  {"username":"...","password":"..."}
// উত্তরে JWT token দেয়, পরে header-এ পাঠাতে হবে: Authorization: Bearer <token>
func tokenHandler(w http.ResponseWriter, r *http.Request) {
	if r.Method != http.MethodPost {
		http.Error(w, "Method not allowed", http.StatusMethodNotAllowed)
		return
	}

	var input LoginRequest

	r.Body = http.MaxBytesReader(w, r.Body, 4096)
	if err := json.NewDecoder(r.Body).Decode(&input); err != nil {
		http.Error(w, "Invalid request body", http.StatusBadRequest)
		return
	}

	// login-এর একই check
	sessionToken, user, err := auth.Login(input.Username, input.Password)

	if errors.Is(err, auth.ErrInvalidLogin) {
		http.Error(w, err.Error(), http.StatusUnauthorized)
		return
	}
	if err != nil {
		http.Error(w, "Could not log in", http.StatusInternalServerError)
		return
	}

	auth.Logout(sessionToken)

	token, err := auth.MakeJWT(user.Username)
	if err != nil {
		http.Error(w, "Could not create token", http.StatusInternalServerError)
		return
	}

	writeJSON(w, http.StatusOK, map[string]any{
		"token":     token,
		"tokenType": "Bearer",
		"expiresIn": int(auth.SessionTTL / time.Second),
		"user":      user,
	})
}

func tokenMeHandler(w http.ResponseWriter, r *http.Request) {
	sess, _ := auth.CurrentSession(r)
	writeJSON(w, http.StatusOK, sess)
}

func logoutHandler(w http.ResponseWriter, r *http.Request) {
	if r.Method != http.MethodPost {
		http.Error(w, "Method not allowed", http.StatusMethodNotAllowed)
		return
	}

	if cookie, err := r.Cookie(auth.CookieName); err == nil {
		auth.Logout(cookie.Value)
	}

	http.SetCookie(w, &http.Cookie{
		Name:     auth.CookieName,
		Value:    "",
		Path:     "/",
		HttpOnly: true,
		SameSite: http.SameSiteLaxMode,
		MaxAge:   -1,
	})

	w.WriteHeader(http.StatusNoContent)
}

func meHandler(w http.ResponseWriter, r *http.Request) {
	if r.Method != http.MethodGet {
		http.Error(w, "Method not allowed", http.StatusMethodNotAllowed)
		return
	}

	user, ok := auth.CurrentSession(r)
	if !ok {
		http.Error(w, "Not logged in", http.StatusUnauthorized)
		return
	}

	writeJSON(w, http.StatusOK, user)
}

func studentsHandler(w http.ResponseWriter, r *http.Request) {
	switch r.Method {
	case http.MethodGet:
		handlers.GetStudents(w, r)

	case http.MethodPost:
		auth.RequireAdmin(handlers.CreateStudent)(w, r)

	default:
		w.Header().Set("Allow", "GET, POST")
		http.Error(w, "Method not allowed", http.StatusMethodNotAllowed)
	}
}

func studentHandler(w http.ResponseWriter, r *http.Request) {
	switch r.Method {
	case http.MethodGet:
		handlers.GetStudentByID(w, r)

	case http.MethodPut:
		auth.RequireAdmin(handlers.UpdateStudent)(w, r)

	case http.MethodDelete:
		auth.RequireAdmin(handlers.DeleteStudent)(w, r)

	default:
		w.Header().Set("Allow", "GET, PUT, DELETE")
		http.Error(w, "Method not allowed", http.StatusMethodNotAllowed)
	}
}

func teachersHandler(w http.ResponseWriter, r *http.Request) {
	switch r.Method {
	case http.MethodGet:
		handlers.GetTeachers(w, r)

	case http.MethodPost:
		auth.RequireAdmin(handlers.CreateTeacher)(w, r)

	default:
		w.Header().Set("Allow", "GET, POST")
		http.Error(w, "Method not allowed", http.StatusMethodNotAllowed)
	}
}

func teacherHandler(w http.ResponseWriter, r *http.Request) {
	switch r.Method {
	case http.MethodDelete:
		handlers.DeleteTeacher(w, r)

	case http.MethodPut: // teacher-এর তথ্য বদলানো
		handlers.UpdateTeacherInfo(w, r)

	default:
		w.Header().Set("Allow", "DELETE, PUT")
		http.Error(w, "Method not allowed", http.StatusMethodNotAllowed)
	}
}

func resetPasswordHandler(w http.ResponseWriter, r *http.Request) {
	if r.Method != http.MethodPost {
		w.Header().Set("Allow", "POST")
		http.Error(w, "Method not allowed", http.StatusMethodNotAllowed)
		return
	}

	handlers.ResetPassword(w, r)
}

func changePasswordHandler(w http.ResponseWriter, r *http.Request) {
	if r.Method != http.MethodPost {
		w.Header().Set("Allow", "POST")
		http.Error(w, "Method not allowed", http.StatusMethodNotAllowed)
		return
	}

	handlers.ChangePassword(w, r)
}

//Dashboard handler 

func dashboardHandler(w http.ResponseWriter, r *http.Request) {
	if r.Method != http.MethodGet {
		w.Header().Set("Allow", "GET")
		http.Error(w, "Method not allowed", http.StatusMethodNotAllowed)
		return
	}

	handlers.GetDashboard(w, r)
}

func classesHandler(w http.ResponseWriter, r *http.Request) {
	switch r.Method {
	case http.MethodGet:
		handlers.GetClasses(w, r)

	case http.MethodPost:
		auth.RequireAdmin(handlers.CreateClass)(w, r)

	case http.MethodDelete:
		auth.RequireAdmin(handlers.DeleteClass)(w, r)

	default:
		w.Header().Set("Allow", "GET, POST, DELETE")
		http.Error(w, "Method not allowed", http.StatusMethodNotAllowed)
	}
}

func attendanceHandler(w http.ResponseWriter, r *http.Request) {
	switch r.Method {
	case http.MethodGet:
		handlers.GetAttendance(w, r)

	case http.MethodPost:
		auth.RequireAdmin(handlers.SaveAttendance)(w, r)

	default:
		w.Header().Set("Allow", "GET, POST")
		http.Error(w, "Method not allowed", http.StatusMethodNotAllowed)
	}
}

//Student management handler

func onlyMethod(method string, w http.ResponseWriter, r *http.Request) bool {
	if r.Method != method {
		w.Header().Set("Allow", method)
		http.Error(w, "Method not allowed", http.StatusMethodNotAllowed)
		return false
	}
	return true
}

func studentProfileHandler(w http.ResponseWriter, r *http.Request) {
	if onlyMethod(http.MethodGet, w, r) {
		handlers.GetStudentProfile(w, r)
	}
}

func guardianUpdateHandler(w http.ResponseWriter, r *http.Request) {
	if onlyMethod(http.MethodPut, w, r) {
		handlers.UpdateGuardian(w, r)
	}
}

func guardiansHandler(w http.ResponseWriter, r *http.Request) {
	if onlyMethod(http.MethodGet, w, r) {
		handlers.GetGuardians(w, r)
	}
}

func admissionApplyHandler(w http.ResponseWriter, r *http.Request) {
	if onlyMethod(http.MethodPost, w, r) {
		handlers.ApplyForAdmission(w, r)
	}
}

func admissionClassesHandler(w http.ResponseWriter, r *http.Request) {
	if onlyMethod(http.MethodGet, w, r) {
		handlers.GetAdmissionClasses(w, r)
	}
}

func admissionsListHandler(w http.ResponseWriter, r *http.Request) {
	if onlyMethod(http.MethodGet, w, r) {
		handlers.GetAdmissions(w, r)
	}
}

func admissionApproveHandler(w http.ResponseWriter, r *http.Request) {
	if onlyMethod(http.MethodPost, w, r) {
		handlers.ApproveAdmission(w, r)
	}
}

func admissionRejectHandler(w http.ResponseWriter, r *http.Request) {
	if onlyMethod(http.MethodPost, w, r) {
		handlers.RejectAdmission(w, r)
	}
}

// Teacher management handler

func teacherProfileHandler(w http.ResponseWriter, r *http.Request) {
	if onlyMethod(http.MethodGet, w, r) {
		handlers.GetTeacherProfile(w, r)
	}
}

func scheduleHandler(w http.ResponseWriter, r *http.Request) {
	switch r.Method {
	case http.MethodGet:
		handlers.GetSchedule(w, r)

	case http.MethodPost:
		handlers.AddPeriod(w, r)

	case http.MethodDelete:
		handlers.DeletePeriod(w, r)

	default:
		w.Header().Set("Allow", "GET, POST, DELETE")
		http.Error(w, "Method not allowed", http.StatusMethodNotAllowed)
	}
}

func myScheduleHandler(w http.ResponseWriter, r *http.Request) {
	if onlyMethod(http.MethodGet, w, r) {
		handlers.GetMySchedule(w, r)
	}
}

// Attendance report handler

func dailyReportHandler(w http.ResponseWriter, r *http.Request) {
	if onlyMethod(http.MethodGet, w, r) {
		handlers.GetDailyReport(w, r)
	}
}

func monthlyReportHandler(w http.ResponseWriter, r *http.Request) {
	if onlyMethod(http.MethodGet, w, r) {
		handlers.GetMonthlyReport(w, r)
	}
}

//Exam & Result handler

func examsHandler(w http.ResponseWriter, r *http.Request) {
	switch r.Method {
	case http.MethodGet:
		handlers.GetExams(w, r)

	case http.MethodPost:
		auth.RequireAdmin(handlers.CreateExam)(w, r)

	case http.MethodDelete:
		auth.RequireAdmin(handlers.DeleteExam)(w, r)

	default:
		w.Header().Set("Allow", "GET, POST, DELETE")
		http.Error(w, "Method not allowed", http.StatusMethodNotAllowed)
	}
}

func examPublishHandler(w http.ResponseWriter, r *http.Request) {
	if onlyMethod(http.MethodPost, w, r) {
		handlers.PublishExam(w, r)
	}
}

func gradesHandler(w http.ResponseWriter, r *http.Request) {
	switch r.Method {
	case http.MethodGet:
		handlers.GetGrades(w, r)

	case http.MethodPut:
		auth.RequireAdmin(handlers.SaveGrades)(w, r)

	default:
		w.Header().Set("Allow", "GET, PUT")
		http.Error(w, "Method not allowed", http.StatusMethodNotAllowed)
	}
}

func subjectsHandler(w http.ResponseWriter, r *http.Request) {
	switch r.Method {
	case http.MethodGet:
		handlers.GetSubjects(w, r)

	case http.MethodPost:
		auth.RequireAdmin(handlers.CreateSubject)(w, r)

	case http.MethodDelete:
		auth.RequireAdmin(handlers.DeleteSubject)(w, r)

	default:
		w.Header().Set("Allow", "GET, POST, DELETE")
		http.Error(w, "Method not allowed", http.StatusMethodNotAllowed)
	}
}

func marksHandler(w http.ResponseWriter, r *http.Request) {
	switch r.Method {
	case http.MethodGet:
		handlers.GetMarks(w, r)

	case http.MethodPost:
		handlers.SaveMarks(w, r)

	default:
		w.Header().Set("Allow", "GET, POST")
		http.Error(w, "Method not allowed", http.StatusMethodNotAllowed)
	}
}

func resultsHandler(w http.ResponseWriter, r *http.Request) {
	if onlyMethod(http.MethodGet, w, r) {
		handlers.GetResults(w, r)
	}
}

func reportCardHandler(w http.ResponseWriter, r *http.Request) {
	if onlyMethod(http.MethodGet, w, r) {
		handlers.GetReportCard(w, r)
	}
}

// Class handler
func getPostDelete(w http.ResponseWriter, r *http.Request, get, post, del http.HandlerFunc) {
	switch r.Method {
	case http.MethodGet:
		get(w, r)

	case http.MethodPost:
		auth.RequireAdmin(post)(w, r)

	case http.MethodDelete:
		auth.RequireAdmin(del)(w, r)

	default:
		w.Header().Set("Allow", "GET, POST, DELETE")
		http.Error(w, "Method not allowed", http.StatusMethodNotAllowed)
	}
}

func sectionsHandler(w http.ResponseWriter, r *http.Request) {
	getPostDelete(w, r, handlers.GetSections, handlers.CreateSection, handlers.DeleteSection)
}

func groupsHandler(w http.ResponseWriter, r *http.Request) {
	getPostDelete(w, r, handlers.GetGroups, handlers.CreateGroup, handlers.DeleteGroup)
}

func academicYearsHandler(w http.ResponseWriter, r *http.Request) {
	getPostDelete(w, r, handlers.GetAcademicYears, handlers.CreateAcademicYear, handlers.DeleteAcademicYear)
}

func academicYearCurrentHandler(w http.ResponseWriter, r *http.Request) {
	if onlyMethod(http.MethodPost, w, r) {
		handlers.SetCurrentAcademicYear(w, r)
	}
}

func syllabusHandler(w http.ResponseWriter, r *http.Request) {
	getPostDelete(w, r, handlers.GetSyllabus, handlers.CreateSyllabus, handlers.DeleteSyllabus)
}

func myRoutineHandler(w http.ResponseWriter, r *http.Request) {
	if onlyMethod(http.MethodGet, w, r) {
		handlers.GetMyRoutine(w, r)
	}
}

// Library handler

func booksHandler(w http.ResponseWriter, r *http.Request) {
	getPostDelete(w, r, handlers.GetBooks, handlers.CreateBook, handlers.DeleteBook)
}

func librarySettingsHandler(w http.ResponseWriter, r *http.Request) {
	switch r.Method {
	case http.MethodGet:
		handlers.GetLibrarySettings(w, r)

	case http.MethodPut:
		auth.RequireAdmin(handlers.SaveLibrarySettings)(w, r)

	default:
		w.Header().Set("Allow", "GET, PUT")
		http.Error(w, "Method not allowed", http.StatusMethodNotAllowed)
	}
}

func issuesHandler(w http.ResponseWriter, r *http.Request) {
	if onlyMethod(http.MethodGet, w, r) {
		handlers.GetIssues(w, r)
	}
}

func issueBookHandler(w http.ResponseWriter, r *http.Request) {
	if onlyMethod(http.MethodPost, w, r) {
		handlers.IssueBook(w, r)
	}
}

func returnBookHandler(w http.ResponseWriter, r *http.Request) {
	if onlyMethod(http.MethodPost, w, r) {
		handlers.ReturnBook(w, r)
	}
}

func fineHandler(w http.ResponseWriter, r *http.Request) {
	if onlyMethod(http.MethodPost, w, r) {
		handlers.SettleFine(w, r)
	}
}

func myLibraryHandler(w http.ResponseWriter, r *http.Request) {
	if onlyMethod(http.MethodGet, w, r) {
		handlers.GetMyLibrary(w, r)
	}
}

//Notice handler

func noticesHandler(w http.ResponseWriter, r *http.Request) {
	getPostDelete(w, r, handlers.GetNotices, handlers.CreateNotice, handlers.DeleteNotice)
}

func publicNoticesHandler(w http.ResponseWriter, r *http.Request) {
	if onlyMethod(http.MethodGet, w, r) {
		handlers.GetPublicNotices(w, r)
	}
}

func writeJSON(w http.ResponseWriter, status int, value any) {
	w.Header().Set("Content-Type", "application/json; charset=utf-8")
	w.WriteHeader(status)

	if err := json.NewEncoder(w).Encode(value); err != nil {
		log.Println("JSON encoding error:", err)
	}
}

func securityHeaders(next http.Handler) http.Handler {
	return http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		w.Header().Set("X-Content-Type-Options", "nosniff")
		w.Header().Set("X-Frame-Options", "DENY")
		w.Header().Set("Referrer-Policy", "strict-origin-when-cross-origin")
		if strings.HasPrefix(r.URL.Path, "/api/") {
			w.Header().Set("Cache-Control", "no-store")
		}

		next.ServeHTTP(w, r)
	})
}

func roleMismatch(tab string, user auth.Session) string {
	kind := "student"
	if user.Role == auth.RoleAdmin {
		kind = "teacher"
		if user.Owner {
			kind = "admin"
		}
	}

	switch tab {
	case "":
		return ""
	case kind:
		return ""
	case "student":
		return "This is not a student account. Please use the " + kind + " login."
	case "teacher":
		return "This is not a teacher account. Please use the " + kind + " login."
	case "admin":
		return "This is not an admin account. Please use the " + kind + " login."
	}
	return "Unknown login type"
}

func passwordsHandler(w http.ResponseWriter, r *http.Request) {
	if onlyMethod(http.MethodGet, w, r) {
		writeJSON(w, http.StatusOK, auth.AllPasswords())
	}
}


func teacherAttendanceHandler(w http.ResponseWriter, r *http.Request) {
	if r.Method == http.MethodGet {
		handlers.GetTeacherAttendance(w, r)
	} else if r.Method == http.MethodPost {
		handlers.SaveTeacherAttendance(w, r)
	} else {
		http.Error(w, "Method not allowed", http.StatusMethodNotAllowed)
	}
}
