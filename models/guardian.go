package models

type GuardianInfo struct {
	FatherName string `json:"fatherName"`
	MotherName string `json:"motherName"`
	Relation   string `json:"relation"` // Father, Mother, Uncle ...
	Phone      string `json:"phone"`
	Occupation string `json:"occupation"`
}
