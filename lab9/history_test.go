package main

import (
	"encoding/json"
	"net/http"
	"net/http/httptest"
	"strings"
	"testing"
	"time"

	"github.com/labstack/echo/v5"
)

func TestOrderHistoryCRUD(t *testing.T) {
	if err := loadDishes(); err != nil {
		t.Fatal(err)
	}
	// Все записи теста изолированы от настоящего orders.json.
	t.Chdir(t.TempDir())
	oldOrders, oldNext := ORDERS, nextOrderID
	t.Cleanup(func() { ORDERS, nextOrderID = oldOrders, oldNext })
	ORDERS, nextOrderID = []Order{}, 1

	e := echo.New()
	registerAPIRoutes(e)
	request := func(method, path, body string, status int) []byte {
		t.Helper()
		req := httptest.NewRequest(method, "/labs/api"+path+"?api_key="+API_KEY, strings.NewReader(body))
		req.Header.Set("Content-Type", "application/json")
		rec := httptest.NewRecorder()
		e.ServeHTTP(rec, req)
		if rec.Code != status {
			t.Fatalf("%s %s: got %d, want %d: %s", method, path, rec.Code, status, rec.Body.String())
		}
		return rec.Body.Bytes()
	}
	readOrder := func(body []byte) Order {
		t.Helper()
		var order Order
		if err := json.Unmarshal(body, &order); err != nil {
			t.Fatal(err)
		}
		return order
	}

	request(http.MethodGet, "/orders", "", http.StatusOK)
	created := readOrder(request(http.MethodPost, "/orders", `{
		"full_name":"Тестовый пользователь","email":"test@example.com",
		"phone":"+79990000000","delivery_address":"Москва","delivery_type":"now",
		"main_course_id":19,"drink_id":4
	}`, http.StatusCreated))
	if created.ID != 1 || created.StudentID != STUDENT_ID {
		t.Fatalf("unexpected order: %+v", created)
	}

	// Имитируем старый заказ с доставкой ко времени и чужой заказ.
	pastTime := "07:00"
	ORDERS[0].DeliveryType = "by_time"
	ORDERS[0].DeliveryTime = &pastTime
	ORDERS[0].CreatedAt = time.Now().AddDate(0, 0, -1)
	original := ORDERS[0]
	other := original
	other.ID, other.StudentID = 2, STUDENT_ID+1
	ORDERS = append(ORDERS, other)
	var history []Order
	if err := json.Unmarshal(request(http.MethodGet, "/orders", "", http.StatusOK), &history); err != nil {
		t.Fatal(err)
	}
	if len(history) != 1 || history[0].ID != 1 {
		t.Fatalf("unexpected history: %+v", history)
	}
	request(http.MethodGet, "/orders/1", "", http.StatusOK)
	request(http.MethodGet, "/orders/2", "", http.StatusNotFound)
	request(http.MethodPut, "/orders/2", `{"phone":"123"}`, http.StatusNotFound)
	request(http.MethodDelete, "/orders/2", "", http.StatusNotFound)
	request(http.MethodPut, "/orders/1", `{"email":"invalid"}`, http.StatusUnprocessableEntity)

	updated := readOrder(request(http.MethodPut, "/orders/1", `{
		"full_name":"Новое имя","delivery_type":"by_time","delivery_time":"07:00","comment":"У двери"
	}`, http.StatusOK))
	if updated.FullName != "Новое имя" || updated.DeliveryTime == nil ||
		*updated.DeliveryTime != pastTime || updated.Comment == nil || *updated.Comment != "У двери" ||
		!updated.CreatedAt.Equal(original.CreatedAt) || updated.MainCourseID == nil ||
		*updated.MainCourseID != *original.MainCourseID || updated.DrinkID != original.DrinkID {
		t.Fatalf("unexpected updated order: %+v", updated)
	}
	updated = readOrder(request(http.MethodPut, "/orders/1", `{"delivery_type":"now","delivery_time":null}`, http.StatusOK))
	if updated.DeliveryType != "now" || updated.DeliveryTime != nil {
		t.Fatalf("delivery time was not cleared: %+v", updated)
	}
	if err := loadOrders(); err != nil {
		t.Fatal(err)
	}
	if ORDERS[0].FullName != "Новое имя" {
		t.Fatal("updated order was not persisted")
	}
	request(http.MethodDelete, "/orders/1", "", http.StatusOK)
	request(http.MethodGet, "/orders/1", "", http.StatusNotFound)
	if err := loadOrders(); err != nil {
		t.Fatal(err)
	}
	if len(ORDERS) != 1 || ORDERS[0].ID != 2 {
		t.Fatalf("deletion was not persisted: %+v", ORDERS)
	}
	history = nil
	if err := json.Unmarshal(request(http.MethodGet, "/orders", "", http.StatusOK), &history); err != nil || len(history) != 0 {
		t.Fatalf("expected empty history: %+v, %v", history, err)
	}
}
