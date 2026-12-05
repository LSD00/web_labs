package main

import "testing"

func TestLoadDishesProvidesStableIDs(t *testing.T) {
	if err := loadDishes(); err != nil {
		t.Fatalf("loadDishes() error = %v", err)
	}
	if len(DISHES) != 33 {
		t.Fatalf("want 33 dishes, got %d", len(DISHES))
	}
	for i, dish := range DISHES {
		wantID := int64(i + 1)
		if dish.ID != wantID {
			t.Errorf("dish at position %d: want ID %d, got %d", i, wantID, dish.ID)
		}
	}
}

func TestValidateOrderAcceptsAvailableCombo(t *testing.T) {
	if err := loadDishes(); err != nil {
		t.Fatal(err)
	}
	subscribe := int8(1)
	mainID := int64(19)
	dessertID := int64(31)
	order := Order{
		FullName:        "Тестовый пользователь",
		Email:           "test@example.com",
		Subscribe:       &subscribe,
		Phone:           "+79990000000",
		DeliveryAddress: "Москва, тестовый адрес",
		DeliveryType:    "now",
		MainCourseID:    &mainID,
		DrinkID:         4,
		DessertID:       &dessertID,
	}
	if err := validateOrder(order); err != nil {
		t.Fatalf("valid combo was rejected: %v", err)
	}
}

func TestValidateOrderRejectsInvalidCombo(t *testing.T) {
	if err := loadDishes(); err != nil {
		t.Fatal(err)
	}
	subscribe := int8(0)
	soupID := int64(1)
	order := Order{
		FullName:        "Тестовый пользователь",
		Email:           "test@example.com",
		Subscribe:       &subscribe,
		Phone:           "+79990000000",
		DeliveryAddress: "Москва, тестовый адрес",
		DeliveryType:    "now",
		SoupID:          &soupID,
		DrinkID:         4,
	}
	if err := validateOrder(order); err == nil {
		t.Fatal("invalid soup + drink combo was accepted")
	}
}

func TestValidateOrderRejectsDishFromWrongCategory(t *testing.T) {
	if err := loadDishes(); err != nil {
		t.Fatal(err)
	}
	subscribe := int8(0)
	// ID 1 — суп, а поле main_course_id должно содержать ID главного блюда.
	wrongMainID := int64(1)
	order := Order{
		FullName:        "Тестовый пользователь",
		Email:           "test@example.com",
		Subscribe:       &subscribe,
		Phone:           "+79990000000",
		DeliveryAddress: "Москва, тестовый адрес",
		DeliveryType:    "now",
		MainCourseID:    &wrongMainID,
		DrinkID:         4,
	}
	if err := validateOrder(order); err == nil {
		t.Fatal("dish from the wrong category was accepted")
	}
}
