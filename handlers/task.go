package handlers

import (
	"encoding/json"
	"net/http"
	"strconv"
	"strings"
	"task-api/middleware"
	"task-api/models"
	"task-api/store"
	"time"

	"github.com/go-chi/chi/v5"
	"github.com/golang-jwt/jwt/v5"
)

var jwtSecret = []byte("a9f3d8e6b1c2f4g7h9i0j1k2l3m4n5o6")
var Store *store.Store

func init() {
	Store = store.NewStore()
}
func writeJSON(w http.ResponseWriter, status int, data any) {
	w.Header().Set("Content-Type", "application/json")
	w.WriteHeader(status)
	json.NewEncoder(w).Encode(data)
}

func writeError(w http.ResponseWriter, status int, msg string) {
	writeJSON(w, status, map[string]string{"error": msg})
}

type loginRequest struct {
	Username string `json:"username"`
	Password string `json:"password"`
}

func Login(w http.ResponseWriter, r *http.Request) {
	var req loginRequest

	if err := json.NewDecoder(r.Body).Decode(&req); err != nil {
		writeError(w, http.StatusBadRequest, "Invalid request body")
		return
	}

	// validation part
	req.Username = strings.TrimSpace(req.Username)
	req.Password = strings.TrimSpace(req.Password)
	if req.Username == "" || req.Password == "" {
		writeError(w, http.StatusBadRequest, "Username and password are required")
		return
	}
	if len(req.Username) < 2 {
		writeError(w, http.StatusBadRequest, "Username must be at least 2 characters")
		return
	}

	user, err := Store.GetUserByUsername(req.Username)
	if err != nil {
		writeError(w, http.StatusUnauthorized, "invalid credentials")
		return
	}
	if user.Password != req.Password {
		writeError(w, http.StatusUnauthorized, "invalid credentials")
		return
	}

	token := jwt.NewWithClaims(jwt.SigningMethodHS256, jwt.MapClaims{
		"user_id": user.ID,
		"exp":     time.Now().Add(24 * time.Hour).Unix(),
	})
	tokenString, err := token.SignedString(jwtSecret)
	if err != nil {
		writeError(w, http.StatusInternalServerError, "could not generate token")
		return
	}

	writeJSON(w, http.StatusOK, map[string]string{"token": tokenString})
}

func CreateTask(w http.ResponseWriter, r *http.Request) {
	userID := r.Context().Value(middleware.UserIDKey).(string)
	var task models.Task

	if err := json.NewDecoder(r.Body).Decode(&task); err != nil {
		writeError(w, http.StatusBadRequest, "invaild request body")
		return
	}

	task.Title = strings.TrimSpace(task.Title)
	task.Description = strings.TrimSpace(task.Description)

	if task.Title == "" || task.Description == "" {
		writeError(w, http.StatusBadRequest, "title and description is requierd")
		return
	}

	if task.Status == "" {
		task.Status = models.TODO // default
	}
	if task.Status != models.TODO && task.Status != models.IN_PROGRESS && task.Status != models.DONE {
		writeError(w, http.StatusBadRequest, "status must be TODO, IN_PROGRESS or DONE")
		return
	}

	task.UserId = userID
	created, err := Store.CreateTask(task)
	if err != nil {
		writeError(w, http.StatusBadRequest, err.Error())
		return
	}

	writeJSON(w, http.StatusCreated, created)
}

func GetAllTasks(w http.ResponseWriter, r *http.Request) {
	userID := r.Context().Value(middleware.UserIDKey).(string)

	// it is like parsing query string
	page, _ := strconv.Atoi(r.URL.Query().Get("page"))
	limit, _ := strconv.Atoi(r.URL.Query().Get("limit"))
	filter := store.TaskFilter{
		Status: r.URL.Query().Get("status"),
		Search: r.URL.Query().Get("q"),
		Page:   page,
		Limit:  limit,
	}

	tasks := Store.GetAllTasks(userID, filter)
	if tasks == nil {
		tasks = []models.Task{}
	}

	writeJSON(w, http.StatusOK, tasks)
}

func GetTaskById(w http.ResponseWriter, r *http.Request) {
	id := chi.URLParam(r, "id")
	userID := r.Context().Value(middleware.UserIDKey).(string)

	task, err := Store.GetTask(id)
	if err != nil {
		writeError(w, http.StatusNotFound, "task not found")
		return
	}
	if task.UserId != userID {
		writeError(w, http.StatusForbidden, "access denied")
		return
	}

	writeJSON(w, http.StatusOK, task)

}

func UpdateTask(w http.ResponseWriter, r *http.Request) {
	id := chi.URLParam(r, "id")
	userID := r.Context().Value(middleware.UserIDKey).(string)

	// check  if task exists and belongs to user
	existing, err := Store.GetTask(id)
	if err != nil {
		writeError(w, http.StatusNotFound, "task not found")
		return
	}
	if existing.UserId != userID {
		writeError(w, http.StatusForbidden, "access denied")
		return
	}

	var updated models.Task
	if err := json.NewDecoder(r.Body).Decode(&updated); err != nil {
		writeError(w, http.StatusBadRequest, "invalid request body")
		return
	}
	updated.Title = strings.TrimSpace(updated.Title)
	if updated.Title == "" {
		writeError(w, http.StatusBadRequest, "title is required")
		return
	}
	if updated.Status != models.TODO && updated.Status != models.IN_PROGRESS && updated.Status != models.DONE {
		writeError(w, http.StatusBadRequest, "status must be TODO, IN_PROGRESS or DONE")
		return
	}

	task, err := Store.UpdateTask(id, updated)
	if err != nil {
		writeError(w, http.StatusBadRequest, err.Error())
		return
	}

	writeJSON(w, http.StatusOK, task)

}

func DeleteTask(w http.ResponseWriter, r *http.Request) {
	id := chi.URLParam(r, "id")
	userID := r.Context().Value(middleware.UserIDKey).(string)

	existing, err := Store.GetTask(id)
	if err != nil {
		writeError(w, http.StatusNotFound, "task not founded")
		return
	}
	if existing.UserId != userID {
		writeError(w, http.StatusForbidden, "denied access")
		return
	}
	Store.DeleteTask(id)
	w.WriteHeader(http.StatusNoContent)

}
