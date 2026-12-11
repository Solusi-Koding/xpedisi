package seeders

import (
	"context"
	"fmt"
	"time"

	laravel "go.laravel.com"
	"go.laravel.com/db"
	"go.laravel.com/hash"

	"xpedisi/models"
	"xpedisi/services"
)

var All = []laravel.Seeder{
	{Name: "database", Run: database, WithoutEvents: true},
}

func database(ctx context.Context) error {
	now := time.Now()

	// 1. Company Settings
	existingSettings, err := db.Table("company_settings").Count(ctx)
	if err != nil {
		return err
	}
	if existingSettings == 0 {
		if err := db.Table("company_settings").Insert(ctx, db.Values{
			"company_name":        "Nusantara Xpedisi Mandiri",
			"tagline":             "Kirim Cepat, Terpantau Akurat ke Seluruh Nusantara",
			"description":         "Perusahaan jasa pengiriman darat, laut, dan kargo antar kota dengan jaringan cabang terintegrasi, tarif transparan, serta pelacakan resi real-time untuk kebutuhan retail maupun korporat.",
			"address":             "Jl. Logistik Raya No. 88, Kawasan Industri Pulogadung, Jakarta Timur",
			"city":                "Jakarta",
			"phone":               "(021) 5088-9900",
			"whatsapp":            "0811-9088-7766",
			"email":               "cs@nusantaraxpedisi.id",
			"website":             "https://nusantaraxpedisi.id",
			"npwp":                "01.234.567.8-009.000",
			"bank_name":           "Bank BCA",
			"bank_account_number": "8890-1122-3344",
			"bank_account_holder": "PT Nusantara Xpedisi Mandiri",
			"volumetric_divisor":  6000,
			"resi_prefix":         "XPD",
			"invoice_prefix":      "INV",
			"created_at":          now,
			"updated_at":          now,
		}); err != nil {
			return err
		}
	}

	// 2. Branches
	type branchSeed struct {
		Code     string
		Name     string
		City     string
		Province string
		Address  string
		Phone    string
		IsHub    bool
	}
	branchSeeds := []branchSeed{
		{Code: "JKT", Name: "Hub Pusat Jakarta", City: "Jakarta", Province: "DKI Jakarta", Address: "Jl. Logistik Raya No. 88, Jakarta Timur", Phone: "021-5088-9900", IsHub: true},
		{Code: "BDG", Name: "Cabang Bandung", City: "Bandung", Province: "Jawa Barat", Address: "Jl. Soekarno Hatta No. 412, Bandung", Phone: "022-7564-1122", IsHub: false},
		{Code: "SMG", Name: "Cabang Semarang", City: "Semarang", Province: "Jawa Tengah", Address: "Jl. Kaligawe Raya KM 6, Semarang", Phone: "024-6582-3311", IsHub: true},
		{Code: "YOG", Name: "Cabang Yogyakarta", City: "Yogyakarta", Province: "DI Yogyakarta", Address: "Jl. Ringroad Selatan No. 19, Bantul", Phone: "0274-419-882", IsHub: false},
		{Code: "SBY", Name: "Hub Timur Surabaya", City: "Surabaya", Province: "Jawa Timur", Address: "Jl. Margomulyo Indah Blok C-12, Surabaya", Phone: "031-7491-7700", IsHub: true},
		{Code: "MDN", Name: "Cabang Medan", City: "Medan", Province: "Sumatera Utara", Address: "Jl. SM Raja KM 8.5, Medan", Phone: "061-7865-440", IsHub: true},
	}

	branchIDs := map[string]int64{}
	for _, b := range branchSeeds {
		existing, err := db.Table("branches").Where("code", "=", b.Code).First[models.Branch](ctx)
		if err == nil {
			branchIDs[b.Code] = existing.ID
			continue
		}
		if !db.IsNotFound(err) {
			return err
		}
		id, err := db.Table("branches").InsertGetID(ctx, db.Values{
			"code":       b.Code,
			"name":       b.Name,
			"city":       b.City,
			"province":   b.Province,
			"address":    b.Address,
			"phone":      b.Phone,
			"is_hub":     b.IsHub,
			"is_active":  true,
			"created_at": now,
			"updated_at": now,
		})
		if err != nil {
			return err
		}
		branchIDs[b.Code] = id
	}

	// 3. Admin & Finance Users
	if err := ensureUser(ctx, "Administrator Utama", "admin@xpedisi.id", "password", "admin", branchIDs["JKT"], now); err != nil {
		return err
	}
	if err := ensureUser(ctx, "Staf Keuangan", "finance@xpedisi.id", "password", "finance", branchIDs["JKT"], now); err != nil {
		return err
	}
	if err := ensureUser(ctx, "Operator Cabang Surabaya", "ops.sby@xpedisi.id", "password", "operator", branchIDs["SBY"], now); err != nil {
		return err
	}

	// 4. Service Types
	svcSeeds := []struct {
		Code    string
		Name    string
		Desc    string
		MinDays int
		MaxDays int
		Divisor int
	}{
		{Code: "REG", Name: "Reguler Darat", Desc: "Layanan ekonomis pengiriman reguler antar kota dengan jadwal keberangkatan harian.", MinDays: 2, MaxDays: 4, Divisor: 6000},
		{Code: "EXP", Name: "Express Prioritas", Desc: "Pengiriman prioritas cepat untuk dokumen penting dan paket bernilai tinggi.", MinDays: 1, MaxDays: 2, Divisor: 6000},
		{Code: "CARGO", Name: "Kargo Besar", Desc: "Pengiriman partai besar, palet, dan barang industri mulai minimal 10 kg dengan tarif hemat.", MinDays: 3, MaxDays: 6, Divisor: 4000},
	}
	svcIDs := map[string]int64{}
	for _, s := range svcSeeds {
		existing, err := db.Table("service_types").Where("code", "=", s.Code).First[models.ServiceType](ctx)
		if err == nil {
			svcIDs[s.Code] = existing.ID
			continue
		}
		if !db.IsNotFound(err) {
			return err
		}
		id, err := db.Table("service_types").InsertGetID(ctx, db.Values{
			"code":               s.Code,
			"name":               s.Name,
			"description":        s.Desc,
			"sla_days_min":       s.MinDays,
			"sla_days_max":       s.MaxDays,
			"volumetric_divisor": s.Divisor,
			"is_active":          true,
			"created_at":         now,
			"updated_at":         now,
		})
		if err != nil {
			return err
		}
		svcIDs[s.Code] = id
	}

	// 5. Tariffs matrix across all branch pairs
	codes := []string{"JKT", "BDG", "SMG", "YOG", "SBY", "MDN"}
	basePriceByPair := func(orig, dest string) int64 {
		if orig == dest {
			return 8000
		}
		if orig == "MDN" || dest == "MDN" {
			return 24000
		}
		if (orig == "JKT" && dest == "BDG") || (orig == "BDG" && dest == "JKT") {
			return 10000
		}
		if (orig == "JKT" && (dest == "SBY" || dest == "SMG" || dest == "YOG")) ||
			((orig == "SBY" || orig == "SMG" || orig == "YOG") && dest == "JKT") {
			return 15000
		}
		return 13000
	}

	existingTariffs, err := db.Table("tariffs").Count(ctx)
	if err != nil {
		return err
	}
	if existingTariffs == 0 {
		for _, o := range codes {
			for _, d := range codes {
				if o == d {
					continue
				}
				baseReg := basePriceByPair(o, d)
				rows := []db.Values{
					{
						"origin_branch_id":      branchIDs[o],
						"destination_branch_id": branchIDs[d],
						"service_type_id":       svcIDs["REG"],
						"base_price":            baseReg,
						"price_per_kg":          baseReg - 2000,
						"min_weight_kg":         1,
						"estimated_days":        slaLabel(o, d, "REG"),
						"is_active":             true,
						"created_at":            now,
						"updated_at":            now,
					},
					{
						"origin_branch_id":      branchIDs[o],
						"destination_branch_id": branchIDs[d],
						"service_type_id":       svcIDs["EXP"],
						"base_price":            baseReg + 12000,
						"price_per_kg":          baseReg + 6000,
						"min_weight_kg":         1,
						"estimated_days":        slaLabel(o, d, "EXP"),
						"is_active":             true,
						"created_at":            now,
						"updated_at":            now,
					},
					{
						"origin_branch_id":      branchIDs[o],
						"destination_branch_id": branchIDs[d],
						"service_type_id":       svcIDs["CARGO"],
						"base_price":            (baseReg / 2) * 10,
						"price_per_kg":          baseReg / 2,
						"min_weight_kg":         10,
						"estimated_days":        slaLabel(o, d, "CARGO"),
						"is_active":             true,
						"created_at":            now,
						"updated_at":            now,
					},
				}
				if err := db.Table("tariffs").Insert(ctx, rows...); err != nil {
					return err
				}
			}
		}
	}

	// 6. Customers
	custSeeds := []struct {
		Code, Name, Type, Contact, Phone, Email, Address, City, NPWP string
		Limit                                                        int64
		Terms                                                        int
	}{
		{"CUST-001", "PT Karya Tekstil Nusantara", "corporate", "Budi Santoso", "0812-3344-5566", "logistik@karyatekstil.co.id", "Kawasan Industri Cikarang Blok B2", "Jakarta", "02.111.222.3-401.000", 50000000, 30},
		{"CUST-002", "CV Maju Elektronik", "corporate", "Siti Rahma", "0813-7788-9900", "purchasing@majuelektronik.id", "Jl. Ahmad Yani No. 144", "Surabaya", "03.444.555.6-602.000", 25000000, 14},
		{"CUST-003", "UD Pangan Sejahtera", "corporate", "Hendra Wijaya", "0815-2233-4455", "admin@pangansejahtera.com", "Jl. Magelang KM 5", "Yogyakarta", "", 15000000, 14},
		{"CUST-004", "Toko Retail Umum", "retail", "Walk-in Customer", "0811-0000-1111", "", "Counter Cabang", "Jakarta", "", 0, 0},
	}
	custIDs := map[string]int64{}
	for _, c := range custSeeds {
		existing, err := db.Table("customers").Where("code", "=", c.Code).First[models.Customer](ctx)
		if err == nil {
			custIDs[c.Code] = existing.ID
			continue
		}
		if !db.IsNotFound(err) {
			return err
		}
		id, err := db.Table("customers").InsertGetID(ctx, db.Values{
			"code":               c.Code,
			"name":               c.Name,
			"type":               c.Type,
			"contact_person":     c.Contact,
			"phone":              c.Phone,
			"email":              c.Email,
			"address":            c.Address,
			"city":               c.City,
			"npwp":               c.NPWP,
			"credit_limit":       c.Limit,
			"payment_terms_days": c.Terms,
			"is_active":          true,
			"created_at":         now,
			"updated_at":         now,
		})
		if err != nil {
			return err
		}
		custIDs[c.Code] = id
	}

	// 7. Sample Shipments, Tracking, Invoices, Payments, Expenses
	existingShips, err := db.Table("shipments").Count(ctx)
	if err != nil {
		return err
	}
	if existingShips == 0 {
		if err := seedSampleOperations(ctx, branchIDs, svcIDs, custIDs, now); err != nil {
			return err
		}
	}

	return nil
}

func slaLabel(orig, dest, svc string) string {
	longHaul := orig == "MDN" || dest == "MDN"
	switch svc {
	case "EXP":
		if longHaul {
			return "2 Hari"
		}
		return "1-2 Hari"
	case "CARGO":
		if longHaul {
			return "5-7 Hari"
		}
		return "3-5 Hari"
	default:
		if longHaul {
			return "4-5 Hari"
		}
		return "2-3 Hari"
	}
}

func ensureUser(ctx context.Context, name, email, plainPassword, role string, branchID int64, now time.Time) error {
	_, err := db.Table("users").Where("email", "=", email).First[models.User](ctx)
	if err == nil {
		return nil
	}
	if !db.IsNotFound(err) {
		return err
	}
	hashed, err := hash.Make(ctx, plainPassword)
	if err != nil {
		return err
	}
	return db.Table("users").Insert(ctx, db.Values{
		"name":       name,
		"email":      email,
		"role":       role,
		"branch_id":  branchID,
		"password":   hashed,
		"created_at": now,
		"updated_at": now,
	})
}

func seedSampleOperations(ctx context.Context, branchIDs, svcIDs, custIDs map[string]int64, now time.Time) error {
	svc := services.Services{}
	dateTag := now.Format("20060102")
	monthTag := now.Format("200601")

	type shipSpec struct {
		Resi          string
		CustCode      string
		Orig, Dest    string
		Svc           string
		SenderName    string
		SenderPhone   string
		SenderAddr    string
		ReceiverName  string
		ReceiverPhone string
		ReceiverAddr  string
		Desc          string
		Colly         int
		Weight        float64
		L, W, H       float64
		Insurance     int64
		Packing       int64
		Method        string
		PayStatus     string
		Status        string
		ReceivedBy    string
		DaysAgo       int
	}

	specs := []shipSpec{
		{
			Resi: fmt.Sprintf("XPD-%s-0001", dateTag), CustCode: "CUST-001", Orig: "JKT", Dest: "SBY", Svc: "CARGO",
			SenderName: "PT Karya Tekstil Nusantara", SenderPhone: "0812-3344-5566", SenderAddr: "Kawasan Industri Cikarang",
			ReceiverName: "Gudang Tekstil Timur", ReceiverPhone: "0812-9988-1122", ReceiverAddr: "Jl. Dupak Rukun No. 45, Surabaya",
			Desc: "12 Roll Kain Katun Premium", Colly: 12, Weight: 180, L: 120, W: 80, H: 60, Insurance: 50000, Packing: 35000,
			Method: "invoice", PayStatus: "paid", Status: "delivered", ReceivedBy: "Pak Agus (Kepala Gudang)", DaysAgo: 8,
		},
		{
			Resi: fmt.Sprintf("XPD-%s-0002", dateTag), CustCode: "CUST-001", Orig: "JKT", Dest: "BDG", Svc: "CARGO",
			SenderName: "PT Karya Tekstil Nusantara", SenderPhone: "0812-3344-5566", SenderAddr: "Kawasan Industri Cikarang",
			ReceiverName: "Garment Factory Cimahi", ReceiverPhone: "0813-4567-8899", ReceiverAddr: "Jl. Industri Cimahi No. 12",
			Desc: "8 Karung Benang Jahit", Colly: 8, Weight: 95, L: 80, W: 60, H: 50, Insurance: 25000, Packing: 20000,
			Method: "invoice", PayStatus: "unpaid", Status: "in_transit", DaysAgo: 2,
		},
		{
			Resi: fmt.Sprintf("XPD-%s-0003", dateTag), CustCode: "CUST-002", Orig: "SBY", Dest: "JKT", Svc: "EXP",
			SenderName: "CV Maju Elektronik", SenderPhone: "0813-7788-9900", SenderAddr: "Jl. Ahmad Yani No. 144, Surabaya",
			ReceiverName: "Harco Glodok Partner", ReceiverPhone: "0817-6655-4433", ReceiverAddr: "Pertokoan Glodok Blok A-18, Jakarta",
			Desc: "15 Unit Router & Switch", Colly: 3, Weight: 18, L: 50, W: 40, H: 40, Insurance: 40000, Packing: 25000,
			Method: "invoice", PayStatus: "partial", Status: "delivered", ReceivedBy: "Rina (Resepsionis)", DaysAgo: 6,
		},
		{
			Resi: fmt.Sprintf("XPD-%s-0004", dateTag), CustCode: "CUST-004", Orig: "JKT", Dest: "YOG", Svc: "REG",
			SenderName: "Andi Pratama", SenderPhone: "0856-7711-2233", SenderAddr: "Tebet Barat Dalam, Jakarta Selatan",
			ReceiverName: "Dewi Lestari", ReceiverPhone: "0857-9900-1122", ReceiverAddr: "Jl. Kaliurang KM 7, Sleman",
			Desc: "Sepatu & Perlengkapan Olahraga", Colly: 1, Weight: 3, L: 35, W: 25, H: 15, Insurance: 0, Packing: 5000,
			Method: "cash", PayStatus: "paid", Status: "delivered", ReceivedBy: "Dewi Lestari", DaysAgo: 5,
		},
		{
			Resi: fmt.Sprintf("XPD-%s-0005", dateTag), CustCode: "CUST-004", Orig: "BDG", Dest: "MDN", Svc: "EXP",
			SenderName: "Butik Paris Van Java", SenderPhone: "0821-1122-8899", SenderAddr: "Jl. Riau No. 72, Bandung",
			ReceiverName: "Medan Fashion House", ReceiverPhone: "0812-6000-7000", ReceiverAddr: "Jl. Iskandar Muda No. 108, Medan",
			Desc: "2 Dus Pakaian Jadi", Colly: 2, Weight: 12, L: 50, W: 40, H: 35, Insurance: 15000, Packing: 10000,
			Method: "transfer", PayStatus: "paid", Status: "out_for_delivery", DaysAgo: 1,
		},
		{
			Resi: fmt.Sprintf("XPD-%s-0006", dateTag), CustCode: "CUST-003", Orig: "YOG", Dest: "SMG", Svc: "REG",
			SenderName: "UD Pangan Sejahtera", SenderPhone: "0815-2233-4455", SenderAddr: "Jl. Magelang KM 5, Yogyakarta",
			ReceiverName: "Minimarket Berkah", ReceiverPhone: "0813-2500-9900", ReceiverAddr: "Jl. Pandanaran No. 55, Semarang",
			Desc: "4 Karton Kemasan Makanan", Colly: 4, Weight: 24, L: 45, W: 35, H: 30, Insurance: 0, Packing: 0,
			Method: "cod", PayStatus: "unpaid", Status: "at_destination_hub", DaysAgo: 1,
		},
		{
			Resi: fmt.Sprintf("XPD-%s-0007", dateTag), CustCode: "CUST-004", Orig: "JKT", Dest: "SMG", Svc: "REG",
			SenderName: "Rizky Ramadhan", SenderPhone: "0812-8899-0011", SenderAddr: "Kelapa Gading, Jakarta Utara",
			ReceiverName: "Fajar Nugroho", ReceiverPhone: "0819-0011-2233", ReceiverAddr: "Tembalang, Semarang",
			Desc: "Sparepart Motor", Colly: 1, Weight: 6, L: 30, W: 25, H: 20, Insurance: 5000, Packing: 10000,
			Method: "cash", PayStatus: "paid", Status: "picked_up", DaysAgo: 0,
		},
	}

	var inv1ShipIDs []int64
	var inv1Total int64
	var inv2ShipIDs []int64
	var inv2Total int64
	paySeq := 1

	for _, sp := range specs {
		createdAt := now.AddDate(0, 0, -sp.DaysAgo)
		svcID := svcIDs[sp.Svc]
		quotes, err := svc.QuoteTariffs(ctx, branchIDs[sp.Orig], branchIDs[sp.Dest], &svcID, sp.Weight, sp.L, sp.W, sp.H)
		if err != nil {
			return err
		}
		var volW, chgW float64
		var shipCost int64
		if len(quotes) > 0 {
			volW = quotes[0].VolumetricWeightKg
			chgW = quotes[0].ChargeableWeightKg
			shipCost = quotes[0].TotalShippingCost
		}
		totalCost := shipCost + sp.Insurance + sp.Packing
		var paidAmount int64
		var paidAt *time.Time
		if sp.PayStatus == "paid" {
			paidAmount = totalCost
			t := createdAt
			paidAt = &t
		} else if sp.PayStatus == "partial" {
			paidAmount = totalCost / 2
			t := createdAt
			paidAt = &t
		}
		var deliveredAt *time.Time
		if sp.Status == "delivered" {
			t := createdAt.Add(36 * time.Hour)
			deliveredAt = &t
		}
		curBranch := branchIDs[sp.Orig]
		if sp.Status == "in_transit" {
			curBranch = branchIDs["SMG"]
		} else if sp.Status == "at_destination_hub" || sp.Status == "out_for_delivery" || sp.Status == "delivered" {
			curBranch = branchIDs[sp.Dest]
		}

		shipID, err := db.Table("shipments").InsertGetID(ctx, db.Values{
			"tracking_number":       sp.Resi,
			"customer_id":           custIDs[sp.CustCode],
			"origin_branch_id":      branchIDs[sp.Orig],
			"destination_branch_id": branchIDs[sp.Dest],
			"current_branch_id":     curBranch,
			"service_type_id":       svcID,
			"sender_name":           sp.SenderName,
			"sender_phone":          sp.SenderPhone,
			"sender_address":        sp.SenderAddr,
			"receiver_name":         sp.ReceiverName,
			"receiver_phone":        sp.ReceiverPhone,
			"receiver_address":      sp.ReceiverAddr,
			"item_description":      sp.Desc,
			"colly_count":           sp.Colly,
			"actual_weight_kg":      sp.Weight,
			"length_cm":             sp.L,
			"width_cm":              sp.W,
			"height_cm":             sp.H,
			"volumetric_weight_kg":  volW,
			"chargeable_weight_kg":  chgW,
			"shipping_cost":         shipCost,
			"insurance_cost":        sp.Insurance,
			"packing_cost":          sp.Packing,
			"discount_amount":       0,
			"total_cost":            totalCost,
			"payment_method":        sp.Method,
			"payment_status":        sp.PayStatus,
			"paid_amount":           paidAmount,
			"paid_at":               paidAt,
			"status":                sp.Status,
			"received_by":           sp.ReceivedBy,
			"delivered_at":          deliveredAt,
			"notes":                 "",
			"created_at":            createdAt,
			"updated_at":            createdAt,
		})
		if err != nil {
			return err
		}

		if err := seedTrackingTimeline(ctx, shipID, branchIDs, sp.Orig, sp.Dest, sp.Status, sp.ReceivedBy, createdAt); err != nil {
			return err
		}

		if sp.Method == "invoice" && sp.CustCode == "CUST-001" && sp.PayStatus == "paid" {
			inv1ShipIDs = append(inv1ShipIDs, shipID)
			inv1Total += totalCost
		}
		if sp.Method == "invoice" && sp.CustCode == "CUST-002" {
			inv2ShipIDs = append(inv2ShipIDs, shipID)
			inv2Total += totalCost
		}

		// Direct payment rows for non-invoice paid orders
		if sp.Method != "invoice" && paidAmount > 0 {
			if err := db.Table("payments").Insert(ctx, db.Values{
				"payment_number": fmt.Sprintf("PAY-%s-%04d", monthTag, paySeq),
				"shipment_id":    shipID,
				"customer_id":    custIDs[sp.CustCode],
				"branch_id":      branchIDs[sp.Orig],
				"amount":         paidAmount,
				"method":         sp.Method,
				"reference_no":   fmt.Sprintf("REF-%s", sp.Resi),
				"payment_date":   createdAt.Format("2006-01-02"),
				"notes":          "Pembayaran langsung order " + sp.Resi,
				"created_at":     createdAt,
				"updated_at":     createdAt,
			}); err != nil {
				return err
			}
			paySeq++
		}
	}

	// Create sample corporate invoices
	if len(inv1ShipIDs) > 0 {
		inv1ID, err := db.Table("invoices").InsertGetID(ctx, db.Values{
			"invoice_number": fmt.Sprintf("INV-%s-0001", monthTag),
			"customer_id":    custIDs["CUST-001"],
			"issue_date":     now.AddDate(0, 0, -7).Format("2006-01-02"),
			"due_date":       now.AddDate(0, 0, 23).Format("2006-01-02"),
			"subtotal":       inv1Total,
			"total_amount":   inv1Total,
			"paid_amount":    inv1Total,
			"status":         "paid",
			"notes":          "Tagihan pengiriman kontrak PT Karya Tekstil Nusantara",
			"created_at":     now.AddDate(0, 0, -7),
			"updated_at":     now.AddDate(0, 0, -5),
		})
		if err != nil {
			return err
		}
		for _, sid := range inv1ShipIDs {
			if _, err := db.Table("shipments").Where("id", "=", sid).Update(ctx, db.Values{"invoice_id": inv1ID}); err != nil {
				return err
			}
		}
		if err := db.Table("payments").Insert(ctx, db.Values{
			"payment_number": fmt.Sprintf("PAY-%s-%04d", monthTag, paySeq),
			"invoice_id":     inv1ID,
			"customer_id":    custIDs["CUST-001"],
			"branch_id":      branchIDs["JKT"],
			"amount":         inv1Total,
			"method":         "transfer",
			"reference_no":   "BCA-8821990",
			"payment_date":   now.AddDate(0, 0, -5).Format("2006-01-02"),
			"notes":          "Pelunasan invoice korporat",
			"created_at":     now.AddDate(0, 0, -5),
			"updated_at":     now.AddDate(0, 0, -5),
		}); err != nil {
			return err
		}
		paySeq++
	}

	if len(inv2ShipIDs) > 0 {
		inv2Paid := inv2Total / 2
		inv2ID, err := db.Table("invoices").InsertGetID(ctx, db.Values{
			"invoice_number": fmt.Sprintf("INV-%s-0002", monthTag),
			"customer_id":    custIDs["CUST-002"],
			"issue_date":     now.AddDate(0, 0, -6).Format("2006-01-02"),
			"due_date":       now.AddDate(0, 0, -1).Format("2006-01-02"),
			"subtotal":       inv2Total,
			"total_amount":   inv2Total,
			"paid_amount":    inv2Paid,
			"status":         "partial",
			"notes":          "Tagihan termin 14 hari CV Maju Elektronik",
			"created_at":     now.AddDate(0, 0, -6),
			"updated_at":     now.AddDate(0, 0, -2),
		})
		if err != nil {
			return err
		}
		for _, sid := range inv2ShipIDs {
			if _, err := db.Table("shipments").Where("id", "=", sid).Update(ctx, db.Values{"invoice_id": inv2ID}); err != nil {
				return err
			}
		}
		if err := db.Table("payments").Insert(ctx, db.Values{
			"payment_number": fmt.Sprintf("PAY-%s-%04d", monthTag, paySeq),
			"invoice_id":     inv2ID,
			"customer_id":    custIDs["CUST-002"],
			"branch_id":      branchIDs["SBY"],
			"amount":         inv2Paid,
			"method":         "transfer",
			"reference_no":   "DP-INV-0002",
			"payment_date":   now.AddDate(0, 0, -2).Format("2006-01-02"),
			"notes":          "Pembayaran termin 1 (50%)",
			"created_at":     now.AddDate(0, 0, -2),
			"updated_at":     now.AddDate(0, 0, -2),
		}); err != nil {
			return err
		}
	}

	// Operational expenses
	expenseSeeds := []struct {
		Number, Branch, Cat, Desc, Method, Ref string
		Amount                                 int64
		DaysAgo                                int
	}{
		{fmt.Sprintf("EXP-%s-0001", monthTag), "JKT", "fuel", "BBM Solar Truk Fuso Linehaul JKT-SBY", "cash", "STRUK-BBM-01", 850000, 7},
		{fmt.Sprintf("EXP-%s-0002", monthTag), "JKT", "toll_parking", "E-Toll Trans Jawa Pulang Pergi", "transfer", "ETOLL-9921", 425000, 6},
		{fmt.Sprintf("EXP-%s-0003", monthTag), "SBY", "courier_commission", "Insentif Kurir Pengantaran Area Surabaya", "cash", "KMS-SBY-01", 320000, 4},
		{fmt.Sprintf("EXP-%s-0004", monthTag), "BDG", "packaging", "Pembelian Lakban, Bubble Wrap & Karung", "cash", "NOTA-PKG-11", 190000, 3},
		{fmt.Sprintf("EXP-%s-0005", monthTag), "JKT", "vehicle_maintenance", "Ganti Oli & Cek Rem Armada Box", "transfer", "BENGKEL-204", 650000, 2},
	}
	for _, ex := range expenseSeeds {
		dt := now.AddDate(0, 0, -ex.DaysAgo)
		if err := db.Table("expenses").Insert(ctx, db.Values{
			"expense_number": ex.Number,
			"branch_id":      branchIDs[ex.Branch],
			"category":       ex.Cat,
			"description":    ex.Desc,
			"amount":         ex.Amount,
			"expense_date":   dt.Format("2006-01-02"),
			"payment_method": ex.Method,
			"reference_no":   ex.Ref,
			"created_at":     dt,
			"updated_at":     dt,
		}); err != nil {
			return err
		}
	}

	return nil
}

func seedTrackingTimeline(ctx context.Context, shipID int64, branchIDs map[string]int64, orig, dest, finalStatus, receivedBy string, baseTime time.Time) error {
	steps := []struct {
		Status string
		Branch string
		Loc    string
		Desc   string
		Hours  int
	}{
		{"booked", orig, fmt.Sprintf("Counter %s", orig), "Order dibuat & paket diterima di counter asal", 0},
	}
	if finalStatus != "booked" {
		steps = append(steps, struct {
			Status string
			Branch string
			Loc    string
			Desc   string
			Hours  int
		}{"picked_up", orig, fmt.Sprintf("Gudang %s", orig), "Paket selesai manifest & siap diberangkatkan", 3})
	}
	if finalStatus == "in_transit" || finalStatus == "at_destination_hub" || finalStatus == "out_for_delivery" || finalStatus == "delivered" {
		steps = append(steps, struct {
			Status string
			Branch string
			Loc    string
			Desc   string
			Hours  int
		}{"in_transit", "SMG", "Hub Transit Semarang", "Paket dalam perjalanan linehaul menuju kota tujuan", 12})
	}
	if finalStatus == "at_destination_hub" || finalStatus == "out_for_delivery" || finalStatus == "delivered" {
		steps = append(steps, struct {
			Status string
			Branch string
			Loc    string
			Desc   string
			Hours  int
		}{"at_destination_hub", dest, fmt.Sprintf("Cabang Tujuan %s", dest), "Paket tiba di cabang tujuan & proses sortir", 24})
	}
	if finalStatus == "out_for_delivery" || finalStatus == "delivered" {
		steps = append(steps, struct {
			Status string
			Branch string
			Loc    string
			Desc   string
			Hours  int
		}{"out_for_delivery", dest, fmt.Sprintf("Kurir %s", dest), "Kurir sedang mengantarkan paket ke alamat penerima", 30})
	}
	if finalStatus == "delivered" {
		steps = append(steps, struct {
			Status string
			Branch string
			Loc    string
			Desc   string
			Hours  int
		}{"delivered", dest, fmt.Sprintf("Alamat Penerima (%s)", dest), "Paket telah diterima oleh: " + receivedBy, 36})
	}

	for _, st := range steps {
		t := baseTime.Add(time.Duration(st.Hours) * time.Hour)
		if err := db.Table("shipment_trackings").Insert(ctx, db.Values{
			"shipment_id":     shipID,
			"branch_id":       branchIDs[st.Branch],
			"status":          st.Status,
			"location":        st.Loc,
			"description":     st.Desc,
			"updated_by_name": "Sistem Operasional",
			"tracked_at":      t,
			"created_at":      t,
			"updated_at":      t,
		}); err != nil {
			return err
		}
	}
	return nil
}
