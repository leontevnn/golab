package handlers

import (
	"encoding/json"
	"log"
	"net/http"
	"strconv"

	"go-rest-api/models"
	"go-rest-api/storage"
	"go-rest-api/utils"

	"github.com/gorilla/mux"
)

var userStorage *storage.MemoryStorage

func InitHandlers() {
	userStorage = storage.NewMemoryStorage()
	// Добавляем тестовые данные
	seedTestData()
}

func seedTestData() {
	testUsers := []models.User{
		{Name: "Ivan", Email: "ivan@example.com", Age: 44},
		{Name: "Egor", Email: "egor@example.com", Age: 22},
		{Name: "Karina", Email: "karina@example.com", Age: 18},
		{Name: "Alice", Email: "alice@example.com", Age: 25},
	}

	for i := range testUsers {
		userStorage.CreateUser(&testUsers[i])
	}
	log.Println("Test data seeded successfully")
}

func GetUsers(w http.ResponseWriter, r *http.Request) {
	w.Header().Set("Content-Type", "application/json")

	// Получение параметров пагинации и фильтрации
	pageStr := r.URL.Query().Get("page")
	limitStr := r.URL.Query().Get("limit")
	nameFilter := r.URL.Query().Get("name")
	ageStr := r.URL.Query().Get("age")

	page, limit, err := utils.ValidatePagination(pageStr, limitStr)
	if err != nil {
		sendErrorResponse(w, http.StatusBadRequest, err.Error())
		return
	}

	age := 0
	if ageStr != "" {
		age, _ = strconv.Atoi(ageStr)
	}

	filter := models.UserFilter{
		Pagination: models.Pagination{
			Page:  page,
			Limit: limit,
		},
		Name: nameFilter,
		Age:  age,
	}

	users, total, err := userStorage.GetUsers(filter)
	if err != nil {
		log.Printf("Error getting users: %v", err)
		sendErrorResponse(w, http.StatusInternalServerError, "Failed to fetch users")
		return
	}

	response := map[string]interface{}{
		"success": true,
		"data": map[string]interface{}{
			"users": users,
			"pagination": map[string]interface{}{
				"page":  page,
				"limit": limit,
				"total": total,
			},
		},
	}

	json.NewEncoder(w).Encode(response)
}

func GetUser(w http.ResponseWriter, r *http.Request) {
	w.Header().Set("Content-Type", "application/json")

	params := mux.Vars(r)
	id, err := utils.ValidateID(params["id"])
	if err != nil {
		sendErrorResponse(w, http.StatusBadRequest, err.Error())
		return
	}

	user, err := userStorage.GetUser(id)
	if err != nil {
		if err == storage.ErrUserNotFound {
			sendErrorResponse(w, http.StatusNotFound, "User not found")
			return
		}
		log.Printf("Error fetching user: %v", err)
		sendErrorResponse(w, http.StatusInternalServerError, "Failed to fetch user")
		return
	}

	sendSuccessResponse(w, user)
}

func CreateUser(w http.ResponseWriter, r *http.Request) {
	w.Header().Set("Content-Type", "application/json")

	var user models.User
	if err := json.NewDecoder(r.Body).Decode(&user); err != nil {
		sendErrorResponse(w, http.StatusBadRequest, "Invalid JSON format")
		return
	}

	if err := utils.ValidateUser(&user); err != nil {
		sendErrorResponse(w, http.StatusBadRequest, err.Error())
		return
	}

	err := userStorage.CreateUser(&user)
	if err != nil {
		if err == storage.ErrEmailExists {
			sendErrorResponse(w, http.StatusConflict, "Email already exists")
			return
		}
		log.Printf("Error creating user: %v", err)
		sendErrorResponse(w, http.StatusInternalServerError, "Failed to create user")
		return
	}

	w.WriteHeader(http.StatusCreated)
	sendSuccessResponse(w, user)
}

func UpdateUser(w http.ResponseWriter, r *http.Request) {
	w.Header().Set("Content-Type", "application/json")

	params := mux.Vars(r)
	id, err := utils.ValidateID(params["id"])
	if err != nil {
		sendErrorResponse(w, http.StatusBadRequest, err.Error())
		return
	}

	var user models.User
	if err := json.NewDecoder(r.Body).Decode(&user); err != nil {
		sendErrorResponse(w, http.StatusBadRequest, "Invalid JSON format")
		return
	}

	if err := utils.ValidateUser(&user); err != nil {
		sendErrorResponse(w, http.StatusBadRequest, err.Error())
		return
	}

	err = userStorage.UpdateUser(id, &user)
	if err != nil {
		if err == storage.ErrUserNotFound {
			sendErrorResponse(w, http.StatusNotFound, "User not found")
			return
		}
		if err == storage.ErrEmailExists {
			sendErrorResponse(w, http.StatusConflict, "Email already exists")
			return
		}
		log.Printf("Error updating user: %v", err)
		sendErrorResponse(w, http.StatusInternalServerError, "Failed to update user")
		return
	}

	// Получаем обновленного пользователя для ответа
	updatedUser, _ := userStorage.GetUser(id)
	sendSuccessResponse(w, updatedUser)
}

func DeleteUser(w http.ResponseWriter, r *http.Request) {
	w.Header().Set("Content-Type", "application/json")

	params := mux.Vars(r)
	id, err := utils.ValidateID(params["id"])
	if err != nil {
		sendErrorResponse(w, http.StatusBadRequest, err.Error())
		return
	}

	err = userStorage.DeleteUser(id)
	if err != nil {
		if err == storage.ErrUserNotFound {
			sendErrorResponse(w, http.StatusNotFound, "User not found")
			return
		}
		log.Printf("Error deleting user: %v", err)
		sendErrorResponse(w, http.StatusInternalServerError, "Failed to delete user")
		return
	}

	sendSuccessResponse(w, map[string]string{"message": "User deleted successfully"})
}

func sendSuccessResponse(w http.ResponseWriter, data interface{}) {
	response := models.UserResponse{
		Success: true,
		Data:    data,
	}
	json.NewEncoder(w).Encode(response)
}

func sendErrorResponse(w http.ResponseWriter, statusCode int, message string) {
	w.WriteHeader(statusCode)
	response := models.UserResponse{
		Success: false,
		Message: message,
	}
	json.NewEncoder(w).Encode(response)
}
