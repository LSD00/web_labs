package main

import (
	"encoding/json"
	"errors"
	"fmt"
	"io"
	"log/slog"
	"net/http"
	"net/mail"
	"os"
	"strconv"
	"strings"
	"sync"
	"time"

	"github.com/labstack/echo/v5"
	"github.com/labstack/echo/v5/middleware"
)

type Dish struct {
	ID       int64  `json:"id"`
	Keyword  string `json:"keyword"`
	Name     string `json:"name"`
	Price    int    `json:"price"`
	Category string `json:"category"`
	Count    string `json:"count"`
	Image    string `json:"image"`
	Kind     string `json:"kind"`
}

type OrderInput struct {
	FullName        string  `json:"full_name"`
	Email           string  `json:"email"`
	Subscribe       *int8   `json:"subscribe,omitempty"`
	Phone           string  `json:"phone"`
	DeliveryAddress string  `json:"delivery_address"`
	DeliveryType    string  `json:"delivery_type"`
	DeliveryTime    *string `json:"delivery_time,omitempty"`
	Comment         *string `json:"comment,omitempty"`
	SoupID          *int64  `json:"soup_id,omitempty"`
	MainCourseID    *int64  `json:"main_course_id,omitempty"`
	SaladID         *int64  `json:"salad_id,omitempty"`
	DrinkID         int64   `json:"drink_id"`
	DessertID       *int64  `json:"dessert_id,omitempty"`
}

type Order struct {
	ID              int64     `json:"id"`
	FullName        string    `json:"full_name"`
	Email           string    `json:"email"`
	Subscribe       *int8     `json:"subscribe,omitempty"`
	Phone           string    `json:"phone"`
	DeliveryAddress string    `json:"delivery_address"`
	DeliveryType    string    `json:"delivery_type"`
	DeliveryTime    *string   `json:"delivery_time,omitempty"`
	Comment         *string   `json:"comment,omitempty"`
	SoupID          *int64    `json:"soup_id,omitempty"`
	MainCourseID    *int64    `json:"main_course_id,omitempty"`
	SaladID         *int64    `json:"salad_id,omitempty"`
	DrinkID         int64     `json:"drink_id"`
	DessertID       *int64    `json:"dessert_id,omitempty"`
	CreatedAt       time.Time `json:"created_at"`
	UpdatedAt       time.Time `json:"updated_at"`
	StudentID       int64     `json:"student_id"`
}

var (
	DISHES []Dish
	ORDERS []Order

	ordersMu    sync.RWMutex
	nextOrderID int64 = 1
	dishesByID  map[int64]Dish
)

const (
	API_KEY       = "123e4567-e89b-12d3-a456-426655440000"
	KEY_NOT_FOUND = "Для получения доступа к API необходимо пройти процедуру авторизации. Для этого нужно передать в запросе персональный API Key."

	DISHES_FILE = "dishes.json"
	ORDERS_FILE = "orders.json"
	STUDENT_ID  = int64(1) // Один условный пользователь для локальной учебной версии API.
	MAX_ORDERS  = 10
	MAX_BODY    = 1 << 20 // 1 MiB
)

var lunchCombos = [][]string{
	{"soup", "main", "starter", "drink"},
	{"soup", "main", "drink"},
	{"soup", "starter", "drink"},
	{"main", "starter", "drink"},
	{"main", "drink"},
}

func authorize(next echo.HandlerFunc) echo.HandlerFunc {
	return func(c *echo.Context) error {
		if c.QueryParam("api_key") != API_KEY {
			return c.JSON(http.StatusForbidden, map[string]string{"error": KEY_NOT_FOUND})
		}
		return next(c)
	}
}

func loadDishes() error {
	content, err := os.ReadFile(DISHES_FILE)
	if err != nil {
		return fmt.Errorf("не удалось прочитать %s: %w", DISHES_FILE, err)
	}
	if err := json.Unmarshal(content, &DISHES); err != nil {
		return fmt.Errorf("не удалось разобрать %s: %w", DISHES_FILE, err)
	}
	if len(DISHES) == 0 {
		return errors.New("каталог блюд пуст")
	}

	dishesByID = make(map[int64]Dish, len(DISHES))
	keywords := make(map[string]struct{}, len(DISHES))
	for i := range DISHES {
		dish := &DISHES[i]
		// В исходном JSON из lab7 ID отсутствуют. Назначаем постоянный ID
		// по порядку записи в файле; он не меняется между запусками сервера.
		if dish.ID == 0 {
			dish.ID = int64(i + 1)
		}
		if dish.ID < 1 || dish.Keyword == "" || dish.Name == "" || dish.Price <= 0 {
			return fmt.Errorf("некорректные данные блюда в позиции %d", i+1)
		}
		if !validDishCategory(dish.Category) {
			return fmt.Errorf("неизвестная категория %q у блюда %q", dish.Category, dish.Keyword)
		}
		if _, exists := dishesByID[dish.ID]; exists {
			return fmt.Errorf("повторяется ID блюда %d", dish.ID)
		}
		if _, exists := keywords[dish.Keyword]; exists {
			return fmt.Errorf("повторяется keyword блюда %q", dish.Keyword)
		}
		dishesByID[dish.ID] = *dish
		keywords[dish.Keyword] = struct{}{}
	}
	return nil
}

func loadOrders() error {
	content, err := os.ReadFile(ORDERS_FILE)
	if errors.Is(err, os.ErrNotExist) {
		ORDERS = []Order{}
		nextOrderID = 1
		return nil
	}
	if err != nil {
		return fmt.Errorf("не удалось прочитать %s: %w", ORDERS_FILE, err)
	}
	if err := json.Unmarshal(content, &ORDERS); err != nil {
		return fmt.Errorf("не удалось разобрать %s: %w", ORDERS_FILE, err)
	}
	if ORDERS == nil {
		ORDERS = []Order{}
	}
	for _, order := range ORDERS {
		if order.ID >= nextOrderID {
			nextOrderID = order.ID + 1
		}
	}
	return nil
}

// saveOrdersLocked вызывается только при удержании ordersMu на запись.
func saveOrdersLocked() error {
	content, err := json.MarshalIndent(ORDERS, "", "  ")
	if err != nil {
		return err
	}

	tempFile := ORDERS_FILE + ".tmp"
	if err := os.WriteFile(tempFile, content, 0600); err != nil {
		return err
	}
	if err := os.Rename(tempFile, ORDERS_FILE); err != nil {
		// На Windows os.Rename не всегда заменяет существующий файл.
		if removeErr := os.Remove(ORDERS_FILE); removeErr != nil && !errors.Is(removeErr, os.ErrNotExist) {
			_ = os.Remove(tempFile)
			return err
		}
		if retryErr := os.Rename(tempFile, ORDERS_FILE); retryErr != nil {
			_ = os.Remove(tempFile)
			return retryErr
		}
	}
	return nil
}

func jsonError(c *echo.Context, status int, message string) error {
	return c.JSON(status, map[string]string{"error": message})
}

func decodeJSON(c *echo.Context, target any) error {
	contentType := c.Request().Header.Get("Content-Type")
	if !strings.HasPrefix(strings.ToLower(contentType), "application/json") {
		return errors.New("ожидается Content-Type: application/json")
	}

	decoder := json.NewDecoder(io.LimitReader(c.Request().Body, MAX_BODY))
	decoder.DisallowUnknownFields()
	if err := decoder.Decode(target); err != nil {
		return fmt.Errorf("некорректный JSON: %w", err)
	}
	var extra any
	if err := decoder.Decode(&extra); !errors.Is(err, io.EOF) {
		if err == nil {
			return errors.New("в теле запроса найдено больше одного JSON-объекта")
		}
		return fmt.Errorf("ошибка после JSON-объекта: %w", err)
	}
	return nil
}

func parseID(c *echo.Context, parameter string) (int64, error) {
	id, err := strconv.ParseInt(c.Param(parameter), 10, 64)
	if err != nil || id < 1 {
		return 0, errors.New("ID должен быть положительным целым числом")
	}
	return id, nil
}

func getDishes(c *echo.Context) error {
	rawID := c.Param("dish_id")
	if rawID == "" {
		return c.JSON(http.StatusOK, DISHES)
	}
	id, err := strconv.ParseInt(rawID, 10, 64)
	if err != nil || id < 1 {
		return jsonError(c, http.StatusBadRequest, "dish_id должен быть положительным целым числом")
	}
	dish, exists := dishesByID[id]
	if !exists {
		return jsonError(c, http.StatusNotFound, "Блюдо не найдено")
	}
	return c.JSON(http.StatusOK, dish)
}

func getOrders(c *echo.Context) error {
	ordersMu.RLock()
	result := []Order{}
	for _, order := range ORDERS {
		if order.StudentID == STUDENT_ID {
			result = append(result, order)
		}
	}
	ordersMu.RUnlock()
	return c.JSON(http.StatusOK, result)
}

func getOrder(c *echo.Context) error {
	id, err := parseID(c, "order_id")
	if err != nil {
		return jsonError(c, http.StatusBadRequest, err.Error())
	}

	ordersMu.RLock()
	defer ordersMu.RUnlock()
	for _, order := range ORDERS {
		if order.ID == id && order.StudentID == STUDENT_ID {
			return c.JSON(http.StatusOK, order)
		}
	}
	return jsonError(c, http.StatusNotFound, "Заказ не найден")
}

func createOrder(c *echo.Context) error {
	var input OrderInput
	if err := decodeJSON(c, &input); err != nil {
		return jsonError(c, http.StatusBadRequest, err.Error())
	}
	order := Order{
		FullName: input.FullName, Email: input.Email, Subscribe: input.Subscribe,
		Phone: input.Phone, DeliveryAddress: input.DeliveryAddress,
		DeliveryType: input.DeliveryType, DeliveryTime: input.DeliveryTime,
		Comment: input.Comment, SoupID: input.SoupID,
		MainCourseID: input.MainCourseID, SaladID: input.SaladID,
		DrinkID: input.DrinkID, DessertID: input.DessertID,
	}
	normalizeOrder(&order)
	if err := validateOrder(order); err != nil {
		return jsonError(c, http.StatusUnprocessableEntity, err.Error())
	}

	ordersMu.Lock()
	defer ordersMu.Unlock()
	if countOrdersByStudent(STUDENT_ID) >= MAX_ORDERS {
		return jsonError(c, http.StatusConflict, "Нельзя создать больше 10 заказов для одного пользователя")
	}

	now := time.Now()
	order.ID = nextOrderID
	order.CreatedAt = now
	order.UpdatedAt = now
	order.StudentID = STUDENT_ID
	ORDERS = append(ORDERS, order)
	if err := saveOrdersLocked(); err != nil {
		ORDERS = ORDERS[:len(ORDERS)-1]
		return jsonError(c, http.StatusInternalServerError, "Не удалось сохранить заказ")
	}
	nextOrderID++
	return c.JSON(http.StatusCreated, order)
}

func updateOrder(c *echo.Context) error {
	id, err := parseID(c, "order_id")
	if err != nil {
		return jsonError(c, http.StatusBadRequest, err.Error())
	}

	var changes map[string]json.RawMessage
	if err := decodeJSON(c, &changes); err != nil {
		return jsonError(c, http.StatusBadRequest, err.Error())
	}
	if len(changes) == 0 {
		return jsonError(c, http.StatusBadRequest, "Не переданы поля для изменения")
	}

	editableFields := map[string]bool{
		"full_name": true, "email": true, "subscribe": true,
		"phone": true, "delivery_address": true, "delivery_type": true,
		"delivery_time": true, "comment": true, "soup_id": true,
		"main_course_id": true, "salad_id": true, "drink_id": true,
		"dessert_id": true,
	}
	for field := range changes {
		if !editableFields[field] {
			return jsonError(c, http.StatusBadRequest, "Поле "+field+" нельзя изменить или оно неизвестно")
		}
	}

	ordersMu.Lock()
	defer ordersMu.Unlock()
	index := findOrderIndex(id)
	if index < 0 {
		return jsonError(c, http.StatusNotFound, "Заказ не найден")
	}

	original := ORDERS[index]
	currentJSON, err := json.Marshal(original)
	if err != nil {
		return jsonError(c, http.StatusInternalServerError, "Не удалось обработать заказ")
	}
	var merged map[string]json.RawMessage
	if err := json.Unmarshal(currentJSON, &merged); err != nil {
		return jsonError(c, http.StatusInternalServerError, "Не удалось обработать заказ")
	}
	for field, value := range changes {
		merged[field] = value
	}
	mergedJSON, err := json.Marshal(merged)
	if err != nil {
		return jsonError(c, http.StatusBadRequest, "Некорректные данные заказа")
	}
	var updated Order
	if err := json.Unmarshal(mergedJSON, &updated); err != nil {
		return jsonError(c, http.StatusBadRequest, "Некорректные данные заказа: "+err.Error())
	}
	normalizeOrder(&updated)
	// У старого заказа можно изменить контакты, не меняя уже прошедшее время доставки.
	sameTime := original.DeliveryType == updated.DeliveryType &&
		original.DeliveryTime != nil && updated.DeliveryTime != nil &&
		*original.DeliveryTime == *updated.DeliveryTime
	if err := validateOrderWithTime(updated, !sameTime); err != nil {
		return jsonError(c, http.StatusUnprocessableEntity, err.Error())
	}
	updated.ID = original.ID
	updated.CreatedAt = original.CreatedAt
	updated.UpdatedAt = time.Now()
	updated.StudentID = original.StudentID

	ORDERS[index] = updated
	if err := saveOrdersLocked(); err != nil {
		ORDERS[index] = original
		return jsonError(c, http.StatusInternalServerError, "Не удалось сохранить изменения заказа")
	}
	return c.JSON(http.StatusOK, updated)
}

func deleteOrder(c *echo.Context) error {
	id, err := parseID(c, "order_id")
	if err != nil {
		return jsonError(c, http.StatusBadRequest, err.Error())
	}

	ordersMu.Lock()
	defer ordersMu.Unlock()
	index := findOrderIndex(id)
	if index < 0 {
		return jsonError(c, http.StatusNotFound, "Заказ не найден")
	}
	deleted := ORDERS[index]
	ORDERS = append(ORDERS[:index], ORDERS[index+1:]...)
	if err := saveOrdersLocked(); err != nil {
		ORDERS = append(ORDERS, Order{})
		copy(ORDERS[index+1:], ORDERS[index:])
		ORDERS[index] = deleted
		return jsonError(c, http.StatusInternalServerError, "Не удалось удалить заказ")
	}
	return c.JSON(http.StatusOK, deleted)
}

func findOrderIndex(id int64) int {
	for i := range ORDERS {
		if ORDERS[i].ID == id && ORDERS[i].StudentID == STUDENT_ID {
			return i
		}
	}
	return -1
}

func countOrdersByStudent(studentID int64) int {
	count := 0
	for _, order := range ORDERS {
		if order.StudentID == studentID {
			count++
		}
	}
	return count
}

func normalizeOrder(order *Order) {
	order.FullName = strings.TrimSpace(order.FullName)
	order.Email = strings.TrimSpace(order.Email)
	order.Phone = strings.TrimSpace(order.Phone)
	order.DeliveryAddress = strings.TrimSpace(order.DeliveryAddress)
	if order.Subscribe == nil {
		zero := int8(0)
		order.Subscribe = &zero
	}
	if order.DeliveryType == "now" {
		order.DeliveryTime = nil
	}
}

func validateOrder(order Order) error {
	return validateOrderWithTime(order, true)
}

func validateOrderWithTime(order Order, checkFuture bool) error {
	if order.FullName == "" {
		return errors.New("Поле full_name обязательно")
	}
	if order.Email == "" {
		return errors.New("Поле email обязательно")
	}
	parsedEmail, err := mail.ParseAddress(order.Email)
	if err != nil || parsedEmail.Address != order.Email {
		return errors.New("Укажите корректный email")
	}
	if order.Phone == "" {
		return errors.New("Поле phone обязательно")
	}
	if order.DeliveryAddress == "" {
		return errors.New("Поле delivery_address обязательно")
	}
	if order.Subscribe == nil || (*order.Subscribe != 0 && *order.Subscribe != 1) {
		return errors.New("Поле subscribe может принимать только 0 или 1")
	}
	if order.DeliveryType != "now" && order.DeliveryType != "by_time" {
		return errors.New("delivery_type должен быть now или by_time")
	}
	if order.DeliveryType == "by_time" {
		if order.DeliveryTime == nil || strings.TrimSpace(*order.DeliveryTime) == "" {
			return errors.New("Для доставки by_time необходимо указать delivery_time")
		}
		if err := validateDeliveryTime(*order.DeliveryTime, checkFuture); err != nil {
			return err
		}
	}
	if order.DrinkID < 1 {
		return errors.New("Поле drink_id обязательно")
	}

	selectedCategories := make(map[string]bool, 4)
	if err := validateOptionalDish(order.SoupID, "soup", selectedCategories); err != nil {
		return err
	}
	if err := validateOptionalDish(order.MainCourseID, "main", selectedCategories); err != nil {
		return err
	}
	if err := validateOptionalDish(order.SaladID, "starter", selectedCategories); err != nil {
		return err
	}
	if err := validateOptionalDish(&order.DrinkID, "drink", selectedCategories); err != nil {
		return err
	}
	if err := validateOptionalDish(order.DessertID, "dessert", nil); err != nil {
		return err
	}

	if !matchesCombo(selectedCategories) {
		return errors.New("Состав заказа не соответствует ни одному доступному комбо")
	}
	return nil
}

func validDishCategory(category string) bool {
	switch category {
	case "soup", "main", "starter", "drink", "dessert":
		return true
	default:
		return false
	}
}

func validateOptionalDish(id *int64, expectedCategory string, selected map[string]bool) error {
	if id == nil {
		return nil
	}
	if *id < 1 {
		return fmt.Errorf("ID блюда для категории %s должен быть положительным", expectedCategory)
	}
	dish, exists := dishesByID[*id]
	if !exists {
		return fmt.Errorf("Блюдо с ID %d не найдено", *id)
	}
	if dish.Category != expectedCategory {
		return fmt.Errorf("Блюдо %q не относится к категории %s", dish.Name, expectedCategory)
	}
	if selected != nil {
		selected[expectedCategory] = true
	}
	return nil
}

func matchesCombo(selected map[string]bool) bool {
	for _, combo := range lunchCombos {
		if len(combo) != len(selected) {
			continue
		}
		match := true
		for _, category := range combo {
			if !selected[category] {
				match = false
				break
			}
		}
		if match {
			return true
		}
	}
	return false
}

func validateDeliveryTime(value string, checkFuture bool) error {
	parsed, err := time.Parse("15:04", value)
	if err != nil {
		return errors.New("delivery_time должен иметь формат HH:MM")
	}
	minutes := parsed.Hour()*60 + parsed.Minute()
	if minutes < 7*60 || minutes > 23*60 {
		return errors.New("Время доставки должно быть с 07:00 до 23:00")
	}
	if parsed.Minute()%5 != 0 {
		return errors.New("Время доставки должно быть кратно 5 минутам")
	}
	now := time.Now()
	delivery := time.Date(now.Year(), now.Month(), now.Day(), parsed.Hour(), parsed.Minute(), 0, 0, now.Location())
	if checkFuture && delivery.Before(now) {
		return errors.New("Время доставки не может быть раньше текущего времени")
	}
	return nil
}

func serveLab10File(c *echo.Context) error {
	allowedFiles := map[string]bool{
		"index.html": true, "order.html": true, "checkout.html": true,
		"orders.html": true, "orders.js": true, "orders.css": true,
		"style.css": true, "api.js": true, "dishes.js": true,
		"render-menu.js": true, "filters.js": true, "combos.js": true,
		"cart.js": true, "order.js": true, "checkout.js": true,
		"dishes.json": true, "landing.css": true, "feedback.js": true,
	}
	name := strings.TrimPrefix(c.Request().URL.Path, "/lab10/")
	if name == "" {
		name = "index.html"
	}
	if !allowedFiles[name] {
		return echo.ErrNotFound
	}
	return c.File(name)
}

func registerStaticRoutes(e *echo.Echo) {
	e.GET("/", func(c *echo.Context) error {
		return c.Redirect(http.StatusTemporaryRedirect, "/lab10/")
	})
	e.GET("/lab10", func(c *echo.Context) error {
		return c.Redirect(http.StatusMovedPermanently, "/lab10/")
	})
	e.GET("/lab10/*", serveLab10File)
	e.GET("/lab6/*", echo.WrapHandler(http.StripPrefix("/lab6/", http.FileServer(http.Dir("../lab6")))))
}

func main() {
	if err := loadDishes(); err != nil {
		slog.Error("Не удалось загрузить каталог блюд", "error", err)
		os.Exit(1)
	}
	if err := loadOrders(); err != nil {
		slog.Error("Не удалось загрузить заказы", "error", err)
		os.Exit(1)
	}

	e := echo.New()
	e.Use(middleware.RequestLogger())
	e.Use(middleware.Recover())
	registerStaticRoutes(e)

	registerAPIRoutes(e)

	slog.Info("RuTea API запущен", "address", "http://localhost:8080", "dishes", len(DISHES))
	if err := e.Start(":8080"); err != nil {
		slog.Error("Сервер остановлен", "error", err)
	}
}

func registerAPIRoutes(e *echo.Echo) {
	api := e.Group("/labs/api", authorize)
	api.GET("/dishes", getDishes)
	api.GET("/dishes/:dish_id", getDishes)
	api.GET("/orders", getOrders)
	api.GET("/orders/:order_id", getOrder)
	api.POST("/orders", createOrder)
	api.POST("/feedback", createFeedback)
	api.PUT("/orders/:order_id", updateOrder)
	api.DELETE("/orders/:order_id", deleteOrder)
}
