package main

import (
	"github.com/go-chi/chi/v5"
	"github.com/go-chi/chi/v5/middleware"
)

func routes() *chi.Mux {
	r := chi.NewRouter()

	// Middlewares
	r.Use(middleware.Logger)
	r.Use(middleware.Recoverer)

	// --- Rutas HTML ---
	r.Get("/users", getUsers)            // Render HTML de usuarios
	r.Get("/user/create", createUser)    // Formulario crear usuario
	r.Post("/user/create", createUser)   // Guardar usuario en Mongo
	r.Get("/user/update", updateUser)    // Formulario actualizar
	r.Post("/user/update", updateUser)   // Guardar cambios
	r.Get("/user/delete", deleteUser)    // Formulario borrar
	r.Post("/user/delete", deleteUser)   // Ejecutar borrado
	r.Get("/user/health", updateUserHealth)
	r.Post("/user/health", updateUserHealth)


	// --- Rutas API JSON ---
	r.Route("/api", func(api chi.Router) {
		api.Get("/users", apiGetUsers)           // Listar usuarios
		api.Post("/users", apiCreateUser)        // Crear usuario
		api.Put("/users/{id}", apiUpdateUser)    // Actualizar usuario
		api.Delete("/users/{id}", apiDeleteUser) // Eliminar usuario
		api.Get("/users/{id}/salud", apiGetSalud)
		api.Put("/users/{id}/salud", apiUpdateSalud)

	})

	return r
}



