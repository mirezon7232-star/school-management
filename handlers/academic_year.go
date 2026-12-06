package handlers

import (
	"net/http"
	"strings"
	"sync"
	"time"
)


const yearsFile = "data/academic_years.json"

type AcademicYear struct {
	ID        int    `json:"id"`
	Name      string `json:"name"` 
	StartDate string `json:"startDate"`
	EndDate   string `json:"endDate"`
	Current   bool   `json:"current"`
}

var academicYears []AcademicYear
var yearNextID = 1
var yearMu sync.Mutex

type yearsFileData struct {
	NextID int            `json:"nextId"`
	Years  []AcademicYear `json:"years"`
}

func LoadAcademicYears() error {
	var saved yearsFileData
	err := loadFromFile(yearsFile, &saved)
	if err != nil {
		return err
	}
	academicYears = saved.Years
	if saved.NextID > 0 {
		yearNextID = saved.NextID
	}
	return nil
}

func saveAcademicYears() {
	saveToFile(yearsFile, yearsFileData{NextID: yearNextID, Years: academicYears})
}


func currentAcademicYear() string {
	yearMu.Lock()
	defer yearMu.Unlock()

	for _, y := range academicYears {
		if y.Current {
			return y.Name
		}
	}
	return ""
}


func GetAcademicYears(w http.ResponseWriter, r *http.Request) {
	yearMu.Lock()
	defer yearMu.Unlock()

	result := []AcademicYear{}
	for i := len(academicYears) - 1; i >= 0; i-- {
		result = append(result, academicYears[i])
	}
	writeJSON(w, http.StatusOK, result)
}


func CreateAcademicYear(w http.ResponseWriter, r *http.Request) {
	var y AcademicYear
	if !readJSON(w, r, &y) {
		return
	}

	y.Name = strings.TrimSpace(y.Name)
	if y.Name == "" || len(y.Name) > 20 {
		http.Error(w, "Year name is required (max 20 characters)", http.StatusBadRequest)
		return
	}

	_, err1 := time.Parse("2006-01-02", y.StartDate)
	_, err2 := time.Parse("2006-01-02", y.EndDate)
	if err1 != nil || err2 != nil || y.StartDate >= y.EndDate {
		http.Error(w, "Start date must be before end date", http.StatusBadRequest)
		return
	}

	yearMu.Lock()
	defer yearMu.Unlock()

	for _, old := range academicYears {
		if strings.EqualFold(old.Name, y.Name) {
			http.Error(w, "This academic year already exists", http.StatusConflict)
			return
		}
	}

	y.ID = yearNextID
	yearNextID++
	y.Current = len(academicYears) == 0 
	academicYears = append(academicYears, y)
	saveAcademicYears()

	writeJSON(w, http.StatusCreated, y)
}


func SetCurrentAcademicYear(w http.ResponseWriter, r *http.Request) {
	id, ok := getIDFromURL(r)
	if !ok {
		http.Error(w, "Valid year ID is required", http.StatusBadRequest)
		return
	}

	yearMu.Lock()
	defer yearMu.Unlock()

	found := false
	for i := range academicYears {
		if academicYears[i].ID == id {
			found = true
		}
	}
	if !found {
		http.Error(w, "Academic year not found", http.StatusNotFound)
		return
	}

	
	for i := range academicYears {
		academicYears[i].Current = academicYears[i].ID == id
	}
	saveAcademicYears()

	w.WriteHeader(http.StatusNoContent)
}


func DeleteAcademicYear(w http.ResponseWriter, r *http.Request) {
	id, ok := getIDFromURL(r)
	if !ok {
		http.Error(w, "Valid year ID is required", http.StatusBadRequest)
		return
	}

	yearMu.Lock()
	defer yearMu.Unlock()

	for i, y := range academicYears {
		if y.ID == id {
			if y.Current {
				http.Error(w, "You cannot delete the current academic year", http.StatusConflict)
				return
			}
			academicYears = append(academicYears[:i], academicYears[i+1:]...)
			saveAcademicYears()

			w.WriteHeader(http.StatusNoContent)
			return
		}
	}

	http.Error(w, "Academic year not found", http.StatusNotFound)
}
