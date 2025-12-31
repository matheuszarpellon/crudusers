package api

import (
	model "crudusers/structs"
	"crudusers/endpoints"
	"encoding/json"
	"net/http"

	"github.com/go-chi/chi/v5"
	"github.com/go-chi/chi/v5/middleware"
	"github.com/google/uuid"
)

func NewHandler(db map[model.ID]model.User) http.Handler {
	r := chi.NewMux()

	r.Use(middleware.Recoverer)
	r.Use(middleware.RequestID)
	r.Use(middleware.Logger)

	// create a new user
	r.Post("/api/users", handleNewUser(db))

	// get all users
	r.Get("/api/users", handleGetUsers(db))

	// get user by ID
	r.Get("/api/users/{id}", handleGetUserByID(db))

	// delete user by ID
	r.Delete("/api/users/{id}", handleDeleteUser(db))

	// update user by ID
	r.Put("/api/users/{id}", handleUpdateUser(db))

	return r
}

func handleNewUser(db map[model.ID]model.User) http.HandlerFunc {
	return func(w http.ResponseWriter, r *http.Request) {
		var user model.User
		if err := json.NewDecoder(r.Body).Decode(&user); err != nil {
			endpoints.SendJson(w, endpoints.Response{Error: "invalid body"}, http.StatusUnprocessableEntity)
			return
		}

		if err := model.Validate.Struct(user); err != nil {
			endpoints.SendJson(w, endpoints.Response{Error: "please provide FirstName, LastName and Bio for the user"}, http.StatusBadRequest)
			return
		}

		userCreated, err := endpoints.InsertNewUser(db, user)
		if err != nil {
			endpoints.SendJson(w, endpoints.Response{Error: err.Error()}, http.StatusInternalServerError)
			return
		}

		endpoints.SendJson(w, endpoints.Response{Data: userCreated}, http.StatusCreated)
	}
}

func handleGetUsers(db map[model.ID]model.User) http.HandlerFunc {
	return func(w http.ResponseWriter, r *http.Request) {
		data := endpoints.FindAll(db)
		endpoints.SendJson(w, endpoints.Response{Data: data}, http.StatusOK)
	}
}

func handleGetUserByID(db map[model.ID]model.User) http.HandlerFunc {
	return func(w http.ResponseWriter, r *http.Request) {
		id := chi.URLParam(r, "id")

		parsedID, err := uuid.Parse(id)
		if err != nil {
			endpoints.SendJson(w, endpoints.Response{Error: "invalid user ID"}, http.StatusBadRequest)
			return
		}

		user, statusCodeErr, err := endpoints.FindByID(db, parsedID)
		if err != nil {
			endpoints.SendJson(w, endpoints.Response{Error: err.Error()}, statusCodeErr)
			return
		}

		endpoints.SendJson(w, endpoints.Response{Data: user}, http.StatusOK)
	}
}

func handleUpdateUser(db map[model.ID]model.User) http.HandlerFunc {
	return func(w http.ResponseWriter, r *http.Request) {
		var newUser model.User
		id := chi.URLParam(r, "id")

		if err := json.NewDecoder(r.Body).Decode(&newUser); err != nil {
			endpoints.SendJson(w, endpoints.Response{Error: "invalid body"}, http.StatusUnprocessableEntity)
			return
		}

		if err := model.Validate.Struct(newUser); err != nil {
			endpoints.SendJson(w, endpoints.Response{Error: "please provide FirstName, LastName and Bio for the user"}, http.StatusBadRequest)
			return
		}

		parsedID, err := uuid.Parse(id)
		if err != nil {
			endpoints.SendJson(w, endpoints.Response{Error: "invalid user ID"}, http.StatusBadRequest)
			return
		}

		_, statusCodeErr, err := endpoints.FindByID(db, parsedID)
		if err != nil {
			endpoints.SendJson(w, endpoints.Response{Error: err.Error()}, statusCodeErr)
			return
		}

		endpoints.UpdateUser(db, parsedID, newUser)
		endpoints.SendJson(w, endpoints.Response{Data: newUser}, http.StatusOK)
	}
}

func handleDeleteUser(db map[model.ID]model.User) http.HandlerFunc {
	return func(w http.ResponseWriter, r *http.Request) {
		id := chi.URLParam(r, "id")

		parsedID, err := uuid.Parse(id)
		if err != nil {
			endpoints.SendJson(w, endpoints.Response{Error: "invalid user ID"}, http.StatusBadRequest)
			return
		}

		statusCodeErr, err := endpoints.DeleteUser(db, parsedID)
		if err != nil {
			endpoints.SendJson(w, endpoints.Response{Error: err.Error()}, statusCodeErr)
			return
		}

		endpoints.SendJson(w, endpoints.Response{}, http.StatusNoContent)
	}
}