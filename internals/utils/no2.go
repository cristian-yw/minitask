package utils

import "fmt"

type User struct {
	username string
	password string
}

var Users = []User{
	{username: "user1", password: "pass1"},
	{username: "user2", password: "pass2"},
	{username: "user3", password: "pass3"},
}

func Login(username, password string) string {
	for _, u := range Users {
		if u.username == username && u.password == password {
			return fmt.Sprint("Login successful:", u.username)
		}
	}
	return "Login failed"

}
