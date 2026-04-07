package main

import (
	"fmt"
	"net/http"
	"task-api/handlers"
	"task-api/middleware"

	"github.com/go-chi/chi/v5"
)

func main() {
	r := chi.NewRouter()

	// public route for login
	r.Post("/login", handlers.Login)

	//protected
	r.Group(func(r chi.Router) {
		// it is like all routes inherit (use() - middleware)
		r.Use(middleware.AuthMiddleWare)

		r.Post("/tasks", handlers.CreateTask)

		r.Get("/tasks", handlers.GetAllTasks)
		r.Get("/tasks/{id}", handlers.GetTaskById)

		r.Put("/tasks/{id}", handlers.UpdateTask)

		r.Delete("/tasks/{id}", handlers.DeleteTask)
	})

	http.ListenAndServe(":8000", r)
	fmt.Println("Server is running at 8000")
}
