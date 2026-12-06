package handlers

import (
	"net/http"
	"strings"
	"sync"
	"time"

	"school-management/auth"
)

// notices.go - School notice, Exam notice, Holiday notice
// "all" audience-এর notice website-এর home page-এও দেখায় (login ছাড়া)
const noticesFile = "data/notices.json"

type Notice struct {
	ID          int    `json:"id"`
	Type        string `json:"type"` // "school", "exam", "holiday"
	Title       string `json:"title"`
	Body        string `json:"body"`
	Audience    string `json:"audience"` // "all", "students", "teachers"
	Date        string `json:"date"`     // কবে দেওয়া হলো
	HolidayFrom string `json:"holidayFrom,omitempty"`
	HolidayTo   string `json:"holidayTo,omitempty"`
	Pinned      bool   `json:"pinned"` // উপরে আটকে থাকবে
	PostedBy    string `json:"postedBy"`
}

var notices []Notice
var noticeNextID = 1
var noticeMu sync.Mutex

type noticesFileData struct {
	NextID  int      `json:"nextId"`
	Notices []Notice `json:"notices"`
}

func LoadNotices() error {
	var saved noticesFileData
	err := loadFromFile(noticesFile, &saved)
	if err != nil {
		return err
	}
	notices = saved.Notices
	if saved.NextID > 0 {
		noticeNextID = saved.NextID
	}
	return nil
}

func saveNotices() {
	saveToFile(noticesFile, noticesFileData{NextID: noticeNextID, Notices: notices})
}

// holidayOn - এই তারিখে কোনো ছুটি থাকলে তার নাম ("" = ছুটি নেই)
// attendance-এর সময় দেখাতে লাগে
func holidayOn(date string) string {
	noticeMu.Lock()
	defer noticeMu.Unlock()

	for _, n := range notices {
		if n.Type == "holiday" && date >= n.HolidayFrom && date <= n.HolidayTo {
			return n.Title
		}
	}
	return ""
}

// sortedNotices - pinned আগে, তারপর নতুনগুলো (noticeMu ধরা অবস্থায় call করতে হবে)
func sortedNotices() []Notice {
	result := []Notice{}

	// প্রথমে pinned (নতুনটা আগে)
	for i := len(notices) - 1; i >= 0; i-- {
		if notices[i].Pinned {
			result = append(result, notices[i])
		}
	}
	// তারপর বাকিগুলো
	for i := len(notices) - 1; i >= 0; i-- {
		if !notices[i].Pinned {
			result = append(result, notices[i])
		}
	}
	return result
}

// GET /api/notices?type=exam - login করা মানুষের জন্য
// student: "all" আর "students", teacher/admin: সব
func GetNotices(w http.ResponseWriter, r *http.Request) {
	sess, _ := auth.CurrentSession(r)
	noticeType := r.URL.Query().Get("type")

	noticeMu.Lock()
	defer noticeMu.Unlock()

	result := []Notice{}
	for _, n := range sortedNotices() {
		// type বাছাই করলে শুধু সেই type
		if noticeType != "" && n.Type != noticeType {
			continue
		}
		// "teachers only" notice student দেখবে না
		if sess.Role != auth.RoleAdmin && n.Audience == "teachers" {
			continue
		}
		result = append(result, n)
	}

	writeJSON(w, http.StatusOK, result)
}

// GET /api/public-notices - website-এর home page-এর জন্য (login লাগে না)
func GetPublicNotices(w http.ResponseWriter, r *http.Request) {
	noticeMu.Lock()
	defer noticeMu.Unlock()

	result := []Notice{}
	for _, n := range sortedNotices() {
		// শুধু "Everyone" notice, সর্বোচ্চ 8 টা
		if n.Audience == "all" && len(result) < 8 {
			result = append(result, n)
		}
	}

	writeJSON(w, http.StatusOK, result)
}

// POST /api/notices (admin)
// body: {"type":"holiday","title":"Victory Day","body":"School will remain closed.","audience":"all",
//
//	"holidayFrom":"2026-12-16","holidayTo":"2026-12-16","pinned":false}
func CreateNotice(w http.ResponseWriter, r *http.Request) {
	sess, _ := auth.CurrentSession(r)

	var n Notice
	if !readJSON(w, r, &n) {
		return
	}

	n.Title = strings.TrimSpace(n.Title)
	n.Body = strings.TrimSpace(n.Body)

	if n.Type != "school" && n.Type != "exam" && n.Type != "holiday" {
		http.Error(w, "Notice type must be school, exam or holiday", http.StatusBadRequest)
		return
	}
	if n.Audience == "" {
		n.Audience = "all"
	}
	if n.Audience != "all" && n.Audience != "students" && n.Audience != "teachers" {
		http.Error(w, "Audience must be all, students or teachers", http.StatusBadRequest)
		return
	}
	if n.Title == "" || len(n.Title) > 120 {
		http.Error(w, "Title is required (max 120 characters)", http.StatusBadRequest)
		return
	}
	if len(n.Body) > 3000 {
		http.Error(w, "Notice text is too long (max 3000 characters)", http.StatusBadRequest)
		return
	}

	if n.Type == "holiday" {
		if n.HolidayTo == "" {
			n.HolidayTo = n.HolidayFrom // এক দিনের ছুটি
		}
		_, err1 := time.Parse("2006-01-02", n.HolidayFrom)
		_, err2 := time.Parse("2006-01-02", n.HolidayTo)
		if err1 != nil || err2 != nil || n.HolidayFrom > n.HolidayTo {
			http.Error(w, "Holiday needs a start date (and an end date on or after it)", http.StatusBadRequest)
			return
		}
	} else {
		n.HolidayFrom = ""
		n.HolidayTo = ""
	}

	n.Date = today()
	n.PostedBy = sess.Name

	noticeMu.Lock()
	n.ID = noticeNextID
	noticeNextID++
	notices = append(notices, n)
	saveNotices()
	noticeMu.Unlock()

	writeJSON(w, http.StatusCreated, n)
}

// DELETE /api/notices?id=4 (admin)
func DeleteNotice(w http.ResponseWriter, r *http.Request) {
	id, ok := getIDFromURL(r)
	if !ok {
		http.Error(w, "Valid notice ID is required", http.StatusBadRequest)
		return
	}

	noticeMu.Lock()
	defer noticeMu.Unlock()

	for i, n := range notices {
		if n.ID == id {
			notices = append(notices[:i], notices[i+1:]...)
			saveNotices()
			w.WriteHeader(http.StatusNoContent)
			return
		}
	}

	http.Error(w, "Notice not found", http.StatusNotFound)
}
