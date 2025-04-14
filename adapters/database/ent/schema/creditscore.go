package schema

import (
	"entgo.io/ent"
	"entgo.io/ent/schema/edge"
	"entgo.io/ent/schema/field"
	"github.com/google/uuid"
)

// CreditScore holds the schema definition for the CreditScore entity.
type CreditScore struct {
	ent.Schema
}

// Fields of the CreditScore.
func (CreditScore) Fields() []ent.Field {
	return []ent.Field{
		field.UUID("id", uuid.UUID{}).Default(uuid.New).Unique().Immutable(),
		field.Float32("payment_history").Default(0),
		field.Float32("credit_utilization").Default(0),
		field.Float32("length_of_credit_history").Default(0),
		field.Int("types_of_credit_accounts").Default(0),
		field.Int("recent_credit_inquiries").Default(0),
		field.Bool("has_account").Default(false),
		field.Bool("is_loan_customer").Default(false),
		field.Bool("has_renewed_id").Default(false),
		field.Bool("has_own_sim_card").Default(false),
		field.Bool("age_above_18").Default(false),
		field.Int("value").Default(0),
	}
}

// Edges of the CreditScore.
func (CreditScore) Edges() []ent.Edge {
	return []ent.Edge{
		edge.From("customer", Customer.Type).
			Ref("credit_score").
			Unique(),
	}
}
