package helpers

import (
	"log"
	"github.com/google/uuid"
)

func GenerateNewUUID() (string, error){
	uuid, err := uuid.NewRandom()
	if err != nil {
		log.Fatalf("failed to generate UUID for new user: %v", err)
		return "", err
	}
	return uuid.String(), nil //convert 16 byte uuid into string
}