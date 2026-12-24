package main

import (
	"crypto/rand"
	"encoding/hex"
	"encoding/json"
	"fmt"
	"net/http"
	"strings"
	"sync"

	"golang.org/x/crypto/bcrypt"
)

type User struct {
    ID           string
    Name         string
    Email        string
    PasswordHash string
}

type RegisterRequest struct {
	Name     string `json:"name"`
	Email    string `json:"email"`
	Password string `json:"password"`
}

type LoginRequest struct {
    Email     string `json:"email"`
    Password  string `json:"password"`
}

type LoginResponse struct {
    Message string `json:"message"`
    ID      string `json:"id"`
    Name    string `json:"name"`
    Email   string `json:"email"`
}

var users = make(map[string]User)
var mu sync.Mutex

func addUser(user User) bool {
    mu.Lock()
    defer mu.Unlock()

    _, exists := users[user.Email]

    if exists {
        return false
    }

    users[user.Email] = user

    return true
}

func findUserByEmail(email string) (User, bool) {
    mu.Lock()
    defer mu.Unlock()

    user, exists := users[email]

    return user, exists
}

func hashPassword(password string) (string, error){
	hashedPassword, err := bcrypt.GenerateFromPassword(
		[]byte(password), bcrypt.DefaultCost,
	)

	if err != nil{
		return "", err
	}

	return string(hashedPassword), nil
}

func verifyPassword(password string, hashedPassword string,) bool {
	if len(password) > 72{
		return false
	}

	err := bcrypt.CompareHashAndPassword(
		[]byte(hashedPassword),
		[]byte(password),
	)

	return err == nil
}

func generateID() (string,error){
	bytes := make([]byte, 16)

	_, err := rand.Read(bytes)

	if err != nil{
		return "", err
	}
	
	return hex.EncodeToString(bytes), nil
}

func healthHandler(
    w http.ResponseWriter,
    r *http.Request,
) {
    fmt.Fprintln(w, "Auth service is running")
}



func registerHandler(
    w http.ResponseWriter,
    r *http.Request,
) {
    // 1. Check HTTP method
    if r.Method != http.MethodPost {
        w.Header().Set("Allow", http.MethodPost)
        http.Error(
            w,
            "Method not allowed",
            http.StatusMethodNotAllowed,
        )
        return
    }

    // 2. Decode incoming JSON
    var req RegisterRequest

    err := json.NewDecoder(r.Body).Decode(&req)

    if err != nil {
        http.Error(
            w,
            "Invalid request body",
            http.StatusBadRequest,
        )
        return
    }

    // 3. Normalize input
    req.Name = strings.TrimSpace(req.Name)
    req.Email = strings.ToLower(
        strings.TrimSpace(req.Email),
    )

    // 4. Validate input
    if req.Name == "" ||
        req.Email == "" ||
        req.Password == "" {

        http.Error(
            w,
            "All fields are required",
            http.StatusBadRequest,
        )
        return
    }

    if len(req.Password) > 72 {
        http.Error(
            w,
            "Password is too long",
            http.StatusBadRequest,
        )
        return
    }

    // 5. Generate password hash
    hashedPassword, err := hashPassword(req.Password)

    if err != nil {
        http.Error(
            w,
            "Registration failed",
            http.StatusInternalServerError,
        )
        return
    }

    // 6. Generate user ID
    id, err := generateID()

    if err != nil {
        http.Error(
            w,
            "Registration failed",
            http.StatusInternalServerError,
        )
        return
    }

    // 7. Create user
    user := User{
        ID:           id,
        Name:         req.Name,
        Email:        req.Email,
        PasswordHash: hashedPassword,
    }

    // 8. Store user
    created := addUser(user)

    if !created {
        http.Error(
            w,
            "Email already registered",
            http.StatusConflict,
        )
        return
    }

    // 9. Send success response
    w.Header().Set(
        "Content-Type",
        "application/json",
    )

    w.WriteHeader(http.StatusCreated)

    json.NewEncoder(w).Encode(map[string]string{
        "message": "User registered successfully",
        "id":      user.ID,
        "name":    user.Name,
        "email":   user.Email,
    })
}

  func loginHandler(
    w http.ResponseWriter,
    r *http.Request,
) {
    // 1. Check HTTP method
    if r.Method != http.MethodPost {
        w.Header().Set("Allow", http.MethodPost)

        http.Error(
            w,
            "Method not allowed",
            http.StatusMethodNotAllowed,
        )
        return
    }

    // 2. Decode incoming JSON
    var req LoginRequest

    err := json.NewDecoder(r.Body).Decode(&req)

    if err != nil {
        http.Error(
            w,
            "Invalid request body",
            http.StatusBadRequest,
        )
        return
    }

    //3. Normalize input
    req.Email = strings.ToLower(strings.TrimSpace(req.Email),)

    //4. Validate input
    if req.Email == "" || req.Password == "" {
    http.Error(
        w,
        "Email and password are required",
        http.StatusBadRequest,
    )
    return
   }

   //5. Find User
   user, exists := findUserByEmail(req.Email)

   if !exists{
    http.Error(
        w,
        "Invalid email or password",
        http.StatusUnauthorized,
    )
    return
  }

  //6. Verify Password
  isValid := verifyPassword(
    req.Password,
    user.PasswordHash,
)

   if !isValid {
    http.Error(
        w,
        "Invalid email or password",
        http.StatusUnauthorized,
    )
    return
}

//7. Create response
response := LoginResponse{
    Message: "Login successful",
    ID:      user.ID,
    Name:    user.Name,
    Email:   user.Email,
}

//8. Send Response
w.Header().Set(
    "Content-Type",
    "application/json",
)

w.WriteHeader(http.StatusOK)

json.NewEncoder(w).Encode(response)

}



func main() {
    http.HandleFunc("/health", healthHandler)
    http.HandleFunc("/register", registerHandler)
    http.HandleFunc("/login", loginHandler)

    fmt.Println("Server started on port 8080")

    err := http.ListenAndServe(":8080", nil)

    if err != nil {
        fmt.Println("Server error:", err)
    }
}