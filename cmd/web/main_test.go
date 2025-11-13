package main

import (
	"net/http/httptest"
	"net/url"
	"strconv"
	"strings"
	"testing"

	"github.com/olahol/melody"
	"gorm.io/driver/sqlite"
	"gorm.io/gorm"
)

func setupTestApp(t *testing.T) *App {
	db, err := gorm.Open(sqlite.Open(":memory:"), &gorm.Config{})
	if err != nil {
		t.Fatalf("failed to connect to test database: %v", err)
	}

	err = db.AutoMigrate(&ToDo{})
	if err != nil {
		t.Fatalf("failed to migrate: %v", err)
	}

	return &App{
		m:  melody.New(),
		db: db,
	}
}

func TestAddTodo(t *testing.T) {
	app := setupTestApp(t)

	form := url.Values{}
	form.Add("title", "Buy groceries")

	req := httptest.NewRequest("POST", "/add", strings.NewReader(form.Encode()))
	req.Header.Set("Content-Type", "application/x-www-form-urlencoded")
	w := httptest.NewRecorder()

	app.AddHandler(w, req)

	// Check database
	var todos []ToDo
	app.db.Find(&todos)

	if len(todos) != 1 {
		t.Errorf("Expected 1 todo, got %d", len(todos))
	}

	if todos[0].Title != "Buy groceries" {
		t.Errorf("Expected 'Buy groceries', got '%s'", todos[0].Title)
	}

	if todos[0].Done {
		t.Errorf("Expected todo to not be done")
	}
}

func TestToggleTodo(t *testing.T) {
	app := setupTestApp(t)

	// Create a todo first
	app.db.Create(&ToDo{Title: "Test todo", Done: false})

	// Toggle it
	form := url.Values{}
	form.Add("id", "1")

	req := httptest.NewRequest("PATCH", "/toggle", strings.NewReader(form.Encode()))
	req.Header.Set("Content-Type", "application/x-www-form-urlencoded")
	w := httptest.NewRecorder()

	app.ToggleHandler(w, req)

	// Check database
	var todo ToDo
	app.db.First(&todo, 1)

	if !todo.Done {
		t.Errorf("Expected todo to be done")
	}
}

func TestDeleteTodo(t *testing.T) {
	app := setupTestApp(t)

	// Create a todo
	todo := ToDo{Title: "Test todo"}
	app.db.Create(&todo)

	// Delete it - use query parameter since DELETE requests don't parse form body
	req := httptest.NewRequest("DELETE", "/delete?id="+strconv.Itoa(int(todo.ID)), nil)
	w := httptest.NewRecorder()

	app.DeleteHandler(w, req)

	// Check database - soft delete means it won't appear in normal queries
	var todos []ToDo
	app.db.Find(&todos)

	if len(todos) != 0 {
		t.Errorf("Expected 0 todos, got %d", len(todos))
	}

	// Verify it's still in database but soft-deleted
	var countIncludingDeleted int64
	app.db.Unscoped().Model(&ToDo{}).Count(&countIncludingDeleted)

	if countIncludingDeleted != 1 {
		t.Errorf("Expected 1 soft-deleted todo in database, got %d", countIncludingDeleted)
	}
}

func TestClearCompleted(t *testing.T) {
	app := setupTestApp(t)

	// Create some todos
	app.db.Create(&ToDo{Title: "Done todo", Done: true})
	app.db.Create(&ToDo{Title: "Not done todo", Done: false})
	app.db.Create(&ToDo{Title: "Another done", Done: true})

	// Clear completed
	req := httptest.NewRequest("POST", "/clearcompleted", nil)
	w := httptest.NewRecorder()

	app.ClearCompletedHandler(w, req)

	// Check database - should only have 1 left
	var todos []ToDo
	app.db.Find(&todos)

	if len(todos) != 1 {
		t.Errorf("Expected 1 todo remaining, got %d", len(todos))
	}

	if todos[0].Title != "Not done todo" {
		t.Errorf("Wrong todo remained: %s", todos[0].Title)
	}
}