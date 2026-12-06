package handlers

import (
	"strings"
	"time"

	"school-management/models"
)

// validateStudentDetails - নতুন field গুলো ঠিক আছে কিনা দেখে
// ভুল থাকলে error লেখা ফেরত দেয়, ঠিক থাকলে ""
func validateStudentDetails(s *models.Student) string {
	s.Section = strings.TrimSpace(s.Section)
	s.Gender = strings.TrimSpace(s.Gender)
	s.DateOfBirth = strings.TrimSpace(s.DateOfBirth)
	s.BloodGroup = strings.TrimSpace(s.BloodGroup)
	s.Phone = strings.TrimSpace(s.Phone)
	s.Address = strings.TrimSpace(s.Address)
	s.Group = strings.TrimSpace(s.Group)
	s.NameBangla = strings.TrimSpace(s.NameBangla)
	s.Religion = strings.TrimSpace(s.Religion)

	if len(s.NameBangla) > 300 || len(s.Religion) > 30 {
		return "One of the fields is too long"
	}

	if len(s.Section) > 20 || len(s.Phone) > 20 || len(s.Address) > 200 || len(s.Group) > 30 {
		return "One of the fields is too long"
	}

	if s.Gender != "" && s.Gender != "Male" && s.Gender != "Female" && s.Gender != "Other" {
		return "Gender must be Male, Female or Other"
	}

	if s.DateOfBirth != "" {
		_, err := time.Parse("2006-01-02", s.DateOfBirth)
		if err != nil || s.DateOfBirth > today() {
			return "Date of birth is not valid"
		}
	}

	if s.BloodGroup != "" {
		validGroups := []string{"A+", "A-", "B+", "B-", "AB+", "AB-", "O+", "O-"}
		found := false
		for _, g := range validGroups {
			if s.BloodGroup == g {
				found = true
			}
		}
		if !found {
			return "Blood group is not valid"
		}
	}

	// অভিভাবকের তথ্য (guardian.go তে আছে)
	return validateGuardian(&s.GuardianInfo)
}
