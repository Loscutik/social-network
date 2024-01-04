package helpers

import (
	"encoding/base64"
	"errors"
	"net/http"
	"os"
	"strings"

	"golang.org/x/crypto/bcrypt"
)

func HashPassword(password string) (string, error) {
	bytes, err := bcrypt.GenerateFromPassword([]byte(password), bcrypt.DefaultCost)
	return string(bytes), err
}

func CompareHashToPassword(hashedPassword, password string) bool {
	err := bcrypt.CompareHashAndPassword([]byte(hashedPassword), []byte(password))
	return err == nil
}

func ShortMessage(message []byte) []byte {
	if len(message) > 100 {
		shortMessage := make([]byte, 100)
		copy(shortMessage, message[:97])
		shortMessage[97] = '.'
		shortMessage[98] = '.'
		shortMessage[99] = '.'
		return append(shortMessage, []byte("...")...)
	}
	return message
}

func ConvertBase64ToImg(encodedImg string) ([]byte, error) {
	dec, err := base64.StdEncoding.DecodeString(encodedImg)
	if err != nil {
		return nil, err
	}
	return dec, nil
}

func CreateUserImgFromBytes(bytes []byte, userID, imgType string) error {

	mimeType := http.DetectContentType(bytes)
	fileExtension := strings.Split(mimeType, "/")
	if fileExtension[0] != "image" {
		return errors.New("invalid file type as profile img")
	}
	f, err := os.Create("data/img/profile/" + userID + "." + fileExtension[1])
	if err != nil {
		return err
	}
	defer f.Close()

	if _, err := f.Write(bytes); err != nil {
		return err
	}
	if err := f.Sync(); err != nil {
		return err
	}
	return nil
}
