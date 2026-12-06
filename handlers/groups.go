package handlers

import (
	"net/http"
	"strings"
	"sync"
)

// groups.go - Group management
// Class Nine থেকে Twelve-এ Science, Humanities, Business Studies
// group অনুযায়ী subject আলাদা হয় (subjects.go দেখো)
const groupsFile = "data/groups.json"

type Group struct {
	ID    int    `json:"id"`
	Class string `json:"class"`
	Name  string `json:"name"`
}

var groups []Group
var groupNextID = 1
var groupMu sync.Mutex

type groupsFileData struct {
	NextID int     `json:"nextId"`
	Groups []Group `json:"groups"`
}

func LoadGroups() error {
	var saved groupsFileData
	err := loadFromFile(groupsFile, &saved)
	if err != nil {
		return err
	}
	groups = saved.Groups
	if saved.NextID > 0 {
		groupNextID = saved.NextID
	}
	return nil
}

func saveGroups() {
	saveToFile(groupsFile, groupsFileData{NextID: groupNextID, Groups: groups})
}

// GET /api/groups?class=Class Nine - কতজন student সহ
func GetGroups(w http.ResponseWriter, r *http.Request) {
	class := strings.TrimSpace(r.URL.Query().Get("class"))
	allStudents := getAllStudents()

	type groupRow struct {
		Group
		Students int `json:"students"`
	}

	groupMu.Lock()
	defer groupMu.Unlock()

	result := []groupRow{}
	for _, g := range groups {
		if class != "" && !strings.EqualFold(g.Class, class) {
			continue
		}

		row := groupRow{Group: g}
		for _, s := range allStudents {
			if strings.EqualFold(s.Class, g.Class) && strings.EqualFold(s.Group, g.Name) {
				row.Students++
			}
		}
		result = append(result, row)
	}

	writeJSON(w, http.StatusOK, result)
}

// POST /api/groups (admin) body: {"class":"Class Nine","name":"Science"}
func CreateGroup(w http.ResponseWriter, r *http.Request) {
	var g Group
	if !readJSON(w, r, &g) {
		return
	}

	g.Class = strings.TrimSpace(g.Class)
	g.Name = strings.TrimSpace(g.Name)
	if g.Class == "" || g.Name == "" || len(g.Name) > 30 {
		http.Error(w, "Class and group name are required (max 30 characters)", http.StatusBadRequest)
		return
	}

	groupMu.Lock()
	defer groupMu.Unlock()

	for _, old := range groups {
		if strings.EqualFold(old.Class, g.Class) && strings.EqualFold(old.Name, g.Name) {
			http.Error(w, "This group already exists", http.StatusConflict)
			return
		}
	}

	g.ID = groupNextID
	groupNextID++
	groups = append(groups, g)
	saveGroups()

	writeJSON(w, http.StatusCreated, g)
}

// DELETE /api/groups?id=2 (admin) - student থাকলে মোছা যাবে না
func DeleteGroup(w http.ResponseWriter, r *http.Request) {
	id, ok := getIDFromURL(r)
	if !ok {
		http.Error(w, "Valid group ID is required", http.StatusBadRequest)
		return
	}

	allStudents := getAllStudents()

	groupMu.Lock()
	defer groupMu.Unlock()

	for i, g := range groups {
		if g.ID != id {
			continue
		}

		for _, s := range allStudents {
			if strings.EqualFold(s.Class, g.Class) && strings.EqualFold(s.Group, g.Name) {
				http.Error(w, "This group still has students", http.StatusConflict)
				return
			}
		}

		groups = append(groups[:i], groups[i+1:]...)
		saveGroups()

		w.WriteHeader(http.StatusNoContent)
		return
	}

	http.Error(w, "Group not found", http.StatusNotFound)
}
