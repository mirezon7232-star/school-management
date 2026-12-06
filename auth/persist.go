package auth

import (
	"encoding/json"
	"log"
	"os"
)

const accountsFile = "data/accounts.json"


type savedAccount struct {
	Username  string `json:"username"`
	Name      string `json:"name"`
	Role      string `json:"role"`
	StudentID int    `json:"studentId"`
	Subject   string `json:"subject"`
	Hash      string `json:"hash"`
	Password  string `json:"password"` // admin দেখতে পারে
}

func loadAccounts() error {
	data, err := os.ReadFile(accountsFile)
	if err != nil {
		
		if os.IsNotExist(err) {
			return nil
		}
		return err
	}

	var list []savedAccount
	err = json.Unmarshal(data, &list)
	if err != nil {
		return err
	}

	for _, a := range list {
		
		if IsAdminName(a.Username) {
			continue
		}

		accounts[a.Username] = &account{
			Session: Session{
				Username:  a.Username,
				Name:      a.Name,
				Role:      a.Role,
				StudentID: a.StudentID,
			},
			subject: a.Subject,
			hash:    []byte(a.Hash),
			plain:   a.Password,
		}
	}

	return nil
}


func saveAccounts() {
	var list []savedAccount

	for _, a := range accounts {
		if a.Owner {
			continue
		}

		list = append(list, savedAccount{
			Username:  a.Username,
			Name:      a.Name,
			Role:      a.Role,
			StudentID: a.StudentID,
			Subject:   a.subject,
			Hash:      string(a.hash),
			Password:  a.plain,
		})
	}

	data, err := json.MarshalIndent(list, "", "  ")
	if err != nil {
		log.Println("Could not save accounts:", err)
		return
	}

	os.MkdirAll("data", 0755)

	err = os.WriteFile(accountsFile, data, 0600)
	if err != nil {
		log.Println("Could not save accounts:", err)
	}
}
