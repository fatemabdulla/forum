package handlers

import (
	"forum/auth"        
	db "forum/database" 
	"forum/models"      
	"html/template"
	"log"
	"net/http"
	"strconv"
	"strings"
     "regexp"
	"golang.org/x/crypto/bcrypt"
)

var templates *template.Template

func Init(tmpl *template.Template) {
	templates = tmpl
}

func renderTemplate(w http.ResponseWriter, name string, data interface{}, status int) {
	funcs := template.FuncMap{
		"add": func(a, b int) int { return a + b },
	}

	tmpl := template.New("").Funcs(funcs)
	tmpl, err := tmpl.ParseFiles("./templates/base.html", "./templates/"+name)
	
	if err != nil {
		log.Printf("Template parsing error (%s): %v", name, err)
		http.Error(w, "Internal Server Error", http.StatusInternalServerError)
		return
	}

	w.WriteHeader(status)
	if err := tmpl.ExecuteTemplate(w, name, data); err != nil {
		log.Printf("Template execution error (%s): %v", name, err)
	}
}

func renderError(w http.ResponseWriter, user *models.User, msg string, status int) {
	cats, _ := db.GetAllCategories()
	renderTemplate(w, "error.html", models.PageData{User: user, Error: msg, Categories: cats}, status)
}

func Index(w http.ResponseWriter, r *http.Request) {
	if r.URL.Path != "/" {
		user, _ := auth.GetCurrentUser(r)
		renderError(w, user, "Page not found", http.StatusNotFound)
		return
	}

	user, _ := auth.GetCurrentUser(r)
	filter := r.URL.Query().Get("filter")
categoryIDStr := r.URL.Query().Get("category")
    categoryID, _ := strconv.Atoi(categoryIDStr)

	userID := 0
	if user != nil {
		userID = user.ID
	}

	if (filter == "my" || filter == "liked") && user == nil {
		http.Redirect(w, r, "/login", http.StatusSeeOther)
		return
	}

	posts, err := db.GetPosts(userID, filter, categoryID)
	if err != nil {
		log.Println("GetPosts error:", err)
		renderError(w, user, "Internal Server Error", http.StatusInternalServerError)
		return
	}

	cats, _ := db.GetAllCategories()
	renderTemplate(w, "index.html", models.PageData{
		User:       user,
		Posts:      posts,
		Categories: cats,
		Filter:     filter,
		CurrentCategoryID: categoryID,
	}, http.StatusOK)
}

func RegisterGet(w http.ResponseWriter, r *http.Request) {
	user, _ := auth.GetCurrentUser(r)
	if user != nil {
		http.Redirect(w, r, "/", http.StatusSeeOther)
		return
	}
	renderTemplate(w, "register.html", models.PageData{}, http.StatusOK)
}

func RegisterPost(w http.ResponseWriter, r *http.Request) {
	if err := r.ParseForm(); err != nil {
		renderTemplate(w, "register.html", models.PageData{Error: "Bad request"}, http.StatusBadRequest)
		return
	}

	email := strings.TrimSpace(r.FormValue("email"))
	username := strings.TrimSpace(r.FormValue("username"))
	password := r.FormValue("password")

	if email == "" || username == "" || password == "" {
		renderTemplate(w, "register.html", models.PageData{Error: "All fields are required"}, http.StatusBadRequest)
		return
	}

	if len(username) < 3 || len(username) > 20 {
		renderTemplate(w, "register.html", models.PageData{Error: "Username must be between 3 and 20 characters"}, http.StatusBadRequest)
		return
	}
     if !isStrongPassword(password) {
        renderTemplate(w, "register.html", models.PageData{
            Error: "Password must include uppercase, lowercase, numbers, and special characters.",
        }, http.StatusBadRequest)
        return
    }

	if db.EmailExists(email) {
		renderTemplate(w, "register.html", models.PageData{Error: "Email already taken"}, http.StatusBadRequest)
		return
	}
	if db.UsernameExists(username) {
		renderTemplate(w, "register.html", models.PageData{Error: "Username already taken"}, http.StatusBadRequest)
		return
	}

	hashed, err := bcrypt.GenerateFromPassword([]byte(password), bcrypt.DefaultCost)
	if err != nil {
		renderTemplate(w, "register.html", models.PageData{Error: "Internal Server Error"}, http.StatusInternalServerError)
		return
	}

	if err := db.CreateUser(email, username, string(hashed)); err != nil {
		renderTemplate(w, "register.html", models.PageData{Error: "Internal Server Error"}, http.StatusInternalServerError)
		return
	}

	http.Redirect(w, r, "/login", http.StatusSeeOther)
}

func LoginGet(w http.ResponseWriter, r *http.Request) {
	user, _ := auth.GetCurrentUser(r)
	if user != nil {
		http.Redirect(w, r, "/", http.StatusSeeOther)
		return
	}
	renderTemplate(w, "login.html", models.PageData{}, http.StatusOK)
}

func LoginPost(w http.ResponseWriter, r *http.Request) {
	if err := r.ParseForm(); err != nil {
		renderTemplate(w, "login.html", models.PageData{Error: "Bad request"}, http.StatusBadRequest)
		return
	}

	email := strings.TrimSpace(r.FormValue("email"))
	password := r.FormValue("password")

	if email == "" || password == "" {
		renderTemplate(w, "login.html", models.PageData{Error: "All fields are required"}, http.StatusBadRequest)
		return
	}

	user, err := db.GetUserByEmail(email)
	if err != nil || bcrypt.CompareHashAndPassword([]byte(user.Password), []byte(password)) != nil {
		renderTemplate(w, "login.html", models.PageData{Error: "Invalid email or password"}, http.StatusUnauthorized)
		return
	}

	if err := auth.CreateSession(w, user.ID); err != nil {
		renderTemplate(w, "login.html", models.PageData{Error: "Internal Server Error"}, http.StatusInternalServerError)
		return
	}

	http.Redirect(w, r, "/", http.StatusSeeOther)
}

func Logout(w http.ResponseWriter, r *http.Request) {
	auth.Logout(w, r) 
	http.Redirect(w, r, "/", http.StatusSeeOther)
}

func PostView(w http.ResponseWriter, r *http.Request) {
	user, _ := auth.GetCurrentUser(r)

	idStr := strings.TrimPrefix(r.URL.Path, "/post/")
	postID, err := strconv.Atoi(idStr)
	if err != nil || postID <= 0 {
		renderError(w, user, "Post not found", http.StatusNotFound)
		return
	}

	userID := 0
	if user != nil {
		userID = user.ID
	}

	post, err := db.GetPostByID(postID, userID)
	if err != nil {
		renderError(w, user, "Post not found", http.StatusNotFound)
		return
	}

	comments, err := db.GetCommentsByPost(postID, userID)
	if err != nil {
		renderError(w, user, "Internal Server Error", http.StatusInternalServerError)
		return
	}

	cats, _ := db.GetAllCategories()
	renderTemplate(w, "post.html", models.PageData{
		User:       user,
		Post:       post,
		Comments:   comments,
		Categories: cats,
	}, http.StatusOK)
}

func CreatePostGet(w http.ResponseWriter, r *http.Request) {
	user, _ := auth.GetCurrentUser(r)
	if user == nil {
		http.Redirect(w, r, "/login", http.StatusSeeOther)
		return
	}
	cats, _ := db.GetAllCategories()
	renderTemplate(w, "create_post.html", models.PageData{User: user, Categories: cats}, http.StatusOK)
}

func CreatePostPost(w http.ResponseWriter, r *http.Request) {
	user, _ := auth.GetCurrentUser(r)
	if user == nil {
		http.Redirect(w, r, "/login", http.StatusSeeOther)
		return
	}

	if err := r.ParseForm(); err != nil {
		cats, _ := db.GetAllCategories()
		renderTemplate(w, "create_post.html", models.PageData{User: user, Error: "Bad request", Categories: cats}, http.StatusBadRequest)
		return
	}

	title := strings.TrimSpace(r.FormValue("title"))
	content := strings.TrimSpace(r.FormValue("content"))
	catStrs := r.Form["categories"]

	if len(title) < 3 || len(title) > 100 {
		cats, _ := db.GetAllCategories()
		renderTemplate(w, "create_post.html", models.PageData{User: user, Error: "Title must be between 3 and 100 characters", Categories: cats}, http.StatusBadRequest)
		return
	}
	if len(content) < 10 {
		cats, _ := db.GetAllCategories()
		renderTemplate(w, "create_post.html", models.PageData{User: user, Error: "Content must be at least 10 characters", Categories: cats}, http.StatusBadRequest)
		return
	}

	if len(catStrs) == 0 {
		cats, _ := db.GetAllCategories()
		renderTemplate(w, "create_post.html", models.PageData{User: user, Error: "Select at least one category", Categories: cats}, http.StatusBadRequest)
		return
	}

	var catIDs []int
	for _, s := range catStrs {
		id, err := strconv.Atoi(s)
		if err == nil {
			catIDs = append(catIDs, id)
		}
	}

	postID, err := db.CreatePost(user.ID, title, content, catIDs)
	if err != nil {
		cats, _ := db.GetAllCategories()
		renderTemplate(w, "create_post.html", models.PageData{User: user, Error: "Internal Server Error", Categories: cats}, http.StatusInternalServerError)
		return
	}

	http.Redirect(w, r, "/post/"+strconv.FormatInt(postID, 10), http.StatusSeeOther)
}

func CreateComment(w http.ResponseWriter, r *http.Request) {
	user, _ := auth.GetCurrentUser(r)
	if user == nil {
		http.Redirect(w, r, "/login", http.StatusSeeOther)
		return
	}

	if r.Method != http.MethodPost {
		renderError(w, user, "Method not allowed", http.StatusMethodNotAllowed)
		return
	}

	if err := r.ParseForm(); err != nil {
		renderError(w, user, "Bad request", http.StatusBadRequest)
		return
	}

	postIDStr := r.FormValue("post_id")
	content := strings.TrimSpace(r.FormValue("content"))
	postID, err := strconv.Atoi(postIDStr)
	if err != nil || postID <= 0 {
		renderError(w, user, "Bad request", http.StatusBadRequest)
		return
	}

	if len(content) == 0 {
		http.Redirect(w, r, "/post/"+postIDStr+"?error=empty", http.StatusSeeOther)
		return
	}
	if len(content) > 500 {
		renderError(w, user, "Comment is too long (max 500 characters)", http.StatusBadRequest)
		return
	}

	if err := db.CreateComment(postID, user.ID, content); err != nil {
		renderError(w, user, "Internal Server Error", http.StatusInternalServerError)
		return
	}

	http.Redirect(w, r, "/post/"+postIDStr, http.StatusSeeOther)
}

func VotePost(w http.ResponseWriter, r *http.Request) {
	user, _ := auth.GetCurrentUser(r)
	if user == nil {
		http.Redirect(w, r, "/login", http.StatusSeeOther)
		return
	}

	if r.Method != http.MethodPost {
		renderError(w, user, "Method not allowed", http.StatusMethodNotAllowed)
		return
	}

	r.ParseForm()
	postIDStr := r.FormValue("post_id")
	voteStr := r.FormValue("vote")
	redirect := r.FormValue("redirect")

	postID, err := strconv.Atoi(postIDStr)
	vote, err2 := strconv.Atoi(voteStr)
	if err != nil || err2 != nil || (vote != 1 && vote != -1) {
		renderError(w, user, "Bad request", http.StatusBadRequest)
		return
	}

	if err := db.VotePost(user.ID, postID, vote); err != nil {
		renderError(w, user, "Internal Server Error", http.StatusInternalServerError)
		return
	}

	if redirect == "" {
		redirect = "/"
	}
	http.Redirect(w, r, redirect, http.StatusSeeOther)
}

func VoteComment(w http.ResponseWriter, r *http.Request) {
	user, _ := auth.GetCurrentUser(r)
	if user == nil {
		http.Redirect(w, r, "/login", http.StatusSeeOther)
		return
	}

	if r.Method != http.MethodPost {
		renderError(w, user, "Method not allowed", http.StatusMethodNotAllowed)
		return
	}

	r.ParseForm()
	commentIDStr := r.FormValue("comment_id")
	voteStr := r.FormValue("vote")
	postIDStr := r.FormValue("post_id")

	commentID, err := strconv.Atoi(commentIDStr)
	vote, err2 := strconv.Atoi(voteStr)
	if err != nil || err2 != nil || (vote != 1 && vote != -1) {
		renderError(w, user, "Bad request", http.StatusBadRequest)
		return
	}

	if err := db.VoteComment(user.ID, commentID, vote); err != nil {
		renderError(w, user, "Internal Server Error", http.StatusInternalServerError)
		return
	}

	http.Redirect(w, r, "/post/"+postIDStr, http.StatusSeeOther)
}

func isStrongPassword(password string) bool {
	if len(password) < 8 {
		return false
	}
	var (
		hasUpper   = regexp.MustCompile(`[A-Z]`).MatchString(password)
		hasLower   = regexp.MustCompile(`[a-z]`).MatchString(password)
		hasNumber  = regexp.MustCompile(`[0-9]`).MatchString(password)
		hasSpecial = regexp.MustCompile(`[^A-Za-z0-9]`).MatchString(password)
	)
	return hasUpper && hasLower && hasNumber && hasSpecial
}
