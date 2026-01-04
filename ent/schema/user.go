package schema

import (
	"time"

	"entgo.io/ent"
	"entgo.io/ent/schema/field"
	"entgo.io/ent/schema/index"
)

// User defines the user entity.
type User struct {
	ent.Schema
}

// Fields defines table fields.
func (User) Fields() []ent.Field {
	return []ent.Field{

		// Unique email
		field.String("email").
			NotEmpty().
			Unique(),

		// Unique phone number
		field.String("phone").
			Optional().
			Unique(),

		// Hashed password (bcrypt)
		field.String("password").
			NotEmpty(),

		// Enum role
		field.Enum("role").
			Values("doctor", "patient", "nurse", "admin").
			Default("patient"),

		// Display name
		field.String("display_name").
			Optional(),

		// Audit fields
		field.Time("created_at").
			Default(time.Now),

		field.Time("updated_at").
			Default(time.Now).
			UpdateDefault(time.Now),

		// Status
		field.Bool("is_active").
			Default(true),
	}
}

// Indexes for performance
func (User) Indexes() []ent.Index {
	return []ent.Index{
		index.Fields("email"),
		index.Fields("phone"),
	}
}
