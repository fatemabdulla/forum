package models

import "time"

type User struct {
	ID        int
	Email     string
	Username  string
	Password  string
	CreatedAt time.Time
}

type Session struct {
	ID        string
	UserID    int
	ExpiresAt time.Time
}

type Category struct {
	ID   int
	Name string
}

type Post struct {
	ID         int
	UserID     int
	Username   string
	Title      string
	Content    string
	CreatedAt  time.Time
	Categories []Category
	Likes      int
	Dislikes   int
	UserVote   int // 1 = like, -1 = dislike, 0 = none
	Comments   int
}

type Comment struct {
	ID        int
	PostID    int
	UserID    int
	Username  string
	Content   string
	CreatedAt time.Time
	Likes     int
	Dislikes  int
	UserVote  int
}

type PageData struct {
	User       *User
	Posts      []Post
	Post       *Post
	Comments   []Comment
	Categories []Category
	Error      string
	Filter     string
	CurrentCategoryID int
}