package tests

import (
	"encoding/json"
	"net/http"
	"strings"
	"testing"
	"time"

	"go.laravel.com/db"
	"go.laravel.com/laraveltest"

	"xpedisi/bootstrap"
	"xpedisi/models"
	"xpedisi/services"
)

func testClient(t *testing.T) *laraveltest.Client {
	t.Helper()
	return laraveltest.New(t, bootstrap.Options(),
		laraveltest.Env(map[string]string{
			"APP_KEY":        "base64:AAAAAAAAAAAAAAAAAAAAAAAAAAAAAAAAAAAAAAAAAAA=",
			"DATABASE_URL":   "sqlite::memory:",
			"SESSION_DRIVER": "memory",
			"CACHE_STORE":    "memory",
		}),
		laraveltest.RefreshDatabase,
		laraveltest.SeedOnce("database"),
	)
}

func TestWeightAndTariffCalculation(t *testing.T) {
	vol, chg := services.ComputeWeights(5, 60, 40, 30, 1, 6000)
	// 60*40*30 / 6000 = 12 kg volumetric > 5 kg actual
	if vol != 12 || chg != 12 {
		t.Fatalf("expected vol=12 chg=12, got vol=%v chg=%v", vol, chg)
	}

	tariff := models.Tariff{BasePrice: 15000, PricePerKg: 13000, MinWeightKg: 1}
	price := services.ComputeTariffPrice(tariff, 12)
	// 15000 + 11 * 13000 = 158000
	if price != 158000 {
		t.Fatalf("expected price 158000, got %d", price)
	}
}

func TestPublicEndpointsAndEmbeddedSPA(t *testing.T) {
	client := testClient(t)

	// Embedded SPA root & client-side route fallback
	client.Get("/").AssertOK()
	client.Get("/cek-tarif").AssertOK()
	client.Get("/tracking").AssertOK()

	// Unmatched API path returns JSON 404
	client.GetJSON("/api/does-not-exist").AssertStatus(http.StatusNotFound)

	// Public profile & master
	client.GetJSON("/api/public/profile").AssertOK()
	client.GetJSON("/api/public/master").AssertOK()

	// Check tariff JKT -> SBY
	jkt, err := db.Table("branches").Where("code", "=", "JKT").First[models.Branch](client.Context())
	if err != nil {
		t.Fatal(err)
	}
	sby, err := db.Table("branches").Where("code", "=", "SBY").First[models.Branch](client.Context())
	if err != nil {
		t.Fatal(err)
	}

	res := client.PostJSON("/api/public/tariffs/check", map[string]any{
		"origin_branch_id":      jkt.ID,
		"destination_branch_id": sby.ID,
		"weight_kg":             5,
		"length_cm":             60,
		"width_cm":              40,
		"height_cm":             30,
	})
	res.AssertOK()
	var quoteBody struct {
		Quotes []services.TariffQuote `json:"quotes"`
	}
	if err := json.Unmarshal([]byte(res.Body), &quoteBody); err != nil {
		t.Fatal(err)
	}
	if len(quoteBody.Quotes) != 3 {
		t.Fatalf("expected 3 service quotes, got %d", len(quoteBody.Quotes))
	}

	// Public tracking lookup on seeded shipment
	ship, err := db.Table("shipments").First[models.Shipment](client.Context())
	if err != nil {
		t.Fatal(err)
	}
	client.GetJSON("/api/public/tracking/" + ship.TrackingNumber).AssertOK()

	// Public tracking PDF & tariff quote PDF
	trackPDF := client.Get("/api/public/tracking/" + ship.TrackingNumber + "/pdf")
	trackPDF.AssertOK()
	if !strings.HasPrefix(trackPDF.Body, "%PDF-") {
		t.Fatalf("expected PDF header for public tracking, got %q", trackPDF.Body[:min(16, len(trackPDF.Body))])
	}
	trackPDFDownload := client.Get("/api/public/tracking/" + ship.TrackingNumber + "/pdf?download=1")
	trackPDFDownload.AssertOK()
	if !strings.HasPrefix(trackPDFDownload.Body, "%PDF-") {
		t.Fatalf("expected PDF header for public tracking download")
	}
	client.Get("/api/public/tracking/XPD-UNKNOWN-9999/pdf").AssertStatus(http.StatusNotFound)

	tariffPDF := client.Get("/api/public/tariffs/pdf?origin_branch_id=" + strconvInt(jkt.ID) + "&destination_branch_id=" + strconvInt(sby.ID) + "&weight_kg=5&length_cm=60&width_cm=40&height_cm=30")
	tariffPDF.AssertOK()
	if !strings.HasPrefix(tariffPDF.Body, "%PDF-") {
		t.Fatalf("expected PDF header for public tariff quote, got %q", tariffPDF.Body[:min(16, len(tariffPDF.Body))])
	}
}

func TestAdminOrderInvoiceExpenseAndFinanceFlow(t *testing.T) {
	client := testClient(t)

	// Unauthenticated admin request returns 401
	client.GetJSON("/api/admin/dashboard").AssertStatus(http.StatusUnauthorized)

	// Login via session API
	client.PostJSON("/api/auth/login", map[string]any{
		"email":    "admin@xpedisi.id",
		"password": "password",
	}).AssertOK()
	client.GetJSON("/api/auth/me").AssertOK()
	client.GetJSON("/api/admin/dashboard").AssertOK()

	jkt, _ := db.Table("branches").Where("code", "=", "JKT").First[models.Branch](client.Context())
	bdg, _ := db.Table("branches").Where("code", "=", "BDG").First[models.Branch](client.Context())
	reg, _ := db.Table("service_types").Where("code", "=", "REG").First[models.ServiceType](client.Context())
	cust, _ := db.Table("customers").Where("code", "=", "CUST-001").First[models.Customer](client.Context())

	// Create corporate invoice-method shipment
	createRes := client.PostJSON("/api/admin/shipments", map[string]any{
		"customer_id":           cust.ID,
		"origin_branch_id":      jkt.ID,
		"destination_branch_id": bdg.ID,
		"service_type_id":       reg.ID,
		"sender_name":           "PT Karya Tekstil Nusantara",
		"sender_phone":          "08123456789",
		"sender_address":        "Cikarang",
		"receiver_name":         "Toko Bandung",
		"receiver_phone":        "081999888777",
		"receiver_address":      "Jl. Asia Afrika, Bandung",
		"item_description":      "Sample Kain 10kg",
		"colly_count":           2,
		"actual_weight_kg":      10,
		"insurance_cost":        5000,
		"packing_cost":          5000,
		"payment_method":        "invoice",
	})
	createRes.AssertStatus(http.StatusCreated)
	var created struct {
		Shipment models.ShipmentDetail `json:"shipment"`
	}
	if err := json.Unmarshal([]byte(createRes.Body), &created); err != nil {
		t.Fatal(err)
	}
	if created.Shipment.TrackingNumber == "" || created.Shipment.TotalCost <= 0 {
		t.Fatalf("invalid created shipment: %+v", created.Shipment)
	}

	// Add tracking milestone -> delivered
	client.PostJSON("/api/admin/shipments/"+strconvInt(created.Shipment.ID)+"/tracking", map[string]any{
		"branch_id":   bdg.ID,
		"status":      "delivered",
		"location":    "Cabang Bandung",
		"description": "Diterima oleh bagian gudang",
		"received_by": "Bapak Dani",
	}).AssertOK()

	// Create invoice for the unbilled shipment
	invRes := client.PostJSON("/api/admin/invoices", map[string]any{
		"customer_id":  cust.ID,
		"shipment_ids": []int64{created.Shipment.ID},
		"issue_date":   time.Now().Format("2006-01-02"),
		"due_date":     time.Now().AddDate(0, 0, 14).Format("2006-01-02"),
	})
	invRes.AssertStatus(http.StatusCreated)
	var invCreated struct {
		Invoice models.Invoice `json:"invoice"`
	}
	if err := json.Unmarshal([]byte(invRes.Body), &invCreated); err != nil {
		t.Fatal(err)
	}

	// Pay invoice in full -> cascades payment_status = 'paid' to linked shipment
	client.PostJSON("/api/admin/invoices/"+strconvInt(invCreated.Invoice.ID)+"/payments", map[string]any{
		"amount":       invCreated.Invoice.TotalAmount,
		"method":       "transfer",
		"reference_no": "TRF-TEST-001",
		"payment_date": time.Now().Format("2006-01-02"),
	}).AssertOK()

	updatedShip, err := db.Table("shipments").Find[models.Shipment](client.Context(), created.Shipment.ID)
	if err != nil {
		t.Fatal(err)
	}
	if updatedShip.PaymentStatus != "paid" {
		t.Fatalf("expected shipment payment_status=paid after invoice settlement, got %s", updatedShip.PaymentStatus)
	}

	// Create operational expense
	client.PostJSON("/api/admin/expenses", map[string]any{
		"branch_id":      jkt.ID,
		"category":       "fuel",
		"description":    "BBM Test Armada",
		"amount":         150000,
		"expense_date":   time.Now().Format("2006-01-02"),
		"payment_method": "cash",
	}).AssertStatus(http.StatusCreated)

	// Finance report, PDF & CSV export
	client.GetJSON("/api/admin/finance/report").AssertOK()
	client.Get("/api/admin/finance/export").AssertOK()

	// Dedicated PDF assertions (magic bytes %PDF-)
	labelRes := client.Get("/api/admin/shipments/" + strconvInt(created.Shipment.ID) + "/pdf?format=label")
	labelRes.AssertOK()
	if !strings.HasPrefix(labelRes.Body, "%PDF-") {
		t.Fatalf("expected PDF header for shipping label, got %q", labelRes.Body[:min(16, len(labelRes.Body))])
	}
	a5Res := client.Get("/api/admin/shipments/" + strconvInt(created.Shipment.ID) + "/pdf?format=a5")
	a5Res.AssertOK()
	if !strings.HasPrefix(a5Res.Body, "%PDF-") {
		t.Fatalf("expected PDF header for A5 waybill")
	}
	batchRes := client.Get("/api/admin/shipments/labels-pdf?ids=" + strconvInt(created.Shipment.ID))
	batchRes.AssertOK()
	if !strings.HasPrefix(batchRes.Body, "%PDF-") {
		t.Fatalf("expected PDF header for batch labels")
	}
	invPDFRes := client.Get("/api/admin/invoices/" + strconvInt(invCreated.Invoice.ID) + "/pdf")
	invPDFRes.AssertOK()
	if !strings.HasPrefix(invPDFRes.Body, "%PDF-") {
		t.Fatalf("expected PDF header for invoice")
	}
	finPDFRes := client.Get("/api/admin/finance/pdf")
	finPDFRes.AssertOK()
	if !strings.HasPrefix(finPDFRes.Body, "%PDF-") {
		t.Fatalf("expected PDF header for finance report")
	}

	// Bulk tracking & Users CRUD
	client.PostJSON("/api/admin/shipments/bulk-tracking", map[string]any{
		"shipment_ids": []int64{created.Shipment.ID},
		"branch_id":    bdg.ID,
		"status":       "delivered",
		"location":     "Cabang Bandung",
		"description":  "Bulk update test",
	}).AssertOK()

	client.GetJSON("/api/admin/users?page=1&per_page=10").AssertOK()
	client.PostJSON("/api/admin/users", map[string]any{
		"name":     "Kurir Baru",
		"email":    "kurir.baru@xpedisi.id",
		"role":     "operator",
		"password": "password123",
	}).AssertStatus(http.StatusCreated)
}

func TestRegressionSequenceCollisionCrossCustomerInvoiceAndRBAC(t *testing.T) {
	client := testClient(t)

	// 1. Sequence collision after delete
	client.PostJSON("/api/auth/login", map[string]any{
		"email":    "admin@xpedisi.id",
		"password": "password",
	}).AssertOK()

	jkt, _ := db.Table("branches").Where("code", "=", "JKT").First[models.Branch](client.Context())
	sby, _ := db.Table("branches").Where("code", "=", "SBY").First[models.Branch](client.Context())
	reg, _ := db.Table("service_types").Where("code", "=", "REG").First[models.ServiceType](client.Context())
	cust1, _ := db.Table("customers").Where("code", "=", "CUST-001").First[models.Customer](client.Context())
	cust2, _ := db.Table("customers").Where("code", "=", "CUST-002").First[models.Customer](client.Context())

	createShip := func(custID int64) models.ShipmentDetail {
		res := client.PostJSON("/api/admin/shipments", map[string]any{
			"customer_id":           custID,
			"origin_branch_id":      jkt.ID,
			"destination_branch_id": sby.ID,
			"service_type_id":       reg.ID,
			"sender_name":           "Sender",
			"sender_phone":          "0811111111",
			"sender_address":        "Jakarta",
			"receiver_name":         "Receiver",
			"receiver_phone":        "0822222222",
			"receiver_address":      "Surabaya",
			"item_description":      "Test Box",
			"colly_count":           1,
			"actual_weight_kg":      2,
			"payment_method":        "invoice",
		})
		res.AssertStatus(http.StatusCreated)
		var out struct {
			Shipment models.ShipmentDetail `json:"shipment"`
		}
		if err := json.Unmarshal([]byte(res.Body), &out); err != nil {
			t.Fatal(err)
		}
		return out.Shipment
	}

	s1 := createShip(cust1.ID)
	s2 := createShip(cust1.ID)
	client.Delete("/api/admin/shipments/" + strconvInt(s1.ID)).AssertStatus(http.StatusNoContent)
	s3 := createShip(cust1.ID)
	if s3.TrackingNumber == s2.TrackingNumber || s3.TrackingNumber == s1.TrackingNumber {
		t.Fatalf("expected unique tracking number after delete, got %s", s3.TrackingNumber)
	}

	// 2. Cross-customer invoice protection: cust2 cannot invoice cust1's shipment
	client.PostJSON("/api/admin/invoices", map[string]any{
		"customer_id":  cust2.ID,
		"shipment_ids": []int64{s2.ID},
	}).AssertStatus(http.StatusUnprocessableEntity)

	// 3. Cancelled shipment cannot receive payment or tracking updates
	client.PostJSON("/api/admin/shipments/"+strconvInt(s2.ID)+"/tracking", map[string]any{
		"branch_id":   jkt.ID,
		"status":      "cancelled",
		"location":    "Jakarta",
		"description": "Dibatalkan oleh pengirim",
	}).AssertOK()
	client.PostJSON("/api/admin/shipments/"+strconvInt(s2.ID)+"/payments", map[string]any{
		"amount": 10000,
		"method": "cash",
	}).AssertStatus(http.StatusUnprocessableEntity)
	client.PostJSON("/api/admin/shipments/"+strconvInt(s2.ID)+"/tracking", map[string]any{
		"branch_id":   jkt.ID,
		"status":      "in_transit",
		"location":    "Jakarta",
		"description": "Should fail",
	}).AssertStatus(http.StatusUnprocessableEntity)

	// 4. RBAC enforcement for operator role
	opsClient := client.NewBrowser()
	opsClient.PostJSON("/api/auth/login", map[string]any{
		"email":    "ops.sby@xpedisi.id",
		"password": "password",
	}).AssertOK()
	opsClient.GetJSON("/api/admin/shipments").AssertOK()
	opsClient.GetJSON("/api/admin/users").AssertStatus(http.StatusForbidden)
	opsClient.GetJSON("/api/admin/finance/report").AssertStatus(http.StatusForbidden)
}

func strconvInt(v int64) string {
	b, _ := json.Marshal(v)
	return string(b)
}
