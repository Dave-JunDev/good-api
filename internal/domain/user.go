package domain

type User struct {
	ID           int64
	Email        string
	Password     string
	PasswordHash string
}
