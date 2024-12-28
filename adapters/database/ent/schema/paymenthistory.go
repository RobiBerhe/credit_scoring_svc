package schema

import (
	"entgo.io/ent"
	"entgo.io/ent/schema/edge"
	"entgo.io/ent/schema/field"
	"github.com/google/uuid"
)

// PaymentHistory holds the schema definition for the PaymentHistory entity.
type PaymentHistory struct {
	ent.Schema
}

// Fields of the PaymentHistory.
func (PaymentHistory) Fields() []ent.Field {
	return []ent.Field{
		field.UUID("id", uuid.UUID{}).Default(uuid.New).Unique().Immutable(),
		field.Time("due_date"),
		field.Time("payment_date"),
		field.Enum("status").Values("ON_TIME", "LATE", "MISSED"),
	}
}

// Edges of the PaymentHistory.
func (PaymentHistory) Edges() []ent.Edge {
	return []ent.Edge{
		edge.From("account", Account.Type).
			Ref("payment_histories").
			Unique(),
	}
}
