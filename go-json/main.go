package main

import (
	"encoding/json"
	"errors"
	"fmt"
	"io"
	"net/http"
	"net/mail"
	"strings"
)

type User struct {
	Id int `json:"id"` 
	Name string `json:"name"`
	Email string `json:"email,omitempty"` // omitempty removes a field when it has its zero value. Avoid using it when clients must distinguish “not supplied” from an explicit zero
}


func main() {
	user := User{
		Id: 1,
		Name: "Doe",
	}

	// encode a struct
	data, err := json.Marshal(user)

	if err != nil {
		fmt.Printf("error: %s", err)
	}

	fmt.Println(data)
}

// decode request json strictly
func decodeJson(r *http.Request, dst any) error {
	dec := json.NewDecoder(http.MaxBytesReader(nil, r.Body, 1<<20))
	dec.DisallowUnknownFields()

	if err := dec.Decode(dst); err != nil {
		return err
	}

	if dec.Decode(&struct{}{}) != io.EOF {
		return errors.New("body must contain one json value")
	}

	return nil
}

// validate after decoding
type CreateUser struct {
	Name string `json:"name"`
	Email string `json:"email"`
}

func (in CreateUser) Validate() error {
	if strings.TrimSpace(in.Name) == "" {
		return errors.New("name is required")
	}

	if err, _ := mail.ParseAddress(in.Email); err != nil {
		return errors.New("email is invalid")
	}

	return nil
}

// write json responses
func writeJson(w http.ResponseWriter, status int, value any) error {
	w.Header().Set("Content-Type", "application/json")
	w.WriteHeader(status)

	return json.NewEncoder(w).Encode(value)
}