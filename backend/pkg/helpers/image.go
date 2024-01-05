package helpers

import (
	"encoding/base64"
	"errors"
	"net/http"
	"os"
	"strings"
)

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

func CreatePostImgFromBytes(bytes []byte, postID, imgType string) error {

	mimeType := http.DetectContentType(bytes)
	fileExtension := strings.Split(mimeType, "/")
	if fileExtension[0] != "image" {
		return errors.New("invalid file type as profile img")
	}
	f, err := os.Create("data/img/post/" + postID + "." + fileExtension[1])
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
