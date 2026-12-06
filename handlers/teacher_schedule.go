package handlers

import (
	"net/http"
	"sort"
	"strconv"
	"strings"
	"sync"
	"time"

	"school-management/auth"
)

// Teacher schedule - সপ্তাহের class routine
// কোন teacher কোন দিন কয়টা থেকে কয়টা কোন class নেবেন
const scheduleFile = "data/teacher_schedule.json"

// স্কুল খোলা থাকে রবিবার থেকে বৃহস্পতিবার
var schoolDays = []string{"Sunday", "Monday", "Tuesday", "Wednesday", "Thursday"}

type Period struct {
	ID       int    `json:"id"`
	Username string `json:"username"`
	Teacher  string `json:"teacher"`
	Day      string `json:"day"`
	Start    string `json:"start"` // "09:00"
	End      string `json:"end"`   // "09:45"
	Class    string `json:"class"`
	Section  string `json:"section"`
	Subject  string `json:"subject"`
	Room     string `json:"room"`
}

var periods []Period
var periodNextID = 1
var scheduleMu sync.Mutex

type scheduleFileData struct {
	NextID  int      `json:"nextId"`
	Periods []Period `json:"periods"`
}

func LoadSchedule() error {
	var saved scheduleFileData

	err := loadFromFile(scheduleFile, &saved)
	if err != nil {
		return err
	}

	periods = saved.Periods
	if saved.NextID > 0 {
		periodNextID = saved.NextID
	}
	return nil
}

func saveSchedule() {
	saveToFile(scheduleFile, scheduleFileData{NextID: periodNextID, Periods: periods})
}

// দিনের ক্রম (Sunday = 0, Monday = 1 ...)
func dayNumber(day string) int {
	for i, d := range schoolDays {
		if d == day {
			return i
		}
	}
	return 99
}

// getScheduleOf - একজন teacher-এর routine (username খালি দিলে সবার), দিন আর সময় অনুযায়ী সাজানো
func getScheduleOf(username string) []Period {
	scheduleMu.Lock()
	result := []Period{}
	for _, p := range periods {
		if username == "" || p.Username == username {
			result = append(result, p)
		}
	}
	scheduleMu.Unlock()

	sort.Slice(result, func(i, j int) bool {
		if result[i].Day != result[j].Day {
			return dayNumber(result[i].Day) < dayNumber(result[j].Day)
		}
		return result[i].Start < result[j].Start
	})
	return result
}

// GET /api/schedule?username=karim (খালি দিলে সবার)
// GET /api/schedule?class=Class Six&section=A - একটা class-এর routine
func GetSchedule(w http.ResponseWriter, r *http.Request) {
	username := strings.ToLower(strings.TrimSpace(r.URL.Query().Get("username")))
	class := strings.TrimSpace(r.URL.Query().Get("class"))
	section := strings.TrimSpace(r.URL.Query().Get("section"))

	list := getScheduleOf(username)

	// class দিলে শুধু সেই class আর section-এর period গুলো রাখি
	if class != "" {
		classList := []Period{}
		for _, p := range list {
			if strings.EqualFold(p.Class, class) && strings.EqualFold(p.Section, section) {
				classList = append(classList, p)
			}
		}
		list = classList
	}

	writeJSON(w, http.StatusOK, list)
}

// দুটো সময় মিলে যাচ্ছে কিনা: (09:00-09:45) আর (09:30-10:15) মিলে যায়
func timesOverlap(start1, end1, start2, end2 string) bool {
	return start1 < end2 && start2 < end1
}

// POST /api/schedule (admin) - নতুন period যোগ
func AddPeriod(w http.ResponseWriter, r *http.Request) {
	var p Period
	if !readJSON(w, r, &p) {
		return
	}

	p.Class = strings.TrimSpace(p.Class)
	p.Section = strings.TrimSpace(p.Section)
	p.Subject = strings.TrimSpace(p.Subject)
	p.Room = strings.TrimSpace(p.Room)

	teacher, found := findTeacher(p.Username)
	if !found {
		http.Error(w, "Teacher not found", http.StatusBadRequest)
		return
	}
	if dayNumber(p.Day) == 99 {
		http.Error(w, "Day must be Sunday to Thursday", http.StatusBadRequest)
		return
	}

	_, err1 := time.Parse("15:04", p.Start)
	_, err2 := time.Parse("15:04", p.End)
	if err1 != nil || err2 != nil || p.Start >= p.End {
		http.Error(w, "Start time must be before end time (like 09:00 and 09:45)", http.StatusBadRequest)
		return
	}

	if p.Class == "" || p.Subject == "" {
		http.Error(w, "Class and subject are required", http.StatusBadRequest)
		return
	}
	if len(p.Class) > 50 || len(p.Section) > 20 || len(p.Subject) > 100 || len(p.Room) > 30 {
		http.Error(w, "One of the fields is too long", http.StatusBadRequest)
		return
	}

	p.Teacher = teacher.Name

	scheduleMu.Lock()
	defer scheduleMu.Unlock()

	for _, old := range periods {
		if old.Day != p.Day || !timesOverlap(old.Start, old.End, p.Start, p.End) {
			continue
		}

		// একই teacher একই সময়ে দুই জায়গায় থাকতে পারে না
		if old.Username == p.Username {
			http.Error(w, teacher.Name+" already has "+old.Class+" at "+old.Start+"-"+old.End+" on "+old.Day, http.StatusConflict)
			return
		}

		// একই class-এ একই সময়ে দুইজন teacher থাকতে পারে না
		if strings.EqualFold(old.Class, p.Class) && strings.EqualFold(old.Section, p.Section) {
			http.Error(w, old.Class+" already has "+old.Subject+" with "+old.Teacher+" at "+old.Start+"-"+old.End, http.StatusConflict)
			return
		}
	}

	p.ID = periodNextID
	periodNextID++
	periods = append(periods, p)
	saveSchedule()

	writeJSON(w, http.StatusCreated, p)
}

// DELETE /api/schedule?id=4 (admin)
func DeletePeriod(w http.ResponseWriter, r *http.Request) {
	id, ok := getIDFromURL(r)
	if !ok {
		http.Error(w, "Valid period ID is required", http.StatusBadRequest)
		return
	}

	scheduleMu.Lock()
	defer scheduleMu.Unlock()

	for i, p := range periods {
		if p.ID == id {
			periods = append(periods[:i], periods[i+1:]...)
			saveSchedule()

			w.WriteHeader(http.StatusNoContent)
			return
		}
	}

	http.Error(w, "Period not found (id "+strconv.Itoa(id)+")", http.StatusNotFound)
}

// GET /api/my-schedule - যে teacher login করেছে তার নিজের routine
func GetMySchedule(w http.ResponseWriter, r *http.Request) {
	sess, _ := auth.CurrentSession(r)
	writeJSON(w, http.StatusOK, getScheduleOf(sess.Username))
}
