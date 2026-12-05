package schema

import (
	"time"

	"entgo.io/ent"
	"entgo.io/ent/dialect"
	"entgo.io/ent/dialect/entsql"
	"entgo.io/ent/schema"
	"entgo.io/ent/schema/field"
	"entgo.io/ent/schema/index"
	"github.com/google/uuid"
)

// XMaintenanceSchedule is a recurring maintenance schedule (table x_maintenance_schedules,
// X8). group_id, entity_id and current_entry_id point at upstream rows by plain UUID (D3).
type XMaintenanceSchedule struct {
	ent.Schema
}

func (XMaintenanceSchedule) Annotations() []schema.Annotation {
	return []schema.Annotation{entsql.Annotation{Table: "x_maintenance_schedules"}}
}

func (XMaintenanceSchedule) Fields() []ent.Field {
	date := map[string]string{dialect.Postgres: "date", dialect.SQLite: "date"}
	return []ent.Field{
		field.UUID("id", uuid.UUID{}).Default(uuid.New),
		field.UUID("group_id", uuid.UUID{}).Immutable(),
		field.UUID("entity_id", uuid.UUID{}),
		field.String("name").MaxLen(255).NotEmpty(),
		field.String("description").Default(""),
		field.Float("est_cost").Optional().Nillable(),
		field.Int("interval_n").Min(1).Max(999),
		field.Enum("interval_unit").Values("day", "week", "month", "year"),
		field.Enum("anchor").Values("completion", "fixed").Default("completion"),
		// anchor_date is the date fixed schedules count from, so month ends don't drift.
		field.Time("anchor_date").SchemaType(date),
		field.Time("next_date").SchemaType(date),
		field.UUID("current_entry_id", uuid.UUID{}).Optional().Nillable(),
		field.Time("last_completed_date").Optional().Nillable().SchemaType(date),
		field.Bool("active").Default(true),
		field.Time("created_at").Default(time.Now).Immutable(),
		field.Time("updated_at").Default(time.Now).UpdateDefault(time.Now),
	}
}

func (XMaintenanceSchedule) Indexes() []ent.Index {
	return []ent.Index{index.Fields("group_id", "active"), index.Fields("entity_id")}
}
