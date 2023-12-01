package helpers

import (
	"log"
	"time"

	"github.com/google/uuid"
	"golang.org/x/crypto/bcrypt"
)

func GenerateNewUUID() (string, error) {
	uuid, err := uuid.NewRandom()
	if err != nil {
		log.Fatalf("failed to generate UUID for new user: %v", err)
		return "", err
	}
	return uuid.String(), nil //convert 16 byte uuid into string
}

func HashPassword(password string) (string, error) {
	bytes, err := bcrypt.GenerateFromPassword([]byte(password), bcrypt.DefaultCost)
	return string(bytes), err
}

func CompareHashToPassword(hashedPassword , password string) bool {
	err := bcrypt.CompareHashAndPassword([]byte(hashedPassword), []byte(password))
	return err == nil
}

func GetCurrentTime() time.Time {
	currentTime := time.Now()
	//timeStr := currentTime.Format("02.01.2006") + " " + currentTime.Format("15:04:05")
	return currentTime
}
