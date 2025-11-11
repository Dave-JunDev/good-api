package db

import (
	"context"
	"fmt"
	"log"

	"entgo.io/ent/dialect/sql/schema"
)

func (c *Client) RunMigrations(ctx context.Context) error {
	log.Println("Iniciando aplicación de migraciones del esquema de Ent...")

	err := c.Schema.Create(
		ctx,
		schema.WithDropColumn(true),
		schema.WithDropIndex(true),
	)

	if err != nil {

		return fmt.Errorf("error in the migration: %w", err)
	}

	log.Println("Migration successfully.")
	return nil
}
