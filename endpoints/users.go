package endpoints

import (
	model "crudusers/structs"
	"fmt"
	"net/http"

	"github.com/google/uuid"
)

type UserWithID struct {
	ID   string      `json:"id"`
	User model.User `json:"user"`
}

func FindAll(db map[model.ID]model.User) []UserWithID {
	var data []UserWithID

	for i, v := range db {
		data = append(data, UserWithID{ID: uuid.UUID(i).String(), User: v})
	}

	return data
}

func FindByID(db map[model.ID]model.User, id uuid.UUID) (*UserWithID, int, error) {
	user, ok := db[model.ID(id)]
	if !ok {
		return nil, http.StatusNotFound, fmt.Errorf("user not found")
	}

	return &UserWithID{
		ID:   id.String(),
		User: user,
	}, http.StatusOK, nil
}

func InsertNewUser(db map[model.ID]model.User, newUser model.User) (*UserWithID, error) {
	uuid, err := uuid.NewUUID()
	if err != nil {
		return nil, err
	}

	db[model.ID(uuid)] = newUser

	return &UserWithID{
		ID:   uuid.String(),
		User: newUser,
	}, nil
}

func UpdateUser(db map[model.ID]model.User, id uuid.UUID, updatedUser model.User) *UserWithID {

	db[model.ID(id)] = updatedUser

	return &UserWithID{
		ID:   id.String(),
		User: updatedUser,
	}
}

func DeleteUser(db map[model.ID]model.User, id uuid.UUID) (int, error) {

	_, ok := db[model.ID(id)]
	if !ok {
		return http.StatusNotFound, fmt.Errorf("user not found")
	}

	delete(db, model.ID(id))

	return http.StatusNoContent, nil
}