// manage user
package handlers

import (
	"encoding/json"
	"godb/database"
	"godb/models"
	"net/http"
)

func CreateUserHandler(w http.ResponseWriter, r *http.Request) {
	var user models.User

	if r.Method != "POST" {
		http.Error(w, "Method not allowed", http.StatusMethodNotAllowed)
		return
	}

	err := json.NewDecoder(r.Body).Decode(&user)

	defer r.Body.Close()

	if err != nil {
		http.Error(w, "Invalid JSON", http.StatusBadRequest)
		return
	}

	query := `INSERT INTO users (username, 	age, date_of_birth)
			  VALUES ($1, $2, $3)`

	_, err = database.DB.Exec(query, user.Username, user.Age, user.DOB)
	if err != nil {
		http.Error(w, "Database Error", http.StatusInternalServerError)
		return
	}

	w.Header().Set("Content-Type", "application/json")
	w.WriteHeader(http.StatusCreated) // 201 Created
	json.NewEncoder(w).Encode(user)

}
