package schema

import (
	"time"

	"entgo.io/ent"
	"entgo.io/ent/schema/edge"
	"entgo.io/ent/schema/field"
	"github.com/google/uuid"
)

// Inquiries holds the schema definition for the Inquiries entity.
type Inquiries struct {
	ent.Schema
}

// Fields of the Inquiries.
func (Inquiries) Fields() []ent.Field {
	return []ent.Field{
		field.UUID("id", uuid.UUID{}).Default(uuid.New).Unique().Immutable(),
		field.UUID("customer_id", uuid.UUID{}),
		field.Time("created_at").Default(time.Now()), //inquiry date
	}
}

// Edges of the Inquiries.
func (Inquiries) Edges() []ent.Edge {
	return []ent.Edge{
		edge.To("inq_customer", Customer.Type).Unique(),
	}
}
