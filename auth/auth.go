package auth

import (
	"crypto/rand"
	"encoding/hex"
	db "forum/database" 
	"forum/models"      
	"net/http"
	"time"
)

const sessionCookieName = "forum_session"
const sessionDuration = 24 * time.Hour

func GenerateSessionID() (string, error) {
	b := make([]byte, 16)
	if _, err := rand.Read(b); err != nil {
		return "", err
	}
	return hex.EncodeToString(b), nil
}

func CreateSession(w http.ResponseWriter, userID int) error {
	db.DeleteUserSessions(userID)

	sessionID, err := GenerateSessionID()
	if err != nil {
		return err
	}

	expiresAt := time.Now().Add(sessionDuration)
	if err := db.CreateSession(sessionID, userID, expiresAt); err != nil {
		return err
	}

	http.SetCookie(w, &http.Cookie{
		Name:     sessionCookieName,
		Value:    sessionID,
		Expires:  expiresAt,
		HttpOnly: true,
		Path:     "/",
	})
	return nil
}

func GetCurrentUser(r *http.Request) (*models.User, error) {
	cookie, err := r.Cookie(sessionCookieName)
	if err != nil {
		return nil, nil
	}

	session, err := db.GetSession(cookie.Value)
	if err != nil {
		return nil, nil
	}

	if time.Now().After(session.ExpiresAt) {
		db.DeleteSession(session.ID)
		return nil, nil
	}

	return db.GetUserByID(session.UserID)
}

func Logout(w http.ResponseWriter, r *http.Request) {
	cookie, err := r.Cookie(sessionCookieName)
	if err == nil {
		db.DeleteSession(cookie.Value)
	}

	http.SetCookie(w, &http.Cookie{
		Name:    sessionCookieName,
		Value:   "",
		Expires: time.Unix(0, 0),
		Path:    "/",
	})
}