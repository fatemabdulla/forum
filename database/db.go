package db

import (
	"database/sql"
	"fmt"
	"forum/models"
	"log"
	"time"

	_ "github.com/mattn/go-sqlite3"
)

var DB *sql.DB

func Init(dataSourceName string) error {
	var err error
	DB, err = sql.Open("sqlite3", dataSourceName)
	if err != nil {
		return fmt.Errorf("error opening database: %w", err)
	}

	DB.SetMaxOpenConns(1)

	if err = DB.Ping(); err != nil {
		return fmt.Errorf("error connecting to database: %w", err)
	}

	return createTables()
}

func createTables() error {
	queries := []string{
		`CREATE TABLE IF NOT EXISTS users (
			id INTEGER PRIMARY KEY AUTOINCREMENT,
			email TEXT UNIQUE NOT NULL,
			username TEXT UNIQUE NOT NULL,
			password TEXT NOT NULL,
			created_at DATETIME DEFAULT CURRENT_TIMESTAMP
		)`,
		`CREATE TABLE IF NOT EXISTS sessions (
			id TEXT PRIMARY KEY,
			user_id INTEGER NOT NULL,
			expires_at DATETIME NOT NULL,
			FOREIGN KEY (user_id) REFERENCES users(id)
		)`,
		`CREATE TABLE IF NOT EXISTS categories (
			id INTEGER PRIMARY KEY AUTOINCREMENT,
			name TEXT UNIQUE NOT NULL
		)`,
		`CREATE TABLE IF NOT EXISTS posts (
			id INTEGER PRIMARY KEY AUTOINCREMENT,
			user_id INTEGER NOT NULL,
			title TEXT NOT NULL,
			content TEXT NOT NULL,
			created_at DATETIME DEFAULT CURRENT_TIMESTAMP,
			FOREIGN KEY (user_id) REFERENCES users(id)
		)`,
		`CREATE TABLE IF NOT EXISTS post_categories (
			post_id INTEGER NOT NULL,
			category_id INTEGER NOT NULL,
			PRIMARY KEY (post_id, category_id),
			FOREIGN KEY (post_id) REFERENCES posts(id),
			FOREIGN KEY (category_id) REFERENCES categories(id)
		)`,
		`CREATE TABLE IF NOT EXISTS comments (
			id INTEGER PRIMARY KEY AUTOINCREMENT,
			post_id INTEGER NOT NULL,
			user_id INTEGER NOT NULL,
			content TEXT NOT NULL,
			created_at DATETIME DEFAULT CURRENT_TIMESTAMP,
			FOREIGN KEY (post_id) REFERENCES posts(id),
			FOREIGN KEY (user_id) REFERENCES users(id)
		)`,
		`CREATE TABLE IF NOT EXISTS post_votes (
			user_id INTEGER NOT NULL,
			post_id INTEGER NOT NULL,
			vote INTEGER NOT NULL,
			PRIMARY KEY (user_id, post_id),
			FOREIGN KEY (user_id) REFERENCES users(id),
			FOREIGN KEY (post_id) REFERENCES posts(id)
		)`,
		`CREATE TABLE IF NOT EXISTS comment_votes (
			user_id INTEGER NOT NULL,
			comment_id INTEGER NOT NULL,
			vote INTEGER NOT NULL,
			PRIMARY KEY (user_id, comment_id),
			FOREIGN KEY (user_id) REFERENCES users(id),
			FOREIGN KEY (comment_id) REFERENCES comments(id)
		)`,
	}

	for _, q := range queries {
		if _, err := DB.Exec(q); err != nil {
			return fmt.Errorf("error creating table: %w", err)
		}
	}

	seedCategories()
	return nil
}

func seedCategories() {
	cats := []string{"General", "Technology", "Science", "Sports", "Entertainment", "Politics", "Health", "Education"}
	for _, c := range cats {
		DB.Exec(`INSERT OR IGNORE INTO categories (name) VALUES (?)`, c)
	}
}

func CreateUser(email, username, password string) error {
	_, err := DB.Exec(`INSERT INTO users (email, username, password) VALUES (?, ?, ?)`, email, username, password)
	return err
}

func GetUserByEmail(email string) (*models.User, error) {
	u := &models.User{}
	err := DB.QueryRow(`SELECT id, email, username, password FROM users WHERE email = ?`, email).
		Scan(&u.ID, &u.Email, &u.Username, &u.Password)
	if err != nil {
		return nil, err
	}
	return u, nil
}

func GetUserByID(id int) (*models.User, error) {
	u := &models.User{}
	err := DB.QueryRow(`SELECT id, email, username, password FROM users WHERE id = ?`, id).
		Scan(&u.ID, &u.Email, &u.Username, &u.Password)
	if err != nil {
		return nil, err
	}
	return u, nil
}

func EmailExists(email string) bool {
	var count int
	DB.QueryRow(`SELECT COUNT(*) FROM users WHERE email = ?`, email).Scan(&count)
	return count > 0
}

func UsernameExists(username string) bool {
	var count int
	DB.QueryRow(`SELECT COUNT(*) FROM users WHERE username = ?`, username).Scan(&count)
	return count > 0
}

func CreateSession(id string, userID int, expiresAt time.Time) error {
	_, err := DB.Exec(`INSERT INTO sessions (id, user_id, expires_at) VALUES (?, ?, ?)`, id, userID, expiresAt)
	return err
}

func GetSession(id string) (*models.Session, error) {
	s := &models.Session{}
	err := DB.QueryRow(`SELECT id, user_id, expires_at FROM sessions WHERE id = ?`, id).
		Scan(&s.ID, &s.UserID, &s.ExpiresAt)
	if err != nil {
		return nil, err
	}
	return s, nil
}

func DeleteSession(id string) error {
	_, err := DB.Exec(`DELETE FROM sessions WHERE id = ?`, id)
	return err
}

func DeleteUserSessions(userID int) error {
	_, err := DB.Exec(`DELETE FROM sessions WHERE user_id = ?`, userID)
	return err
}

func DeleteExpiredSessions() {
	_, err := DB.Exec(`DELETE FROM sessions WHERE expires_at < ?`, time.Now())
	if err != nil {
		log.Println("Error deleting expired sessions:", err)
	}
}

func GetAllCategories() ([]models.Category, error) {
	rows, err := DB.Query(`SELECT id, name FROM categories ORDER BY name`)
	if err != nil {
		return nil, err
	}
	defer rows.Close()

	var cats []models.Category
	for rows.Next() {
		var c models.Category
		if err := rows.Scan(&c.ID, &c.Name); err != nil {
			return nil, err
		}
		cats = append(cats, c)
	}
	return cats, nil
}

func CreatePost(userID int, title, content string, categoryIDs []int) (int64, error) {
	result, err := DB.Exec(`INSERT INTO posts (user_id, title, content) VALUES (?, ?, ?)`, userID, title, content)
	if err != nil {
		return 0, err
	}
	postID, err := result.LastInsertId()
	if err != nil {
		return 0, err
	}
	for _, cid := range categoryIDs {
		DB.Exec(`INSERT INTO post_categories (post_id, category_id) VALUES (?, ?)`, postID, cid)
	}
	return postID, nil
}

func GetPosts(userID int, filter string, categoryID int) ([]models.Post, error) {
	var (
		rows *sql.Rows
		err  error
	)

	baseQuery := `
		SELECT p.id, p.user_id, u.username, p.title, p.content, p.created_at,
			COALESCE(SUM(CASE WHEN pv.vote = 1 THEN 1 ELSE 0 END), 0) as likes,
			COALESCE(SUM(CASE WHEN pv.vote = -1 THEN 1 ELSE 0 END), 0) as dislikes,
			(SELECT COUNT(*) FROM comments c WHERE c.post_id = p.id) as comment_count
		FROM posts p
		JOIN users u ON p.user_id = u.id
		LEFT JOIN post_votes pv ON p.id = pv.post_id`

	switch filter {
	case "my":
		rows, err = DB.Query(baseQuery+` WHERE p.user_id = ? GROUP BY p.id ORDER BY p.created_at DESC`, userID)
	case "liked":
		rows, err = DB.Query(baseQuery+` WHERE EXISTS (SELECT 1 FROM post_votes v WHERE v.post_id = p.id AND v.user_id = ? AND v.vote = 1) GROUP BY p.id ORDER BY p.created_at DESC`, userID)
	case "category":
		rows, err = DB.Query(baseQuery+`
			JOIN post_categories pc ON p.id = pc.post_id
			WHERE pc.category_id = ? GROUP BY p.id ORDER BY p.created_at DESC`, categoryID)
	default:
		rows, err = DB.Query(baseQuery + ` GROUP BY p.id ORDER BY p.created_at DESC`)
	}

	if err != nil {
		return nil, err
	}
	defer rows.Close()

	return scanPosts(rows, userID)
}

func GetPostByID(postID, userID int) (*models.Post, error) {
	row := DB.QueryRow(`
		SELECT p.id, p.user_id, u.username, p.title, p.content, p.created_at,
			COALESCE(SUM(CASE WHEN pv.vote = 1 THEN 1 ELSE 0 END), 0),
			COALESCE(SUM(CASE WHEN pv.vote = -1 THEN 1 ELSE 0 END), 0),
			(SELECT COUNT(*) FROM comments c WHERE c.post_id = p.id)
		FROM posts p
		JOIN users u ON p.user_id = u.id
		LEFT JOIN post_votes pv ON p.id = pv.post_id
		WHERE p.id = ?
		GROUP BY p.id`, postID)

	p := &models.Post{}
	if err := row.Scan(&p.ID, &p.UserID, &p.Username, &p.Title, &p.Content, &p.CreatedAt,
		&p.Likes, &p.Dislikes, &p.Comments); err != nil {
		return nil, err
	}

	if userID > 0 {
		DB.QueryRow(`SELECT vote FROM post_votes WHERE user_id = ? AND post_id = ?`, userID, postID).Scan(&p.UserVote)
	}

	cats, _ := GetPostCategories(postID)
	p.Categories = cats
	return p, nil
}

func scanPosts(rows *sql.Rows, userID int) ([]models.Post, error) {
	var posts []models.Post
	
	for rows.Next() {
		var p models.Post
		if err := rows.Scan(&p.ID, &p.UserID, &p.Username, &p.Title, &p.Content,
			&p.CreatedAt, &p.Likes, &p.Dislikes, &p.Comments); err != nil {
			return nil, err
		}
		posts = append(posts, p)
	}
	
	rows.Close() 

	for i := range posts {
		if userID > 0 {
			DB.QueryRow(`SELECT vote FROM post_votes WHERE user_id = ? AND post_id = ?`, userID, posts[i].ID).Scan(&posts[i].UserVote)
		}
		cats, _ := GetPostCategories(posts[i].ID)
		posts[i].Categories = cats
	}
	
	return posts, nil
}

func GetPostCategories(postID int) ([]models.Category, error) {
	rows, err := DB.Query(`
		SELECT c.id, c.name FROM categories c
		JOIN post_categories pc ON c.id = pc.category_id
		WHERE pc.post_id = ?`, postID)
	if err != nil {
		return nil, err
	}
	defer rows.Close()

	var cats []models.Category
	for rows.Next() {
		var c models.Category
		rows.Scan(&c.ID, &c.Name)
		cats = append(cats, c)
	}
	return cats, nil
}

func VotePost(userID, postID, vote int) error {
	var existing int
	err := DB.QueryRow(`SELECT vote FROM post_votes WHERE user_id = ? AND post_id = ?`, userID, postID).Scan(&existing)
	if err == sql.ErrNoRows {
		_, err = DB.Exec(`INSERT INTO post_votes (user_id, post_id, vote) VALUES (?, ?, ?)`, userID, postID, vote)
		return err
	}
	if existing == vote {
		_, err = DB.Exec(`DELETE FROM post_votes WHERE user_id = ? AND post_id = ?`, userID, postID)
		return err
	}
	_, err = DB.Exec(`UPDATE post_votes SET vote = ? WHERE user_id = ? AND post_id = ?`, vote, userID, postID)
	return err
}

func VoteComment(userID, commentID, vote int) error {
	var existing int
	err := DB.QueryRow(`SELECT vote FROM comment_votes WHERE user_id = ? AND comment_id = ?`, userID, commentID).Scan(&existing)
	if err == sql.ErrNoRows {
		_, err = DB.Exec(`INSERT INTO comment_votes (user_id, comment_id, vote) VALUES (?, ?, ?)`, userID, commentID, vote)
		return err
	}
	if existing == vote {
		_, err = DB.Exec(`DELETE FROM comment_votes WHERE user_id = ? AND comment_id = ?`, userID, commentID)
		return err
	}
	_, err = DB.Exec(`UPDATE comment_votes SET vote = ? WHERE user_id = ? AND comment_id = ?`, vote, userID, commentID)
	return err
}

func CreateComment(postID, userID int, content string) error {
	_, err := DB.Exec(`INSERT INTO comments (post_id, user_id, content) VALUES (?, ?, ?)`, postID, userID, content)
	return err
}

func GetCommentsByPost(postID, userID int) ([]models.Comment, error) {
	rows, err := DB.Query(`
		SELECT cm.id, cm.post_id, cm.user_id, u.username, cm.content, cm.created_at,
			COALESCE(SUM(CASE WHEN cv.vote = 1 THEN 1 ELSE 0 END), 0),
			COALESCE(SUM(CASE WHEN cv.vote = -1 THEN 1 ELSE 0 END), 0)
		FROM comments cm
		JOIN users u ON cm.user_id = u.id
		LEFT JOIN comment_votes cv ON cm.id = cv.comment_id
		WHERE cm.post_id = ?
		GROUP BY cm.id
		ORDER BY cm.created_at ASC`, postID)
	if err != nil {
		return nil, err
	}
	defer rows.Close()

	var comments []models.Comment
	
	for rows.Next() {
		var c models.Comment
		if err := rows.Scan(&c.ID, &c.PostID, &c.UserID, &c.Username, &c.Content,
			&c.CreatedAt, &c.Likes, &c.Dislikes); err != nil {
			return nil, err
		}
		comments = append(comments, c)
	}
	
	rows.Close() 

	for i := range comments {
		if userID > 0 {
			DB.QueryRow(`SELECT vote FROM comment_votes WHERE user_id = ? AND comment_id = ?`, userID, comments[i].ID).Scan(&comments[i].UserVote)
		}
	}
	
	return comments, nil
}