package helpers

import (
	"github.com/google/uuid"
)

func GenerateNewUUID() (string, error) {
	uuid, err := uuid.NewRandom()
	if err != nil {
		return "", err
	}
	return uuid.String(), nil // convert 16 byte uuid into string
}
