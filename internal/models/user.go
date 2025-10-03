package models


type User struct {
	Id             int
	Username       string
	HashedPassword string
}

type UserCreate struct {
	Username string
	Password string
}

type UserLogin struct {
	Username string
	Password string
}

type UserUpdate struct {
	Username *string
	Password *string
}

type UserResponse struct {
	Id       	int    	`json:"id"`
	Username 	string	`json:"username"`
}

