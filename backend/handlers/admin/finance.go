package admin

import (
	"bytes"
	"context"
	"encoding/csv"
	"fmt"
	"net/http"
	"strconv"
	"strings"
	"time"

	"go.laravel.com/db"
	"go.laravel.com/validation"
	"go.laravel.com/validation/rule"
	"go.laravel.com/web"

	"xpedisi/models"
	"xpedisi/services"
)

// --- Invoices ---

func ListInvoices(r *web.Request) *web.Response {
	p := parsePage(r, 15)
	where := "WHERE 1=1"
	args := []any{}
	qs := r.URL.Query()
	today := time.Now().Format("2006-01-02")
	if status := strings.TrimSpace(qs.Get("status")); status != "" {
		if status == "overdue" {
			where += " AND i.status IN ('unpaid', 'partial') AND i.due_date != '' AND i.due_date < ?"
			args = append(args, today)
		} else {
			where += " AND i.status = ?"
			args = append(args, status)
		}
	}
	if customerID := strings.TrimSpace(qs.Get("customer_id")); customerID != "" {
		where += " AND i.customer_id = ?"
		args = append(args, customerID)
	}
	if search := strings.TrimSpace(qs.Get("search")); search != "" {
		like := "%" + search + "%"
		where += " AND (i.invoice_number LIKE ? OR c.name LIKE ?)"
		args = append(args, like, like)
	}

	type cntRow struct {
		Total int64 `db:"total"`
	}
	cnt, err := db.SelectOne[cntRow](r, "SELECT COUNT(*) AS total FROM invoices i JOIN customers c ON c.id = i.customer_id "+where, args...)
	if err != nil {
		return web.Fail(err)
	}

	q := `
		SELECT i.*,
			c.name AS customer_name, c.phone AS customer_phone, c.city AS customer_city,
			(SELECT COUNT(*) FROM shipments s WHERE s.invoice_id = i.id) AS shipment_count
		FROM invoices i
		JOIN customers c ON c.id = i.customer_id
		` + where + ` ORDER BY i.created_at DESC, i.id DESC LIMIT ? OFFSET ?`

	queryArgs := append(append([]any{}, args...), p.PerPage, p.Offset)
	items, err := db.Select[models.InvoiceDetail](r, q, queryArgs...)
	if err != nil {
		return web.Fail(err)
	}
	return web.JSON(map[string]any{
		"invoices": items,
		"meta":     buildMeta(p, cnt.Total),
	})
}

func GetInvoice(r *web.Request) *web.Response {
	id, err := r.PathInt("id")
	if err != nil {
		return web.Abort(http.StatusBadRequest)
	}
	invoice, err := db.SelectOne[models.InvoiceDetail](r, `
		SELECT i.*, c.name AS customer_name, c.phone AS customer_phone, c.city AS customer_city,
			(SELECT COUNT(*) FROM shipments s WHERE s.invoice_id = i.id) AS shipment_count
		FROM invoices i
		JOIN customers c ON c.id = i.customer_id
		WHERE i.id = ?`, id)
	if err != nil {
		if db.IsNotFound(err) {
			return web.Abort(http.StatusNotFound)
		}
		return web.Fail(err)
	}
	shipments, err := db.Select[models.ShipmentDetail](r, `
		SELECT s.*,
			ob.code AS origin_branch_code, db2.code AS destination_branch_code,
			st.code AS service_code, st.name AS service_name
		FROM shipments s
		JOIN branches ob ON ob.id = s.origin_branch_id
		JOIN branches db2 ON db2.id = s.destination_branch_id
		JOIN service_types st ON st.id = s.service_type_id
		WHERE s.invoice_id = ?
		ORDER BY s.created_at ASC`, id)
	if err != nil {
		return web.Fail(err)
	}
	payments, err := db.Table("payments").Where("invoice_id", "=", id).OrderByDesc("payment_date").Get[models.Payment](r)
	if err != nil {
		return web.Fail(err)
	}
	return web.JSON(map[string]any{
		"invoice":   invoice,
		"shipments": shipments,
		"payments":  payments,
	})
}

type CreateInvoiceForm struct {
	CustomerID     int64   `json:"customer_id"`
	ShipmentIDs    []int64 `json:"shipment_ids"`
	IssueDate      string  `json:"issue_date"`
	DueDate        string  `json:"due_date"`
	TaxAmount      int64   `json:"tax_amount"`
	DiscountAmount int64   `json:"discount_amount"`
	Notes          string  `json:"notes"`
}

func (f *CreateInvoiceForm) Rules() validation.Rules {
	return validation.For(f,
		rule.Field(&f.CustomerID, rule.Required, rule.Min(1)),
		rule.Field(&f.ShipmentIDs, rule.Required, rule.Min(1)),
	)
}

func CreateInvoice(r *web.Request) *web.Response {
	form, err := r.Validate[CreateInvoiceForm]()
	if err != nil {
		return web.Fail(err)
	}

	customer, err := db.Table("customers").Find[models.Customer](r, form.CustomerID)
	if err != nil {
		return web.Invalid("customer_id", "Pelanggan tidak ditemukan.")
	}

	settings, _ := db.Table("company_settings").First[models.CompanySetting](r)
	invPrefix := "INV"
	if settings.InvoicePrefix != "" {
		invPrefix = settings.InvoicePrefix
	}

	now := time.Now()
	issueDate := form.IssueDate
	if issueDate == "" {
		issueDate = now.Format("2006-01-02")
	}
	dueDate := form.DueDate
	if dueDate == "" {
		terms := customer.PaymentTermsDays
		if terms <= 0 {
			terms = 14
		}
		dueDate = now.AddDate(0, 0, terms).Format("2006-01-02")
	}

	user := models.CurrentUser(r)
	var userID *int64
	if user != nil {
		userID = &user.ID
	}

	var invoiceID int64
	err = db.Transaction(r, func(tx context.Context) error {
		ships, err := db.Table("shipments").
			WhereIn("id", form.ShipmentIDs).
			Where("customer_id", "=", form.CustomerID).
			WhereNull("invoice_id").
			Where("status", "!=", "cancelled").
			Where("payment_status", "!=", "paid").
			Get[models.Shipment](tx)
		if err != nil {
			return err
		}
		if len(ships) == 0 {
			return &web.InputError{Fields: validation.Errors{{Field: "shipment_ids", Messages: []string{"Tidak ada order valid milik pelanggan ini yang belum ditagih."}}}}
		}

		var subtotal int64
		for _, s := range ships {
			subtotal += s.TotalCost
		}
		totalAmount := subtotal + form.TaxAmount - form.DiscountAmount
		if totalAmount < 0 {
			totalAmount = 0
		}

		invNumber, err := services.GenerateDocNumber(tx, "invoices", "invoice_number", invPrefix, now)
		if err != nil {
			return err
		}

		id, err := db.Table("invoices").InsertGetID(tx, db.Values{
			"invoice_number":  invNumber,
			"customer_id":     form.CustomerID,
			"issue_date":      issueDate,
			"due_date":        dueDate,
			"subtotal":        subtotal,
			"tax_amount":      form.TaxAmount,
			"discount_amount": form.DiscountAmount,
			"total_amount":    totalAmount,
			"paid_amount":     0,
			"status":          "unpaid",
			"notes":           form.Notes,
			"created_by":      userID,
			"created_at":      now,
			"updated_at":      now,
		})
		if err != nil {
			return err
		}
		invoiceID = id

		ids := make([]int64, 0, len(ships))
		for _, s := range ships {
			ids = append(ids, s.ID)
		}
		_, err = db.Table("shipments").WhereIn("id", ids).Update(tx, db.Values{
			"invoice_id": invoiceID,
			"updated_at": now,
		})
		return err
	})
	if err != nil {
		return web.Fail(err)
	}

	invoice, err := db.Table("invoices").Find[models.Invoice](r, invoiceID)
	if err != nil {
		return web.Fail(err)
	}
	return web.Created(map[string]any{"invoice": invoice})
}

type InvoicePaymentForm struct {
	Amount      int64  `json:"amount"`
	Method      string `json:"method"`
	ReferenceNo string `json:"reference_no"`
	PaymentDate string `json:"payment_date"`
	Notes       string `json:"notes"`
}

func (f *InvoicePaymentForm) Rules() validation.Rules {
	return validation.For(f,
		rule.Field(&f.Amount, rule.Required, rule.Min(1)),
		rule.Field(&f.Method, rule.Required, rule.In("cash", "transfer", "qris", "giro")),
	)
}

func RecordInvoicePayment(r *web.Request) *web.Response {
	id, err := r.PathInt("id")
	if err != nil {
		return web.Abort(http.StatusBadRequest)
	}
	form, err := r.Validate[InvoicePaymentForm]()
	if err != nil {
		return web.Fail(err)
	}

	inv, err := db.Table("invoices").Find[models.Invoice](r, id)
	if err != nil {
		if db.IsNotFound(err) {
			return web.Abort(http.StatusNotFound)
		}
		return web.Fail(err)
	}
	if inv.Status == "void" {
		return web.Invalid("invoice", "Invoice yang dibatalkan tidak bisa menerima pembayaran.")
	}
	remaining := inv.TotalAmount - inv.PaidAmount
	if form.Amount > remaining {
		return web.Invalid("amount", "Nominal melebihi sisa tagihan invoice.")
	}

	user := models.CurrentUser(r)
	var userID *int64
	if user != nil {
		userID = &user.ID
	}
	now := time.Now()
	payDate := form.PaymentDate
	if payDate == "" {
		payDate = now.Format("2006-01-02")
	}

	err = db.Transaction(r, func(tx context.Context) error {
		payNo, err := services.GenerateDocNumber(tx, "payments", "payment_number", "PAY", now)
		if err != nil {
			return err
		}
		if err := db.Table("payments").Insert(tx, db.Values{
			"payment_number": payNo,
			"invoice_id":     inv.ID,
			"customer_id":    inv.CustomerID,
			"amount":         form.Amount,
			"method":         form.Method,
			"reference_no":   form.ReferenceNo,
			"payment_date":   payDate,
			"notes":          form.Notes,
			"recorded_by":    userID,
			"created_at":     now,
			"updated_at":     now,
		}); err != nil {
			return err
		}

		newPaid := inv.PaidAmount + form.Amount
		newStatus := "partial"
		if newPaid >= inv.TotalAmount {
			newStatus = "paid"
		}
		if _, err := db.Table("invoices").Where("id", "=", inv.ID).Update(tx, db.Values{
			"paid_amount": newPaid,
			"status":      newStatus,
			"updated_at":  now,
		}); err != nil {
			return err
		}

		// Sync linked shipments payment status when invoice is settled
		if newStatus == "paid" {
			if _, err := db.Exec(tx,
				`UPDATE shipments SET payment_status = 'paid', paid_amount = total_cost, paid_at = ?, updated_at = ? WHERE invoice_id = ?`,
				now, now, inv.ID); err != nil {
				return err
			}
		} else {
			if _, err := db.Exec(tx,
				`UPDATE shipments SET payment_status = 'partial', updated_at = ? WHERE invoice_id = ? AND payment_status = 'unpaid'`,
				now, inv.ID); err != nil {
				return err
			}
		}
		return nil
	})
	if err != nil {
		return web.Fail(err)
	}

	updated, err := db.Table("invoices").Find[models.Invoice](r, id)
	if err != nil {
		return web.Fail(err)
	}
	return web.JSON(map[string]any{"invoice": updated})
}

func VoidInvoice(r *web.Request) *web.Response {
	id, err := r.PathInt("id")
	if err != nil {
		return web.Abort(http.StatusBadRequest)
	}
	inv, err := db.Table("invoices").Find[models.Invoice](r, id)
	if err != nil {
		if db.IsNotFound(err) {
			return web.Abort(http.StatusNotFound)
		}
		return web.Fail(err)
	}
	if inv.Status == "void" {
		return web.Invalid("invoice", "Invoice sudah di-void.")
	}
	if inv.PaidAmount > 0 {
		return web.Invalid("invoice", "Invoice yang sudah ada pembayaran tidak dapat di-void.")
	}
	now := time.Now()
	err = db.Transaction(r, func(tx context.Context) error {
		if _, err := db.Table("shipments").Where("invoice_id", "=", id).Update(tx, db.Values{
			"invoice_id": nil,
			"updated_at": now,
		}); err != nil {
			return err
		}
		_, err := db.Table("invoices").Where("id", "=", id).Update(tx, db.Values{
			"status":     "void",
			"updated_at": now,
		})
		return err
	})
	if err != nil {
		return web.Fail(err)
	}
	return web.NoContent()
}

// --- Expenses ---

func ListExpenses(r *web.Request) *web.Response {
	p := parsePage(r, 15)
	where := "WHERE 1=1"
	args := []any{}
	qs := r.URL.Query()
	if cat := strings.TrimSpace(qs.Get("category")); cat != "" {
		where += " AND e.category = ?"
		args = append(args, cat)
	}
	if branchID := strings.TrimSpace(qs.Get("branch_id")); branchID != "" {
		where += " AND e.branch_id = ?"
		args = append(args, branchID)
	}
	if search := strings.TrimSpace(qs.Get("search")); search != "" {
		like := "%" + search + "%"
		where += " AND (e.expense_number LIKE ? OR e.description LIKE ? OR e.reference_no LIKE ?)"
		args = append(args, like, like, like)
	}
	if from := strings.TrimSpace(qs.Get("from_date")); from != "" {
		where += " AND e.expense_date >= ?"
		args = append(args, from)
	}
	if to := strings.TrimSpace(qs.Get("to_date")); to != "" {
		where += " AND e.expense_date <= ?"
		args = append(args, to)
	}

	type aggRow struct {
		Total       int64 `db:"total"`
		TotalAmount int64 `db:"total_amount"`
	}
	agg, err := db.SelectOne[aggRow](r, "SELECT COUNT(*) AS total, COALESCE(SUM(e.amount), 0) AS total_amount FROM expenses e "+where, args...)
	if err != nil {
		return web.Fail(err)
	}

	q := `
		SELECT e.*, COALESCE(b.name, 'Kantor Pusat') AS branch_name
		FROM expenses e
		LEFT JOIN branches b ON b.id = e.branch_id
		` + where + ` ORDER BY e.expense_date DESC, e.id DESC LIMIT ? OFFSET ?`

	queryArgs := append(append([]any{}, args...), p.PerPage, p.Offset)
	items, err := db.Select[models.ExpenseDetail](r, q, queryArgs...)
	if err != nil {
		return web.Fail(err)
	}
	return web.JSON(map[string]any{
		"expenses":     items,
		"categories":   services.ExpenseCategoryLabels,
		"total_amount": agg.TotalAmount,
		"meta":         buildMeta(p, agg.Total),
	})
}

type ExpenseForm struct {
	BranchID      *int64 `json:"branch_id"`
	Category      string `json:"category"`
	Description   string `json:"description"`
	Amount        int64  `json:"amount"`
	ExpenseDate   string `json:"expense_date"`
	PaymentMethod string `json:"payment_method"`
	ReferenceNo   string `json:"reference_no"`
}

func (f *ExpenseForm) Rules() validation.Rules {
	return validation.For(f,
		rule.Field(&f.Category, rule.Required),
		rule.Field(&f.Description, rule.Required, rule.Max(255)),
		rule.Field(&f.Amount, rule.Required, rule.Min(1)),
		rule.Field(&f.ExpenseDate, rule.Required),
		rule.Field(&f.PaymentMethod, rule.Required, rule.In("cash", "transfer")),
	)
}

func CreateExpense(r *web.Request) *web.Response {
	form, err := r.Validate[ExpenseForm]()
	if err != nil {
		return web.Fail(err)
	}
	if form.BranchID != nil && *form.BranchID <= 0 {
		form.BranchID = nil
	}
	user := models.CurrentUser(r)
	var userID *int64
	if user != nil {
		userID = &user.ID
	}
	now := time.Now()
	expNo, err := services.GenerateDocNumber(r, "expenses", "expense_number", "EXP", now)
	if err != nil {
		return web.Fail(err)
	}
	id, err := db.Table("expenses").InsertGetID(r, db.Values{
		"expense_number": expNo,
		"branch_id":      form.BranchID,
		"category":       form.Category,
		"description":    form.Description,
		"amount":         form.Amount,
		"expense_date":   form.ExpenseDate,
		"payment_method": form.PaymentMethod,
		"reference_no":   form.ReferenceNo,
		"recorded_by":    userID,
		"created_at":     now,
		"updated_at":     now,
	})
	if err != nil {
		return web.Fail(err)
	}
	item, err := db.Table("expenses").Find[models.Expense](r, id)
	if err != nil {
		return web.Fail(err)
	}
	return web.Created(map[string]any{"expense": item})
}

func UpdateExpense(r *web.Request) *web.Response {
	id, err := r.PathInt("id")
	if err != nil {
		return web.Abort(http.StatusBadRequest)
	}
	form, err := r.Validate[ExpenseForm]()
	if err != nil {
		return web.Fail(err)
	}
	if form.BranchID != nil && *form.BranchID <= 0 {
		form.BranchID = nil
	}
	if _, err := db.Table("expenses").Where("id", "=", id).Update(r, db.Values{
		"branch_id":      form.BranchID,
		"category":       form.Category,
		"description":    form.Description,
		"amount":         form.Amount,
		"expense_date":   form.ExpenseDate,
		"payment_method": form.PaymentMethod,
		"reference_no":   form.ReferenceNo,
		"updated_at":     time.Now(),
	}); err != nil {
		return web.Fail(err)
	}
	item, err := db.Table("expenses").Find[models.Expense](r, id)
	if err != nil {
		return web.Fail(err)
	}
	return web.JSON(map[string]any{"expense": item})
}

func DeleteExpense(r *web.Request) *web.Response {
	id, err := r.PathInt("id")
	if err != nil {
		return web.Abort(http.StatusBadRequest)
	}
	if _, err := db.Table("expenses").Where("id", "=", id).Delete(r); err != nil {
		return web.Fail(err)
	}
	return web.NoContent()
}

// --- Payments Ledger & Finance Report ---

func ListPayments(r *web.Request) *web.Response {
	p := parsePage(r, 15)
	where := "WHERE 1=1"
	args := []any{}
	qs := r.URL.Query()
	if method := strings.TrimSpace(qs.Get("method")); method != "" {
		where += " AND p.method = ?"
		args = append(args, method)
	}
	if from := strings.TrimSpace(qs.Get("from_date")); from != "" {
		where += " AND p.payment_date >= ?"
		args = append(args, from)
	}
	if to := strings.TrimSpace(qs.Get("to_date")); to != "" {
		where += " AND p.payment_date <= ?"
		args = append(args, to)
	}

	type cntRow struct {
		Total int64 `db:"total"`
	}
	cnt, err := db.SelectOne[cntRow](r, "SELECT COUNT(*) AS total FROM payments p "+where, args...)
	if err != nil {
		return web.Fail(err)
	}

	queryArgs := append(append([]any{}, args...), p.PerPage, p.Offset)
	items, err := db.Select[models.PaymentDetail](r, `
		SELECT p.*,
			COALESCE(s.tracking_number, '') AS tracking_number,
			COALESCE(i.invoice_number, '') AS invoice_number,
			COALESCE(c.name, '') AS customer_name
		FROM payments p
		LEFT JOIN shipments s ON s.id = p.shipment_id
		LEFT JOIN invoices i ON i.id = p.invoice_id
		LEFT JOIN customers c ON c.id = p.customer_id
		`+where+`
		ORDER BY p.payment_date DESC, p.id DESC LIMIT ? OFFSET ?`, queryArgs...)
	if err != nil {
		return web.Fail(err)
	}
	return web.JSON(map[string]any{
		"payments": items,
		"meta":     buildMeta(p, cnt.Total),
	})
}

func GetFinanceReport(r *web.Request) *web.Response {
	qs := r.URL.Query()
	fromDate := strings.TrimSpace(qs.Get("from_date"))
	toDate := strings.TrimSpace(qs.Get("to_date"))
	var branchID int64
	if b := strings.TrimSpace(qs.Get("branch_id")); b != "" {
		branchID, _ = strconv.ParseInt(b, 10, 64)
	}

	report, err := services.From(r).BuildFinanceReport(r, fromDate, toDate, branchID)
	if err != nil {
		return web.Fail(err)
	}
	return web.JSON(map[string]any{"report": report})
}

func ExportFinanceCSV(r *web.Request) *web.Response {
	qs := r.URL.Query()
	fromDate := strings.TrimSpace(qs.Get("from_date"))
	toDate := strings.TrimSpace(qs.Get("to_date"))
	var branchID int64
	if b := strings.TrimSpace(qs.Get("branch_id")); b != "" {
		branchID, _ = strconv.ParseInt(b, 10, 64)
	}

	report, err := services.From(r).BuildFinanceReport(r, fromDate, toDate, branchID)
	if err != nil {
		return web.Fail(err)
	}

	var buf bytes.Buffer
	// UTF-8 BOM for clean Excel opening in Indonesia
	buf.Write([]byte{0xEF, 0xBB, 0xBF})
	w := csv.NewWriter(&buf)

	_ = w.Write([]string{"LAPORAN KEUANGAN EKSPEDISI", report.FromDate + " s/d " + report.ToDate})
	_ = w.Write([]string{})
	_ = w.Write([]string{"RINGKASAN LABA RUGI & ARUS KAS", "Nilai (IDR)"})
	_ = w.Write([]string{"Total Pendapatan (Omzet Order)", strconv.FormatInt(report.TotalRevenue, 10)})
	_ = w.Write([]string{"Total Kas Masuk (Pembayaran Diterima)", strconv.FormatInt(report.TotalCashIn, 10)})
	_ = w.Write([]string{"Total Biaya Operasional", strconv.FormatInt(report.TotalExpenses, 10)})
	_ = w.Write([]string{"Laba / Rugi Bersih", strconv.FormatInt(report.NetProfit, 10)})
	_ = w.Write([]string{"Net Cash Flow", strconv.FormatInt(report.NetCashFlow, 10)})
	_ = w.Write([]string{"Total Piutang Berjalan", strconv.FormatInt(report.TotalReceivables, 10)})
	_ = w.Write([]string{"Piutang Jatuh Tempo", strconv.FormatInt(report.OverdueReceivables, 10)})

	_ = w.Write([]string{})
	_ = w.Write([]string{"PENDAPATAN PER LAYANAN", "Jumlah Order", "Total (IDR)"})
	for _, item := range report.RevenueByService {
		_ = w.Write([]string{item.Label, strconv.FormatInt(item.Count, 10), strconv.FormatInt(item.Total, 10)})
	}

	_ = w.Write([]string{})
	_ = w.Write([]string{"BIAYA OPERASIONAL PER KATEGORI", "Jumlah Transaksi", "Total (IDR)"})
	for _, item := range report.ExpensesByCategory {
		_ = w.Write([]string{item.Label, strconv.FormatInt(item.Count, 10), strconv.FormatInt(item.Total, 10)})
	}

	_ = w.Write([]string{})
	_ = w.Write([]string{"DAFTAR PIUTANG BELUM LUNAS", "Tipe", "Pelanggan", "Jatuh Tempo", "Sisa Tagihan (IDR)"})
	for _, item := range report.Receivables {
		_ = w.Write([]string{item.DocumentNumber, item.Type, item.PartyName, item.DueDate, strconv.FormatInt(item.RemainingAmount, 10)})
	}

	w.Flush()
	filename := fmt.Sprintf("laporan-keuangan-%s-%s.csv", report.FromDate, report.ToDate)
	return web.Attachment(filename, bytes.NewReader(buf.Bytes())).WithHeader("Content-Type", "text/csv; charset=utf-8")
}
