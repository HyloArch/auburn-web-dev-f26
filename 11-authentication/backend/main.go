package main

import (
	"context"
	"crypto/rand"
	"crypto/sha256"
	"database/sql"
	"encoding/json"
	"log"
	"net/http"
	"net/mail"
	"strconv"
	"strings"
	"time"

	"golang.org/x/crypto/bcrypt"
	_ "modernc.org/sqlite"
)

type Project struct {
	ID          int    `json:"id"`
	Name        string `json:"name"`
	Description string `json:"description"`
	Link        string `json:"link"`
}

type userInfo struct {
	Email    string `json:"email"`
	Password string `json:"password"`
}

type User struct {
	ID           int    `json:"id"`
	Email        string `json:"email"`
	PasswordHash string `json:"_"`
}

type Session struct {
	ID        int
	User      User
	TokenHash string
	ExpiresAt time.Time
}

type contextKey string

const userIDKey contextKey = "userID"

type Env struct {
	db *sql.DB
}

func (e *Env) getProjects(w http.ResponseWriter, r *http.Request) {
	userId, ok := r.Context().Value(userIDKey).(int)
	if !ok {
		log.Printf("getting userId from context")
	}

	rows, err := e.db.Query(
		"SELECT id, name, description, link FROM projects WHERE user_id = ?;",
		userId,
	)
	if err != nil {
		http.Error(w, "Could not fetch projects", http.StatusInternalServerError)
		return
	}
	defer rows.Close()

	projects := []Project{}

	for rows.Next() {
		var project Project

		if err := rows.Scan(
			&project.ID,
			&project.Name,
			&project.Description,
			&project.Link,
		); err != nil {
			http.Error(w, "Could not read projects", http.StatusInternalServerError)
			return
		}

		projects = append(projects, project)
	}

	if err := rows.Err(); err != nil {
		http.Error(w, "Could not read projects", http.StatusInternalServerError)
		return
	}

	w.Header().Set("Content-Type", "application/json")
	w.WriteHeader(http.StatusOK)

	if err := json.NewEncoder(w).Encode(projects); err != nil {
		log.Printf("encoding projects: %v", err)
	}
}

func (e *Env) getProjectsByID(w http.ResponseWriter, r *http.Request) {
	id, err := strconv.Atoi(r.PathValue("id"))
	if err != nil {
		http.Error(w, "Project IDs must be an integer", http.StatusBadRequest)
		return
	}

	userId, ok := r.Context().Value(userIDKey).(int)
	if !ok {
		log.Printf("getting userId from context")
	}

	rows, err := e.db.Query(
		"SELECT id, name, description, link FROM projects WHERE id = ? AND user_id = ?;",
		id,
		userId,
	)
	if err != nil {
		http.Error(w, "Could not fetch project", http.StatusInternalServerError)
		return
	}
	defer rows.Close()

	var project Project

	if rows.Next() {
		if err := rows.Scan(
			&project.ID,
			&project.Name,
			&project.Description,
			&project.Link,
		); err != nil {
			http.Error(w, "Could not read project", http.StatusInternalServerError)
			return
		}
	} else {
		if err := rows.Err(); err != nil {
			http.Error(w, "Could not read project", http.StatusInternalServerError)
		} else {
			http.Error(w, "Project not found", http.StatusNotFound)
		}
		return
	}

	w.Header().Set("Content-Type", "application/json")
	w.WriteHeader(http.StatusOK)

	if err := json.NewEncoder(w).Encode(project); err != nil {
		log.Printf("encoding projects: %v", err)
	}
}

func (e *Env) postProjects(w http.ResponseWriter, r *http.Request) {
	var project Project
	if err := json.NewDecoder(r.Body).Decode(&project); err != nil {
		http.Error(w, "Invalid JSON", http.StatusBadRequest)
		return
	}

	if strings.TrimSpace(project.Name) == "" {
		http.Error(w, "Project Name must be provided", http.StatusBadRequest)
		return
	}

	userId, ok := r.Context().Value(userIDKey).(int)
	if !ok {
		log.Printf("getting userId from context")
	}

	result, err := e.db.Exec(
		"INSERT INTO projects (name, description, link, user_id) VALUES (?, ?, ?, ?);",
		project.Name,
		project.Description,
		project.Link,
		userId,
	)
	if err != nil {
		http.Error(w, "Could not create project", http.StatusInternalServerError)
		return
	}

	id, err := result.LastInsertId()
	if err != nil {
		http.Error(w, "Could not retrieve project ID", http.StatusInternalServerError)
		return
	}

	project.ID = int(id)

	w.Header().Set("Content-Type", "application/json")
	w.WriteHeader(http.StatusCreated)

	if err := json.NewEncoder(w).Encode(project); err != nil {
		log.Printf("encoding projects: %v", err)
	}
}

func (e *Env) deleteProjectsByID(w http.ResponseWriter, r *http.Request) {
	id, err := strconv.Atoi(r.PathValue("id"))
	if err != nil {
		http.Error(w, "Project IDs must be an integer", http.StatusBadRequest)
		return
	}

	userId, ok := r.Context().Value(userIDKey).(int)
	if !ok {
		log.Printf("getting userId from context")
	}

	_, err = e.db.Exec(
		"DELETE FROM projects WHERE id = (?) AND user_id = ?;",
		id,
		userId,
	)
	if err != nil {
		http.Error(w, "Could not delete project", http.StatusBadRequest)
		return
	}

	w.WriteHeader(http.StatusNoContent)
}

func (e *Env) register(w http.ResponseWriter, r *http.Request) {
	var userInfo userInfo
	if err := json.NewDecoder(r.Body).Decode(&userInfo); err != nil {
		http.Error(w, "Invalid JSON", http.StatusBadRequest)
		return
	}

	if _, err := mail.ParseAddress(userInfo.Email); err != nil {
		http.Error(w, "Bad email address", http.StatusBadRequest)
		return
	}

	passwordHash, err := bcrypt.GenerateFromPassword(
		[]byte(userInfo.Password),
		bcrypt.DefaultCost,
	)
	if err != nil {
		http.Error(w, "Error encrypting password", http.StatusInternalServerError)
		return
	}

	result, err := e.db.Exec(
		"INSERT INTO users (email, password_hash) VALUES (?, ?)",
		userInfo.Email,
		passwordHash,
	)
	if err != nil {
		http.Error(w, "Could not create user", http.StatusInternalServerError)
		return
	}

	id, err := result.LastInsertId()
	if err != nil {
		http.Error(w, "Could not retrieve user ID", http.StatusInternalServerError)
		return
	}

	user := User{ID: int(id), Email: userInfo.Email}

	w.Header().Set("Content-Type", "application/json")
	w.WriteHeader(http.StatusCreated)

	if err := json.NewEncoder(w).Encode(user); err != nil {
		log.Printf("encoding users: %v", err)
	}
}

func (e *Env) login(w http.ResponseWriter, r *http.Request) {
	var userInfo userInfo
	if err := json.NewDecoder(r.Body).Decode(&userInfo); err != nil {
		http.Error(w, "Invalid JSON", http.StatusBadRequest)
		return
	}

	row := e.db.QueryRow("SELECT id, password_hash FROM users WHERE email = ?", userInfo.Email)
	if err := row.Err(); err != nil {
		http.Error(w, "Invalid email or password", http.StatusBadRequest)
		return
	}

	var id int
	var passwordHash []byte
	err := row.Scan(&id, &passwordHash)
	if err != nil {
		http.Error(w, "Invalid email or password", http.StatusBadRequest)
		return
	}

	err = bcrypt.CompareHashAndPassword(passwordHash, []byte(userInfo.Password))
	if err != nil {
		http.Error(w, "Invalid email or password", http.StatusBadRequest)
		return
	}

	token := rand.Text()
	tokenHash := sha256.Sum256([]byte(token))
	expiresAt := time.Now().Add(24 * time.Hour).UTC()

	_, err = e.db.Exec(
		"INSERT INTO sessions (user_id, token_hash, expires_at) VALUES (?, ?, ?)",
		id,
		tokenHash[:],
		expiresAt,
	)
	if err != nil {
		http.Error(w, "Invalid email or password", http.StatusBadRequest)
		return
	}

	cookie := &http.Cookie{
		Name:     "session",
		Value:    token,
		MaxAge:   int((24 * time.Hour).Seconds()),
		HttpOnly: true,
		// Secure: true,
	}
	http.SetCookie(w, cookie)
	w.WriteHeader(http.StatusOK)
}

func (e *Env) logout(w http.ResponseWriter, r *http.Request) {
	userId, ok := r.Context().Value(userIDKey).(int)
	if !ok {
		log.Printf("getting userId from context")
	}

	_, err := e.db.Exec(
		"DELETE FROM sessions WHERE user_id = ?;",
		userId,
	)
	if err != nil {
		http.Error(w, "Could not logout", http.StatusBadRequest)
		return
	}

	w.WriteHeader(http.StatusOK)
}

func (e *Env) me(w http.ResponseWriter, r *http.Request) {
	userId, ok := r.Context().Value(userIDKey).(int)
	if !ok {
		log.Printf("getting userId from context")
	}

	row := e.db.QueryRow(
		"SELECT email FROM users WHERE id = ?",
		userId,
	)
	if err := row.Err(); err != nil {
		http.Error(w, "Error getting user info", http.StatusInternalServerError)
		return
	}

	var user User
	err := row.Scan(&user.Email)
	if err != nil {
		http.Error(w, "Error getting user info", http.StatusInternalServerError)
		return
	}

	w.Header().Set("Content-Type", "application/json")
	w.WriteHeader(http.StatusOK)

	if err := json.NewEncoder(w).Encode(user); err != nil {
		log.Printf("encoding user: %v", err)
	}
}

func (e *Env) requireAuth(next http.Handler) http.Handler {
	return http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		cookie, err := r.Cookie("session")
		if err != nil {
			http.Error(w, "Session invalid", http.StatusUnauthorized)
			return
		}

		token := cookie.Value
		tokenHash := sha256.Sum256([]byte(token))

		row := e.db.QueryRow(
			"SELECT user_id, expires_at FROM sessions WHERE token_hash = ?",
			tokenHash[:],
		)
		if err := row.Err(); err != nil {
			http.Error(w, "Session invalid", http.StatusUnauthorized)
			return
		}

		var userID int
		var expiresAt time.Time
		err = row.Scan(&userID, &expiresAt)
		if err != nil {
			http.Error(w, "Session invalid", http.StatusUnauthorized)
			return
		}

		if expiresAt.Before(time.Now()) {
			http.Error(w, "Session invalid", http.StatusUnauthorized)
			return
		}

		ctx := context.WithValue(r.Context(), userIDKey, userID)
		r = r.WithContext(ctx)

		next.ServeHTTP(w, r)
	})
}

func main() {
	db := openDB()
	defer db.Close()

	env := &Env{db: db}

	http.Handle("GET /projects", env.requireAuth(http.HandlerFunc(env.getProjects)))
	http.Handle("POST /projects", env.requireAuth(http.HandlerFunc(env.postProjects)))
	http.Handle("GET /projects/{id}", env.requireAuth(http.HandlerFunc(env.getProjectsByID)))
	http.Handle("DELETE /projects/{id}", env.requireAuth(http.HandlerFunc(env.deleteProjectsByID)))

	http.HandleFunc("POST /register", env.register)
	http.HandleFunc("POST /login", env.login)
	http.Handle("POST /logout", env.requireAuth(http.HandlerFunc(env.logout)))
	http.Handle("GET /me", env.requireAuth(http.HandlerFunc(env.me)))

	log.Printf("Server running on http://localhost:8080")
	log.Fatal(http.ListenAndServe(":8080", nil))
}
