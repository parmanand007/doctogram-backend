package schema

import (
	"entgo.io/ent"
	"entgo.io/ent/schema/field"
)

// User defines user entity fields
type User struct {
	ent.Schema
}

func (User) Fields() []ent.Field {
	return []ent.Field{
		field.String("email").Unique(),
		field.String("display_name").Optional(),
		field.String("role").Default("user"),
	}
}
