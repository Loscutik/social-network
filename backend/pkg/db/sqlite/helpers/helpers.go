package helpers

import (
	"database/sql"
	"strings"

	"github.com/google/uuid"
)

func GenerateNewUUID() (string, error) {
	uuid, err := uuid.NewRandom()
	if err != nil {
		return "", err
	}
	return uuid.String(), nil // convert 16 byte uuid into string
}

func ImagesToNullString(images []string) (strOfImages sql.NullString ){
	if len(images) != 0 {
		strOfImages.String = strings.Join(images, ",")
		strOfImages.Valid = true
	}
	return
}
