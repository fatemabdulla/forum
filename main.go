package main

import (
	"forum/internal/db"
	"forum/internal/handlers"
	"html/template"
	"log"
	"net/http"
	"time"
)

func main() {
	if err := db.Init("./forum.db"); err != nil {
		log.Fatal("Database init failed:", err)
	}
	log.Println("Database initialized")

	go func() {
		for {
			time.Sleep(1 * time.Hour)
			db.DeleteExpiredSessions()
		}
	}()

	tmpl, err := template.New("").Funcs(template.FuncMap{
		"add": func(a, b int) int { return a + b },
	}).ParseGlob("./templates/*.html")
	if err != nil {
		log.Fatal("Template parse failed:", err)
	}

	handlers.Init(tmpl)

	mux := http.NewServeMux()

	mux.Handle("/static/", http.StripPrefix("/static/", http.FileServer(http.Dir("./static"))))

	mux.HandleFunc("/", handlers.Index)
	mux.HandleFunc("/register", routeMethod(handlers.RegisterGet, handlers.RegisterPost))
	mux.HandleFunc("/login", routeMethod(handlers.LoginGet, handlers.LoginPost))
	mux.HandleFunc("/logout", handlers.Logout)
	mux.HandleFunc("/post/create", routeMethod(handlers.CreatePostGet, handlers.CreatePostPost))
	mux.HandleFunc("/post/", handlers.PostView)
	mux.HandleFunc("/comment/create", handlers.CreateComment)
	mux.HandleFunc("/vote/post", handlers.VotePost)
	mux.HandleFunc("/vote/comment", handlers.VoteComment)

	log.Println("Server running on :8080")
	if err := http.ListenAndServe(":8080", mux); err != nil {
		log.Fatal(err)
	}
}

func routeMethod(get, post http.HandlerFunc) http.HandlerFunc {
	return func(w http.ResponseWriter, r *http.Request) {
		switch r.Method {
		case http.MethodGet:
			get(w, r)
		case http.MethodPost:
			post(w, r)
		default:
			http.Error(w, "Method Not Allowed", http.StatusMethodNotAllowed)
		}
	}
}