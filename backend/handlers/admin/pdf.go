package admin

import (
	"fmt"
	"net/http"
	"strconv"
	"strings"

	"go.laravel.com/db"
	"go.laravel.com/web"

	"xpedisi/handlers/pdfutil"
	"xpedisi/models"
	"xpedisi/services"
)

func pdfResponse(filename string, data []byte, download bool) *web.Response {
	return pdfutil.Response(filename, data, download)
}

func ShipmentPDF(r *web.Request) *web.Response {
	id, err := r.PathInt("id")
	if err != nil {
		return web.Abort(http.StatusBadRequest)
	}
	shipment, err := fetchShipmentDetail(r, id)
	if err != nil {
		if db.IsNotFound(err) {
			return web.Abort(http.StatusNotFound)
		}
		return web.Fail(err)
	}
	company, _ := db.Table("company_settings").First[models.CompanySetting](r)
	qs := r.URL.Query()
	format := qs.Get("format")
	if format == "" {
		format = "label"
	}
	download := qs.Get("download") == "1"

	data, err := services.BuildShippingLabelsPDF(company, []models.ShipmentDetail{shipment}, r.Root(), format)
	if err != nil {
		return web.Fail(err)
	}
	filename := fmt.Sprintf("resi-%s-%s.pdf", shipment.TrackingNumber, format)
	return pdfResponse(filename, data, download)
}

func BulkShipmentLabelsPDF(r *web.Request) *web.Response {
	rawIDs := strings.TrimSpace(r.URL.Query().Get("ids"))
	if rawIDs == "" {
		return web.Invalid("ids", "Pilih minimal satu order untuk cetak label massal.")
	}
	parts := strings.Split(rawIDs, ",")
	ids := make([]int64, 0, len(parts))
	for _, p := range parts {
		if v, err := strconv.ParseInt(strings.TrimSpace(p), 10, 64); err == nil && v > 0 {
			ids = append(ids, v)
		}
	}
	if len(ids) == 0 {
		return web.Invalid("ids", "ID order tidak valid.")
	}

	shipments := make([]models.ShipmentDetail, 0, len(ids))
	for _, id := range ids {
		s, err := fetchShipmentDetail(r, id)
		if err == nil {
			shipments = append(shipments, s)
		}
	}
	if len(shipments) == 0 {
		return web.Abort(http.StatusNotFound)
	}

	company, _ := db.Table("company_settings").First[models.CompanySetting](r)
	format := r.URL.Query().Get("format")
	if format == "" {
		format = "label"
	}
	download := r.URL.Query().Get("download") == "1"

	data, err := services.BuildShippingLabelsPDF(company, shipments, r.Root(), format)
	if err != nil {
		return web.Fail(err)
	}
	return pdfResponse("batch-resi.pdf", data, download)
}

func InvoicePDF(r *web.Request) *web.Response {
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

	company, _ := db.Table("company_settings").First[models.CompanySetting](r)
	download := r.URL.Query().Get("download") == "1"

	data, err := services.BuildInvoicePDF(company, invoice, shipments)
	if err != nil {
		return web.Fail(err)
	}
	return pdfResponse(fmt.Sprintf("%s.pdf", invoice.InvoiceNumber), data, download)
}

func FinanceReportPDF(r *web.Request) *web.Response {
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

	branchLabel := "Semua Cabang"
	if branchID > 0 {
		if br, err := db.Table("branches").Find[models.Branch](r, branchID); err == nil {
			branchLabel = br.Name
		}
	}
	company, _ := db.Table("company_settings").First[models.CompanySetting](r)
	download := qs.Get("download") == "1"

	data, err := services.BuildFinanceReportPDF(company, report, branchLabel)
	if err != nil {
		return web.Fail(err)
	}
	filename := fmt.Sprintf("laporan-keuangan-%s-%s.pdf", report.FromDate, report.ToDate)
	return pdfResponse(filename, data, download)
}
