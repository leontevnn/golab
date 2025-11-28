package utils

import (
	"errors"
	"net/mail"
	"strconv"
	"strings"
	"unicode/utf8"

	"go-rest-api/models"
)

func ValidateUser(user *models.User) error {
	if strings.TrimSpace(user.Name) == "" {
		return errors.New("name is required")
	}

	if utf8.RuneCountInString(user.Name) < 2 || utf8.RuneCountInString(user.Name) > 50 {
		return errors.New("name must be between 2 and 50 characters")
	}

	if strings.TrimSpace(user.Email) == "" {
		return errors.New("email is required")
	}

	_, err := mail.ParseAddress(user.Email)
	if err != nil {
		return errors.New("invalid email format")
	}

	if user.Age < 1 || user.Age > 120 {
		return errors.New("age must be between 1 and 90")
	}

	return nil
}

func ValidateID(idStr string) (int, error) {
	id, err := strconv.Atoi(idStr)
	if err != nil || id < 1 {
		return 0, errors.New("invalid user ID")
	}
	return id, nil
}

func ValidatePagination(pageStr, limitStr string) (int, int, error) {
	page := 1
	limit := 10

	if pageStr != "" {
		p, err := strconv.Atoi(pageStr)
		if err != nil || p < 1 {
			return 0, 0, errors.New("invalid page parameter")
		}
		page = p
	}

	if limitStr != "" {
		l, err := strconv.Atoi(limitStr)
		if err != nil || l < 1 || l > 100 {
			return 0, 0, errors.New("invalid limit parameter (1-100)")
		}
		limit = l
	}

	return page, limit, nil
}
