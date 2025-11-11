package schema

import (
	"time"

	"entgo.io/ent"
	"entgo.io/ent/schema/field"
)

// User holds the schema definition for the User entity.
type User struct {
	ent.Schema
}

// Fields of the User.
func (User) Fields() []ent.Field {
	return []ent.Field{
		field.String("email").
			Unique().
			NotEmpty().
			Comment("The email of the user"),

		field.String("password").
			NotEmpty().
			Comment("The password of the user"),

		field.Time("created_at").
			Immutable().
			Default(time.Now).
			Nillable().Comment("The time when the user was created"),

		field.Time("updated_at").
			Default(time.Now).
			UpdateDefault(time.Now).
			Nillable().Comment("The time when the user was last updated"),
	}
}

// Edges of the User.
func (User) Edges() []ent.Edge {
	return nil
}
