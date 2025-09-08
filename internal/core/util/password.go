package util

import (
	"encoding/json"
	"fmt"
	"time"

	"golang.org/x/crypto/bcrypt"
)

func HashPassword(password string) (string, error) {
	bytes, err := bcrypt.GenerateFromPassword([]byte(password), 14)
	return string(bytes), err
}

func CheckPasswordHash(password, hash string) error {
	return bcrypt.CompareHashAndPassword([]byte(hash), []byte(password))

}
func Convert[I, O any](input *I) *O {
	var output O
	bytes, err := json.Marshal(input)
	if err != nil {
		fmt.Printf("Error in convert marshal :: %v", err)
		return &output
	}
	err = json.Unmarshal(bytes, &output)
	if err != nil {
		fmt.Printf("Error in convert unmarshal :: %v", err)
		return &output
	}
	return &output
}

func ConvertToJson(input any) []byte {
	bytes, err := json.Marshal(input)
	if err != nil {
		fmt.Printf("Error in convertToJson :: %v", err)
		return []byte{}
	}
	return bytes
}

func ConvertFromJson[T any](input []byte) T {
	var output T
	err := json.Unmarshal(input, &output)
	if err != nil {
		fmt.Printf("Error in convertFromJson :: %v", err)
		return output
	}
	return output
}
func SecondsToDurationFormat(seconds float64) string {
	duration := time.Duration(seconds * float64(time.Second))
	return duration.String()
}
