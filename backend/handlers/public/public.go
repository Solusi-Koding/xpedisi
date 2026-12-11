package public

import (
	"fmt"
	"net/http"
	"strconv"
	"strings"

	"go.laravel.com/db"
	"go.laravel.com/validation"
	"go.laravel.com/validation/rule"
	"go.laravel.com/web"

	"xpedisi/commands"
	"xpedisi/handlers/pdfutil"
	"xpedisi/models"
	"xpedisi/services"
)

type DemoSample struct {
	Code   string `json:"code"`
	Status string `json:"status"`
}

func Profile(r *web.Request) *web.Response {
	settings, err := db.Table("company_settings").First[models.CompanySetting](r)
	if err != nil && !db.IsNotFound(err) {
		return web.Fail(err)
	}

	branches, err := db.Table("branches").Where("is_active", "=", true).OrderByDesc("is_hub").OrderBy("name").Get[models.Branch](r)
	if err != nil {
		return web.Fail(err)
	}

	serviceTypes, err := db.Table("service_types").Where("is_active", "=", true).OrderBy("sla_days_min").Get[models.ServiceType](r)
	if err != nil {
		return web.Fail(err)
	}

	deliveredCount, err := db.Table("shipments").Where("status", "=", "delivered").Count(r)
	if err != nil {
		return web.Fail(err)
	}

	demo := commands.IsDemoEnabled()
	var sampleCodes []DemoSample
	if demo {
		sampleCodes, _ = db.Select[DemoSample](r, `SELECT tracking_number AS code, status FROM shipments ORDER BY id ASC LIMIT 3`)
	}

	return web.JSON(map[string]any{
		"company":         settings,
		"branches":        branches,
		"service_types":   serviceTypes,
		"delivered_count": deliveredCount,
		"demo":            demo,
		"sample_codes":    sampleCodes,
	})
}

func Master(r *web.Request) *web.Response {
	branches, err := db.Table("branches").Where("is_active", "=", true).OrderBy("city").Get[models.Branch](r)
	if err != nil {
		return web.Fail(err)
	}
	serviceTypes, err := db.Table("service_types").Where("is_active", "=", true).OrderBy("sla_days_min").Get[models.ServiceType](r)
	if err != nil {
		return web.Fail(err)
	}
	return web.JSON(map[string]any{
		"branches":      branches,
		"service_types": serviceTypes,
	})
}

type CheckTariffForm struct {
	OriginBranchID      int64   `json:"origin_branch_id"`
	DestinationBranchID int64   `json:"destination_branch_id"`
	ServiceTypeID       *int64  `json:"service_type_id"`
	WeightKg            float64 `json:"weight_kg"`
	LengthCm            float64 `json:"length_cm"`
	WidthCm             float64 `json:"width_cm"`
	HeightCm            float64 `json:"height_cm"`
}

func (f *CheckTariffForm) Rules() validation.Rules {
	return validation.For(f,
		rule.Field(&f.OriginBranchID, rule.Required, rule.Min(1)),
		rule.Field(&f.DestinationBranchID, rule.Required, rule.Min(1)),
		rule.Field(&f.WeightKg, rule.Required, rule.Min(0.1)),
	)
}

func CheckTariff(r *web.Request) *web.Response {
	form, err := r.Validate[CheckTariffForm]()
	if err != nil {
		return web.Fail(err)
	}
	if form.OriginBranchID == form.DestinationBranchID {
		return web.Invalid("destination_branch_id", "Cabang tujuan harus berbeda dengan cabang asal.")
	}

	quotes, err := services.From(r).QuoteTariffs(
		r,
		form.OriginBranchID,
		form.DestinationBranchID,
		form.ServiceTypeID,
		form.WeightKg,
		form.LengthCm,
		form.WidthCm,
		form.HeightCm,
	)
	if err != nil {
		return web.Fail(err)
	}

	return web.JSON(map[string]any{
		"quotes": quotes,
	})
}

func fetchPublicTracking(r *web.Request) (models.ShipmentDetail, []models.ShipmentTracking, *web.Response) {
	resi := strings.ToUpper(strings.TrimSpace(r.PathValue("resi")))
	if resi == "" {
		return models.ShipmentDetail{}, nil, web.Invalid("resi", "Nomor resi wajib diisi.")
	}

	shipment, err := db.SelectOne[models.ShipmentDetail](r, `
		SELECT s.*,
			ob.code AS origin_branch_code, ob.name AS origin_branch_name, ob.city AS origin_city,
			db2.code AS destination_branch_code, db2.name AS destination_branch_name, db2.city AS destination_city,
			COALESCE(cb.name, '') AS current_branch_name,
			st.code AS service_code, st.name AS service_name
		FROM shipments s
		JOIN branches ob ON ob.id = s.origin_branch_id
		JOIN branches db2 ON db2.id = s.destination_branch_id
		LEFT JOIN branches cb ON cb.id = s.current_branch_id
		JOIN service_types st ON st.id = s.service_type_id
		WHERE UPPER(s.tracking_number) = ?`, resi)
	if err != nil {
		if db.IsNotFound(err) {
			return models.ShipmentDetail{}, nil, web.JSON(map[string]any{"message": "Nomor resi tidak ditemukan."}).WithStatus(http.StatusNotFound)
		}
		return models.ShipmentDetail{}, nil, web.Fail(err)
	}

	timeline, err := db.Table("shipment_trackings").
		Where("shipment_id", "=", shipment.ID).
		OrderByDesc("tracked_at").
		OrderByDesc("id").
		Get[models.ShipmentTracking](r)
	if err != nil {
		return models.ShipmentDetail{}, nil, web.Fail(err)
	}

	return shipment, timeline, nil
}

func Tracking(r *web.Request) *web.Response {
	shipment, timeline, errResp := fetchPublicTracking(r)
	if errResp != nil {
		return errResp
	}

	// Return sanitized public tracking view (without internal pricing/discount details)
	return web.JSON(map[string]any{
		"shipment": map[string]any{
			"tracking_number":         shipment.TrackingNumber,
			"status":                  shipment.Status,
			"origin_branch_code":      shipment.OriginBranchCode,
			"origin_branch_name":      shipment.OriginBranchName,
			"origin_city":             shipment.OriginCity,
			"destination_branch_code": shipment.DestinationBranchCode,
			"destination_branch_name": shipment.DestinationBranchName,
			"destination_city":        shipment.DestinationCity,
			"current_branch_name":     shipment.CurrentBranchName,
			"service_code":            shipment.ServiceCode,
			"service_name":            shipment.ServiceName,
			"sender_name":             shipment.SenderName,
			"receiver_name":           shipment.ReceiverName,
			"item_description":        shipment.ItemDescription,
			"colly_count":             shipment.CollyCount,
			"chargeable_weight_kg":    shipment.ChargeableWeightKg,
			"payment_method":          shipment.PaymentMethod,
			"payment_status":          shipment.PaymentStatus,
			"received_by":             shipment.ReceivedBy,
			"delivered_at":            shipment.DeliveredAt,
			"created_at":              shipment.CreatedAt,
		},
		"timeline": timeline,
	})
}

func TrackingPDF(r *web.Request) *web.Response {
	shipment, timeline, errResp := fetchPublicTracking(r)
	if errResp != nil {
		return errResp
	}

	company, _ := db.Table("company_settings").First[models.CompanySetting](r)
	download := r.URL.Query().Get("download") == "1"

	data, err := services.BuildPublicTrackingPDF(company, shipment, timeline, r.Root())
	if err != nil {
		return web.Fail(err)
	}
	filename := fmt.Sprintf("tracking-%s.pdf", shipment.TrackingNumber)
	return pdfutil.Response(filename, data, download)
}

func TariffQuotePDF(r *web.Request) *web.Response {
	qs := r.URL.Query()
	originID, _ := strconv.ParseInt(strings.TrimSpace(qs.Get("origin_branch_id")), 10, 64)
	destID, _ := strconv.ParseInt(strings.TrimSpace(qs.Get("destination_branch_id")), 10, 64)
	if originID <= 0 || destID <= 0 {
		return web.Invalid("origin_branch_id", "Cabang asal dan tujuan wajib dipilih.")
	}
	if originID == destID {
		return web.Invalid("destination_branch_id", "Cabang tujuan harus berbeda dengan cabang asal.")
	}

	weightKg, err := strconv.ParseFloat(strings.TrimSpace(qs.Get("weight_kg")), 64)
	if err != nil || weightKg < 0.1 {
		return web.Invalid("weight_kg", "Berat paket minimal 0.1 kg.")
	}
	lengthCm, _ := strconv.ParseFloat(strings.TrimSpace(qs.Get("length_cm")), 64)
	widthCm, _ := strconv.ParseFloat(strings.TrimSpace(qs.Get("width_cm")), 64)
	heightCm, _ := strconv.ParseFloat(strings.TrimSpace(qs.Get("height_cm")), 64)

	var serviceTypeID *int64
	if rawSvc := strings.TrimSpace(qs.Get("service_type_id")); rawSvc != "" {
		if svcVal, err := strconv.ParseInt(rawSvc, 10, 64); err == nil && svcVal > 0 {
			serviceTypeID = &svcVal
		}
	}

	quotes, err := services.From(r).QuoteTariffs(
		r,
		originID,
		destID,
		serviceTypeID,
		weightKg,
		lengthCm,
		widthCm,
		heightCm,
	)
	if err != nil {
		return web.Fail(err)
	}

	originLabel := ""
	destLabel := ""
	if len(quotes) > 0 {
		originLabel = quotes[0].OriginBranch
		destLabel = quotes[0].DestinationBranch
	} else {
		if origBr, err := db.Table("branches").Find[models.Branch](r, originID); err == nil {
			originLabel = fmt.Sprintf("%s (%s)", origBr.City, origBr.Code)
		}
		if destBr, err := db.Table("branches").Find[models.Branch](r, destID); err == nil {
			destLabel = fmt.Sprintf("%s (%s)", destBr.City, destBr.Code)
		}
	}

	company, _ := db.Table("company_settings").First[models.CompanySetting](r)
	download := qs.Get("download") == "1"

	data, err := services.BuildTariffQuotePDF(company, quotes, originLabel, destLabel, weightKg, lengthCm, widthCm, heightCm)
	if err != nil {
		return web.Fail(err)
	}
	return pdfutil.Response("estimasi-tarif.pdf", data, download)
}
