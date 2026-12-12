package main

import (
	"encoding/json"
	"net/http"
	"net/mail"
	"os"
	"strings"
	"sync"
	"time"
	"unicode/utf8"

	"github.com/labstack/echo/v5"
)

const feedbackFile = "feedback.jsonl"

var feedbackMu sync.Mutex

type Feedback struct {
	Name      string    `json:"name"`
	Email     string    `json:"email"`
	Message   string    `json:"message"`
	CreatedAt time.Time `json:"created_at"`
}

func createFeedback(c *echo.Context) error {
	var input struct {
		Name    string `json:"name"`
		Email   string `json:"email"`
		Message string `json:"message"`
	}
	if err := decodeJSON(c, &input); err != nil {
		return jsonError(c, http.StatusBadRequest, err.Error())
	}
	name, email, message := strings.TrimSpace(input.Name), strings.TrimSpace(input.Email), strings.TrimSpace(input.Message)
	if name == "" || utf8.RuneCountInString(name) > 100 || email == "" || len(email) > 254 ||
		message == "" || utf8.RuneCountInString(message) > 2000 {
		return jsonError(c, http.StatusBadRequest, "Заполните все поля и проверьте длину сообщения")
	}
	address, err := mail.ParseAddress(email)
	if err != nil || address.Address != email {
		return jsonError(c, http.StatusBadRequest, "Некорректный email")
	}
	entry := Feedback{Name: name, Email: email, Message: message, CreatedAt: time.Now()}
	if err := saveFeedback(entry); err != nil {
		return jsonError(c, http.StatusInternalServerError, "Не удалось сохранить сообщение")
	}
	return c.JSON(http.StatusCreated, map[string]string{"status": "ok"})
}

func saveFeedback(entry Feedback) error {
	feedbackMu.Lock()
	defer feedbackMu.Unlock()

	file, err := os.OpenFile(feedbackFile, os.O_CREATE|os.O_WRONLY|os.O_APPEND, 0600)
	if err != nil {
		return err
	}
	err = json.NewEncoder(file).Encode(entry)
	closeErr := file.Close()
	if err != nil {
		return err
	}
	return closeErr
}
