package models

type User struct {
	Username string `json:"username"`
	Age      int    `json:"age"`
	DOB      string `json:"date_of_birth"`
}
