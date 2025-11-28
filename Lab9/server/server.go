package main

import (
	"crypto/rand"
	"encoding/hex"
	"encoding/json"
	"fmt"
	"log"
	"net/http"
	"strconv"
	"strings"
	"sync"
)

type User struct {
	ID       int    `json:"id,omitempty"`
	Username string `json:"username"`
	Email    string `json:"email"`
	FullName string `json:"full_name"`
}

var (
	usersMu    sync.RWMutex
	users      = make(map[int]User)
	nextUserID = 1

	sessionsMu sync.RWMutex
	sessions   = make(map[string]string)
)

var (
	testUsername = "leontevnn"
	testPassword = "1233"
)

func writeJSON(w http.ResponseWriter, status int, v interface{}) {
	w.Header().Set("Content-Type", "application/json")
	w.WriteHeader(status)
	_ = json.NewEncoder(w).Encode(v)
}

func genToken() string {
	b := make([]byte, 16)
	_, err := rand.Read(b)
	if err != nil {
		return fmt.Sprintf("tok-%d", randFallback())
	}
	return hex.EncodeToString(b)
}

func randFallback() int64 {
	var x int64 = 1
	for i := 0; i < 5; i++ {
		x = x*31 + int64(i+1)
	}
	return x
}

func requireAuth(r *http.Request) (string, bool) {
	h := r.Header.Get("Authorization")
	if h == "" {
		return "", false
	}
	parts := strings.SplitN(h, " ", 2)
	if len(parts) != 2 || !strings.EqualFold(parts[0], "Bearer") {
		return "", false
	}
	token := strings.TrimSpace(parts[1])
	sessionsMu.RLock()
	defer sessionsMu.RUnlock()
	user, ok := sessions[token]
	return user, ok
}

func handleLogin(w http.ResponseWriter, r *http.Request) {
	if r.Method != http.MethodPost {
		writeJSON(w, http.StatusMethodNotAllowed, map[string]string{"error": "method not allowed"})
		return
	}
	var raw map[string]string
	if err := json.NewDecoder(r.Body).Decode(&raw); err != nil {
		writeJSON(w, http.StatusBadRequest, map[string]string{"error": "invalid json"})
		return
	}

	var username, password string
	if u, ok := raw["username"]; ok {
		username = u
		password = raw["password"]
	} else {
		i := 0
		for _, v := range raw {
			if i == 0 {
				username = v
			} else if i == 1 {
				password = v
			}
			i++
			if i >= 2 {
				break
			}
		}
	}

	if username != testUsername || password != testPassword {
		writeJSON(w, http.StatusUnauthorized, map[string]string{"error": "invalid credentials"})
		return
	}

	token := genToken()
	sessionsMu.Lock()
	sessions[token] = username
	sessionsMu.Unlock()

	writeJSON(w, http.StatusOK, map[string]string{"token": token})
}

func handleListUsers(w http.ResponseWriter, r *http.Request) {
	if r.Method != http.MethodGet {
		writeJSON(w, http.StatusMethodNotAllowed, map[string]string{"error": "method not allowed"})
		return
	}
	if _, ok := requireAuth(r); !ok {
		writeJSON(w, http.StatusUnauthorized, map[string]string{"error": "unauthorized"})
		return
	}
	usersMu.RLock()
	defer usersMu.RUnlock()
	list := make([]User, 0, len(users))
	for _, u := range users {
		list = append(list, u)
	}
	writeJSON(w, http.StatusOK, list)
}

func handleCreateUser(w http.ResponseWriter, r *http.Request) {
	if r.Method != http.MethodPost {
		writeJSON(w, http.StatusMethodNotAllowed, map[string]string{"error": "method not allowed"})
		return
	}
	if _, ok := requireAuth(r); !ok {
		writeJSON(w, http.StatusUnauthorized, map[string]string{"error": "unauthorized"})
		return
	}
	var u User
	if err := json.NewDecoder(r.Body).Decode(&u); err != nil {
		writeJSON(w, http.StatusBadRequest, map[string]string{"error": "invalid json"})
		return
	}
	if strings.TrimSpace(u.Username) == "" {
		writeJSON(w, http.StatusBadRequest, map[string]string{"error": "username required"})
		return
	}
	usersMu.Lock()
	u.ID = nextUserID
	nextUserID++
	users[u.ID] = u
	usersMu.Unlock()
	writeJSON(w, http.StatusCreated, u)
}

func handleUserByID(w http.ResponseWriter, r *http.Request) {
	parts := strings.Split(strings.Trim(r.URL.Path, "/"), "/")
	if len(parts) != 2 {
		writeJSON(w, http.StatusNotFound, map[string]string{"error": "not found"})
		return
	}
	idStr := parts[1]
	id, err := strconv.Atoi(idStr)
	if err != nil {
		writeJSON(w, http.StatusBadRequest, map[string]string{"error": "invalid id"})
		return
	}

	if _, ok := requireAuth(r); !ok {
		writeJSON(w, http.StatusUnauthorized, map[string]string{"error": "unauthorized"})
		return
	}

	switch r.Method {
	case http.MethodGet:
		usersMu.RLock()
		u, ok := users[id]
		usersMu.RUnlock()
		if !ok {
			writeJSON(w, http.StatusNotFound, map[string]string{"error": "user not found"})
			return
		}
		writeJSON(w, http.StatusOK, u)
		return
	case http.MethodPut:
		var patch User
		if err := json.NewDecoder(r.Body).Decode(&patch); err != nil {
			writeJSON(w, http.StatusBadRequest, map[string]string{"error": "invalid json"})
			return
		}
		usersMu.Lock()
		u, ok := users[id]
		if !ok {
			usersMu.Unlock()
			writeJSON(w, http.StatusNotFound, map[string]string{"error": "user not found"})
			return
		}
		if strings.TrimSpace(patch.Username) != "" {
			u.Username = patch.Username
		}
		if strings.TrimSpace(patch.Email) != "" {
			u.Email = patch.Email
		}
		if strings.TrimSpace(patch.FullName) != "" {
			u.FullName = patch.FullName
		}
		users[id] = u
		usersMu.Unlock()
		writeJSON(w, http.StatusOK, u)
		return
	case http.MethodDelete:
		usersMu.Lock()
		_, ok := users[id]
		if !ok {
			usersMu.Unlock()
			writeJSON(w, http.StatusNotFound, map[string]string{"error": "user not found"})
			return
		}
		delete(users, id)
		usersMu.Unlock()
		w.WriteHeader(http.StatusNoContent)
		return
	default:
		writeJSON(w, http.StatusMethodNotAllowed, map[string]string{"error": "method not allowed"})
		return
	}
}

func main() {
	usersMu.Lock()
	users[nextUserID] = User{
		ID:       nextUserID,
		Username: "vanya",
		Email:    "ivashka@example.com",
		FullName: "Ivan",
	}
	nextUserID++
	usersMu.Unlock()

	usersMu.Lock()
	users[nextUserID] = User{
		ID:       nextUserID,
		Username: "Tigr",
		Email:    "sasha2008@example.com",
		FullName: "Alexandr",
	}
	nextUserID++
	usersMu.Unlock()

	usersMu.Lock()
	users[nextUserID] = User{
		ID:       nextUserID,
		Username: "Ler4ik",
		Email:    "ler4ik@example.com",
		FullName: "Valeria",
	}
	nextUserID++
	usersMu.Unlock()

	http.HandleFunc("/auth/login", handleLogin)
	http.HandleFunc("/users", func(w http.ResponseWriter, r *http.Request) {
		if r.URL.Path != "/users" && r.URL.Path != "/users/" {
			handleUserByID(w, r)
			return
		}
		if r.Method == http.MethodGet {
			handleListUsers(w, r)
			return
		}
		if r.Method == http.MethodPost {
			handleCreateUser(w, r)
			return
		}
		writeJSON(w, http.StatusMethodNotAllowed, map[string]string{"error": "method not allowed"})
	})
	http.HandleFunc("/users/", handleUserByID)

	addr := ":8080"
	log.Println("Starting server at", addr)
	if err := http.ListenAndServe(addr, nil); err != nil {
		log.Fatal(err)
	}
}
