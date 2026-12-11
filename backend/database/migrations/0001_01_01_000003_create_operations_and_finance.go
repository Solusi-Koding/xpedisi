package migrations

import (
	"context"

	"go.laravel.com/schema"
)

func createOperationsAndFinanceTables(ctx context.Context) error {
	if err := schema.Create(ctx, "customers", func(table *schema.Blueprint) {
		table.ID()
		table.String("code").Unique()
		table.String("name")
		table.String("type").Default("retail")
		table.String("contact_person").Default("")
		table.String("phone")
		table.String("email").Default("")
		table.Text("address").Default("")
		table.String("city").Default("")
		table.String("npwp").Default("")
		table.BigInteger("credit_limit").Default(0)
		table.Integer("payment_terms_days").Default(0)
		table.Boolean("is_active").Default(true)
		table.Timestamps()
	}); err != nil {
		return err
	}

	if err := schema.Create(ctx, "invoices", func(table *schema.Blueprint) {
		table.ID()
		table.String("invoice_number").Unique()
		table.ForeignID("customer_id").Constrained().References("customers")
		table.String("issue_date")
		table.String("due_date")
		table.BigInteger("subtotal").Default(0)
		table.BigInteger("tax_amount").Default(0)
		table.BigInteger("discount_amount").Default(0)
		table.BigInteger("total_amount").Default(0)
		table.BigInteger("paid_amount").Default(0)
		table.String("status").Default("unpaid")
		table.Text("notes").Default("")
		table.BigInteger("created_by").Nullable()
		table.Timestamps()

		table.Index("customer_id", "status")
	}); err != nil {
		return err
	}

	if err := schema.Create(ctx, "shipments", func(table *schema.Blueprint) {
		table.ID()
		table.String("tracking_number").Unique()
		table.BigInteger("customer_id").Nullable()
		table.ForeignID("origin_branch_id").Constrained().References("branches")
		table.ForeignID("destination_branch_id").Constrained().References("branches")
		table.BigInteger("current_branch_id").Nullable()
		table.ForeignID("service_type_id").Constrained().References("service_types")
		table.BigInteger("invoice_id").Nullable()

		table.String("sender_name")
		table.String("sender_phone")
		table.Text("sender_address")
		table.String("receiver_name")
		table.String("receiver_phone")
		table.Text("receiver_address")

		table.String("item_description")
		table.Integer("colly_count").Default(1)
		table.Double("actual_weight_kg").Default(1)
		table.Double("length_cm").Default(0)
		table.Double("width_cm").Default(0)
		table.Double("height_cm").Default(0)
		table.Double("volumetric_weight_kg").Default(0)
		table.Double("chargeable_weight_kg").Default(1)

		table.BigInteger("shipping_cost").Default(0)
		table.BigInteger("insurance_cost").Default(0)
		table.BigInteger("packing_cost").Default(0)
		table.BigInteger("discount_amount").Default(0)
		table.BigInteger("total_cost").Default(0)

		table.String("payment_method").Default("cash")
		table.String("payment_status").Default("unpaid")
		table.BigInteger("paid_amount").Default(0)
		table.Timestamp("paid_at").Nullable()

		table.String("status").Default("booked")
		table.String("received_by").Default("")
		table.Timestamp("delivered_at").Nullable()
		table.Text("notes").Default("")
		table.BigInteger("created_by").Nullable()
		table.Timestamps()

		table.Index("status", "created_at")
		table.Index("customer_id", "invoice_id")
	}); err != nil {
		return err
	}

	if err := schema.Create(ctx, "shipment_trackings", func(table *schema.Blueprint) {
		table.ID()
		table.ForeignID("shipment_id").Constrained().References("shipments").CascadeOnDelete()
		table.BigInteger("branch_id").Nullable()
		table.String("status")
		table.String("location")
		table.Text("description")
		table.String("updated_by_name").Default("System")
		table.Timestamp("tracked_at")
		table.Timestamps()

		table.Index("shipment_id", "tracked_at")
	}); err != nil {
		return err
	}

	if err := schema.Create(ctx, "payments", func(table *schema.Blueprint) {
		table.ID()
		table.String("payment_number").Unique()
		table.BigInteger("shipment_id").Nullable()
		table.BigInteger("invoice_id").Nullable()
		table.BigInteger("customer_id").Nullable()
		table.BigInteger("branch_id").Nullable()
		table.BigInteger("amount")
		table.String("method")
		table.String("reference_no").Default("")
		table.String("payment_date")
		table.Text("notes").Default("")
		table.BigInteger("recorded_by").Nullable()
		table.Timestamps()

		table.Index("payment_date")
		table.Index("shipment_id")
		table.Index("invoice_id")
	}); err != nil {
		return err
	}

	return schema.Create(ctx, "expenses", func(table *schema.Blueprint) {
		table.ID()
		table.String("expense_number").Unique()
		table.BigInteger("branch_id").Nullable()
		table.String("category")
		table.Text("description")
		table.BigInteger("amount")
		table.String("expense_date")
		table.String("payment_method").Default("cash")
		table.String("reference_no").Default("")
		table.BigInteger("recorded_by").Nullable()
		table.Timestamps()

		table.Index("expense_date", "category")
	})
}
