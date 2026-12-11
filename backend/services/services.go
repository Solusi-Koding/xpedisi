package services

import (
	"context"
	"fmt"
	"math"
	"strings"
	"time"

	laravel "go.laravel.com"
	"go.laravel.com/config"
	"go.laravel.com/db"

	"xpedisi/models"
)

type Services struct{}

func New(env *config.Env, app *laravel.App) Services {
	return Services{}
}

func From(ctx context.Context) *Services {
	return laravel.ServicesOf[*Services](ctx)
}

type TariffQuote struct {
	TariffID           int64   `json:"tariff_id"`
	ServiceTypeID      int64   `json:"service_type_id"`
	ServiceCode        string  `json:"service_code"`
	ServiceName        string  `json:"service_name"`
	ServiceDescription string  `json:"service_description"`
	EstimatedDays      string  `json:"estimated_days"`
	OriginBranch       string  `json:"origin_branch"`
	DestinationBranch  string  `json:"destination_branch"`
	ActualWeightKg     float64 `json:"actual_weight_kg"`
	VolumetricWeightKg float64 `json:"volumetric_weight_kg"`
	ChargeableWeightKg float64 `json:"chargeable_weight_kg"`
	VolumetricDivisor  int     `json:"volumetric_divisor"`
	MinWeightKg        float64 `json:"min_weight_kg"`
	BasePrice          int64   `json:"base_price"`
	PricePerKg         int64   `json:"price_per_kg"`
	TotalShippingCost  int64   `json:"total_shipping_cost"`
}

// ComputeWeights calculates volumetric weight and chargeable weight rounded up to nearest integer kg (respecting minWeight).
func ComputeWeights(actualKg, lengthCm, widthCm, heightCm, minWeightKg float64, divisor int) (volumetricKg, chargeableKg float64) {
	if divisor <= 0 {
		divisor = 6000
	}
	if actualKg < 0 {
		actualKg = 0
	}
	if lengthCm > 0 && widthCm > 0 && heightCm > 0 {
		volumetricKg = math.Round(((lengthCm*widthCm*heightCm)/float64(divisor))*100) / 100
	}
	rawMax := math.Max(actualKg, volumetricKg)
	if minWeightKg < 1 {
		minWeightKg = 1
	}
	if rawMax < minWeightKg {
		rawMax = minWeightKg
	}
	chargeableKg = math.Ceil(rawMax)
	return volumetricKg, chargeableKg
}

// ComputeTariffPrice computes shipping price where base_price covers up to min_weight_kg and price_per_kg applies to extra kg (or all kg when base_price == 0).
func ComputeTariffPrice(t models.Tariff, chargeableKg float64) int64 {
	minW := t.MinWeightKg
	if minW < 1 {
		minW = 1
	}
	if chargeableKg < minW {
		chargeableKg = minW
	}
	if t.BasePrice <= 0 {
		return int64(math.Round(chargeableKg)) * t.PricePerKg
	}
	extraKg := chargeableKg - minW
	if extraKg < 0 {
		extraKg = 0
	}
	return t.BasePrice + int64(math.Round(extraKg))*t.PricePerKg
}

func (Services) QuoteTariffs(ctx context.Context, originID, destID int64, serviceTypeID *int64, actualKg, lengthCm, widthCm, heightCm float64) ([]TariffQuote, error) {
	query := `
		SELECT t.*,
			ob.code AS origin_branch_code, ob.name AS origin_branch_name, ob.city AS origin_city,
			db2.code AS destination_branch_code, db2.name AS destination_branch_name, db2.city AS destination_city,
			st.code AS service_code, st.name AS service_name, st.description AS service_description,
			st.volumetric_divisor AS service_volumetric_divisor
		FROM tariffs t
		JOIN branches ob ON ob.id = t.origin_branch_id
		JOIN branches db2 ON db2.id = t.destination_branch_id
		JOIN service_types st ON st.id = t.service_type_id
		WHERE t.origin_branch_id = ? AND t.destination_branch_id = ? AND t.is_active = 1 AND st.is_active = 1`
	args := []any{originID, destID}
	if serviceTypeID != nil && *serviceTypeID > 0 {
		query += " AND t.service_type_id = ?"
		args = append(args, *serviceTypeID)
	}
	query += " ORDER BY st.sla_days_min ASC, t.base_price ASC"

	type tariffRow struct {
		models.TariffDetail
		ServiceDescription string `db:"service_description"`
		ServiceDivisor     int    `db:"service_volumetric_divisor"`
	}

	rows, err := db.Select[tariffRow](ctx, query, args...)
	if err != nil {
		return nil, err
	}

	quotes := make([]TariffQuote, 0, len(rows))
	for _, row := range rows {
		divisor := row.ServiceDivisor
		if divisor <= 0 {
			divisor = 6000
		}
		volKg, chgKg := ComputeWeights(actualKg, lengthCm, widthCm, heightCm, row.MinWeightKg, divisor)
		total := ComputeTariffPrice(row.Tariff, chgKg)
		quotes = append(quotes, TariffQuote{
			TariffID:           row.ID,
			ServiceTypeID:      row.ServiceTypeID,
			ServiceCode:        row.ServiceCode,
			ServiceName:        row.ServiceName,
			ServiceDescription: row.ServiceDescription,
			EstimatedDays:      row.EstimatedDays,
			OriginBranch:       fmt.Sprintf("%s (%s)", row.OriginCity, row.OriginBranchCode),
			DestinationBranch:  fmt.Sprintf("%s (%s)", row.DestinationCity, row.DestinationBranchCode),
			ActualWeightKg:     actualKg,
			VolumetricWeightKg: volKg,
			ChargeableWeightKg: chgKg,
			VolumetricDivisor:  divisor,
			MinWeightKg:        row.MinWeightKg,
			BasePrice:          row.BasePrice,
			PricePerKg:         row.PricePerKg,
			TotalShippingCost:  total,
		})
	}
	return quotes, nil
}

func nextSequence(ctx context.Context, table, column, prefix string) (int, error) {
	type maxRow struct {
		MaxCode *string `db:"max_code"`
	}
	row, err := db.SelectOne[maxRow](ctx,
		fmt.Sprintf("SELECT MAX(%s) AS max_code FROM %s WHERE %s LIKE ?", column, table, column),
		prefix+"%",
	)
	if err != nil {
		return 0, err
	}
	if row.MaxCode == nil || *row.MaxCode == "" {
		return 1, nil
	}
	suffix := strings.TrimPrefix(*row.MaxCode, prefix)
	var n int
	if _, err := fmt.Sscanf(suffix, "%d", &n); err != nil || n < 1 {
		count, err := db.Table(table).Where(column, "like", prefix+"%").Count(ctx)
		if err != nil {
			return 0, err
		}
		return count + 1, nil
	}
	return n + 1, nil
}

func GenerateTrackingNumber(ctx context.Context, prefix string, now time.Time) (string, error) {
	if strings.TrimSpace(prefix) == "" {
		prefix = "XPD"
	}
	dayPrefix := fmt.Sprintf("%s-%s-", strings.ToUpper(strings.TrimSpace(prefix)), now.Format("20060102"))
	seq, err := nextSequence(ctx, "shipments", "tracking_number", dayPrefix)
	if err != nil {
		return "", err
	}
	return fmt.Sprintf("%s%04d", dayPrefix, seq), nil
}

func GenerateDocNumber(ctx context.Context, table, column, prefix string, now time.Time) (string, error) {
	monthPrefix := fmt.Sprintf("%s-%s-", strings.ToUpper(strings.TrimSpace(prefix)), now.Format("200601"))
	seq, err := nextSequence(ctx, table, column, monthPrefix)
	if err != nil {
		return "", err
	}
	return fmt.Sprintf("%s%04d", monthPrefix, seq), nil
}

type CategoryTotal struct {
	Key   string `db:"key" json:"key"`
	Label string `db:"label" json:"label"`
	Count int64  `db:"count" json:"count"`
	Total int64  `db:"total" json:"total"`
}

type CashflowPoint struct {
	Date    string `db:"date" json:"date"`
	CashIn  int64  `db:"cash_in" json:"cash_in"`
	CashOut int64  `db:"cash_out" json:"cash_out"`
	Net     int64  `db:"net" json:"net"`
}

type ReceivableItem struct {
	Type            string `json:"type"`
	ID              int64  `json:"id"`
	DocumentNumber  string `json:"document_number"`
	PartyName       string `json:"party_name"`
	IssueDate       string `json:"issue_date"`
	DueDate         string `json:"due_date"`
	TotalAmount     int64  `json:"total_amount"`
	PaidAmount      int64  `json:"paid_amount"`
	RemainingAmount int64  `json:"remaining_amount"`
	Status          string `json:"status"`
	IsOverdue       bool   `json:"is_overdue"`
}

type FinanceReport struct {
	FromDate            string           `json:"from_date"`
	ToDate              string           `json:"to_date"`
	BranchID            int64            `json:"branch_id"`
	TotalRevenue        int64            `json:"total_revenue"`
	TotalOrders         int64            `json:"total_orders"`
	TotalWeightKg       float64          `json:"total_weight_kg"`
	TotalCashIn         int64            `json:"total_cash_in"`
	TotalExpenses       int64            `json:"total_expenses"`
	NetProfit           int64            `json:"net_profit"`
	ProfitMarginPercent float64          `json:"profit_margin_percent"`
	NetCashFlow         int64            `json:"net_cash_flow"`
	TotalReceivables    int64            `json:"total_receivables"`
	OverdueReceivables  int64            `json:"overdue_receivables"`
	RevenueByService    []CategoryTotal  `json:"revenue_by_service"`
	RevenueByBranch     []CategoryTotal  `json:"revenue_by_branch"`
	CashInByMethod      []CategoryTotal  `json:"cash_in_by_method"`
	ExpensesByCategory  []CategoryTotal  `json:"expenses_by_category"`
	CashflowTimeline    []CashflowPoint  `json:"cashflow_timeline"`
	Receivables         []ReceivableItem `json:"receivables"`
}

var ExpenseCategoryLabels = map[string]string{
	"fuel":                "BBM / Solar Armada",
	"toll_parking":        "Tol & Parkir",
	"courier_commission":  "Komisi & Insentif Kurir",
	"vehicle_maintenance": "Perawatan & Servis Armada",
	"warehouse_rent":      "Sewa Gudang & Agen",
	"salary":              "Gaji & Tunjangan",
	"utilities":           "Listrik, Air & Internet",
	"packaging":           "Perlengkapan Packing & Lakban",
	"other":               "Biaya Operasional Lainnya",
}

func (Services) BuildFinanceReport(ctx context.Context, fromDate, toDate string, branchID int64) (*FinanceReport, error) {
	if fromDate == "" {
		now := time.Now()
		fromDate = time.Date(now.Year(), now.Month(), 1, 0, 0, 0, 0, time.Local).Format("2006-01-02")
	}
	if toDate == "" {
		toDate = time.Now().Format("2006-01-02")
	}

	report := &FinanceReport{
		FromDate:           fromDate,
		ToDate:             toDate,
		BranchID:           branchID,
		RevenueByService:   []CategoryTotal{},
		RevenueByBranch:    []CategoryTotal{},
		CashInByMethod:     []CategoryTotal{},
		ExpensesByCategory: []CategoryTotal{},
		CashflowTimeline:   []CashflowPoint{},
		Receivables:        []ReceivableItem{},
	}

	shipFilter := "s.status != 'cancelled' AND substr(s.created_at, 1, 10) >= ? AND substr(s.created_at, 1, 10) <= ?"
	shipArgs := []any{fromDate, toDate}
	if branchID > 0 {
		shipFilter += " AND s.origin_branch_id = ?"
		shipArgs = append(shipArgs, branchID)
	}

	type revSummary struct {
		TotalRevenue  int64   `db:"total_revenue"`
		TotalOrders   int64   `db:"total_orders"`
		TotalWeightKg float64 `db:"total_weight_kg"`
	}
	rev, err := db.SelectOne[revSummary](ctx,
		`SELECT COALESCE(SUM(s.total_cost), 0) AS total_revenue,
		        COUNT(*) AS total_orders,
		        COALESCE(SUM(s.chargeable_weight_kg), 0) AS total_weight_kg
		 FROM shipments s WHERE `+shipFilter, shipArgs...)
	if err != nil {
		return nil, err
	}
	report.TotalRevenue = rev.TotalRevenue
	report.TotalOrders = rev.TotalOrders
	report.TotalWeightKg = math.Round(rev.TotalWeightKg*100) / 100

	revBySvc, err := db.Select[CategoryTotal](ctx,
		`SELECT st.code AS key, st.name AS label, COUNT(*) AS count, COALESCE(SUM(s.total_cost), 0) AS total
		 FROM shipments s
		 JOIN service_types st ON st.id = s.service_type_id
		 WHERE `+shipFilter+`
		 GROUP BY st.id, st.code, st.name
		 ORDER BY total DESC`, shipArgs...)
	if err != nil {
		return nil, err
	}
	report.RevenueByService = revBySvc

	revByBranch, err := db.Select[CategoryTotal](ctx,
		`SELECT b.code AS key, b.name AS label, COUNT(*) AS count, COALESCE(SUM(s.total_cost), 0) AS total
		 FROM shipments s
		 JOIN branches b ON b.id = s.origin_branch_id
		 WHERE `+shipFilter+`
		 GROUP BY b.id, b.code, b.name
		 ORDER BY total DESC`, shipArgs...)
	if err != nil {
		return nil, err
	}
	report.RevenueByBranch = revByBranch

	payFilter := "p.payment_date >= ? AND p.payment_date <= ?"
	payArgs := []any{fromDate, toDate}
	if branchID > 0 {
		payFilter += " AND p.branch_id = ?"
		payArgs = append(payArgs, branchID)
	}
	payByMethod, err := db.Select[CategoryTotal](ctx,
		`SELECT p.method AS key, UPPER(p.method) AS label, COUNT(*) AS count, COALESCE(SUM(p.amount), 0) AS total
		 FROM payments p WHERE `+payFilter+`
		 GROUP BY p.method ORDER BY total DESC`, payArgs...)
	if err != nil {
		return nil, err
	}
	report.CashInByMethod = payByMethod
	for _, item := range payByMethod {
		report.TotalCashIn += item.Total
	}

	expFilter := "e.expense_date >= ? AND e.expense_date <= ?"
	expArgs := []any{fromDate, toDate}
	if branchID > 0 {
		expFilter += " AND e.branch_id = ?"
		expArgs = append(expArgs, branchID)
	}
	expByCat, err := db.Select[CategoryTotal](ctx,
		`SELECT e.category AS key, e.category AS label, COUNT(*) AS count, COALESCE(SUM(e.amount), 0) AS total
		 FROM expenses e WHERE `+expFilter+`
		 GROUP BY e.category ORDER BY total DESC`, expArgs...)
	if err != nil {
		return nil, err
	}
	for i := range expByCat {
		if label, ok := ExpenseCategoryLabels[expByCat[i].Key]; ok {
			expByCat[i].Label = label
		}
		report.TotalExpenses += expByCat[i].Total
	}
	report.ExpensesByCategory = expByCat

	report.NetProfit = report.TotalRevenue - report.TotalExpenses
	if report.TotalRevenue > 0 {
		report.ProfitMarginPercent = math.Round((float64(report.NetProfit)/float64(report.TotalRevenue))*10000) / 100
	}
	report.NetCashFlow = report.TotalCashIn - report.TotalExpenses

	// Timeline cashflow by date
	type dateAgg struct {
		Date  string `db:"dt"`
		Total int64  `db:"total"`
	}
	inDates, err := db.Select[dateAgg](ctx,
		`SELECT p.payment_date AS dt, COALESCE(SUM(p.amount), 0) AS total
		 FROM payments p WHERE `+payFilter+` GROUP BY p.payment_date ORDER BY dt ASC`, payArgs...)
	if err != nil {
		return nil, err
	}
	outDates, err := db.Select[dateAgg](ctx,
		`SELECT e.expense_date AS dt, COALESCE(SUM(e.amount), 0) AS total
		 FROM expenses e WHERE `+expFilter+` GROUP BY e.expense_date ORDER BY dt ASC`, expArgs...)
	if err != nil {
		return nil, err
	}
	timelineMap := map[string]*CashflowPoint{}
	dateOrder := make([]string, 0)
	ensureDate := func(dt string) *CashflowPoint {
		if p, ok := timelineMap[dt]; ok {
			return p
		}
		p := &CashflowPoint{Date: dt}
		timelineMap[dt] = p
		dateOrder = append(dateOrder, dt)
		return p
	}
	for _, d := range inDates {
		ensureDate(d.Date).CashIn += d.Total
	}
	for _, d := range outDates {
		ensureDate(d.Date).CashOut += d.Total
	}
	// Simple sort on dateOrder
	for i := 0; i < len(dateOrder); i++ {
		for j := i + 1; j < len(dateOrder); j++ {
			if dateOrder[j] < dateOrder[i] {
				dateOrder[i], dateOrder[j] = dateOrder[j], dateOrder[i]
			}
		}
	}
	for _, dt := range dateOrder {
		pt := timelineMap[dt]
		pt.Net = pt.CashIn - pt.CashOut
		report.CashflowTimeline = append(report.CashflowTimeline, *pt)
	}

	// Open receivables: unpaid/partial invoices + unbilled non-cancelled unpaid/partial shipments
	today := time.Now().Format("2006-01-02")
	invRows, err := db.Select[models.InvoiceDetail](ctx,
		`SELECT i.*, c.name AS customer_name, c.phone AS customer_phone, c.city AS customer_city, 0 AS shipment_count
		 FROM invoices i
		 JOIN customers c ON c.id = i.customer_id
		 WHERE i.status IN ('unpaid', 'partial', 'overdue')
		 ORDER BY i.due_date ASC`)
	if err != nil {
		return nil, err
	}
	for _, inv := range invRows {
		rem := inv.TotalAmount - inv.PaidAmount
		if rem <= 0 {
			continue
		}
		overdue := inv.DueDate != "" && inv.DueDate < today
		report.TotalReceivables += rem
		if overdue {
			report.OverdueReceivables += rem
		}
		report.Receivables = append(report.Receivables, ReceivableItem{
			Type:            "invoice",
			ID:              inv.ID,
			DocumentNumber:  inv.InvoiceNumber,
			PartyName:       inv.CustomerName,
			IssueDate:       inv.IssueDate,
			DueDate:         inv.DueDate,
			TotalAmount:     inv.TotalAmount,
			PaidAmount:      inv.PaidAmount,
			RemainingAmount: rem,
			Status:          inv.Status,
			IsOverdue:       overdue,
		})
	}

	unbilledShipSQL := `SELECT s.*, COALESCE(c.name, s.sender_name) AS customer_name
		 FROM shipments s
		 LEFT JOIN customers c ON c.id = s.customer_id
		 WHERE s.invoice_id IS NULL AND s.status != 'cancelled' AND s.payment_status IN ('unpaid', 'partial')`
	unbilledArgs := []any{}
	if branchID > 0 {
		unbilledShipSQL += " AND s.origin_branch_id = ?"
		unbilledArgs = append(unbilledArgs, branchID)
	}
	unbilledShipSQL += " ORDER BY s.created_at DESC LIMIT 100"
	unbilledShips, err := db.Select[models.ShipmentDetail](ctx, unbilledShipSQL, unbilledArgs...)
	if err != nil {
		return nil, err
	}
	for _, s := range unbilledShips {
		rem := s.TotalCost - s.PaidAmount
		if rem <= 0 {
			continue
		}
		report.TotalReceivables += rem
		report.Receivables = append(report.Receivables, ReceivableItem{
			Type:            "shipment",
			ID:              s.ID,
			DocumentNumber:  s.TrackingNumber,
			PartyName:       fmt.Sprintf("%s (%s)", s.CustomerName, strings.ToUpper(s.PaymentMethod)),
			IssueDate:       s.CreatedAt.Format("2006-01-02"),
			DueDate:         "-",
			TotalAmount:     s.TotalCost,
			PaidAmount:      s.PaidAmount,
			RemainingAmount: rem,
			Status:          s.PaymentStatus,
			IsOverdue:       false,
		})
	}

	return report, nil
}
