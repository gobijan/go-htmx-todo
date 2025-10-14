// ARCHITECTURE PHILOSOPHY
//
// This codebase intentionally prioritizes simplicity and shipping speed over
// "best practices" and premature abstractions. Here's why:
//
// 1. NO LAYERS UNTIL NEEDED
//    - Handlers call the database directly
//    - No repository pattern, no service layer, no interfaces
//    - These add complexity without solving actual problems we have
//    - Extract to functions (not services) only when you repeat yourself 3+ times
//
// 2. ONE FILE FOR AS LONG AS POSSIBLE
//    - Everything visible at once makes reasoning easier
//    - Split into multiple files only when this one becomes genuinely hard to navigate
//    - "Proper structure" can wait until it's actually painful
//
// 3. GORM IS FINE
//    - Yes, we could use plain SQL for "performance" or "control"
//    - But GORM gives us schema-as-structs and instant CRUD
//    - Optimize when we have actual performance problems, not theoretical ones
//
// 4. ADD COMPLEXITY INCREMENTALLY
//    - Start simple, add features one at a time
//    - Refactor when pain is real, not anticipated
//    - Future requirements are guesses; ship what works now
//
// 5. FUNCTIONS > OBJECTS
//    - When you need to extract logic, write functions with explicit parameters
//    - Example: toggleTodo(db *gorm.DB, id int) not service.Toggle(id)
//    - Dependencies should be visible, not hidden in struct fields
//
// This approach trades "enterprise readiness" for shipping speed. That's intentional.
// The goal is to build and deploy real features, not to demonstrate architecture knowledge.
// Complexity can always be added later when it's actually needed.
//
// References: Pieter Levels ($40M+ revenue, single PHP file), Jon Calhoun, DHH
//
// Last thing: If this codebase bothers you, ask whether the suggested changes would
// help ship faster or just make the code "more correct." We optimize for the former.

package main

import (
	"embed"
	"html/template"
	"log"
	"net/http"
	"strconv"
	"time"

	"github.com/olahol/melody"
	"gorm.io/driver/sqlite"
	"gorm.io/gorm"
)

type App struct {
	m          *melody.Melody
	indexTmpl  *template.Template
	renameTmpl *template.Template
	assets     embed.FS
	db         *gorm.DB
}

type ToDo struct {
	gorm.Model
	Title string
	Done  bool
}

var (
	//go:embed templates/*
	templates embed.FS

	//go:embed assets/*
	assets embed.FS
)

func main() {
	indexTmpl := template.Must(template.ParseFS(templates, "templates/application.go.html", "templates/index.go.html"))
	renameTmpl := template.Must(template.ParseFS(templates, "templates/rename.go.html"))

	db, err := gorm.Open(sqlite.Open("database.db"), &gorm.Config{})
	if err != nil {
		log.Fatal("failed to connect database:", err)
	}

	db.Exec("PRAGMA journal_mode = WAL;")
	if err := db.AutoMigrate(&ToDo{}); err != nil {
		log.Fatal("failed to migrate:", err)
	}

	app := &App{
		m:          melody.New(),
		indexTmpl:  indexTmpl,
		renameTmpl: renameTmpl,
		assets:     assets,
		db:         db,
	}

	http.HandleFunc("/", app.IndexHandler)
	http.HandleFunc("POST /add", app.AddHandler)
	http.HandleFunc("PATCH /toggle", app.ToggleHandler)
	http.HandleFunc("DELETE /delete", app.DeleteHandler)
	http.HandleFunc("GET /showrename", app.ShowRenameHandler)
	http.HandleFunc("PATCH /rename", app.RenameHandler)
	http.HandleFunc("POST /clear", app.ClearHandler)
	http.HandleFunc("POST /clearcompleted", app.ClearCompletedHandler)
	http.HandleFunc("/ws", app.WebSocketHandler)
	http.Handle("/assets/", http.FileServer(http.FS(assets)))

	log.Println("Server running at http://localhost:8080")
	if err := http.ListenAndServe("localhost:8080", nil); err != nil {
		log.Fatal("server failed:", err)
	}
}

func (a *App) IndexHandler(w http.ResponseWriter, _ *http.Request) {
	var todos []ToDo
	a.db.Order("id desc").Find(&todos)

	var completedCount int64
	a.db.Model(&ToDo{}).Where("done = ?", true).Count(&completedCount)

	data := struct {
		Timestamp           int64
		TodoList            []ToDo
		CompletedTodosCount int64
	}{
		Timestamp:           time.Now().Unix(),
		TodoList:            todos,
		CompletedTodosCount: completedCount,
	}

	if err := a.indexTmpl.Execute(w, data); err != nil {
		log.Println("template error:", err)
		http.Error(w, "Internal Server Error", http.StatusInternalServerError)
	}
}

func (a *App) AddHandler(w http.ResponseWriter, r *http.Request) {
	title := r.FormValue("title")
	if title == "" {
		http.Redirect(w, r, "/", http.StatusSeeOther)
		return
	}
	a.db.Create(&ToDo{Title: title})
	_ = a.m.Broadcast([]byte("update"))
	http.Redirect(w, r, "/", http.StatusSeeOther)
}

func (a *App) ToggleHandler(w http.ResponseWriter, r *http.Request) {
	id, err := strconv.Atoi(r.FormValue("id"))
	if err != nil {
		http.Error(w, "Invalid ID", http.StatusBadRequest)
		return
	}

	var todo ToDo
	if err := a.db.First(&todo, id).Error; err != nil {
		http.Error(w, "Not Found", http.StatusNotFound)
		return
	}
	todo.Done = !todo.Done
	a.db.Save(&todo)

	_ = a.m.Broadcast([]byte("update"))
	http.Redirect(w, r, "/", http.StatusSeeOther)
}

func (a *App) DeleteHandler(w http.ResponseWriter, r *http.Request) {
	id, err := strconv.Atoi(r.FormValue("id"))
	if err != nil {
		http.Error(w, "Invalid ID", http.StatusBadRequest)
		return
	}
	a.db.Delete(&ToDo{}, id)
	_ = a.m.Broadcast([]byte("update"))
	http.Redirect(w, r, "/", http.StatusSeeOther)
}

func (a *App) ShowRenameHandler(w http.ResponseWriter, r *http.Request) {
	id, err := strconv.Atoi(r.FormValue("id"))
	if err != nil {
		http.Error(w, "Invalid ID", http.StatusBadRequest)
		return
	}

	var todo ToDo
	if err = a.db.First(&todo, id).Error; err != nil {
		http.Error(w, "Not Found", http.StatusNotFound)
		return
	}

	data := struct {
		Timestamp int64
		ID        string
		Todo      ToDo
	}{
		Timestamp: time.Now().Unix(),
		ID:        strconv.Itoa(id),
		Todo:      todo,
	}

	if err := a.renameTmpl.Execute(w, data); err != nil {
		log.Println("template error:", err)
		http.Error(w, "Internal Server Error", http.StatusInternalServerError)
	}
}

func (a *App) RenameHandler(w http.ResponseWriter, r *http.Request) {
	id, err := strconv.Atoi(r.FormValue("id"))
	if err != nil {
		http.Error(w, "Invalid ID", http.StatusBadRequest)
		return
	}
	title := r.FormValue("title")
	if title == "" {
		http.Error(w, "Title required", http.StatusBadRequest)
		return
	}

	var todo ToDo
	if err := a.db.First(&todo, id).Error; err != nil {
		http.Error(w, "Not Found", http.StatusNotFound)
		return
	}
	todo.Title = title
	a.db.Save(&todo)

	_ = a.m.Broadcast([]byte("update"))
}

func (a *App) ClearHandler(w http.ResponseWriter, r *http.Request) {
	a.db.Session(&gorm.Session{AllowGlobalUpdate: true}).Delete(&ToDo{})
	_ = a.m.Broadcast([]byte("update"))
	http.Redirect(w, r, "/", http.StatusSeeOther)
}

func (a *App) ClearCompletedHandler(w http.ResponseWriter, r *http.Request) {
	a.db.Where("done = ?", true).Delete(&ToDo{})
	_ = a.m.Broadcast([]byte("update"))
	http.Redirect(w, r, "/", http.StatusSeeOther)
}

func (a *App) WebSocketHandler(w http.ResponseWriter, r *http.Request) {
	if err := a.m.HandleRequest(w, r); err != nil {
		log.Println("websocket error:", err)
	}
}

// Helper functions - extract when handlers get complex or you repeat yourself
// Example for when you add AI later:
// func toggleTodoWithAI(db *gorm.DB, aiClient *openai.Client, id int) {
//     var todo ToDo
//     db.First(&todo, id)
//     todo.Done = !todo.Done
//     db.Save(&todo)
//
//     if todo.Done {
//         go generateSuggestedTodos(db, aiClient, todo.Title)
//     }
// }
