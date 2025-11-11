package db

import (
	"errors"
	"os"
	"user-api/ent"

	_ "github.com/lib/pq"
)

type Client struct {
	*ent.Client
}

func NewClient() (*Client, error) {
	dsn := os.Getenv("DB_URI")
	if dsn == "" {
		return nil, errors.New("DB_URI environment variable is not set")
	}

	client, err := ent.Open("postgres", dsn)
	if err != nil {
		return nil, err
	}
	return &Client{Client: client}, nil
}
