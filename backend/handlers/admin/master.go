package admin

import (
	"fmt"
	"net/http"
	"strings"
	"time"

	"go.laravel.com/db"
	"go.laravel.com/validation"
	"go.laravel.com/validation/rule"
	"go.laravel.com/web"

	"xpedisi/models"
)

// --- Branches ---

func ListBranches(r *web.Request) *web.Response {
	branches, err := db.Table("branches").OrderByDesc("is_hub").OrderBy("code").Get[models.Branch](r)
	if err != nil {
		return web.Fail(err)
	}
	return web.JSON(map[string]any{"branches": branches})
}

type BranchForm struct {
	Code     string `json:"code"`
	Name     string `json:"name"`
	City     string `json:"city"`
	Province string `json:"province"`
	Address  string `json:"address"`
	Phone    string `json:"phone"`
	IsHub    bool   `json:"is_hub"`
	IsActive bool   `json:"is_active"`
}

func (f *BranchForm) Rules() validation.Rules {
	return validation.For(f,
		rule.Field(&f.Code, rule.Required, rule.Max(16)),
		rule.Field(&f.Name, rule.Required, rule.Max(120)),
		rule.Field(&f.City, rule.Required, rule.Max(80)),
		rule.Field(&f.Province, rule.Required, rule.Max(80)),
	)
}

func CreateBranch(r *web.Request) *web.Response {
	form, err := r.Validate[BranchForm]()
	if err != nil {
		return web.Fail(err)
	}
	now := time.Now()
	id, err := db.Table("branches").InsertGetID(r, db.Values{
		"code":       strings.ToUpper(strings.TrimSpace(form.Code)),
		"name":       form.Name,
		"city":       form.City,
		"province":   form.Province,
		"address":    form.Address,
		"phone":      form.Phone,
		"is_hub":     form.IsHub,
		"is_active":  form.IsActive,
		"created_at": now,
		"updated_at": now,
	})
	if err != nil {
		if db.IsUniqueViolation(err) {
			return web.Invalid("code", "Kode cabang sudah digunakan.")
		}
		return web.Fail(err)
	}
	branch, err := db.Table("branches").Find[models.Branch](r, id)
	if err != nil {
		return web.Fail(err)
	}
	return web.Created(map[string]any{"branch": branch})
}

func UpdateBranch(r *web.Request) *web.Response {
	id, err := r.PathInt("id")
	if err != nil {
		return web.Abort(http.StatusBadRequest)
	}
	form, err := r.Validate[BranchForm]()
	if err != nil {
		return web.Fail(err)
	}
	affected, err := db.Table("branches").Where("id", "=", id).Update(r, db.Values{
		"code":       strings.ToUpper(strings.TrimSpace(form.Code)),
		"name":       form.Name,
		"city":       form.City,
		"province":   form.Province,
		"address":    form.Address,
		"phone":      form.Phone,
		"is_hub":     form.IsHub,
		"is_active":  form.IsActive,
		"updated_at": time.Now(),
	})
	if err != nil {
		if db.IsUniqueViolation(err) {
			return web.Invalid("code", "Kode cabang sudah digunakan.")
		}
		return web.Fail(err)
	}
	if affected == 0 {
		return web.Abort(http.StatusNotFound)
	}
	branch, err := db.Table("branches").Find[models.Branch](r, id)
	if err != nil {
		return web.Fail(err)
	}
	return web.JSON(map[string]any{"branch": branch})
}

func DeleteBranch(r *web.Request) *web.Response {
	id, err := r.PathInt("id")
	if err != nil {
		return web.Abort(http.StatusBadRequest)
	}
	used, err := db.Table("shipments").
		Where("origin_branch_id", "=", id).
		OrWhere("destination_branch_id", "=", id).
		Count(r)
	if err != nil {
		return web.Fail(err)
	}
	if used > 0 {
		return web.Invalid("branch", "Cabang tidak bisa dihapus karena sudah memiliki data order pengiriman. Nonaktifkan saja.")
	}
	if _, err := db.Table("branches").Where("id", "=", id).Delete(r); err != nil {
		return web.Fail(err)
	}
	return web.NoContent()
}

// --- Service Types ---

func ListServices(r *web.Request) *web.Response {
	items, err := db.Table("service_types").OrderBy("sla_days_min").Get[models.ServiceType](r)
	if err != nil {
		return web.Fail(err)
	}
	return web.JSON(map[string]any{"services": items})
}

type ServiceForm struct {
	Code              string `json:"code"`
	Name              string `json:"name"`
	Description       string `json:"description"`
	SLADaysMin        int    `json:"sla_days_min"`
	SLADaysMax        int    `json:"sla_days_max"`
	VolumetricDivisor int    `json:"volumetric_divisor"`
	IsActive          bool   `json:"is_active"`
}

func (f *ServiceForm) Rules() validation.Rules {
	return validation.For(f,
		rule.Field(&f.Code, rule.Required, rule.Max(20)),
		rule.Field(&f.Name, rule.Required, rule.Max(100)),
		rule.Field(&f.SLADaysMin, rule.Min(1)),
		rule.Field(&f.SLADaysMax, rule.Min(1)),
		rule.Field(&f.VolumetricDivisor, rule.Min(1000)),
	)
}

func CreateService(r *web.Request) *web.Response {
	form, err := r.Validate[ServiceForm]()
	if err != nil {
		return web.Fail(err)
	}
	now := time.Now()
	id, err := db.Table("service_types").InsertGetID(r, db.Values{
		"code":               strings.ToUpper(strings.TrimSpace(form.Code)),
		"name":               form.Name,
		"description":        form.Description,
		"sla_days_min":       form.SLADaysMin,
		"sla_days_max":       form.SLADaysMax,
		"volumetric_divisor": form.VolumetricDivisor,
		"is_active":          form.IsActive,
		"created_at":         now,
		"updated_at":         now,
	})
	if err != nil {
		if db.IsUniqueViolation(err) {
			return web.Invalid("code", "Kode layanan sudah ada.")
		}
		return web.Fail(err)
	}
	item, err := db.Table("service_types").Find[models.ServiceType](r, id)
	if err != nil {
		return web.Fail(err)
	}
	return web.Created(map[string]any{"service": item})
}

func UpdateService(r *web.Request) *web.Response {
	id, err := r.PathInt("id")
	if err != nil {
		return web.Abort(http.StatusBadRequest)
	}
	form, err := r.Validate[ServiceForm]()
	if err != nil {
		return web.Fail(err)
	}
	if _, err := db.Table("service_types").Where("id", "=", id).Update(r, db.Values{
		"code":               strings.ToUpper(strings.TrimSpace(form.Code)),
		"name":               form.Name,
		"description":        form.Description,
		"sla_days_min":       form.SLADaysMin,
		"sla_days_max":       form.SLADaysMax,
		"volumetric_divisor": form.VolumetricDivisor,
		"is_active":          form.IsActive,
		"updated_at":         time.Now(),
	}); err != nil {
		return web.Fail(err)
	}
	item, err := db.Table("service_types").Find[models.ServiceType](r, id)
	if err != nil {
		return web.Fail(err)
	}
	return web.JSON(map[string]any{"service": item})
}

// --- Tariffs ---

func ListTariffs(r *web.Request) *web.Response {
	p := parsePage(r, 15)
	where := "WHERE 1=1"
	args := []any{}
	qs := r.URL.Query()
	if orig := strings.TrimSpace(qs.Get("origin_branch_id")); orig != "" {
		where += " AND t.origin_branch_id = ?"
		args = append(args, orig)
	}
	if dest := strings.TrimSpace(qs.Get("destination_branch_id")); dest != "" {
		where += " AND t.destination_branch_id = ?"
		args = append(args, dest)
	}
	if svcID := strings.TrimSpace(qs.Get("service_type_id")); svcID != "" {
		where += " AND t.service_type_id = ?"
		args = append(args, svcID)
	}
	if search := strings.TrimSpace(qs.Get("search")); search != "" {
		like := "%" + search + "%"
		where += " AND (ob.city LIKE ? OR ob.code LIKE ? OR db2.city LIKE ? OR db2.code LIKE ? OR st.name LIKE ?)"
		args = append(args, like, like, like, like, like)
	}

	type cntRow struct {
		Total int64 `db:"total"`
	}
	cnt, err := db.SelectOne[cntRow](r, `
		SELECT COUNT(*) AS total
		FROM tariffs t
		JOIN branches ob ON ob.id = t.origin_branch_id
		JOIN branches db2 ON db2.id = t.destination_branch_id
		JOIN service_types st ON st.id = t.service_type_id
		`+where, args...)
	if err != nil {
		return web.Fail(err)
	}

	q := `
		SELECT t.*,
			ob.code AS origin_branch_code, ob.name AS origin_branch_name, ob.city AS origin_city,
			db2.code AS destination_branch_code, db2.name AS destination_branch_name, db2.city AS destination_city,
			st.code AS service_code, st.name AS service_name
		FROM tariffs t
		JOIN branches ob ON ob.id = t.origin_branch_id
		JOIN branches db2 ON db2.id = t.destination_branch_id
		JOIN service_types st ON st.id = t.service_type_id
		` + where + ` ORDER BY ob.code, db2.code, st.sla_days_min LIMIT ? OFFSET ?`

	queryArgs := append(append([]any{}, args...), p.PerPage, p.Offset)
	items, err := db.Select[models.TariffDetail](r, q, queryArgs...)
	if err != nil {
		return web.Fail(err)
	}
	return web.JSON(map[string]any{
		"tariffs": items,
		"meta":    buildMeta(p, cnt.Total),
	})
}

type TariffForm struct {
	OriginBranchID      int64   `json:"origin_branch_id"`
	DestinationBranchID int64   `json:"destination_branch_id"`
	ServiceTypeID       int64   `json:"service_type_id"`
	BasePrice           int64   `json:"base_price"`
	PricePerKg          int64   `json:"price_per_kg"`
	MinWeightKg         float64 `json:"min_weight_kg"`
	EstimatedDays       string  `json:"estimated_days"`
	IsActive            bool    `json:"is_active"`
}

func (f *TariffForm) Rules() validation.Rules {
	return validation.For(f,
		rule.Field(&f.OriginBranchID, rule.Required, rule.Min(1)),
		rule.Field(&f.DestinationBranchID, rule.Required, rule.Min(1)),
		rule.Field(&f.ServiceTypeID, rule.Required, rule.Min(1)),
		rule.Field(&f.PricePerKg, rule.Min(0)),
		rule.Field(&f.BasePrice, rule.Min(0)),
		rule.Field(&f.MinWeightKg, rule.Min(1)),
		rule.Field(&f.EstimatedDays, rule.Required),
	)
}

func CreateTariff(r *web.Request) *web.Response {
	form, err := r.Validate[TariffForm]()
	if err != nil {
		return web.Fail(err)
	}
	if form.OriginBranchID == form.DestinationBranchID {
		return web.Invalid("destination_branch_id", "Cabang asal dan tujuan harus berbeda.")
	}
	now := time.Now()
	id, err := db.Table("tariffs").InsertGetID(r, db.Values{
		"origin_branch_id":      form.OriginBranchID,
		"destination_branch_id": form.DestinationBranchID,
		"service_type_id":       form.ServiceTypeID,
		"base_price":            form.BasePrice,
		"price_per_kg":          form.PricePerKg,
		"min_weight_kg":         form.MinWeightKg,
		"estimated_days":        form.EstimatedDays,
		"is_active":             form.IsActive,
		"created_at":            now,
		"updated_at":            now,
	})
	if err != nil {
		if db.IsUniqueViolation(err) {
			return web.Invalid("service_type_id", "Tarif untuk rute dan layanan tersebut sudah terdaftar.")
		}
		return web.Fail(err)
	}
	item, err := db.Table("tariffs").Find[models.Tariff](r, id)
	if err != nil {
		return web.Fail(err)
	}
	return web.Created(map[string]any{"tariff": item})
}

func UpdateTariff(r *web.Request) *web.Response {
	id, err := r.PathInt("id")
	if err != nil {
		return web.Abort(http.StatusBadRequest)
	}
	form, err := r.Validate[TariffForm]()
	if err != nil {
		return web.Fail(err)
	}
	if _, err := db.Table("tariffs").Where("id", "=", id).Update(r, db.Values{
		"origin_branch_id":      form.OriginBranchID,
		"destination_branch_id": form.DestinationBranchID,
		"service_type_id":       form.ServiceTypeID,
		"base_price":            form.BasePrice,
		"price_per_kg":          form.PricePerKg,
		"min_weight_kg":         form.MinWeightKg,
		"estimated_days":        form.EstimatedDays,
		"is_active":             form.IsActive,
		"updated_at":            time.Now(),
	}); err != nil {
		return web.Fail(err)
	}
	item, err := db.Table("tariffs").Find[models.Tariff](r, id)
	if err != nil {
		return web.Fail(err)
	}
	return web.JSON(map[string]any{"tariff": item})
}

func DeleteTariff(r *web.Request) *web.Response {
	id, err := r.PathInt("id")
	if err != nil {
		return web.Abort(http.StatusBadRequest)
	}
	if _, err := db.Table("tariffs").Where("id", "=", id).Delete(r); err != nil {
		return web.Fail(err)
	}
	return web.NoContent()
}

// --- Customers ---

func ListCustomers(r *web.Request) *web.Response {
	p := parsePage(r, 15)
	where := "WHERE 1=1"
	args := []any{}
	qs := r.URL.Query()
	if search := strings.TrimSpace(qs.Get("search")); search != "" {
		like := "%" + search + "%"
		where += " AND (c.name LIKE ? OR c.code LIKE ? OR c.phone LIKE ?)"
		args = append(args, like, like, like)
	}
	if ctype := strings.TrimSpace(qs.Get("type")); ctype != "" {
		where += " AND c.type = ?"
		args = append(args, ctype)
	}

	type cntRow struct {
		Total int64 `db:"total"`
	}
	cnt, err := db.SelectOne[cntRow](r, "SELECT COUNT(*) AS total FROM customers c "+where, args...)
	if err != nil {
		return web.Fail(err)
	}

	q := `
		SELECT c.*,
			COALESCE((SELECT COUNT(*) FROM shipments s WHERE s.customer_id = c.id AND s.status != 'cancelled'), 0) AS total_orders,
			COALESCE((SELECT SUM(s.total_cost - s.paid_amount) FROM shipments s WHERE s.customer_id = c.id AND s.status != 'cancelled' AND s.payment_status != 'paid'), 0) AS outstanding_balance
		FROM customers c
		` + where + ` ORDER BY c.type ASC, c.name ASC`
	queryArgs := append([]any{}, args...)
	if qs.Get("all") != "1" {
		q += " LIMIT ? OFFSET ?"
		queryArgs = append(queryArgs, p.PerPage, p.Offset)
	}

	items, err := db.Select[models.CustomerSummary](r, q, queryArgs...)
	if err != nil {
		return web.Fail(err)
	}
	return web.JSON(map[string]any{
		"customers": items,
		"meta":      buildMeta(p, cnt.Total),
	})
}

type CustomerForm struct {
	Code             string `json:"code"`
	Name             string `json:"name"`
	Type             string `json:"type"`
	ContactPerson    string `json:"contact_person"`
	Phone            string `json:"phone"`
	Email            string `json:"email"`
	Address          string `json:"address"`
	City             string `json:"city"`
	NPWP             string `json:"npwp"`
	CreditLimit      int64  `json:"credit_limit"`
	PaymentTermsDays int    `json:"payment_terms_days"`
	IsActive         bool   `json:"is_active"`
}

func (f *CustomerForm) Rules() validation.Rules {
	return validation.For(f,
		rule.Field(&f.Name, rule.Required, rule.Max(150)),
		rule.Field(&f.Type, rule.Required, rule.In("corporate", "retail")),
		rule.Field(&f.Phone, rule.Required, rule.Max(40)),
	)
}

func CreateCustomer(r *web.Request) *web.Response {
	form, err := r.Validate[CustomerForm]()
	if err != nil {
		return web.Fail(err)
	}
	code := strings.ToUpper(strings.TrimSpace(form.Code))
	if code == "" {
		cnt, err := db.Table("customers").Count(r)
		if err != nil {
			return web.Fail(err)
		}
		code = fmt.Sprintf("CUST-%03d", cnt+1)
	}
	now := time.Now()
	id, err := db.Table("customers").InsertGetID(r, db.Values{
		"code":               code,
		"name":               form.Name,
		"type":               form.Type,
		"contact_person":     form.ContactPerson,
		"phone":              form.Phone,
		"email":              form.Email,
		"address":            form.Address,
		"city":               form.City,
		"npwp":               form.NPWP,
		"credit_limit":       form.CreditLimit,
		"payment_terms_days": form.PaymentTermsDays,
		"is_active":          form.IsActive,
		"created_at":         now,
		"updated_at":         now,
	})
	if err != nil {
		if db.IsUniqueViolation(err) {
			return web.Invalid("code", "Kode pelanggan sudah digunakan.")
		}
		return web.Fail(err)
	}
	cust, err := db.Table("customers").Find[models.Customer](r, id)
	if err != nil {
		return web.Fail(err)
	}
	return web.Created(map[string]any{"customer": cust})
}

func UpdateCustomer(r *web.Request) *web.Response {
	id, err := r.PathInt("id")
	if err != nil {
		return web.Abort(http.StatusBadRequest)
	}
	form, err := r.Validate[CustomerForm]()
	if err != nil {
		return web.Fail(err)
	}
	if _, err := db.Table("customers").Where("id", "=", id).Update(r, db.Values{
		"code":               strings.ToUpper(strings.TrimSpace(form.Code)),
		"name":               form.Name,
		"type":               form.Type,
		"contact_person":     form.ContactPerson,
		"phone":              form.Phone,
		"email":              form.Email,
		"address":            form.Address,
		"city":               form.City,
		"npwp":               form.NPWP,
		"credit_limit":       form.CreditLimit,
		"payment_terms_days": form.PaymentTermsDays,
		"is_active":          form.IsActive,
		"updated_at":         time.Now(),
	}); err != nil {
		return web.Fail(err)
	}
	cust, err := db.Table("customers").Find[models.Customer](r, id)
	if err != nil {
		return web.Fail(err)
	}
	return web.JSON(map[string]any{"customer": cust})
}

func DeleteCustomer(r *web.Request) *web.Response {
	id, err := r.PathInt("id")
	if err != nil {
		return web.Abort(http.StatusBadRequest)
	}
	usedShips, err := db.Table("shipments").Where("customer_id", "=", id).Count(r)
	if err != nil {
		return web.Fail(err)
	}
	usedInvs, err := db.Table("invoices").Where("customer_id", "=", id).Count(r)
	if err != nil {
		return web.Fail(err)
	}
	if usedShips > 0 || usedInvs > 0 {
		return web.Invalid("customer", "Pelanggan sudah memiliki riwayat order atau invoice. Nonaktifkan saja.")
	}
	if _, err := db.Table("customers").Where("id", "=", id).Delete(r); err != nil {
		return web.Fail(err)
	}
	return web.NoContent()
}

// --- Company Settings ---

func GetSettings(r *web.Request) *web.Response {
	settings, err := db.Table("company_settings").First[models.CompanySetting](r)
	if err != nil {
		return web.Fail(err)
	}
	return web.JSON(map[string]any{"settings": settings})
}

type SettingsForm struct {
	CompanyName       string `json:"company_name"`
	Tagline           string `json:"tagline"`
	Description       string `json:"description"`
	Address           string `json:"address"`
	City              string `json:"city"`
	Phone             string `json:"phone"`
	Whatsapp          string `json:"whatsapp"`
	Email             string `json:"email"`
	Website           string `json:"website"`
	NPWP              string `json:"npwp"`
	BankName          string `json:"bank_name"`
	BankAccountNumber string `json:"bank_account_number"`
	BankAccountHolder string `json:"bank_account_holder"`
	VolumetricDivisor int    `json:"volumetric_divisor"`
	ResiPrefix        string `json:"resi_prefix"`
	InvoicePrefix     string `json:"invoice_prefix"`
	LogoInDocs        bool   `json:"logo_in_docs"`
}

func (f *SettingsForm) Rules() validation.Rules {
	return validation.For(f,
		rule.Field(&f.CompanyName, rule.Required, rule.Max(150)),
		rule.Field(&f.Tagline, rule.Required, rule.Max(255)),
		rule.Field(&f.VolumetricDivisor, rule.Min(1000)),
		rule.Field(&f.ResiPrefix, rule.Required, rule.Max(10)),
		rule.Field(&f.InvoicePrefix, rule.Required, rule.Max(10)),
	)
}

func UpdateSettings(r *web.Request) *web.Response {
	form, err := r.Validate[SettingsForm]()
	if err != nil {
		return web.Fail(err)
	}
	existing, err := db.Table("company_settings").First[models.CompanySetting](r)
	if err != nil {
		return web.Fail(err)
	}
	if _, err := db.Table("company_settings").Where("id", "=", existing.ID).Update(r, db.Values{
		"company_name":        form.CompanyName,
		"tagline":             form.Tagline,
		"description":         form.Description,
		"address":             form.Address,
		"city":                form.City,
		"phone":               form.Phone,
		"whatsapp":            form.Whatsapp,
		"email":               form.Email,
		"website":             form.Website,
		"npwp":                form.NPWP,
		"bank_name":           form.BankName,
		"bank_account_number": form.BankAccountNumber,
		"bank_account_holder": form.BankAccountHolder,
		"volumetric_divisor":  form.VolumetricDivisor,
		"resi_prefix":         strings.ToUpper(strings.TrimSpace(form.ResiPrefix)),
		"invoice_prefix":      strings.ToUpper(strings.TrimSpace(form.InvoicePrefix)),
		"logo_in_docs":        form.LogoInDocs,
		"updated_at":          time.Now(),
	}); err != nil {
		return web.Fail(err)
	}
	updated, err := db.Table("company_settings").Find[models.CompanySetting](r, existing.ID)
	if err != nil {
		return web.Fail(err)
	}
	return web.JSON(map[string]any{"settings": updated})
}
