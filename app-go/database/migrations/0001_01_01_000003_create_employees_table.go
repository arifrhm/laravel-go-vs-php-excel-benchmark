package migrations

import (
	"context"

	"go.laravel.com/schema"
)

func createEmployeesTable(ctx context.Context) error {
	return schema.Create(ctx, "employees", func(table *schema.Blueprint) {
		table.ID()
		table.String("name")
		table.String("email")
		table.String("department")
		table.Integer("salary")
		table.String("status")
		table.String("phone")
		table.String("city")
		table.String("country")
		table.Text("notes")
	})
}
