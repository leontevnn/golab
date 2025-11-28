package storage

import (
	"errors"
	"sort"
	"strings"
	"sync"
	"time"

	"go-rest-api/models"
)

var (
	ErrUserNotFound = errors.New("user not found")
	ErrEmailExists  = errors.New("email already exists")
)

type MemoryStorage struct {
	users  map[int]*models.User
	mu     sync.RWMutex
	nextID int
}

func NewMemoryStorage() *MemoryStorage {
	return &MemoryStorage{
		users:  make(map[int]*models.User),
		nextID: 1,
	}
}

func (s *MemoryStorage) GetUsers(filter models.UserFilter) ([]models.User, int, error) {
	s.mu.RLock()
	defer s.mu.RUnlock()

	var users []models.User

	// Собираем всех пользователей, применяя фильтры
	for _, user := range s.users {
		if filter.Name != "" && !containsIgnoreCase(user.Name, filter.Name) {
			continue
		}
		if filter.Age > 0 && user.Age != filter.Age {
			continue
		}
		users = append(users, *user)
	}

	// Сортируем по ID
	sort.Slice(users, func(i, j int) bool {
		return users[i].ID < users[j].ID
	})

	total := len(users)

	// Применяем пагинацию
	start := (filter.Page - 1) * filter.Limit
	if start > len(users) {
		return []models.User{}, total, nil
	}

	end := start + filter.Limit
	if end > len(users) {
		end = len(users)
	}

	return users[start:end], total, nil
}

func (s *MemoryStorage) GetUser(id int) (*models.User, error) {
	s.mu.RLock()
	defer s.mu.RUnlock()

	user, exists := s.users[id]
	if !exists {
		return nil, ErrUserNotFound
	}

	userCopy := *user
	return &userCopy, nil
}

func (s *MemoryStorage) CreateUser(user *models.User) error {
	s.mu.Lock()
	defer s.mu.Unlock()

	// Проверяем уникальность email
	for _, existingUser := range s.users {
		if existingUser.Email == user.Email {
			return ErrEmailExists
		}
	}

	// Устанавливаем ID и временные метки
	user.ID = s.nextID
	user.CreatedAt = time.Now()
	user.UpdatedAt = time.Now()

	s.users[user.ID] = user
	s.nextID++

	return nil
}

func (s *MemoryStorage) UpdateUser(id int, updatedUser *models.User) error {
	s.mu.Lock()
	defer s.mu.Unlock()

	existingUser, exists := s.users[id]
	if !exists {
		return ErrUserNotFound
	}

	// Проверяем уникальность email (исключая текущего пользователя)
	for _, user := range s.users {
		if user.ID != id && user.Email == updatedUser.Email {
			return ErrEmailExists
		}
	}

	// Обновляем поля
	existingUser.Name = updatedUser.Name
	existingUser.Email = updatedUser.Email
	existingUser.Age = updatedUser.Age
	existingUser.UpdatedAt = time.Now()

	return nil
}

func (s *MemoryStorage) DeleteUser(id int) error {
	s.mu.Lock()
	defer s.mu.Unlock()

	if _, exists := s.users[id]; !exists {
		return ErrUserNotFound
	}

	delete(s.users, id)
	return nil
}

func (s *MemoryStorage) UserExists(id int) bool {
	s.mu.RLock()
	defer s.mu.RUnlock()

	_, exists := s.users[id]
	return exists
}

// Вспомогательная функция для поиска без учета регистра
func containsIgnoreCase(s, substr string) bool {
	if len(substr) > len(s) {
		return false
	}

	sLower := strings.ToLower(s)
	substrLower := strings.ToLower(substr)

	return strings.Contains(sLower, substrLower)
}
