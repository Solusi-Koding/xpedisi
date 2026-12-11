package admin

import (
	"context"
	"fmt"
	"net/http"
	"strings"
	"time"

	"go.laravel.com/db"
	"go.laravel.com/validation"
	"go.laravel.com/validation/rule"
	"go.laravel.com/web"

	"xpedisi/models"
	"xpedisi/services"
)

func ListShipments(r *web.Request) *web.Response {
	p := parsePage(r, 15)
	where := "WHERE 1=1"
	args := []any{}
	qs := r.URL.Query()
	if search := strings.TrimSpace(qs.Get("search")); search != "" {
		like := "%" + search + "%"
		where += " AND (s.tracking_number LIKE ? OR s.sender_name LIKE ? OR s.receiver_name LIKE ? OR s.item_description LIKE ?)"
		args = append(args, like, like, like, like)
	}
	if status := strings.TrimSpace(qs.Get("status")); status != "" {
		where += " AND s.status = ?"
		args = append(args, status)
	}
	if payStatus := strings.TrimSpace(qs.Get("payment_status")); payStatus != "" {
		where += " AND s.payment_status = ?"
		args = append(args, payStatus)
	}
	if payMethod := strings.TrimSpace(qs.Get("payment_method")); payMethod != "" {
		where += " AND s.payment_method = ?"
		args = append(args, payMethod)
	}
	if orig := strings.TrimSpace(qs.Get("origin_branch_id")); orig != "" {
		where += " AND s.origin_branch_id = ?"
		args = append(args, orig)
	}
	if dest := strings.TrimSpace(qs.Get("destination_branch_id")); dest != "" {
		where += " AND s.destination_branch_id = ?"
		args = append(args, dest)
	}
	if svcID := strings.TrimSpace(qs.Get("service_type_id")); svcID != "" {
		where += " AND s.service_type_id = ?"
		args = append(args, svcID)
	}
	if dateFrom := strings.TrimSpace(qs.Get("date_from")); dateFrom != "" {
		where += " AND substr(s.created_at, 1, 10) >= ?"
		args = append(args, dateFrom)
	}
	if dateTo := strings.TrimSpace(qs.Get("date_to")); dateTo != "" {
		where += " AND substr(s.created_at, 1, 10) <= ?"
		args = append(args, dateTo)
	}
	if customerID := strings.TrimSpace(qs.Get("customer_id")); customerID != "" {
		where += " AND s.customer_id = ?"
		args = append(args, customerID)
	}
	if unbilled := qs.Get("unbilled"); unbilled == "1" || unbilled == "true" {
		where += " AND s.invoice_id IS NULL AND s.status != 'cancelled' AND s.payment_method = 'invoice'"
	}

	type cntRow struct {
		Total int64 `db:"total"`
	}
	cnt, err := db.SelectOne[cntRow](r, "SELECT COUNT(*) AS total FROM shipments s "+where, args...)
	if err != nil {
		return web.Fail(err)
	}

	q := `
		SELECT s.*,
			ob.code AS origin_branch_code, ob.name AS origin_branch_name, ob.city AS origin_city,
			db2.code AS destination_branch_code, db2.name AS destination_branch_name, db2.city AS destination_city,
			COALESCE(cb.name, '') AS current_branch_name,
			st.code AS service_code, st.name AS service_name,
			COALESCE(c.name, s.sender_name) AS customer_name,
			COALESCE(inv.invoice_number, '') AS invoice_number
		FROM shipments s
		JOIN branches ob ON ob.id = s.origin_branch_id
		JOIN branches db2 ON db2.id = s.destination_branch_id
		LEFT JOIN branches cb ON cb.id = s.current_branch_id
		JOIN service_types st ON st.id = s.service_type_id
		LEFT JOIN customers c ON c.id = s.customer_id
		LEFT JOIN invoices inv ON inv.id = s.invoice_id
		` + where + ` ORDER BY s.created_at DESC, s.id DESC`

	queryArgs := append([]any{}, args...)
	if qs.Get("all") != "1" {
		q += " LIMIT ? OFFSET ?"
		queryArgs = append(queryArgs, p.PerPage, p.Offset)
	}

	items, err := db.Select[models.ShipmentDetail](r, q, queryArgs...)
	if err != nil {
		return web.Fail(err)
	}
	return web.JSON(map[string]any{
		"shipments": items,
		"meta":      buildMeta(p, cnt.Total),
	})
}

func GetShipment(r *web.Request) *web.Response {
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
	trackings, err := db.Table("shipment_trackings").
		Where("shipment_id", "=", id).
		OrderByDesc("tracked_at").
		OrderByDesc("id").
		Get[models.ShipmentTracking](r)
	if err != nil {
		return web.Fail(err)
	}
	payments, err := db.Table("payments").
		Where("shipment_id", "=", id).
		OrderByDesc("payment_date").
		OrderByDesc("id").
		Get[models.Payment](r)
	if err != nil {
		return web.Fail(err)
	}
	return web.JSON(map[string]any{
		"shipment":  shipment,
		"trackings": trackings,
		"payments":  payments,
	})
}

func fetchShipmentDetail(ctx context.Context, id int64) (models.ShipmentDetail, error) {
	return db.SelectOne[models.ShipmentDetail](ctx, `
		SELECT s.*,
			ob.code AS origin_branch_code, ob.name AS origin_branch_name, ob.city AS origin_city,
			db2.code AS destination_branch_code, db2.name AS destination_branch_name, db2.city AS destination_city,
			COALESCE(cb.name, '') AS current_branch_name,
			st.code AS service_code, st.name AS service_name,
			COALESCE(c.name, s.sender_name) AS customer_name,
			COALESCE(inv.invoice_number, '') AS invoice_number
		FROM shipments s
		JOIN branches ob ON ob.id = s.origin_branch_id
		JOIN branches db2 ON db2.id = s.destination_branch_id
		LEFT JOIN branches cb ON cb.id = s.current_branch_id
		JOIN service_types st ON st.id = s.service_type_id
		LEFT JOIN customers c ON c.id = s.customer_id
		LEFT JOIN invoices inv ON inv.id = s.invoice_id
		WHERE s.id = ?`, id)
}

type CreateShipmentForm struct {
	CustomerID          *int64  `json:"customer_id"`
	OriginBranchID      int64   `json:"origin_branch_id"`
	DestinationBranchID int64   `json:"destination_branch_id"`
	ServiceTypeID       int64   `json:"service_type_id"`
	SenderName          string  `json:"sender_name"`
	SenderPhone         string  `json:"sender_phone"`
	SenderAddress       string  `json:"sender_address"`
	ReceiverName        string  `json:"receiver_name"`
	ReceiverPhone       string  `json:"receiver_phone"`
	ReceiverAddress     string  `json:"receiver_address"`
	ItemDescription     string  `json:"item_description"`
	CollyCount          int     `json:"colly_count"`
	ActualWeightKg      float64 `json:"actual_weight_kg"`
	LengthCm            float64 `json:"length_cm"`
	WidthCm             float64 `json:"width_cm"`
	HeightCm            float64 `json:"height_cm"`
	ShippingCost        *int64  `json:"shipping_cost"`
	InsuranceCost       int64   `json:"insurance_cost"`
	PackingCost         int64   `json:"packing_cost"`
	DiscountAmount      int64   `json:"discount_amount"`
	PaymentMethod       string  `json:"payment_method"`
	MarkPaid            bool    `json:"mark_paid"`
	ReferenceNo         string  `json:"reference_no"`
	Notes               string  `json:"notes"`
}

func (f *CreateShipmentForm) Rules() validation.Rules {
	return validation.For(f,
		rule.Field(&f.OriginBranchID, rule.Required, rule.Min(1)),
		rule.Field(&f.DestinationBranchID, rule.Required, rule.Min(1)),
		rule.Field(&f.ServiceTypeID, rule.Required, rule.Min(1)),
		rule.Field(&f.SenderName, rule.Required, rule.Max(150)),
		rule.Field(&f.SenderPhone, rule.Required, rule.Max(40)),
		rule.Field(&f.SenderAddress, rule.Required),
		rule.Field(&f.ReceiverName, rule.Required, rule.Max(150)),
		rule.Field(&f.ReceiverPhone, rule.Required, rule.Max(40)),
		rule.Field(&f.ReceiverAddress, rule.Required),
		rule.Field(&f.ItemDescription, rule.Required, rule.Max(255)),
		rule.Field(&f.CollyCount, rule.Min(1)),
		rule.Field(&f.ActualWeightKg, rule.Required, rule.Min(0.1)),
		rule.Field(&f.PaymentMethod, rule.Required, rule.In("cash", "transfer", "qris", "cod", "invoice")),
	)
}

func CreateShipment(r *web.Request) *web.Response {
	form, err := r.Validate[CreateShipmentForm]()
	if err != nil {
		return web.Fail(err)
	}
	if form.OriginBranchID == form.DestinationBranchID {
		return web.Invalid("destination_branch_id", "Cabang tujuan harus berbeda dengan cabang asal.")
	}
	if form.CustomerID != nil && *form.CustomerID <= 0 {
		form.CustomerID = nil
	}

	user := models.CurrentUser(r)
	var userID *int64
	userName := "Admin"
	if user != nil {
		userID = &user.ID
		userName = user.Name
	}

	svc := services.From(r)
	svcID := form.ServiceTypeID
	quotes, err := svc.QuoteTariffs(r, form.OriginBranchID, form.DestinationBranchID, &svcID, form.ActualWeightKg, form.LengthCm, form.WidthCm, form.HeightCm)
	if err != nil {
		return web.Fail(err)
	}

	var volW, chgW float64
	var shippingCost int64
	if len(quotes) > 0 {
		volW = quotes[0].VolumetricWeightKg
		chgW = quotes[0].ChargeableWeightKg
		shippingCost = quotes[0].TotalShippingCost
	} else {
		serviceType, err := db.Table("service_types").Find[models.ServiceType](r, form.ServiceTypeID)
		if err != nil {
			return web.Invalid("service_type_id", "Layanan tidak ditemukan.")
		}
		volW, chgW = services.ComputeWeights(form.ActualWeightKg, form.LengthCm, form.WidthCm, form.HeightCm, 1, serviceType.VolumetricDivisor)
		if form.ShippingCost == nil || *form.ShippingCost <= 0 {
			return web.Invalid("shipping_cost", "Tarif rute belum tersedia; masukkan ongkos kirim manual.")
		}
	}
	if form.ShippingCost != nil && *form.ShippingCost > 0 {
		shippingCost = *form.ShippingCost
	}

	totalCost := shippingCost + form.InsuranceCost + form.PackingCost - form.DiscountAmount
	if totalCost < 0 {
		totalCost = 0
	}

	originBranch, err := db.Table("branches").Find[models.Branch](r, form.OriginBranchID)
	if err != nil {
		return web.Invalid("origin_branch_id", "Cabang asal tidak valid.")
	}
	settings, err := db.Table("company_settings").First[models.CompanySetting](r)
	resiPrefix := "XPD"
	if err == nil && settings.ResiPrefix != "" {
		resiPrefix = settings.ResiPrefix
	}

	now := time.Now()
	var createdID int64

	err = db.Transaction(r, func(tx context.Context) error {
		trackingNumber, err := services.GenerateTrackingNumber(tx, resiPrefix, now)
		if err != nil {
			return err
		}

		payStatus := "unpaid"
		var paidAmount int64
		var paidAt *time.Time
		if (form.PaymentMethod == "cash" || form.PaymentMethod == "transfer" || form.PaymentMethod == "qris") && form.MarkPaid {
			payStatus = "paid"
			paidAmount = totalCost
			paidAt = &now
		}

		shipID, err := db.Table("shipments").InsertGetID(tx, db.Values{
			"tracking_number":       trackingNumber,
			"customer_id":           form.CustomerID,
			"origin_branch_id":      form.OriginBranchID,
			"destination_branch_id": form.DestinationBranchID,
			"current_branch_id":     form.OriginBranchID,
			"service_type_id":       form.ServiceTypeID,
			"sender_name":           form.SenderName,
			"sender_phone":          form.SenderPhone,
			"sender_address":        form.SenderAddress,
			"receiver_name":         form.ReceiverName,
			"receiver_phone":        form.ReceiverPhone,
			"receiver_address":      form.ReceiverAddress,
			"item_description":      form.ItemDescription,
			"colly_count":           form.CollyCount,
			"actual_weight_kg":      form.ActualWeightKg,
			"length_cm":             form.LengthCm,
			"width_cm":              form.WidthCm,
			"height_cm":             form.HeightCm,
			"volumetric_weight_kg":  volW,
			"chargeable_weight_kg":  chgW,
			"shipping_cost":         shippingCost,
			"insurance_cost":        form.InsuranceCost,
			"packing_cost":          form.PackingCost,
			"discount_amount":       form.DiscountAmount,
			"total_cost":            totalCost,
			"payment_method":        form.PaymentMethod,
			"payment_status":        payStatus,
			"paid_amount":           paidAmount,
			"paid_at":               paidAt,
			"status":                "booked",
			"notes":                 form.Notes,
			"created_by":            userID,
			"created_at":            now,
			"updated_at":            now,
		})
		if err != nil {
			return err
		}
		createdID = shipID

		if err := db.Table("shipment_trackings").Insert(tx, db.Values{
			"shipment_id":     shipID,
			"branch_id":       form.OriginBranchID,
			"status":          "booked",
			"location":        fmt.Sprintf("%s (%s)", originBranch.Name, originBranch.City),
			"description":     "Order dibuat & paket terdaftar di sistem",
			"updated_by_name": userName,
			"tracked_at":      now,
			"created_at":      now,
			"updated_at":      now,
		}); err != nil {
			return err
		}

		if paidAmount > 0 {
			payNo, err := services.GenerateDocNumber(tx, "payments", "payment_number", "PAY", now)
			if err != nil {
				return err
			}
			if err := db.Table("payments").Insert(tx, db.Values{
				"payment_number": payNo,
				"shipment_id":    shipID,
				"customer_id":    form.CustomerID,
				"branch_id":      form.OriginBranchID,
				"amount":         paidAmount,
				"method":         form.PaymentMethod,
				"reference_no":   form.ReferenceNo,
				"payment_date":   now.Format("2006-01-02"),
				"notes":          "Pembayaran langsung order " + trackingNumber,
				"recorded_by":    userID,
				"created_at":     now,
				"updated_at":     now,
			}); err != nil {
				return err
			}
		}

		return nil
	})
	if err != nil {
		return web.Fail(err)
	}

	shipment, err := fetchShipmentDetail(r, createdID)
	if err != nil {
		return web.Fail(err)
	}
	return web.Created(map[string]any{"shipment": shipment})
}

type AddTrackingForm struct {
	BranchID    *int64 `json:"branch_id"`
	Status      string `json:"status"`
	Location    string `json:"location"`
	Description string `json:"description"`
	ReceivedBy  string `json:"received_by"`
}

func (f *AddTrackingForm) Rules() validation.Rules {
	return validation.For(f,
		rule.Field(&f.Status, rule.Required, rule.In("booked", "picked_up", "in_transit", "at_destination_hub", "out_for_delivery", "delivered", "cancelled")),
		rule.Field(&f.Location, rule.Required, rule.Max(150)),
		rule.Field(&f.Description, rule.Required, rule.Max(500)),
	)
}

func AddTracking(r *web.Request) *web.Response {
	id, err := r.PathInt("id")
	if err != nil {
		return web.Abort(http.StatusBadRequest)
	}
	form, err := r.Validate[AddTrackingForm]()
	if err != nil {
		return web.Fail(err)
	}

	shipment, err := db.Table("shipments").Find[models.Shipment](r, id)
	if err != nil {
		if db.IsNotFound(err) {
			return web.Abort(http.StatusNotFound)
		}
		return web.Fail(err)
	}
	if shipment.Status == "cancelled" {
		return web.Invalid("status", "Order yang sudah dibatalkan tidak dapat diperbarui lagi.")
	}
	if shipment.Status == "delivered" && form.Status != "delivered" {
		return web.Invalid("status", "Order yang sudah diterima tidak dapat dikembalikan ke status sebelumnya.")
	}
	if form.BranchID != nil && *form.BranchID <= 0 {
		form.BranchID = nil
	}

	user := models.CurrentUser(r)
	userName := "Admin"
	if user != nil {
		userName = user.Name
	}
	now := time.Now()

	err = db.Transaction(r, func(tx context.Context) error {
		updates := db.Values{
			"status":     form.Status,
			"updated_at": now,
		}
		if form.BranchID != nil && *form.BranchID > 0 {
			updates["current_branch_id"] = *form.BranchID
		}
		if form.Status == "delivered" {
			updates["delivered_at"] = now
			if strings.TrimSpace(form.ReceivedBy) != "" {
				updates["received_by"] = form.ReceivedBy
			}
		}

		if _, err := db.Table("shipments").Where("id", "=", shipment.ID).Update(tx, updates); err != nil {
			return err
		}

		return db.Table("shipment_trackings").Insert(tx, db.Values{
			"shipment_id":     shipment.ID,
			"branch_id":       form.BranchID,
			"status":          form.Status,
			"location":        form.Location,
			"description":     form.Description,
			"updated_by_name": userName,
			"tracked_at":      now,
			"created_at":      now,
			"updated_at":      now,
		})
	})
	if err != nil {
		return web.Fail(err)
	}

	updated, err := fetchShipmentDetail(r, id)
	if err != nil {
		return web.Fail(err)
	}
	trackings, err := db.Table("shipment_trackings").
		Where("shipment_id", "=", id).
		OrderByDesc("tracked_at").
		OrderByDesc("id").
		Get[models.ShipmentTracking](r)
	if err != nil {
		return web.Fail(err)
	}
	return web.JSON(map[string]any{
		"shipment":  updated,
		"trackings": trackings,
	})
}

type ShipmentPaymentForm struct {
	Amount      int64  `json:"amount"`
	Method      string `json:"method"`
	ReferenceNo string `json:"reference_no"`
	PaymentDate string `json:"payment_date"`
	Notes       string `json:"notes"`
}

func (f *ShipmentPaymentForm) Rules() validation.Rules {
	return validation.For(f,
		rule.Field(&f.Amount, rule.Required, rule.Min(1)),
		rule.Field(&f.Method, rule.Required, rule.In("cash", "transfer", "qris", "cod", "giro")),
	)
}

func RecordShipmentPayment(r *web.Request) *web.Response {
	id, err := r.PathInt("id")
	if err != nil {
		return web.Abort(http.StatusBadRequest)
	}
	form, err := r.Validate[ShipmentPaymentForm]()
	if err != nil {
		return web.Fail(err)
	}

	shipment, err := db.Table("shipments").Find[models.Shipment](r, id)
	if err != nil {
		if db.IsNotFound(err) {
			return web.Abort(http.StatusNotFound)
		}
		return web.Fail(err)
	}
	if shipment.Status == "cancelled" {
		return web.Invalid("amount", "Order yang sudah dibatalkan tidak dapat dibayar.")
	}
	if shipment.InvoiceID != nil {
		return web.Invalid("amount", "Order ini sudah tergabung dalam Invoice. Catat pembayaran melalui menu Invoice.")
	}
	remaining := shipment.TotalCost - shipment.PaidAmount
	if form.Amount > remaining {
		return web.Invalid("amount", "Nominal pembayaran melebihi sisa tagihan order.")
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
			"shipment_id":    shipment.ID,
			"customer_id":    shipment.CustomerID,
			"branch_id":      shipment.OriginBranchID,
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

		newPaid := shipment.PaidAmount + form.Amount
		newStatus := "partial"
		if newPaid >= shipment.TotalCost {
			newStatus = "paid"
		}
		return func() error {
			_, err := db.Table("shipments").Where("id", "=", shipment.ID).Update(tx, db.Values{
				"paid_amount":    newPaid,
				"payment_status": newStatus,
				"paid_at":        now,
				"updated_at":     now,
			})
			return err
		}()
	})
	if err != nil {
		return web.Fail(err)
	}

	updated, err := fetchShipmentDetail(r, id)
	if err != nil {
		return web.Fail(err)
	}
	return web.JSON(map[string]any{"shipment": updated})
}

func DeleteShipment(r *web.Request) *web.Response {
	id, err := r.PathInt("id")
	if err != nil {
		return web.Abort(http.StatusBadRequest)
	}
	shipment, err := db.Table("shipments").Find[models.Shipment](r, id)
	if err != nil {
		if db.IsNotFound(err) {
			return web.Abort(http.StatusNotFound)
		}
		return web.Fail(err)
	}
	if shipment.InvoiceID != nil {
		return web.Invalid("shipment", "Order sudah masuk ke dalam Invoice dan tidak bisa dihapus.")
	}
	err = db.Transaction(r, func(tx context.Context) error {
		if _, err := db.Table("payments").Where("shipment_id", "=", id).Delete(tx); err != nil {
			return err
		}
		if _, err := db.Table("shipments").Where("id", "=", id).Delete(tx); err != nil {
			return err
		}
		return nil
	})
	if err != nil {
		return web.Fail(err)
	}
	return web.NoContent()
}

type UpdateShipmentForm struct {
	SenderName      string `json:"sender_name"`
	SenderPhone     string `json:"sender_phone"`
	SenderAddress   string `json:"sender_address"`
	ReceiverName    string `json:"receiver_name"`
	ReceiverPhone   string `json:"receiver_phone"`
	ReceiverAddress string `json:"receiver_address"`
	ItemDescription string `json:"item_description"`
	CollyCount      int    `json:"colly_count"`
	InsuranceCost   int64  `json:"insurance_cost"`
	PackingCost     int64  `json:"packing_cost"`
	DiscountAmount  int64  `json:"discount_amount"`
	Notes           string `json:"notes"`
}

func (f *UpdateShipmentForm) Rules() validation.Rules {
	return validation.For(f,
		rule.Field(&f.SenderName, rule.Required, rule.Max(150)),
		rule.Field(&f.SenderPhone, rule.Required, rule.Max(40)),
		rule.Field(&f.SenderAddress, rule.Required),
		rule.Field(&f.ReceiverName, rule.Required, rule.Max(150)),
		rule.Field(&f.ReceiverPhone, rule.Required, rule.Max(40)),
		rule.Field(&f.ReceiverAddress, rule.Required),
		rule.Field(&f.ItemDescription, rule.Required, rule.Max(255)),
		rule.Field(&f.CollyCount, rule.Min(1)),
	)
}

func UpdateShipment(r *web.Request) *web.Response {
	id, err := r.PathInt("id")
	if err != nil {
		return web.Abort(http.StatusBadRequest)
	}
	form, err := r.Validate[UpdateShipmentForm]()
	if err != nil {
		return web.Fail(err)
	}
	s, err := db.Table("shipments").Find[models.Shipment](r, id)
	if err != nil {
		if db.IsNotFound(err) {
			return web.Abort(http.StatusNotFound)
		}
		return web.Fail(err)
	}

	updates := db.Values{
		"sender_name":      form.SenderName,
		"sender_phone":     form.SenderPhone,
		"sender_address":   form.SenderAddress,
		"receiver_name":    form.ReceiverName,
		"receiver_phone":   form.ReceiverPhone,
		"receiver_address": form.ReceiverAddress,
		"item_description": form.ItemDescription,
		"colly_count":      form.CollyCount,
		"notes":            form.Notes,
		"updated_at":       time.Now(),
	}
	if s.InvoiceID == nil && s.PaidAmount == 0 {
		total := s.ShippingCost + form.InsuranceCost + form.PackingCost - form.DiscountAmount
		if total < 0 {
			total = 0
		}
		updates["insurance_cost"] = form.InsuranceCost
		updates["packing_cost"] = form.PackingCost
		updates["discount_amount"] = form.DiscountAmount
		updates["total_cost"] = total
	}
	if _, err := db.Table("shipments").Where("id", "=", id).Update(r, updates); err != nil {
		return web.Fail(err)
	}
	updated, err := fetchShipmentDetail(r, id)
	if err != nil {
		return web.Fail(err)
	}
	return web.JSON(map[string]any{"shipment": updated})
}

type BulkTrackingForm struct {
	ShipmentIDs []int64 `json:"shipment_ids"`
	BranchID    *int64  `json:"branch_id"`
	Status      string  `json:"status"`
	Location    string  `json:"location"`
	Description string  `json:"description"`
}

func (f *BulkTrackingForm) Rules() validation.Rules {
	return validation.For(f,
		rule.Field(&f.ShipmentIDs, rule.Required, rule.Min(1)),
		rule.Field(&f.Status, rule.Required, rule.In("picked_up", "in_transit", "at_destination_hub", "out_for_delivery", "delivered")),
		rule.Field(&f.Location, rule.Required, rule.Max(150)),
		rule.Field(&f.Description, rule.Required, rule.Max(500)),
	)
}

func BulkTracking(r *web.Request) *web.Response {
	form, err := r.Validate[BulkTrackingForm]()
	if err != nil {
		return web.Fail(err)
	}
	if form.BranchID != nil && *form.BranchID <= 0 {
		form.BranchID = nil
	}
	user := models.CurrentUser(r)
	userName := "Admin"
	if user != nil {
		userName = user.Name
	}
	now := time.Now()
	var updatedCount int64

	err = db.Transaction(r, func(tx context.Context) error {
		for _, shipID := range form.ShipmentIDs {
			updates := db.Values{
				"status":     form.Status,
				"updated_at": now,
			}
			if form.BranchID != nil && *form.BranchID > 0 {
				updates["current_branch_id"] = *form.BranchID
			}
			if form.Status == "delivered" {
				updates["delivered_at"] = now
			}
			aff, err := db.Table("shipments").Where("id", "=", shipID).Update(tx, updates)
			if err != nil {
				return err
			}
			if aff == 0 {
				continue
			}
			updatedCount++
			if err := db.Table("shipment_trackings").Insert(tx, db.Values{
				"shipment_id":     shipID,
				"branch_id":       form.BranchID,
				"status":          form.Status,
				"location":        form.Location,
				"description":     form.Description,
				"updated_by_name": userName,
				"tracked_at":      now,
				"created_at":      now,
				"updated_at":      now,
			}); err != nil {
				return err
			}
		}
		return nil
	})
	if err != nil {
		return web.Fail(err)
	}
	return web.JSON(map[string]any{"updated_count": updatedCount})
}
