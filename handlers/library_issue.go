package handlers

import (
	"net/http"
	"strconv"
	"strings"
	"time"

	"school-management/auth"
)

// library_issue.go - বই ধার দেওয়া, ফেরত নেওয়া আর জরিমানা
//
// জরিমানার নিয়ম: ফেরতের শেষ দিনের (DueDate) পরে যত দিন দেরি, প্রতিদিন FinePerDay টাকা

type BookIssue struct {
	ID           int    `json:"id"`
	BookID       int    `json:"bookId"`
	BookTitle    string `json:"bookTitle"`
	BorrowerType string `json:"borrowerType"` // "student" বা "teacher"
	StudentID    int    `json:"studentId,omitempty"`
	Username     string `json:"username,omitempty"` // teacher হলে
	BorrowerName string `json:"borrowerName"`
	IssueDate    string `json:"issueDate"`
	DueDate      string `json:"dueDate"`
	ReturnDate   string `json:"returnDate"` // খালি = এখনো ফেরত দেয়নি
	Fine         int    `json:"fine"`       // ফেরতের সময় হিসাব হয়
	FinePaid     bool   `json:"finePaid"`
	IssuedBy     string `json:"issuedBy"`
}

var issues []BookIssue
var issueNextID = 1

// itoaSimple - ছোট helper
func itoaSimple(n int) string {
	return strconv.Itoa(n)
}

// daysLate - due থেকে day পর্যন্ত কতদিন দেরি (দেরি না হলে 0)
func daysLate(due string, day string) int {
	d1, err1 := time.Parse("2006-01-02", due)
	d2, err2 := time.Parse("2006-01-02", day)
	if err1 != nil || err2 != nil || !d2.After(d1) {
		return 0
	}
	return int(d2.Sub(d1).Hours() / 24)
}

// fineNow - এখন ফেরত দিলে কত জরিমানা হতো (ফেরত দেওয়া থাকলে আসল জরিমানা)
func fineNow(is BookIssue) int {
	if is.ReturnDate != "" {
		return is.Fine
	}
	return daysLate(is.DueDate, today()) * librarySettings.FinePerDay
}

// issueRow - দেখানোর জন্য: দেরি কিনা আর এখনকার জরিমানা সহ
type issueRow struct {
	BookIssue
	Overdue     bool `json:"overdue"`
	CurrentFine int  `json:"currentFine"`
}

func makeIssueRow(is BookIssue) issueRow {
	row := issueRow{BookIssue: is, CurrentFine: fineNow(is)}
	row.Overdue = is.ReturnDate == "" && daysLate(is.DueDate, today()) > 0
	return row
}

// GET /api/library/issues?status=out|overdue|returned|fines|all (admin)
func GetIssues(w http.ResponseWriter, r *http.Request) {
	status := r.URL.Query().Get("status")

	libraryMu.Lock()
	defer libraryMu.Unlock()

	result := []issueRow{}
	for i := len(issues) - 1; i >= 0; i-- {
		row := makeIssueRow(issues[i])

		keep := false
		if status == "out" {
			keep = row.ReturnDate == ""
		} else if status == "overdue" {
			keep = row.Overdue
		} else if status == "returned" {
			keep = row.ReturnDate != ""
		} else if status == "fines" {
			keep = row.ReturnDate != "" && row.Fine > 0 && !row.FinePaid // বাকি জরিমানা
		} else {
			keep = true
		}

		if keep {
			result = append(result, row)
		}
	}

	writeJSON(w, http.StatusOK, result)
}

// GET /api/my-library - student নিজের ধার করা বই আর জরিমানা দেখবে
func GetMyLibrary(w http.ResponseWriter, r *http.Request) {
	sess, _ := auth.CurrentSession(r)

	libraryMu.Lock()
	defer libraryMu.Unlock()

	result := []issueRow{}
	for i := len(issues) - 1; i >= 0; i-- {
		is := issues[i]
		if (sess.Role == auth.RoleAdmin && is.Username == sess.Username) ||
			(sess.Role != auth.RoleAdmin && is.BorrowerType == "student" && is.StudentID == sess.StudentID) {
			result = append(result, makeIssueRow(is))
		}
	}

	writeJSON(w, http.StatusOK, map[string]interface{}{
		"issues":   result,
		"settings": librarySettings,
	})
}

// POST /api/library/issue (admin) - বই ধার দেওয়া
// student: {"bookId":2,"borrowerType":"student","studentId":5}
// teacher: {"bookId":2,"borrowerType":"teacher","username":"shahana"}
func IssueBook(w http.ResponseWriter, r *http.Request) {
	sess, _ := auth.CurrentSession(r)

	var input BookIssue
	if !readJSON(w, r, &input) {
		return
	}

	// কে নিচ্ছে
	if input.BorrowerType == "student" {
		student, found := findStudent(input.StudentID)
		if !found {
			http.Error(w, "Student not found", http.StatusBadRequest)
			return
		}
		input.BorrowerName = student.Name + " (" + student.Class + ", roll " + strconv.Itoa(student.Roll) + ")"
		input.Username = ""
	} else if input.BorrowerType == "teacher" {
		input.Username = strings.ToLower(strings.TrimSpace(input.Username))
		teacher, found := findTeacher(input.Username)
		if !found {
			http.Error(w, "Teacher not found", http.StatusBadRequest)
			return
		}
		input.BorrowerName = teacher.Name + " (teacher)"
		input.StudentID = 0
	} else {
		http.Error(w, "Borrower must be a student or a teacher", http.StatusBadRequest)
		return
	}

	libraryMu.Lock()
	defer libraryMu.Unlock()

	// বইটা খুঁজি আর কপি আছে কিনা দেখি
	var book Book
	bookFound := false
	for _, b := range books {
		if b.ID == input.BookID {
			book = b
			bookFound = true
		}
	}
	if !bookFound {
		http.Error(w, "Book not found", http.StatusBadRequest)
		return
	}
	if issuedCount(book.ID) >= book.Copies {
		http.Error(w, "No copy of this book is available right now", http.StatusConflict)
		return
	}

	// এই মানুষের কাছে এখন কয়টা বই, আর কোনো জরিমানা বাকি আছে কিনা
	holding := 0
	unpaidFine := 0
	for _, is := range issues {
		same := (input.BorrowerType == "student" && is.StudentID == input.StudentID && is.BorrowerType == "student") ||
			(input.BorrowerType == "teacher" && is.Username == input.Username)
		if !same {
			continue
		}
		if is.ReturnDate == "" {
			holding++
			if is.BookID == book.ID {
				http.Error(w, "This person already has a copy of this book", http.StatusConflict)
				return
			}
		} else if is.Fine > 0 && !is.FinePaid {
			unpaidFine += is.Fine
		}
	}
	if holding >= librarySettings.MaxBooks {
		http.Error(w, "This person already has "+strconv.Itoa(holding)+" books (limit "+strconv.Itoa(librarySettings.MaxBooks)+")", http.StatusConflict)
		return
	}
	if unpaidFine > 0 {
		http.Error(w, "This person has an unpaid fine of ৳"+strconv.Itoa(unpaidFine)+". Collect it first", http.StatusConflict)
		return
	}

	input.ID = issueNextID
	issueNextID++
	input.BookTitle = book.Title
	input.IssueDate = today()
	input.DueDate = time.Now().AddDate(0, 0, librarySettings.LoanDays).Format("2006-01-02")
	input.ReturnDate = ""
	input.Fine = 0
	input.FinePaid = false
	input.IssuedBy = sess.Name

	issues = append(issues, input)
	saveLibrary()

	writeJSON(w, http.StatusCreated, input)
}

// POST /api/library/return?id=7 (admin) - বই ফেরত, দেরি হলে জরিমানা হিসাব
func ReturnBook(w http.ResponseWriter, r *http.Request) {
	id, ok := getIDFromURL(r)
	if !ok {
		http.Error(w, "Valid issue ID is required", http.StatusBadRequest)
		return
	}

	libraryMu.Lock()
	defer libraryMu.Unlock()

	for i := range issues {
		if issues[i].ID != id {
			continue
		}
		if issues[i].ReturnDate != "" {
			http.Error(w, "This book is already returned", http.StatusConflict)
			return
		}

		issues[i].ReturnDate = today()
		late := daysLate(issues[i].DueDate, issues[i].ReturnDate)
		issues[i].Fine = late * librarySettings.FinePerDay
		issues[i].FinePaid = issues[i].Fine == 0
		saveLibrary()

		writeJSON(w, http.StatusOK, makeIssueRow(issues[i]))
		return
	}

	http.Error(w, "Issue record not found", http.StatusNotFound)
}

// POST /api/library/fine?id=7 (admin) body: {"action":"paid"} বা {"action":"waive"}
// paid = জরিমানা নেওয়া হলো, waive = মাফ করা হলো
func SettleFine(w http.ResponseWriter, r *http.Request) {
	id, ok := getIDFromURL(r)
	if !ok {
		http.Error(w, "Valid issue ID is required", http.StatusBadRequest)
		return
	}

	var input struct {
		Action string `json:"action"`
	}
	if !readJSON(w, r, &input) {
		return
	}
	if input.Action != "paid" && input.Action != "waive" {
		http.Error(w, "Action must be paid or waive", http.StatusBadRequest)
		return
	}

	libraryMu.Lock()
	defer libraryMu.Unlock()

	for i := range issues {
		if issues[i].ID != id {
			continue
		}
		if issues[i].Fine == 0 || issues[i].FinePaid {
			http.Error(w, "There is no unpaid fine here", http.StatusConflict)
			return
		}

		issues[i].FinePaid = true
		if input.Action == "waive" {
			issues[i].Fine = 0 // মাফ করলে জরিমানা শূন্য
		}
		saveLibrary()
		w.WriteHeader(http.StatusNoContent)
		return
	}

	http.Error(w, "Issue record not found", http.StatusNotFound)
}
