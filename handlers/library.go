package handlers

import (
	"net/http"
	"strings"
	"sync"
)

// library.go - বইয়ের তালিকা আর library-র নিয়ম (কতদিনের জন্য বই, দেরিতে কত জরিমানা)
// বই ধার দেওয়া/ফেরত library_issue.go-তে
const libraryFile = "data/library.json"

type Book struct {
	ID       int    `json:"id"`
	Title    string `json:"title"`
	Author   string `json:"author"`
	Category string `json:"category"` // Textbook, Story, Science ...
	ISBN     string `json:"isbn"`
	Shelf    string `json:"shelf"`  // কোন তাকে, যেমন "A-3"
	Copies   int    `json:"copies"` // মোট কয়টা কপি
	AddedOn  string `json:"addedOn"`
}

type LibrarySettings struct {
	LoanDays   int `json:"loanDays"`   // কতদিনের জন্য বই দেওয়া হয়
	FinePerDay int `json:"finePerDay"` // দেরির প্রতি দিনে কত টাকা
	MaxBooks   int `json:"maxBooks"`   // একজন একসাথে সর্বোচ্চ কয়টা বই নিতে পারবে
}

var books []Book
var bookNextID = 1
var librarySettings = LibrarySettings{LoanDays: 14, FinePerDay: 5, MaxBooks: 3}
var libraryMu sync.Mutex // বই, issue আর settings সব এই lock দিয়ে

type libraryFileData struct {
	BookNextID  int             `json:"bookNextId"`
	Books       []Book          `json:"books"`
	IssueNextID int             `json:"issueNextId"`
	Issues      []BookIssue     `json:"issues"`
	Settings    LibrarySettings `json:"settings"`
}

func LoadLibrary() error {
	var saved libraryFileData
	err := loadFromFile(libraryFile, &saved)
	if err != nil {
		return err
	}

	books = saved.Books
	issues = saved.Issues
	if saved.BookNextID > 0 {
		bookNextID = saved.BookNextID
	}
	if saved.IssueNextID > 0 {
		issueNextID = saved.IssueNextID
	}
	if saved.Settings.LoanDays > 0 {
		librarySettings = saved.Settings
	}
	return nil
}

// libraryMu ধরা অবস্থায়
func saveLibrary() {
	saveToFile(libraryFile, libraryFileData{
		BookNextID:  bookNextID,
		Books:       books,
		IssueNextID: issueNextID,
		Issues:      issues,
		Settings:    librarySettings,
	})
}

// issuedCount - এই বইয়ের কয়টা কপি এখন বাইরে (libraryMu ধরা অবস্থায়)
func issuedCount(bookID int) int {
	count := 0
	for _, is := range issues {
		if is.BookID == bookID && is.ReturnDate == "" {
			count++
		}
	}
	return count
}

// GET /api/books - সব বই, কয়টা পাওয়া যাবে সহ (student-রাও দেখতে পারে)
func GetBooks(w http.ResponseWriter, r *http.Request) {
	type bookRow struct {
		Book
		Available int `json:"available"`
	}

	libraryMu.Lock()
	defer libraryMu.Unlock()

	result := []bookRow{}
	for _, b := range books {
		result = append(result, bookRow{Book: b, Available: b.Copies - issuedCount(b.ID)})
	}

	writeJSON(w, http.StatusOK, result)
}

// POST /api/books (admin) - নতুন বই
// একই নাম আর লেখকের বই আগে থাকলে শুধু কপি বাড়ে
func CreateBook(w http.ResponseWriter, r *http.Request) {
	var b Book
	if !readJSON(w, r, &b) {
		return
	}

	b.Title = strings.TrimSpace(b.Title)
	b.Author = strings.TrimSpace(b.Author)
	b.Category = strings.TrimSpace(b.Category)
	b.ISBN = strings.TrimSpace(b.ISBN)
	b.Shelf = strings.TrimSpace(b.Shelf)

	if b.Title == "" {
		http.Error(w, "Book title is required", http.StatusBadRequest)
		return
	}
	if len(b.Title) > 150 || len(b.Author) > 100 || len(b.Category) > 40 || len(b.ISBN) > 20 || len(b.Shelf) > 20 {
		http.Error(w, "One of the fields is too long", http.StatusBadRequest)
		return
	}
	if b.Copies == 0 {
		b.Copies = 1
	}
	if b.Copies < 1 || b.Copies > 1000 {
		http.Error(w, "Copies must be between 1 and 1000", http.StatusBadRequest)
		return
	}

	libraryMu.Lock()
	defer libraryMu.Unlock()

	for i := range books {
		if strings.EqualFold(books[i].Title, b.Title) && strings.EqualFold(books[i].Author, b.Author) {
			books[i].Copies += b.Copies
			saveLibrary()
			writeJSON(w, http.StatusOK, books[i])
			return
		}
	}

	b.ID = bookNextID
	bookNextID++
	b.AddedOn = today()
	books = append(books, b)
	saveLibrary()

	writeJSON(w, http.StatusCreated, b)
}

// DELETE /api/books?id=4 (admin) - কোনো কপি বাইরে থাকলে মোছা যাবে না
func DeleteBook(w http.ResponseWriter, r *http.Request) {
	id, ok := getIDFromURL(r)
	if !ok {
		http.Error(w, "Valid book ID is required", http.StatusBadRequest)
		return
	}

	libraryMu.Lock()
	defer libraryMu.Unlock()

	for i, b := range books {
		if b.ID == id {
			if issuedCount(id) > 0 {
				http.Error(w, "Some copies of this book are still out. Take them back first", http.StatusConflict)
				return
			}
			books = append(books[:i], books[i+1:]...)
			saveLibrary()
			w.WriteHeader(http.StatusNoContent)
			return
		}
	}

	http.Error(w, "Book not found", http.StatusNotFound)
}

// GET /api/library/settings
func GetLibrarySettings(w http.ResponseWriter, r *http.Request) {
	libraryMu.Lock()
	defer libraryMu.Unlock()
	writeJSON(w, http.StatusOK, librarySettings)
}

// PUT /api/library/settings (admin) body: {"loanDays":14,"finePerDay":5,"maxBooks":3}
func SaveLibrarySettings(w http.ResponseWriter, r *http.Request) {
	var s LibrarySettings
	if !readJSON(w, r, &s) {
		return
	}

	if s.LoanDays < 1 || s.LoanDays > 90 || s.FinePerDay < 0 || s.FinePerDay > 1000 || s.MaxBooks < 1 || s.MaxBooks > 20 {
		http.Error(w, "Loan days 1-90, fine 0-1000 a day, max books 1-20", http.StatusBadRequest)
		return
	}

	libraryMu.Lock()
	librarySettings = s
	saveLibrary()
	libraryMu.Unlock()

	writeJSON(w, http.StatusOK, s)
}
