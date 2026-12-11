package migrations

import (
	"context"

	"go.laravel.com/schema"
)

func createBranchesAndServicesTables(ctx context.Context) error {
	if err := schema.Create(ctx, "company_settings", func(table *schema.Blueprint) {
		table.ID()
		table.String("company_name")
		table.String("tagline")
		table.Text("description")
		table.Text("address")
		table.String("city")
		table.String("phone")
		table.String("whatsapp")
		table.String("email")
		table.String("website")
		table.String("npwp").Default("")
		table.String("bank_name").Default("")
		table.String("bank_account_number").Default("")
		table.String("bank_account_holder").Default("")
		table.Integer("volumetric_divisor").Default(6000)
		table.String("resi_prefix").Default("XPD")
		table.String("invoice_prefix").Default("INV")
		table.Timestamps()
	}); err != nil {
		return err
	}

	if err := schema.Create(ctx, "branches", func(table *schema.Blueprint) {
		table.ID()
		table.String("code").Unique()
		table.String("name")
		table.String("city")
		table.String("province")
		table.Text("address")
		table.String("phone")
		table.Boolean("is_hub").Default(false)
		table.Boolean("is_active").Default(true)
		table.Timestamps()
	}); err != nil {
		return err
	}

	if err := schema.Create(ctx, "service_types", func(table *schema.Blueprint) {
		table.ID()
		table.String("code").Unique()
		table.String("name")
		table.Text("description")
		table.Integer("sla_days_min").Default(1)
		table.Integer("sla_days_max").Default(3)
		table.Integer("volumetric_divisor").Default(6000)
		table.Boolean("is_active").Default(true)
		table.Timestamps()
	}); err != nil {
		return err
	}

	return schema.Create(ctx, "tariffs", func(table *schema.Blueprint) {
		table.ID()
		table.ForeignID("origin_branch_id").Constrained().References("branches").CascadeOnDelete()
		table.ForeignID("destination_branch_id").Constrained().References("branches").CascadeOnDelete()
		table.ForeignID("service_type_id").Constrained().References("service_types").CascadeOnDelete()
		table.BigInteger("base_price").Default(0)
		table.BigInteger("price_per_kg").Default(0)
		table.Double("min_weight_kg").Default(1)
		table.String("estimated_days")
		table.Boolean("is_active").Default(true)
		table.Timestamps()

		table.Unique("origin_branch_id", "destination_branch_id", "service_type_id")
	})
}
