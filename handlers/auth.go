package handlers

import (
	"database/sql"
	"fmt"
	"html/template"
	"net/http"

	"forum/database"

	"golang.org/x/crypto/bcrypt"
)

func Register(w http.ResponseWriter, r *http.Request) {

	if r.Method == "GET" {
		tmpl, _ := template.ParseFiles("templates/register.html")
		tmpl.Execute(w, nil)
		return
	}

	email := r.FormValue("email")
	username := r.FormValue("username")
	password := r.FormValue("password")

	if email == "" || username == "" || password == "" {
		http.Error(w, "Missing fields", http.StatusBadRequest)
		return
	}

	hashedPassword, _ := bcrypt.GenerateFromPassword([]byte(password), bcrypt.DefaultCost)

	query := `INSERT INTO users(email, username, password) VALUES(?,?,?)`

	_, err := database.DB.Exec(query, email, username, hashedPassword)

	if err != nil {
		http.Error(w, "User already exists", http.StatusBadRequest)
		return
	}

	fmt.Fprintln(w, "User registered successfully")
}

func Login(w http.ResponseWriter, r *http.Request) {

	if r.Method == "GET" {
		tmpl, _ := template.ParseFiles("templates/login.html")
		tmpl.Execute(w, nil)
		return
	}

	email := r.FormValue("email")
	password := r.FormValue("password")

	var storedPassword string

	query := `SELECT password FROM users WHERE email=?`

	err := database.DB.QueryRow(query, email).Scan(&storedPassword)

	if err == sql.ErrNoRows {
		http.Error(w, "Invalid credentials", http.StatusUnauthorized)
		return
	}

	err = bcrypt.CompareHashAndPassword([]byte(storedPassword), []byte(password))

	if err != nil {
		http.Error(w, "Invalid credentials", http.StatusUnauthorized)
		return
	}

	fmt.Fprintln(w, "Login successful")
}