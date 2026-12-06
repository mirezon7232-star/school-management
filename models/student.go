package models

type Student struct {
	ID       int    `json:"id"`
	Name     string `json:"name"`
	Roll     int    `json:"roll"`
	Class    string `json:"class"`
	Guardian string `json:"guardian"`
	Username string `json:"username"` 
	RegNo    string `json:"regNo"`    

	NameBangla string `json:"nameBangla"` 
	Religion   string `json:"religion"`

	
	Section       string       `json:"section"`
	Gender        string       `json:"gender"`
	DateOfBirth   string       `json:"dateOfBirth"` 
	BloodGroup    string       `json:"bloodGroup"`
	Phone         string       `json:"phone"`
	Address       string       `json:"address"`
	AdmissionDate string       `json:"admissionDate"`
	GuardianInfo  GuardianInfo `json:"guardianInfo"`
	Group         string       `json:"group"` 
}

type StudentView struct {
	ID       int    `json:"id"`
	Name     string `json:"name"`
	Roll     int    `json:"roll"`
	Class    string `json:"class,omitempty"`
	Guardian string `json:"guardian,omitempty"`
	Username string `json:"username,omitempty"`
	RegNo    string `json:"regNo,omitempty"`
	Own      bool   `json:"own,omitempty"`

	NameBangla string `json:"nameBangla,omitempty"`
	Religion   string `json:"religion,omitempty"`


	Section       string        `json:"section,omitempty"`
	Gender        string        `json:"gender,omitempty"`
	DateOfBirth   string        `json:"dateOfBirth,omitempty"`
	BloodGroup    string        `json:"bloodGroup,omitempty"`
	Phone         string        `json:"phone,omitempty"`
	Address       string        `json:"address,omitempty"`
	AdmissionDate string        `json:"admissionDate,omitempty"`
	GuardianInfo  *GuardianInfo `json:"guardianInfo,omitempty"`
	Group         string        `json:"group,omitempty"`
}

type CreatedStudent struct {
	StudentView
	Password string `json:"password"`
}
