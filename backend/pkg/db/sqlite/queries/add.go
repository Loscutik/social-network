package queries

import (
	"01.kood.tech/git/Hems_Chrisworth/social-network/backend/pkg/db/sqlite"
	"01.kood.tech/git/Hems_Chrisworth/social-network/backend/pkg/helpers"
	"01.kood.tech/git/Hems_Chrisworth/social-network/backend/pkg/models"
)

func AddUserToDatabase(user models.UserCredentials) error {

	// check if user exists
	userID, err := helpers.GenerateNewUUID()
	if err != nil {
		return err
	}
	password_hash, err := helpers.HashPassword(user.Password)
	if err != nil {
		return err
	}
	if _, err = sqlite.DB.Exec(insertUserQuery, userID, user.Email, user.Username, password_hash); err != nil {
		return err
	}
	return err
}

func AddSessionToDatabase(userID, cookie string) error {
	_, err := sqlite.DB.Exec("INSERT INTO sessions (userID, sessionID) VALUES (?, ?)", userID, cookie)
	if err != nil {
		return err
	}
	return err
}
