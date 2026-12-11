package admin

import (
	"time"

	"go.laravel.com/db"
	"go.laravel.com/web"

	"xpedisi/models"
	"xpedisi/services"
)

func Dashboard(r *web.Request) *web.Response {
	now := time.Now()
	today := now.Format("2006-01-02")
	monthStart := time.Date(now.Year(), now.Month(), 1, 0, 0, 0, 0, time.Local).Format("2006-01-02")

	finance, err := services.From(r).BuildFinanceReport(r, monthStart, today, 0)
	if err != nil {
		return web.Fail(err)
	}

	todayOrders, err := db.Table("shipments").
		Where("status", "!=", "cancelled").
		WhereRaw("substr(created_at, 1, 10) = ?", today).
		Count(r)
	if err != nil {
		return web.Fail(err)
	}

	activeShipments, err := db.Table("shipments").
		WhereIn("status", []string{"booked", "picked_up", "in_transit", "at_destination_hub", "out_for_delivery"}).
		Count(r)
	if err != nil {
		return web.Fail(err)
	}

	deliveredMonth, err := db.Table("shipments").
		Where("status", "=", "delivered").
		WhereRaw("substr(created_at, 1, 10) >= ?", monthStart).
		Count(r)
	if err != nil {
		return web.Fail(err)
	}

	type statusAgg struct {
		Status string `db:"status" json:"status"`
		Total  int64  `db:"total" json:"total"`
	}
	statusBreakdown, err := db.Select[statusAgg](r,
		`SELECT status, COUNT(*) AS total FROM shipments GROUP BY status ORDER BY total DESC`)
	if err != nil {
		return web.Fail(err)
	}

	recentShipments, err := db.Select[models.ShipmentDetail](r, `
		SELECT s.*,
			ob.code AS origin_branch_code, ob.city AS origin_city,
			db2.code AS destination_branch_code, db2.city AS destination_city,
			st.code AS service_code, st.name AS service_name
		FROM shipments s
		JOIN branches ob ON ob.id = s.origin_branch_id
		JOIN branches db2 ON db2.id = s.destination_branch_id
		JOIN service_types st ON st.id = s.service_type_id
		ORDER BY s.created_at DESC LIMIT 8`)
	if err != nil {
		return web.Fail(err)
	}

	return web.JSON(map[string]any{
		"kpi": map[string]any{
			"today_orders":        todayOrders,
			"active_shipments":    activeShipments,
			"delivered_month":     deliveredMonth,
			"month_revenue":       finance.TotalRevenue,
			"month_cash_in":       finance.TotalCashIn,
			"month_expenses":      finance.TotalExpenses,
			"month_net_profit":    finance.NetProfit,
			"profit_margin":       finance.ProfitMarginPercent,
			"total_receivables":   finance.TotalReceivables,
			"overdue_receivables": finance.OverdueReceivables,
		},
		"status_breakdown": statusBreakdown,
		"recent_shipments": recentShipments,
		"cashflow_timeline": finance.CashflowTimeline,
		"revenue_by_service": finance.RevenueByService,
	})
}
