package main

import (
	"encoding/json"
	"net/http"
	"net/http/httptest"
	"os"
	"strings"
	"testing"

	"github.com/labstack/echo/v5"
)

func TestLandingRoutes(t *testing.T) {
	e := echo.New()
	registerStaticRoutes(e)
	for _, path := range []string{"/lab10/", "/lab10/landing.css", "/lab10/feedback.js", "/lab10/order.html", "/lab10/checkout.html", "/lab10/orders.html", "/lab6/images/starter-chicken.jpg"} {
		rec := httptest.NewRecorder()
		e.ServeHTTP(rec, httptest.NewRequest(http.MethodGet, path, nil))
		if rec.Code != http.StatusOK {
			t.Errorf("%s: got %d, want 200", path, rec.Code)
		}
	}
	rec := httptest.NewRecorder()
	e.ServeHTTP(rec, httptest.NewRequest(http.MethodGet, "/lab10/feedback.jsonl", nil))
	if rec.Code != http.StatusNotFound {
		t.Errorf("feedback file must not be publicly accessible: %d", rec.Code)
	}
}

func TestFeedback(t *testing.T) {
	t.Chdir(t.TempDir())
	e := echo.New()
	registerAPIRoutes(e)
	request := func(key, body string, status int) {
		t.Helper()
		req := httptest.NewRequest(http.MethodPost, "/labs/api/feedback?api_key="+key, strings.NewReader(body))
		req.Header.Set("Content-Type", "application/json")
		rec := httptest.NewRecorder()
		e.ServeHTTP(rec, req)
		if rec.Code != status {
			t.Fatalf("got %d, want %d: %s", rec.Code, status, rec.Body.String())
		}
	}
	valid := `{"name":"Анна","email":"test@example.com","message":"Вопрос о меню"}`
	request("wrong", valid, http.StatusForbidden)
	request(API_KEY, `{"name":"Анна","email":"invalid","message":"Вопрос"}`, http.StatusBadRequest)
	request(API_KEY, `{"name":"Анна","email":"test@example.com","message":" "}`, http.StatusBadRequest)
	request(API_KEY, valid, http.StatusCreated)
	data, err := os.ReadFile(feedbackFile)
	if err != nil {
		t.Fatal(err)
	}
	var entry Feedback
	if err := json.Unmarshal(data, &entry); err != nil {
		t.Fatal(err)
	}
	if entry.Name != "Анна" || entry.Email != "test@example.com" || entry.Message != "Вопрос о меню" || entry.CreatedAt.IsZero() {
		t.Fatalf("unexpected feedback: %+v", entry)
	}
}
