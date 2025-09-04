package schema

import (
	"time"

	"entgo.io/ent"
	"entgo.io/ent/schema/edge"
	"entgo.io/ent/schema/field"
	"github.com/google/uuid"
)

// Customer holds the schema definition for the Customer entity.
type Customer struct {
	ent.Schema
}

// Fields of the Customer.
// func (Customer) Fields() []ent.Field {
// 	return []ent.Field{
// 		field.UUID("id", uuid.UUID{}).Default(uuid.New).Unique().Immutable(),
// 		field.String("first_name").NotEmpty(),
// 		field.String("middle_name").NotEmpty(),
// 		field.String("last_name").NotEmpty(),
// 		field.String("phone_number").NotEmpty(),
// 		field.Time("birth_date"),
// 		// field.Int("credit_score").Default(0), //not a credit score /it just means there is no credit score
// 		field.Time("created_at").Default(time.Now()),
// 		field.Time("updated_at").Default(time.Now()),
// 	}
// }

// customer fields
// made optinal to allow empty registration for customers.
func (Customer) Fields() []ent.Field {
	return []ent.Field{
		field.UUID("id", uuid.UUID{}).Default(uuid.New).Unique().Immutable(),
		field.String("first_name").Optional(),
		field.String("middle_name").Optional(),
		field.String("last_name").Optional(),
		field.String("phone_number").Optional(),
		field.Time("birth_date").Optional(),
		// field.Int("credit_score").Default(0), //not a credit score /it just means there is no credit score
		field.Time("created_at").Default(time.Now()),
		field.Time("updated_at").Default(time.Now()),
	}
}

// Edges of the Customer.
func (Customer) Edges() []ent.Edge {
	return []ent.Edge{
		edge.To("accounts", Account.Type),
		edge.To("inquiries", Inquiries.Type),
		edge.To("credit_score", CreditScore.Type).Unique(),
	}
}
