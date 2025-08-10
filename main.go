package main

import (
	"database/sql"
	"encoding/json"
	"log"
	"net/http"
	"time"

	"github.com/gorilla/mux"
	_ "github.com/lib/pq"
)

var db *sql.DB

func initDB() {
	var err error
	conntStr := "user=databaseuser password=databasepassword dbname=postgres sslmode=disable"
	db, err = sql.Open("postgres", conntStr)
	if err != nil {
		log.Fatal(err)
	}

	err = db.Ping()
	if err != nil {
		log.Fatal(err)
	}
	log.Println("Successfully connected to the database!")
}

type UserData struct {
	Username     string
	Password     string
	MobileNumber string
	CountryCode  string
	CreatedAt    time.Time
	UpdatedAt    time.Time
}

func main() {
	initDB()
	router := mux.NewRouter()
	router.HandleFunc("/users/create", CreateUser).Methods("POST")
	router.HandleFunc("/users/login", login).Methods("POST")
	router.HandleFunc("/users/{username}", getUserbyname).Methods("GET")
	router.HandleFunc("/users/{username}", updateUser).Methods("PUT")
	router.HandleFunc("/users/{username}", deleteUser).Methods("DELETE")
	router.HandleFunc("/users", listUsers).Methods("GET")
	log.Println("Server running on http://localhost:8080")
	log.Fatal(http.ListenAndServe(":8080", router))

}
func CreateUser(w http.ResponseWriter, r *http.Request) {
	var Newuser UserData
	err := json.NewDecoder(r.Body).Decode(&Newuser)
	if err != nil {
		http.Error(w, "Invalid", http.StatusBadRequest)
		return
	}
	_, err = db.Exec("INSERT into users (username,password,mobilenumber,countrycode,createdat,updatedat) VALUES ($1,$2,$3,$4,NOW(),NOW())", Newuser.Username, Newuser.Password, Newuser.MobileNumber, Newuser.CountryCode)
	if err != nil {
		http.Error(w, "Failed to create a user", http.StatusInternalServerError)
		return
	}
	json.NewEncoder(w).Encode(map[string]string{"message": "the user created successfully"})

}
func login(w http.ResponseWriter, r *http.Request) {
	type valid struct {
		Username string
		Password string
	}
	var user valid
	err := json.NewDecoder(r.Body).Decode(&user)
	if err != nil {
		http.Error(w, "Invalid request", http.StatusBadRequest)
		return
	}

	var storedpassword string
	err = db.QueryRow("SELECT password FROM users Where username=$1", user.Username).Scan(&storedpassword)
	if err != nil {
		http.Error(w, "User not found", http.StatusUnauthorized)
		return
	}
	if user.Password != storedpassword {
		http.Error(w, "Wrong password", http.StatusUnauthorized)
		return
	}
	json.NewEncoder(w).Encode(map[string]string{"message": "Login successful"})
}

func getUserbyname(w http.ResponseWriter, r *http.Request) {
	username := mux.Vars(r)["username"]
	var user UserData
	err := db.QueryRow("SELECT username, mobilenumber, countrycode, createdat, updatedat FROM users WHERE username=$1", username).
		Scan(&user.Username, &user.MobileNumber, &user.CountryCode, &user.CreatedAt, &user.UpdatedAt)
	if err != nil {
		http.Error(w, "User not found", http.StatusNotFound)
		return
	}
	json.NewEncoder(w).Encode(user)
}

func updateUser(w http.ResponseWriter, r *http.Request) {
	username := mux.Vars(r)["username"]
	var updatedUser UserData
	err := json.NewDecoder(r.Body).Decode(&updatedUser)
	if err != nil {
		http.Error(w, "Failed", http.StatusBadRequest)
		return
	}
	_, err = db.Exec("UPDATE users SET mobilenumber=$1 , countrycode =$2 ,updatedat = NOW() WHERE username=$3", updatedUser.MobileNumber, updatedUser.CountryCode, username)
	if err != nil {
		http.Error(w, "Failed to update the user", http.StatusInternalServerError)
		return
	}

	json.NewEncoder(w).Encode(map[string]string{"message": "User updated successfuly"})
}
func deleteUser(w http.ResponseWriter, r *http.Request) {
	username := mux.Vars(r)["username"]
	_, err := db.Exec("DELETE FROM users WHERE username=$1", username)
	if err != nil {
		http.Error(w, "Failed", http.StatusInternalServerError)
		return
	}
	json.NewEncoder(w).Encode(map[string]string{"message": "User deleted successfuly"})
}

func listUsers(w http.ResponseWriter, r *http.Request) {
	rows, err := db.Query("SELECT username,mobilenumber,countrycode,createdat,updatedat FROM users")
	if err != nil {
		http.Error(w, "Failed", http.StatusInternalServerError)
		return
	}
	var users []UserData
	for rows.Next() {
		var user UserData
		err := rows.Scan(&user.Username, &user.MobileNumber, &user.CountryCode, &user.CreatedAt, &user.UpdatedAt)
		if err != nil {
			http.Error(w, "ERROR", http.StatusInternalServerError)
			return
		}
		users = append(users, user)
	}
	json.NewEncoder(w).Encode(users)
}
