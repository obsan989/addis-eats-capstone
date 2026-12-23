package main

import (
	"errors"
	"log"
	"net/http"

	"github.com/amdi24/addis-eats-api/internal/menu"
)

type application struct {
	logger *log.Logger
	dishes menu.DishReader
}

// GET /health
func (app *application) health(
	w http.ResponseWriter,
	r *http.Request,
) {
	writeJSON(w, http.StatusOK, map[string]string{
		"status": "ok",
	})
}

// GET /menu
func (app *application) listDishes(
	w http.ResponseWriter,
	r *http.Request,
) {
	dishes, err := app.dishes.All()

	if err != nil {
		app.logger.Println("list dishes:", err)
		writeError(
			w,
			http.StatusInternalServerError,
			"internal server error",
		)
		return
	}

	writeJSON(w, http.StatusOK, dishes)
}

// GET /menu/{id}
func (app *application) showDish(
	w http.ResponseWriter,
	r *http.Request,
) {
	id := r.PathValue("id")

	dish, err := app.dishes.ByID(id)

	if errors.Is(err, menu.ErrNotFound) {
		writeError(
			w,
			http.StatusNotFound,
			"dish not found",
		)
		return
	}

	if err != nil {
		app.logger.Println("show dish:", err)
		writeError(
			w,
			http.StatusInternalServerError,
			"internal server error",
		)
		return
	}

	writeJSON(w, http.StatusOK, dish)
}
