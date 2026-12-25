package models

import "time"

type User struct {
	Id              int       `json:"id"`
	Name            string    `json:"name"`
	Email           string    `json:"email"`
	Hashed_password []byte    `json:"-"`
	Created_at      time.Time `json:"created_at"`
	Profile         Profile   `json:"profile"`
}

type Profile struct {
	UserId     int       `json:"id"`
	Avatar     string    `json:"name"`
	Created_at time.Time `json:"created_at"`
}