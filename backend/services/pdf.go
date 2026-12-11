package services

import (
	"bytes"
	"fmt"
	"image"
	_ "image/gif"
	_ "image/jpeg"
	_ "image/png"
	"os"
	"path/filepath"
	"strings"
	"time"

	"github.com/boombuler/barcode/qr"
	"github.com/go-pdf/fpdf"
	"github.com/go-pdf/fpdf/contrib/barcode"

	"xpedisi/models"
)

func formatIDRPDF(n int64) string {
	neg := n < 0
	if neg {
		n = -n
	}
	s := fmt.Sprintf("%d", n)
	var out []byte
	for i, c := range s {
		if i > 0 && (len(s)-i)%3 == 0 {
			out = append(out, '.')
		}
		out = append(out, byte(c))
	}
	if neg {
		return "-Rp " + string(out)
	}
	return "Rp " + string(out)
}

func sanitizePDFText(s string) string {
	replacer := strings.NewReplacer(
		"\u2013", "-",
		"\u2014", "-",
		"\u2192", "->",
		"\u00d7", "x",
		"\u2022", "|",
		"\u2018", "'",
		"\u2019", "'",
		"\u201c", "\"",
		"\u201d", "\"",
		"\u00a0", " ",
		"\u2605", "*",
	)
	replaced := replacer.Replace(strings.TrimSpace(s))
	var b strings.Builder
	b.Grow(len(replaced))
	for _, r := range replaced {
		if r >= 32 && r <= 126 {
			b.WriteRune(r)
		} else if r == '\n' || r == '\r' || r == '\t' {
			b.WriteRune(' ')
		}
	}
	return strings.TrimSpace(b.String())
}

func safeStr(s, fallback string) string {
	s = sanitizePDFText(s)
	if s == "" {
		return sanitizePDFText(fallback)
	}
	return s
}

func truncateRunes(s string, max int) string {
	r := []rune(sanitizePDFText(s))
	if len(r) <= max {
		return string(r)
	}
	if max <= 3 {
		return string(r[:max])
	}
	return string(r[:max-3]) + "..."
}

func pdfBytes(pdf *fpdf.Fpdf) ([]byte, error) {
	var buf bytes.Buffer
	if err := pdf.Output(&buf); err != nil {
		return nil, err
	}
	return buf.Bytes(), nil
}

// drawBrandLogoPDF draws custom uploaded raster logo (if PNG/JPG/GIF) or Nusantara Xpedisi's vector freight emblem when LogoInDocs is enabled.
func drawBrandLogoPDF(pdf *fpdf.Fpdf, company models.CompanySetting, x, y, size float64) float64 {
	if !company.LogoInDocs {
		return 0
	}

	if strings.HasPrefix(company.LogoURL, "/api/public/media/brand/") {
		filename := filepath.Base(company.LogoURL)
		ext := strings.ToLower(filepath.Ext(filename))
		imgType := ""
		switch ext {
		case ".png":
			imgType = "PNG"
		case ".jpg", ".jpeg":
			imgType = "JPG"
		case ".gif":
			imgType = "GIF"
		}
		if imgType != "" {
			if data, err := os.ReadFile(filepath.Join("storage", "uploads", "brand", filename)); err == nil {
				if _, _, cfgErr := image.DecodeConfig(bytes.NewReader(data)); cfgErr == nil {
					if pdf.GetImageInfo("brand_logo") == nil {
						pdf.RegisterImageOptionsReader("brand_logo", fpdf.ImageOptions{ImageType: imgType, ReadDpi: true}, bytes.NewReader(data))
					}
					if !pdf.Err() {
						pdf.SetFillColor(255, 255, 255)
						pdf.Rect(x, y, size, size, "F")
						pdf.ImageOptions("brand_logo", x+0.4, y+0.4, size-0.8, size-0.8, false, fpdf.ImageOptions{ImageType: imgType}, 0, "")
						return size + 2.8
					}
				}
			}
		}
	}

	// Default vector emblem: Vermilion tile + Ink border + White isometric/express arrow
	pdf.SetFillColor(255, 77, 28)
	pdf.SetDrawColor(255, 255, 255)
	pdf.SetLineWidth(0.3)
	pdf.Rect(x, y, size, size, "DF")

	pdf.SetFillColor(255, 255, 255)
	pdf.Polygon([]fpdf.PointType{
		{X: x + size*0.20, Y: y + size*0.26},
		{X: x + size*0.54, Y: y + size*0.26},
		{X: x + size*0.78, Y: y + size*0.50},
		{X: x + size*0.54, Y: y + size*0.74},
		{X: x + size*0.20, Y: y + size*0.74},
		{X: x + size*0.44, Y: y + size*0.50},
	}, "F")

	pdf.SetFillColor(13, 19, 33)
	pdf.Rect(x+size*0.18, y+size*0.43, size*0.18, size*0.14, "F")

	return size + 2.8
}

// BuildShippingLabelsPDF builds either 100x150mm thermal courier labels ("label") or A5 landscape waybills ("a5").
func BuildShippingLabelsPDF(company models.CompanySetting, shipments []models.ShipmentDetail, baseURL, format string) ([]byte, error) {
	if format == "a5" {
		return buildA5WaybillsPDF(company, shipments, baseURL)
	}
	return buildThermalLabelsPDF(company, shipments, baseURL)
}

func buildThermalLabelsPDF(company models.CompanySetting, shipments []models.ShipmentDetail, baseURL string) ([]byte, error) {
	pdf := fpdf.NewCustom(&fpdf.InitType{
		OrientationStr: "P",
		UnitStr:        "mm",
		Size:           fpdf.SizeType{Wd: 100, Ht: 150},
	})
	pdf.SetMargins(4, 4, 4)
	pdf.SetAutoPageBreak(false, 4)

	for _, s := range shipments {
		pdf.AddPage()

		// Outer border
		pdf.SetDrawColor(13, 19, 33)
		pdf.SetLineWidth(0.5)
		pdf.Rect(4, 4, 92, 142, "D")

		// Header bar: Company left + Service badge right
		pdf.SetFillColor(13, 19, 33)
		pdf.Rect(4, 4, 68, 12, "F")
		logoShift := drawBrandLogoPDF(pdf, company, 5.5, 5.5, 9)
		pdf.SetTextColor(255, 255, 255)
		pdf.SetFont("Helvetica", "B", 9.5)
		pdf.SetXY(6+logoShift, 5.5)
		pdf.CellFormat(64-logoShift, 5, strings.ToUpper(safeStr(company.CompanyName, "NUSANTARA XPEDISI")), "", 0, "L", false, 0, "")
		pdf.SetFont("Helvetica", "", 6.5)
		pdf.SetXY(6+logoShift, 10.5)
		pdf.CellFormat(64-logoShift, 4, safeStr(company.Phone, "")+"  |  "+safeStr(company.Website, "nusantaraxpedisi.id"), "", 0, "L", false, 0, "")

		// Service Badge in Signal Vermilion
		pdf.SetFillColor(255, 77, 28)
		pdf.Rect(72, 4, 24, 12, "F")
		pdf.SetTextColor(255, 255, 255)
		pdf.SetFont("Helvetica", "B", 12)
		pdf.SetXY(72, 5.5)
		pdf.CellFormat(24, 6, strings.ToUpper(safeStr(s.ServiceCode, "REG")), "", 0, "C", false, 0, "")
		pdf.SetFont("Helvetica", "", 6)
		pdf.SetXY(72, 11.2)
		pdf.CellFormat(24, 3.5, "LAYANAN", "", 0, "C", false, 0, "")

		// Barcode Code128 + Tracking Number
		pdf.SetTextColor(13, 19, 33)
		key128 := barcode.RegisterCode128(pdf, s.TrackingNumber)
		barcode.Barcode(pdf, key128, 10, 18.5, 80, 13, false)
		pdf.SetFont("Courier", "B", 12.5)
		pdf.SetXY(4, 32.5)
		pdf.CellFormat(92, 6, s.TrackingNumber, "", 0, "C", false, 0, "")

		// Routing Matrix Banner (ORIGIN -> DEST)
		pdf.SetLineWidth(0.35)
		pdf.SetFillColor(246, 244, 239)
		pdf.Rect(4, 40, 92, 17, "DF")
		pdf.Line(37, 40, 37, 57)
		pdf.Line(70, 40, 70, 57)

		pdf.SetFont("Helvetica", "", 6.5)
		pdf.SetTextColor(90, 96, 110)
		pdf.SetXY(5.5, 41)
		pdf.CellFormat(30, 3.5, "ASAL / ORIGIN", "", 0, "C", false, 0, "")
		pdf.SetXY(38.5, 41)
		pdf.CellFormat(30, 3.5, "TUJUAN / DEST", "", 0, "C", false, 0, "")
		pdf.SetXY(71, 41)
		pdf.CellFormat(24, 3.5, "KOLI / BERAT", "", 0, "C", false, 0, "")

		pdf.SetTextColor(13, 19, 33)
		pdf.SetFont("Helvetica", "B", 15)
		pdf.SetXY(5.5, 44.5)
		pdf.CellFormat(30, 7, s.OriginBranchCode, "", 0, "C", false, 0, "")
		pdf.SetXY(38.5, 44.5)
		pdf.CellFormat(30, 7, s.DestinationBranchCode, "", 0, "C", false, 0, "")
		pdf.SetFont("Helvetica", "B", 9.5)
		pdf.SetXY(71, 45)
		pdf.CellFormat(24, 5, fmt.Sprintf("%d Koli", s.CollyCount), "", 0, "C", false, 0, "")

		pdf.SetFont("Helvetica", "", 7)
		pdf.SetTextColor(60, 65, 78)
		pdf.SetXY(5.5, 51.5)
		pdf.CellFormat(30, 4, safeStr(s.OriginCity, s.OriginBranchName), "", 0, "C", false, 0, "")
		pdf.SetXY(38.5, 51.5)
		pdf.CellFormat(30, 4, safeStr(s.DestinationCity, s.DestinationBranchName), "", 0, "C", false, 0, "")
		pdf.SetFont("Helvetica", "B", 8)
		pdf.SetXY(71, 50.5)
		pdf.CellFormat(24, 5, fmt.Sprintf("%.1f kg", s.ChargeableWeightKg), "", 0, "C", false, 0, "")

		// Consignee / Penerima (prominent)
		pdf.SetTextColor(13, 19, 33)
		pdf.SetFont("Helvetica", "B", 7)
		pdf.SetXY(6, 59)
		pdf.CellFormat(88, 4, "PENERIMA / CONSIGNEE:", "", 0, "L", false, 0, "")
		pdf.SetFont("Helvetica", "B", 10.5)
		pdf.SetXY(6, 63)
		pdf.CellFormat(56, 5, s.ReceiverName, "", 0, "L", false, 0, "")
		pdf.SetFont("Courier", "B", 9)
		pdf.SetXY(62, 63)
		pdf.CellFormat(32, 5, s.ReceiverPhone, "", 0, "R", false, 0, "")
		pdf.SetFont("Helvetica", "", 8.2)
		pdf.SetXY(6, 68.5)
		pdf.MultiCell(88, 4, s.ReceiverAddress, "", "L", false)

		// Divider
		pdf.Line(4, 83, 96, 83)

		// Shipper / Pengirim
		pdf.SetFont("Helvetica", "B", 7)
		pdf.SetTextColor(90, 96, 110)
		pdf.SetXY(6, 84.5)
		pdf.CellFormat(88, 4, "PENGIRIM / SHIPPER:", "", 0, "L", false, 0, "")
		pdf.SetTextColor(13, 19, 33)
		pdf.SetFont("Helvetica", "B", 8.5)
		pdf.SetXY(6, 88.5)
		pdf.CellFormat(56, 4.5, s.SenderName, "", 0, "L", false, 0, "")
		pdf.SetFont("Courier", "", 8)
		pdf.SetXY(62, 88.5)
		pdf.CellFormat(32, 4.5, s.SenderPhone, "", 0, "R", false, 0, "")
		pdf.SetFont("Helvetica", "", 7.5)
		pdf.SetXY(6, 93)
		pdf.MultiCell(88, 3.6, s.SenderAddress, "", "L", false)

		// Payment & Item Strip
		pdf.Line(4, 103, 96, 103)
		pdf.SetFont("Helvetica", "B", 7)
		pdf.SetTextColor(90, 96, 110)
		pdf.SetXY(6, 104.5)
		pdf.CellFormat(50, 3.5, "ISI PAKET / DESKRIPSI:", "", 0, "L", false, 0, "")
		pdf.SetTextColor(13, 19, 33)
		pdf.SetFont("Helvetica", "", 8)
		pdf.SetXY(6, 108.5)
		pdf.MultiCell(50, 3.8, s.ItemDescription, "", "L", false)

		// COD / Payment Highlight Box
		if strings.EqualFold(s.PaymentMethod, "cod") && s.PaymentStatus != "paid" {
			pdf.SetFillColor(13, 19, 33)
			pdf.Rect(58, 104, 36, 16, "F")
			pdf.SetTextColor(255, 107, 66)
			pdf.SetFont("Helvetica", "B", 7.5)
			pdf.SetXY(58, 105.5)
			pdf.CellFormat(36, 4, "TAGIH COD", "", 0, "C", false, 0, "")
			pdf.SetTextColor(255, 255, 255)
			pdf.SetFont("Helvetica", "B", 9.5)
			pdf.SetXY(58, 110.5)
			pdf.CellFormat(36, 6, formatIDRPDF(s.TotalCost-s.PaidAmount), "", 0, "C", false, 0, "")
		} else {
			pdf.SetFillColor(246, 244, 239)
			pdf.Rect(58, 104, 36, 16, "DF")
			pdf.SetTextColor(13, 19, 33)
			pdf.SetFont("Helvetica", "B", 7.5)
			pdf.SetXY(58, 105.5)
			pdf.CellFormat(36, 4, strings.ToUpper(s.PaymentMethod)+" ("+strings.ToUpper(s.PaymentStatus)+")", "", 0, "C", false, 0, "")
			pdf.SetFont("Helvetica", "B", 9)
			pdf.SetXY(58, 110.5)
			pdf.CellFormat(36, 6, formatIDRPDF(s.TotalCost), "", 0, "C", false, 0, "")
		}

		// Footer QR Code + Tracking + POD
		pdf.Line(4, 122, 96, 122)
		trackURL := strings.TrimRight(baseURL, "/") + "/tracking/" + s.TrackingNumber
		keyQR := barcode.RegisterQR(pdf, trackURL, qr.M, qr.Auto)
		barcode.Barcode(pdf, keyQR, 6, 124, 19, 19, false)

		pdf.SetTextColor(13, 19, 33)
		pdf.SetFont("Helvetica", "B", 7.5)
		pdf.SetXY(27, 124.5)
		pdf.CellFormat(67, 4, "Scan QR untuk lacak status paket", "", 0, "L", false, 0, "")
		pdf.SetFont("Helvetica", "", 7)
		pdf.SetTextColor(90, 96, 110)
		pdf.SetXY(27, 129)
		pdf.CellFormat(67, 4, fmt.Sprintf("Tgl Order: %s  |  Layanan: %s", s.CreatedAt.Format("02/01/2006 15:04"), s.ServiceName), "", 0, "L", false, 0, "")
		pdf.SetXY(27, 134)
		pdf.CellFormat(67, 4, "Penerima (Nama & TTD): ___________________________", "", 0, "L", false, 0, "")
		pdf.SetXY(27, 139)
		pdf.CellFormat(67, 4, "Catatan: "+safeStr(s.Notes, "-"), "", 0, "L", false, 0, "")
	}

	return pdfBytes(pdf)
}

func buildA5WaybillsPDF(company models.CompanySetting, shipments []models.ShipmentDetail, baseURL string) ([]byte, error) {
	pdf := fpdf.New("L", "mm", "A5", "") // 210 x 148 mm
	pdf.SetMargins(8, 8, 8)
	pdf.SetAutoPageBreak(false, 8)

	for _, s := range shipments {
		pdf.AddPage()

		// Outer frame
		pdf.SetDrawColor(13, 19, 33)
		pdf.SetLineWidth(0.4)
		pdf.Rect(8, 8, 194, 132, "D")

		// Top dark header
		pdf.SetFillColor(13, 19, 33)
		pdf.Rect(8, 8, 194, 15, "F")
		logoShift := drawBrandLogoPDF(pdf, company, 10.5, 10, 11)
		pdf.SetTextColor(255, 255, 255)
		pdf.SetFont("Helvetica", "B", 11)
		pdf.SetXY(11+logoShift, 10)
		pdf.CellFormat(110-logoShift, 5.5, strings.ToUpper(safeStr(company.CompanyName, "NUSANTARA XPEDISI MANDIRI")), "", 0, "L", false, 0, "")
		pdf.SetFont("Helvetica", "", 7.5)
		pdf.SetXY(11+logoShift, 16)
		pdf.CellFormat(110-logoShift, 4, safeStr(company.Address, "")+"  |  "+safeStr(company.Phone, ""), "", 0, "L", false, 0, "")

		// Right title badge
		pdf.SetFillColor(255, 77, 28)
		pdf.Rect(142, 8, 60, 15, "F")
		pdf.SetFont("Helvetica", "B", 11)
		pdf.SetXY(142, 10)
		pdf.CellFormat(60, 5.5, "SURAT JALAN / RESI", "", 0, "C", false, 0, "")
		pdf.SetFont("Courier", "B", 9.5)
		pdf.SetXY(142, 16)
		pdf.CellFormat(60, 4.5, s.TrackingNumber, "", 0, "C", false, 0, "")

		// Barcode + Route summary row
		pdf.SetTextColor(13, 19, 33)
		key128 := barcode.RegisterCode128(pdf, s.TrackingNumber)
		barcode.Barcode(pdf, key128, 11, 26, 68, 10, false)

		pdf.SetFillColor(246, 244, 239)
		pdf.Rect(83, 25, 116, 12, "DF")
		pdf.SetFont("Helvetica", "B", 10)
		pdf.SetXY(85, 26.5)
		pdf.CellFormat(112, 5, fmt.Sprintf("%s (%s)   --->   %s (%s)   |   %s", s.OriginCity, s.OriginBranchCode, s.DestinationCity, s.DestinationBranchCode, s.ServiceName), "", 0, "L", false, 0, "")
		pdf.SetFont("Helvetica", "", 7.5)
		pdf.SetXY(85, 31.8)
		pdf.CellFormat(112, 4, fmt.Sprintf("Tanggal: %s   |   Pembayaran: %s (%s)", s.CreatedAt.Format("02 Jan 2006 15:04"), strings.ToUpper(s.PaymentMethod), strings.ToUpper(s.PaymentStatus)), "", 0, "L", false, 0, "")

		// Shipper & Consignee Boxes
		pdf.Rect(11, 40, 92, 32, "D")
		pdf.Rect(107, 40, 92, 32, "D")
		pdf.SetFont("Helvetica", "B", 7.5)
		pdf.SetTextColor(90, 96, 110)
		pdf.SetXY(13, 41.5)
		pdf.CellFormat(88, 4, "PENGIRIM (SHIPPER)", "", 0, "L", false, 0, "")
		pdf.SetXY(109, 41.5)
		pdf.CellFormat(88, 4, "PENERIMA (CONSIGNEE)", "", 0, "L", false, 0, "")

		pdf.SetTextColor(13, 19, 33)
		pdf.SetFont("Helvetica", "B", 9.5)
		pdf.SetXY(13, 46)
		pdf.CellFormat(88, 5, s.SenderName+"  ("+s.SenderPhone+")", "", 0, "L", false, 0, "")
		pdf.SetXY(109, 46)
		pdf.CellFormat(88, 5, s.ReceiverName+"  ("+s.ReceiverPhone+")", "", 0, "L", false, 0, "")

		pdf.SetFont("Helvetica", "", 8)
		pdf.SetXY(13, 52)
		pdf.MultiCell(88, 4, s.SenderAddress, "", "L", false)
		pdf.SetXY(109, 52)
		pdf.MultiCell(88, 4, s.ReceiverAddress, "", "L", false)

		// Payload & Cost Table
		pdf.SetFillColor(13, 19, 33)
		pdf.SetTextColor(255, 255, 255)
		pdf.SetFont("Helvetica", "B", 7.5)
		pdf.SetXY(11, 75)
		pdf.CellFormat(62, 6, "Deskripsi Barang", "1", 0, "L", true, 0, "")
		pdf.CellFormat(16, 6, "Koli", "1", 0, "C", true, 0, "")
		pdf.CellFormat(24, 6, "Berat Tagih", "1", 0, "C", true, 0, "")
		pdf.CellFormat(22, 6, "Ongkir", "1", 0, "R", true, 0, "")
		pdf.CellFormat(20, 6, "Asuransi", "1", 0, "R", true, 0, "")
		pdf.CellFormat(20, 6, "Packing", "1", 0, "R", true, 0, "")
		pdf.CellFormat(24, 6, "TOTAL BIAYA", "1", 1, "R", true, 0, "")

		pdf.SetTextColor(13, 19, 33)
		pdf.SetFont("Helvetica", "", 8)
		pdf.SetX(11)
		pdf.CellFormat(62, 8, s.ItemDescription, "1", 0, "L", false, 0, "")
		pdf.CellFormat(16, 8, fmt.Sprintf("%d", s.CollyCount), "1", 0, "C", false, 0, "")
		pdf.CellFormat(24, 8, fmt.Sprintf("%.1f kg", s.ChargeableWeightKg), "1", 0, "C", false, 0, "")
		pdf.CellFormat(22, 8, formatIDRPDF(s.ShippingCost), "1", 0, "R", false, 0, "")
		pdf.CellFormat(20, 8, formatIDRPDF(s.InsuranceCost), "1", 0, "R", false, 0, "")
		pdf.CellFormat(20, 8, formatIDRPDF(s.PackingCost), "1", 0, "R", false, 0, "")
		pdf.SetFont("Helvetica", "B", 8.5)
		pdf.CellFormat(24, 8, formatIDRPDF(s.TotalCost), "1", 1, "R", false, 0, "")

		// QR + 3 Signature Boxes
		trackURL := strings.TrimRight(baseURL, "/") + "/tracking/" + s.TrackingNumber
		keyQR := barcode.RegisterQR(pdf, trackURL, qr.M, qr.Auto)
		barcode.Barcode(pdf, keyQR, 11, 93, 24, 24, false)
		pdf.SetFont("Helvetica", "", 6.5)
		pdf.SetXY(11, 118)
		pdf.CellFormat(24, 4, "Scan Lacak Resi", "", 0, "C", false, 0, "")

		sigs := []string{"Pengirim", "Petugas Cabang", "Penerima (POD)"}
		for idx, title := range sigs {
			x := 42.0 + float64(idx)*53.0
			pdf.Rect(x, 93, 49, 29, "D")
			pdf.SetFont("Helvetica", "B", 7.5)
			pdf.SetXY(x, 94.5)
			pdf.CellFormat(49, 4, title, "", 0, "C", false, 0, "")
			pdf.SetFont("Helvetica", "", 7)
			pdf.SetXY(x, 116)
			pdf.CellFormat(49, 4, "( __________________ )", "", 0, "C", false, 0, "")
		}

		pdf.SetFont("Helvetica", "", 7)
		pdf.SetTextColor(90, 96, 110)
		pdf.SetXY(11, 132)
		pdf.CellFormat(188, 5, "Catatan: "+safeStr(s.Notes, "-")+"   |   Dicetak pada "+time.Now().Format("02 Jan 2006 15:04"), "", 0, "L", false, 0, "")
	}

	return pdfBytes(pdf)
}

// BuildInvoicePDF builds an A4 portrait formal corporate invoice PDF.
func BuildInvoicePDF(company models.CompanySetting, inv models.InvoiceDetail, shipments []models.ShipmentDetail) ([]byte, error) {
	pdf := fpdf.New("P", "mm", "A4", "")
	pdf.AliasNbPages("")
	pdf.SetMargins(14, 14, 14)
	pdf.SetAutoPageBreak(true, 18)

	pdf.SetFooterFunc(func() {
		pdf.SetY(-12)
		pdf.SetFont("Helvetica", "", 8)
		pdf.SetTextColor(120, 125, 135)
		pdf.CellFormat(0, 6, fmt.Sprintf("%s  |  Invoice %s  |  Halaman %d / {nb}", safeStr(company.CompanyName, "Nusantara Xpedisi"), inv.InvoiceNumber, pdf.PageNo()), "", 0, "C", false, 0, "")
	})

	pdf.AddPage()

	// Top brand bar
	pdf.SetFillColor(13, 19, 33)
	pdf.Rect(14, 14, 182, 3, "F")
	pdf.SetFillColor(255, 77, 28)
	pdf.Rect(14, 14, 48, 3, "F")

	// Company Info left & INVOICE header right
	logoShift := drawBrandLogoPDF(pdf, company, 14, 21, 13)
	pdf.SetTextColor(13, 19, 33)
	pdf.SetFont("Helvetica", "B", 14)
	pdf.SetXY(14+logoShift, 21)
	pdf.CellFormat(110-logoShift, 6, safeStr(company.CompanyName, "PT Nusantara Xpedisi Mandiri"), "", 1, "L", false, 0, "")
	pdf.SetFont("Helvetica", "", 8.5)
	pdf.SetTextColor(80, 85, 98)
	pdf.SetX(14 + logoShift)
	pdf.MultiCell(105-logoShift, 4.2, fmt.Sprintf("%s\nTelp: %s  |  Email: %s\nNPWP: %s", safeStr(company.Address, ""), safeStr(company.Phone, ""), safeStr(company.Email, ""), safeStr(company.NPWP, "-")), "", "L", false)

	pdf.SetTextColor(13, 19, 33)
	pdf.SetFont("Helvetica", "B", 20)
	pdf.SetXY(130, 21)
	pdf.CellFormat(66, 8, "INVOICE", "", 1, "R", false, 0, "")
	pdf.SetFont("Courier", "B", 11)
	pdf.SetX(130)
	pdf.CellFormat(66, 6, inv.InvoiceNumber, "", 1, "R", false, 0, "")

	// Status Stamp Badge
	statusLabel := strings.ToUpper(inv.Status)
	rCol, gCol, bCol := 180, 83, 9
	if inv.Status == "paid" {
		statusLabel = "LUNAS"
		rCol, gCol, bCol = 4, 120, 87
	} else if inv.Status == "void" {
		statusLabel = "VOID / BATAL"
		rCol, gCol, bCol = 100, 116, 139
	} else if inv.DueDate != "" && inv.DueDate < time.Now().Format("2006-01-02") {
		statusLabel = "JATUH TEMPO"
		rCol, gCol, bCol = 190, 18, 60
	}
	pdf.SetDrawColor(rCol, gCol, bCol)
	pdf.SetTextColor(rCol, gCol, bCol)
	pdf.SetLineWidth(0.6)
	pdf.SetFont("Helvetica", "B", 9)
	pdf.SetXY(156, 37)
	pdf.CellFormat(40, 7, statusLabel, "1", 1, "C", false, 0, "")

	// Bill-To & Dates Box
	pdf.SetDrawColor(210, 206, 196)
	pdf.SetLineWidth(0.3)
	pdf.SetFillColor(246, 244, 239)
	pdf.Rect(14, 48, 115, 24, "DF")
	pdf.Rect(132, 48, 64, 24, "DF")

	pdf.SetTextColor(90, 96, 110)
	pdf.SetFont("Helvetica", "B", 7.5)
	pdf.SetXY(17, 50.5)
	pdf.CellFormat(100, 4, "DITAGIHKAN KEPADA:", "", 1, "L", false, 0, "")
	pdf.SetTextColor(13, 19, 33)
	pdf.SetFont("Helvetica", "B", 11)
	pdf.SetX(17)
	pdf.CellFormat(108, 6, inv.CustomerName, "", 1, "L", false, 0, "")
	pdf.SetFont("Helvetica", "", 8.5)
	pdf.SetX(17)
	pdf.CellFormat(108, 5, fmt.Sprintf("%s  |  Telp: %s", safeStr(inv.CustomerCity, "-"), safeStr(inv.CustomerPhone, "-")), "", 1, "L", false, 0, "")

	pdf.SetFont("Helvetica", "", 8.5)
	pdf.SetXY(135, 51)
	pdf.CellFormat(28, 5, "Tanggal Terbit:", "", 0, "L", false, 0, "")
	pdf.SetFont("Courier", "B", 8.5)
	pdf.CellFormat(30, 5, inv.IssueDate, "", 1, "R", false, 0, "")
	pdf.SetX(135)
	pdf.SetFont("Helvetica", "", 8.5)
	pdf.CellFormat(28, 5, "Jatuh Tempo:", "", 0, "L", false, 0, "")
	pdf.SetFont("Courier", "B", 8.5)
	pdf.CellFormat(30, 5, inv.DueDate, "", 1, "R", false, 0, "")
	pdf.SetX(135)
	pdf.SetFont("Helvetica", "", 8.5)
	pdf.CellFormat(28, 5, "Jumlah Resi:", "", 0, "L", false, 0, "")
	pdf.SetFont("Courier", "B", 8.5)
	pdf.CellFormat(30, 5, fmt.Sprintf("%d Resi", len(shipments)), "", 1, "R", false, 0, "")

	// Line items table
	pdf.SetY(78)
	drawTableHeader := func() {
		pdf.SetFillColor(13, 19, 33)
		pdf.SetTextColor(255, 255, 255)
		pdf.SetFont("Helvetica", "B", 8)
		pdf.CellFormat(9, 7, "No", "1", 0, "C", true, 0, "")
		pdf.CellFormat(34, 7, "No. Resi", "1", 0, "L", true, 0, "")
		pdf.CellFormat(24, 7, "Rute", "1", 0, "C", true, 0, "")
		pdf.CellFormat(20, 7, "Layanan", "1", 0, "C", true, 0, "")
		pdf.CellFormat(49, 7, "Deskripsi Barang", "1", 0, "L", true, 0, "")
		pdf.CellFormat(18, 7, "Berat", "1", 0, "R", true, 0, "")
		pdf.CellFormat(28, 7, "Total (IDR)", "1", 1, "R", true, 0, "")
	}
	drawTableHeader()

	pdf.SetTextColor(13, 19, 33)
	pdf.SetFont("Helvetica", "", 8)
	for i, s := range shipments {
		if pdf.GetY() > 255 {
			pdf.AddPage()
			drawTableHeader()
			pdf.SetTextColor(13, 19, 33)
			pdf.SetFont("Helvetica", "", 8)
		}
		pdf.CellFormat(9, 6.5, fmt.Sprintf("%d", i+1), "1", 0, "C", false, 0, "")
		pdf.SetFont("Courier", "B", 7.8)
		pdf.CellFormat(34, 6.5, s.TrackingNumber, "1", 0, "L", false, 0, "")
		pdf.SetFont("Helvetica", "", 8)
		pdf.CellFormat(24, 6.5, s.OriginBranchCode+" -> "+s.DestinationBranchCode, "1", 0, "C", false, 0, "")
		pdf.CellFormat(20, 6.5, s.ServiceCode, "1", 0, "C", false, 0, "")
		desc := truncateRunes(s.ItemDescription, 28)
		pdf.CellFormat(49, 6.5, desc, "1", 0, "L", false, 0, "")
		pdf.CellFormat(18, 6.5, fmt.Sprintf("%.1f kg", s.ChargeableWeightKg), "1", 0, "R", false, 0, "")
		pdf.SetFont("Helvetica", "B", 8)
		pdf.CellFormat(28, 6.5, formatIDRPDF(s.TotalCost), "1", 1, "R", false, 0, "")
		pdf.SetFont("Helvetica", "", 8)
	}

	// Totals & Bank Details
	if pdf.GetY() > 225 {
		pdf.AddPage()
	}
	yStart := pdf.GetY() + 6
	pdf.SetFillColor(246, 244, 239)
	pdf.Rect(14, yStart, 102, 34, "DF")
	pdf.SetFont("Helvetica", "B", 8)
	pdf.SetXY(17, yStart+3)
	pdf.CellFormat(96, 4.5, "INSTRUKSI PEMBAYARAN TRANSFER:", "", 1, "L", false, 0, "")
	pdf.SetFont("Helvetica", "", 8.5)
	pdf.SetX(17)
	pdf.CellFormat(96, 5, fmt.Sprintf("Bank: %s", safeStr(company.BankName, "-")), "", 1, "L", false, 0, "")
	pdf.SetX(17)
	pdf.SetFont("Courier", "B", 9.5)
	pdf.CellFormat(96, 5.5, fmt.Sprintf("No. Rek: %s", safeStr(company.BankAccountNumber, "-")), "", 1, "L", false, 0, "")
	pdf.SetX(17)
	pdf.SetFont("Helvetica", "", 8.5)
	pdf.CellFormat(96, 5, fmt.Sprintf("A/N: %s", safeStr(company.BankAccountHolder, safeStr(company.CompanyName, ""))), "", 1, "L", false, 0, "")
	if inv.Notes != "" {
		pdf.SetX(17)
		pdf.SetFont("Helvetica", "I", 7.5)
		pdf.CellFormat(96, 5, "Catatan: "+inv.Notes, "", 1, "L", false, 0, "")
	}

	// Right Totals Table
	rows := []struct {
		label string
		val   string
		bold  bool
	}{
		{"Subtotal", formatIDRPDF(inv.Subtotal), false},
		{"Pajak / PPN", formatIDRPDF(inv.TaxAmount), false},
		{"Diskon", "-" + formatIDRPDF(inv.DiscountAmount), false},
		{"TOTAL TAGIHAN", formatIDRPDF(inv.TotalAmount), true},
		{"Sudah Dibayar", formatIDRPDF(inv.PaidAmount), false},
		{"SISA PIUTANG", formatIDRPDF(maxInt64(0, inv.TotalAmount-inv.PaidAmount)), true},
	}
	yTot := yStart
	for _, r := range rows {
		pdf.SetXY(122, yTot)
		if r.bold {
			pdf.SetFont("Helvetica", "B", 9)
			pdf.SetFillColor(13, 19, 33)
			pdf.SetTextColor(255, 255, 255)
			pdf.CellFormat(36, 6.5, r.label, "1", 0, "L", true, 0, "")
			pdf.CellFormat(38, 6.5, r.val, "1", 1, "R", true, 0, "")
		} else {
			pdf.SetFont("Helvetica", "", 8.5)
			pdf.SetTextColor(13, 19, 33)
			pdf.CellFormat(36, 5.5, r.label, "1", 0, "L", false, 0, "")
			pdf.CellFormat(38, 5.5, r.val, "1", 1, "R", false, 0, "")
		}
		yTot += 6
	}

	// Signature
	pdf.SetTextColor(13, 19, 33)
	pdf.SetXY(138, yTot+12)
	pdf.SetFont("Helvetica", "", 8.5)
	pdf.CellFormat(58, 5, safeStr(company.City, "Jakarta")+", "+inv.IssueDate, "", 1, "C", false, 0, "")
	pdf.SetXY(138, yTot+30)
	pdf.SetFont("Helvetica", "B", 8.5)
	pdf.CellFormat(58, 5, "Bagian Keuangan / Finance", "T", 1, "C", false, 0, "")

	return pdfBytes(pdf)
}

// BuildFinanceReportPDF builds an A4 portrait executive financial report (Laba Rugi, Arus Kas, Piutang).
func BuildFinanceReportPDF(company models.CompanySetting, rep *FinanceReport, branchLabel string) ([]byte, error) {
	pdf := fpdf.New("P", "mm", "A4", "")
	pdf.AliasNbPages("")
	pdf.SetMargins(14, 14, 14)
	pdf.SetAutoPageBreak(true, 16)

	pdf.SetFooterFunc(func() {
		pdf.SetY(-11)
		pdf.SetFont("Helvetica", "", 8)
		pdf.SetTextColor(120, 125, 135)
		pdf.CellFormat(0, 5, fmt.Sprintf("%s  |  Laporan Keuangan (%s s/d %s)  |  Halaman %d / {nb}", safeStr(company.CompanyName, "Nusantara Xpedisi"), rep.FromDate, rep.ToDate, pdf.PageNo()), "", 0, "C", false, 0, "")
	})

	pdf.AddPage()

	// Top Bar
	pdf.SetFillColor(13, 19, 33)
	pdf.Rect(14, 14, 182, 18, "F")
	logoShift := drawBrandLogoPDF(pdf, company, 17, 16.5, 13)
	pdf.SetTextColor(255, 255, 255)
	pdf.SetFont("Helvetica", "B", 13)
	pdf.SetXY(18+logoShift, 16.5)
	pdf.CellFormat(120-logoShift, 6, "LAPORAN KEUANGAN EKSPEDISI", "", 1, "L", false, 0, "")
	pdf.SetFont("Helvetica", "", 8.5)
	pdf.SetX(18 + logoShift)
	pdf.CellFormat(120-logoShift, 5, fmt.Sprintf("%s  |  Periode: %s s/d %s  |  Filter: %s", safeStr(company.CompanyName, "Nusantara Xpedisi"), rep.FromDate, rep.ToDate, branchLabel), "", 1, "L", false, 0, "")

	pdf.SetFillColor(255, 77, 28)
	pdf.Rect(156, 14, 40, 18, "F")
	pdf.SetFont("Helvetica", "B", 8)
	pdf.SetXY(156, 17)
	pdf.CellFormat(40, 4.5, "DICETAK PADA", "", 1, "C", false, 0, "")
	pdf.SetFont("Courier", "B", 8.5)
	pdf.SetX(156)
	pdf.CellFormat(40, 5, time.Now().Format("02/01/2006"), "", 1, "C", false, 0, "")

	// Executive KPI Grid (3x2)
	kpis := []struct {
		title string
		val   string
		sub   string
	}{
		{"OMZET PENDAPATAN", formatIDRPDF(rep.TotalRevenue), fmt.Sprintf("%d Order  |  %.1f kg", rep.TotalOrders, rep.TotalWeightKg)},
		{"TOTAL KAS MASUK", formatIDRPDF(rep.TotalCashIn), "Pembayaran diterima (Cash/TF/Invoice)"},
		{"BIAYA OPERASIONAL", formatIDRPDF(rep.TotalExpenses), fmt.Sprintf("%d kategori pengeluaran", len(rep.ExpensesByCategory))},
		{"LABA / RUGI BERSIH", formatIDRPDF(rep.NetProfit), fmt.Sprintf("Profit Margin: %.2f%%", rep.ProfitMarginPercent)},
		{"NET CASH FLOW", formatIDRPDF(rep.NetCashFlow), "Selisih Kas Masuk & Biaya"},
		{"TOTAL PIUTANG (AR)", formatIDRPDF(rep.TotalReceivables), fmt.Sprintf("Jatuh tempo: %s", formatIDRPDF(rep.OverdueReceivables))},
	}

	pdf.SetDrawColor(210, 206, 196)
	for i, k := range kpis {
		col := i % 3
		row := i / 3
		x := 14.0 + float64(col)*62.0
		y := 36.0 + float64(row)*21.0
		pdf.SetFillColor(246, 244, 239)
		pdf.Rect(x, y, 58, 18.5, "DF")
		pdf.SetTextColor(90, 96, 110)
		pdf.SetFont("Helvetica", "B", 7)
		pdf.SetXY(x+3, y+2.5)
		pdf.CellFormat(52, 3.5, k.title, "", 1, "L", false, 0, "")
		pdf.SetTextColor(13, 19, 33)
		pdf.SetFont("Helvetica", "B", 11)
		pdf.SetXY(x+3, y+6.5)
		pdf.CellFormat(52, 5.5, k.val, "", 1, "L", false, 0, "")
		pdf.SetTextColor(100, 105, 118)
		pdf.SetFont("Helvetica", "", 6.8)
		pdf.SetXY(x+3, y+12.5)
		pdf.CellFormat(52, 4, k.sub, "", 1, "L", false, 0, "")
	}

	pdf.SetY(82)
	writeSection := func(title string) {
		if pdf.GetY() > 250 {
			pdf.AddPage()
		}
		pdf.Ln(3)
		pdf.SetFont("Helvetica", "B", 10.5)
		pdf.SetTextColor(13, 19, 33)
		pdf.CellFormat(182, 6, title, "B", 1, "L", false, 0, "")
		pdf.Ln(2)
	}

	// 1. Revenue by Service & Expenses by Category
	writeSection("1. Rincian Pendapatan per Layanan")
	pdf.SetFillColor(13, 19, 33)
	pdf.SetTextColor(255, 255, 255)
	pdf.SetFont("Helvetica", "B", 8)
	pdf.CellFormat(92, 6.5, "Layanan", "1", 0, "L", true, 0, "")
	pdf.CellFormat(40, 6.5, "Jumlah Order", "1", 0, "C", true, 0, "")
	pdf.CellFormat(50, 6.5, "Total Omzet (IDR)", "1", 1, "R", true, 0, "")
	pdf.SetTextColor(13, 19, 33)
	pdf.SetFont("Helvetica", "", 8.5)
	for _, it := range rep.RevenueByService {
		pdf.CellFormat(92, 6, it.Label, "1", 0, "L", false, 0, "")
		pdf.CellFormat(40, 6, fmt.Sprintf("%d", it.Count), "1", 0, "C", false, 0, "")
		pdf.CellFormat(50, 6, formatIDRPDF(it.Total), "1", 1, "R", false, 0, "")
	}

	writeSection("2. Rincian Biaya Operasional per Kategori")
	pdf.SetFillColor(13, 19, 33)
	pdf.SetTextColor(255, 255, 255)
	pdf.SetFont("Helvetica", "B", 8)
	pdf.CellFormat(92, 6.5, "Kategori Biaya", "1", 0, "L", true, 0, "")
	pdf.CellFormat(40, 6.5, "Transaksi", "1", 0, "C", true, 0, "")
	pdf.CellFormat(50, 6.5, "Total Pengeluaran (IDR)", "1", 1, "R", true, 0, "")
	pdf.SetTextColor(13, 19, 33)
	pdf.SetFont("Helvetica", "", 8.5)
	for _, it := range rep.ExpensesByCategory {
		pdf.CellFormat(92, 6, it.Label, "1", 0, "L", false, 0, "")
		pdf.CellFormat(40, 6, fmt.Sprintf("%d", it.Count), "1", 0, "C", false, 0, "")
		pdf.CellFormat(50, 6, formatIDRPDF(it.Total), "1", 1, "R", false, 0, "")
	}

	writeSection("3. Arus Kas Harian (Cash Flow)")
	pdf.SetFillColor(13, 19, 33)
	pdf.SetTextColor(255, 255, 255)
	pdf.SetFont("Helvetica", "B", 8)
	pdf.CellFormat(46, 6.5, "Tanggal", "1", 0, "L", true, 0, "")
	pdf.CellFormat(45, 6.5, "Kas Masuk", "1", 0, "R", true, 0, "")
	pdf.CellFormat(45, 6.5, "Kas Keluar", "1", 0, "R", true, 0, "")
	pdf.CellFormat(46, 6.5, "Net Harian", "1", 1, "R", true, 0, "")
	pdf.SetTextColor(13, 19, 33)
	pdf.SetFont("Helvetica", "", 8.5)
	for _, pt := range rep.CashflowTimeline {
		pdf.CellFormat(46, 6, pt.Date, "1", 0, "L", false, 0, "")
		pdf.CellFormat(45, 6, formatIDRPDF(pt.CashIn), "1", 0, "R", false, 0, "")
		pdf.CellFormat(45, 6, formatIDRPDF(pt.CashOut), "1", 0, "R", false, 0, "")
		pdf.CellFormat(46, 6, formatIDRPDF(pt.Net), "1", 1, "R", false, 0, "")
	}

	writeSection("4. Daftar Piutang Usaha Belum Lunas")
	if len(rep.Receivables) == 0 {
		pdf.SetFont("Helvetica", "I", 8.5)
		pdf.CellFormat(182, 6, "Tidak ada piutang belum lunas.", "", 1, "L", false, 0, "")
	} else {
		pdf.SetFillColor(13, 19, 33)
		pdf.SetTextColor(255, 255, 255)
		pdf.SetFont("Helvetica", "B", 8)
		pdf.CellFormat(36, 6.5, "Dokumen", "1", 0, "L", true, 0, "")
		pdf.CellFormat(20, 6.5, "Tipe", "1", 0, "C", true, 0, "")
		pdf.CellFormat(66, 6.5, "Pelanggan", "1", 0, "L", true, 0, "")
		pdf.CellFormat(26, 6.5, "Jatuh Tempo", "1", 0, "C", true, 0, "")
		pdf.CellFormat(34, 6.5, "Sisa (IDR)", "1", 1, "R", true, 0, "")
		pdf.SetTextColor(13, 19, 33)
		pdf.SetFont("Helvetica", "", 8)
		for _, ar := range rep.Receivables {
			party := truncateRunes(ar.PartyName, 35)
			due := ar.DueDate
			if ar.IsOverdue {
				due += " *"
			}
			pdf.CellFormat(36, 6, ar.DocumentNumber, "1", 0, "L", false, 0, "")
			pdf.CellFormat(20, 6, strings.ToUpper(ar.Type), "1", 0, "C", false, 0, "")
			pdf.CellFormat(66, 6, party, "1", 0, "L", false, 0, "")
			pdf.CellFormat(26, 6, due, "1", 0, "C", false, 0, "")
			pdf.CellFormat(34, 6, formatIDRPDF(ar.RemainingAmount), "1", 1, "R", false, 0, "")
		}
	}

	return pdfBytes(pdf)
}

func maxInt64(a, b int64) int64 {
	if a > b {
		return a
	}
	return b
}

func shipmentStatusLabelPDF(status string) string {
	switch status {
	case "booked":
		return "Order Dibuat"
	case "picked_up":
		return "Siap Berangkat"
	case "in_transit":
		return "Dalam Perjalanan"
	case "at_destination_hub":
		return "Tiba di Cabang Tujuan"
	case "out_for_delivery":
		return "Sedang Diantar Kurir"
	case "delivered":
		return "Terkirim / Diterima"
	case "cancelled":
		return "Dibatalkan"
	default:
		return strings.ToUpper(safeStr(status, "-"))
	}
}

func paymentMethodLabelPDF(method string) string {
	switch strings.ToLower(strings.TrimSpace(method)) {
	case "cash":
		return "Tunai"
	case "transfer":
		return "Transfer Bank"
	case "qris":
		return "QRIS"
	case "cod":
		return "COD"
	case "invoice":
		return "Invoice / Tempo"
	case "giro":
		return "Giro / Cek"
	default:
		return strings.ToUpper(safeStr(method, "-"))
	}
}

func paymentStatusLabelPDF(status string) string {
	switch strings.ToLower(strings.TrimSpace(status)) {
	case "paid":
		return "Lunas"
	case "partial":
		return "Sebagian"
	case "unpaid":
		return "Belum Lunas"
	case "overdue":
		return "Jatuh Tempo"
	case "void":
		return "Batal"
	default:
		return strings.ToUpper(safeStr(status, "-"))
	}
}

// BuildPublicTrackingPDF builds a sanitized A4 portrait tracking receipt & checkpoint history PDF for public tracking.
func BuildPublicTrackingPDF(company models.CompanySetting, s models.ShipmentDetail, timeline []models.ShipmentTracking, baseURL string) ([]byte, error) {
	pdf := fpdf.New("P", "mm", "A4", "")
	pdf.AliasNbPages("")
	pdf.SetMargins(14, 14, 14)
	pdf.SetAutoPageBreak(true, 16)

	pdf.SetFooterFunc(func() {
		pdf.SetY(-11)
		pdf.SetFont("Helvetica", "", 8)
		pdf.SetTextColor(120, 125, 135)
		pdf.CellFormat(0, 5, fmt.Sprintf("%s  |  Bukti Pelacakan %s  |  Halaman %d / {nb}", safeStr(company.CompanyName, "Nusantara Xpedisi"), s.TrackingNumber, pdf.PageNo()), "", 0, "C", false, 0, "")
	})

	pdf.AddPage()

	// Top corporate header + vermilion badge
	pdf.SetFillColor(13, 19, 33)
	pdf.Rect(14, 14, 134, 20, "F")
	logoShift := drawBrandLogoPDF(pdf, company, 17, 17, 14)
	pdf.SetTextColor(255, 255, 255)
	pdf.SetFont("Helvetica", "B", 12.5)
	pdf.SetXY(18+logoShift, 16.5)
	pdf.CellFormat(126-logoShift, 6, strings.ToUpper(safeStr(company.CompanyName, "NUSANTARA XPEDISI MANDIRI")), "", 1, "L", false, 0, "")
	pdf.SetFont("Helvetica", "", 7.8)
	pdf.SetTextColor(203, 213, 225)
	pdf.SetX(18 + logoShift)
	pdf.CellFormat(126-logoShift, 4.5, truncateRunes(safeStr(company.Address, "-"), 75), "", 1, "L", false, 0, "")
	pdf.SetX(18 + logoShift)
	pdf.CellFormat(126-logoShift, 4.5, fmt.Sprintf("Telp: %s  |  %s", safeStr(company.Phone, "-"), safeStr(company.Website, "nusantaraxpedisi.id")), "", 1, "L", false, 0, "")

	pdf.SetFillColor(255, 77, 28)
	pdf.Rect(148, 14, 48, 20, "F")
	pdf.SetTextColor(255, 255, 255)
	pdf.SetFont("Helvetica", "B", 8)
	pdf.SetXY(148, 17.5)
	pdf.CellFormat(48, 4.5, "BUKTI PELACAKAN", "", 1, "C", false, 0, "")
	pdf.SetFont("Courier", "B", 10)
	pdf.SetX(148)
	pdf.CellFormat(48, 5.5, "XPD WAYBILL", "", 1, "C", false, 0, "")

	// Resi, Barcode, Route Summary, QR Code
	pdf.SetDrawColor(210, 206, 196)
	pdf.SetLineWidth(0.35)
	pdf.Rect(14, 38, 182, 32, "D")

	pdf.SetTextColor(90, 96, 110)
	pdf.SetFont("Helvetica", "B", 7)
	pdf.SetXY(17, 40)
	pdf.CellFormat(76, 3.5, "NOMOR RESI PENGIRIMAN", "", 1, "L", false, 0, "")
	pdf.SetTextColor(13, 19, 33)
	pdf.SetFont("Courier", "B", 14)
	pdf.SetX(17)
	pdf.CellFormat(76, 6.5, s.TrackingNumber, "", 1, "L", false, 0, "")

	key128 := barcode.RegisterCode128(pdf, s.TrackingNumber)
	barcode.Barcode(pdf, key128, 17, 51.5, 74, 12, false)

	// Status pill + route info (middle column)
	rCol, gCol, bCol := 13, 19, 33
	if s.Status == "delivered" {
		rCol, gCol, bCol = 4, 120, 87
	} else if s.Status == "cancelled" {
		rCol, gCol, bCol = 190, 18, 60
	} else if s.Status == "out_for_delivery" || s.Status == "in_transit" {
		rCol, gCol, bCol = 217, 56, 13
	}
	pdf.SetFillColor(rCol, gCol, bCol)
	pdf.Rect(95, 41, 70, 7, "F")
	pdf.SetTextColor(255, 255, 255)
	pdf.SetFont("Helvetica", "B", 8)
	pdf.SetXY(95, 42)
	pdf.CellFormat(70, 5, strings.ToUpper(shipmentStatusLabelPDF(s.Status)), "", 0, "C", false, 0, "")

	pdf.SetFillColor(246, 244, 239)
	pdf.Rect(95, 50, 70, 17, "DF")
	pdf.SetTextColor(13, 19, 33)
	pdf.SetFont("Helvetica", "B", 9)
	pdf.SetXY(97, 51.5)
	routeTxt := fmt.Sprintf("%s (%s) -> %s (%s)", safeStr(s.OriginCity, "-"), safeStr(s.OriginBranchCode, "ORIG"), safeStr(s.DestinationCity, "-"), safeStr(s.DestinationBranchCode, "DEST"))
	pdf.CellFormat(66, 5, truncateRunes(routeTxt, 34), "", 1, "L", false, 0, "")
	pdf.SetFont("Helvetica", "", 7.8)
	pdf.SetTextColor(71, 85, 105)
	pdf.SetX(97)
	pdf.CellFormat(66, 4.2, "Layanan: "+safeStr(s.ServiceName, "-"), "", 1, "L", false, 0, "")
	pdf.SetX(97)
	curLoc := safeStr(s.CurrentBranchName, safeStr(s.OriginBranchName, "-"))
	pdf.CellFormat(66, 4.2, truncateRunes("Posisi: "+curLoc, 38), "", 1, "L", false, 0, "")

	// QR code (right column)
	trackURL := strings.TrimRight(baseURL, "/") + "/tracking/" + s.TrackingNumber
	if strings.TrimSpace(baseURL) == "" {
		trackURL = "/tracking/" + s.TrackingNumber
	}
	keyQR := barcode.RegisterQR(pdf, trackURL, qr.M, qr.Auto)
	barcode.Barcode(pdf, keyQR, 170, 40.5, 22, 22, false)
	pdf.SetFont("Helvetica", "", 6.5)
	pdf.SetTextColor(90, 96, 110)
	pdf.SetXY(168, 63.5)
	pdf.CellFormat(26, 4, "Scan Lacak Resi", "", 0, "C", false, 0, "")

	// Sanitized 3-column summary (no phone, address, or internal pricing)
	infoCards := []struct {
		title string
		main  string
		sub   string
	}{
		{"PENGIRIM", safeStr(s.SenderName, "-"), safeStr(s.OriginBranchName, "-")},
		{"PENERIMA", safeStr(s.ReceiverName, "-"), safeStr(s.DestinationBranchName, "-")},
		{
			"DETAIL MUATAN",
			safeStr(s.ItemDescription, "-"),
			fmt.Sprintf("%d Koli | %.1f kg | %s (%s)", s.CollyCount, s.ChargeableWeightKg, paymentMethodLabelPDF(s.PaymentMethod), paymentStatusLabelPDF(s.PaymentStatus)),
		},
	}

	yCards := 74.0
	for i, c := range infoCards {
		x := 14.0 + float64(i)*62.0
		pdf.SetFillColor(248, 250, 252)
		pdf.Rect(x, yCards, 58, 22, "DF")
		pdf.SetTextColor(90, 96, 110)
		pdf.SetFont("Helvetica", "B", 7)
		pdf.SetXY(x+3, yCards+2.5)
		pdf.CellFormat(52, 3.5, c.title, "", 1, "L", false, 0, "")
		pdf.SetTextColor(13, 19, 33)
		pdf.SetFont("Helvetica", "B", 9)
		pdf.SetXY(x+3, yCards+6.5)
		pdf.CellFormat(52, 4.8, truncateRunes(c.main, 26), "", 1, "L", false, 0, "")
		pdf.SetTextColor(71, 85, 105)
		pdf.SetFont("Helvetica", "", 7.5)
		pdf.SetXY(x+3, yCards+12)
		pdf.MultiCell(52, 3.8, truncateRunes(c.sub, 56), "", "L", false)
	}

	yNext := yCards + 26.0
	if s.Status == "delivered" && strings.TrimSpace(s.ReceivedBy) != "" {
		pdf.SetFillColor(236, 253, 245)
		pdf.SetDrawColor(167, 243, 208)
		pdf.Rect(14, yNext, 182, 11, "DF")
		pdf.SetTextColor(6, 95, 70)
		pdf.SetFont("Helvetica", "B", 8.5)
		podText := "BUKTI SERAH-TERIMA: Diterima oleh " + safeStr(s.ReceivedBy, "-")
		if s.DeliveredAt != nil {
			podText += fmt.Sprintf(" (%s)", s.DeliveredAt.Format("02/01/2006 15:04"))
		}
		pdf.SetXY(17, yNext+2.8)
		pdf.CellFormat(176, 5.5, podText, "", 1, "L", false, 0, "")
		yNext += 15.0
	}

	// Timeline section
	pdf.SetDrawColor(210, 206, 196)
	pdf.SetXY(14, yNext)
	pdf.SetFont("Helvetica", "B", 10)
	pdf.SetTextColor(13, 19, 33)
	pdf.CellFormat(182, 6, fmt.Sprintf("RIWAYAT CHECKPOINT PERJALANAN (%d LOG)", len(timeline)), "B", 1, "L", false, 0, "")
	pdf.Ln(2.5)

	drawTimelineHeader := func() {
		pdf.SetFillColor(13, 19, 33)
		pdf.SetTextColor(255, 255, 255)
		pdf.SetFont("Helvetica", "B", 8)
		pdf.CellFormat(34, 7, "Waktu", "1", 0, "L", true, 0, "")
		pdf.CellFormat(46, 7, "Lokasi / Cabang", "1", 0, "L", true, 0, "")
		pdf.CellFormat(36, 7, "Status", "1", 0, "L", true, 0, "")
		pdf.CellFormat(66, 7, "Keterangan", "1", 1, "L", true, 0, "")
	}

	if len(timeline) == 0 {
		pdf.SetFont("Helvetica", "I", 8.5)
		pdf.SetTextColor(100, 116, 139)
		pdf.CellFormat(182, 7, "Belum ada catatan checkpoint perjalanan.", "", 1, "L", false, 0, "")
	} else {
		drawTimelineHeader()
		for idx, item := range timeline {
			timeStr := item.TrackedAt.Format("02/01/2006 15:04")
			locStr := safeStr(item.Location, "-")
			statusStr := shipmentStatusLabelPDF(item.Status)
			descStr := safeStr(item.Description, "-")

			pdf.SetFont("Helvetica", "", 8)
			locLines := pdf.SplitLines([]byte(locStr), 42)
			statusLines := pdf.SplitLines([]byte(statusStr), 32)
			descLines := pdf.SplitLines([]byte(descStr), 62)
			maxLines := len(locLines)
			if len(statusLines) > maxLines {
				maxLines = len(statusLines)
			}
			if len(descLines) > maxLines {
				maxLines = len(descLines)
			}
			if maxLines < 1 {
				maxLines = 1
			}
			rowH := float64(maxLines)*4.4 + 3.0
			if rowH < 7.5 {
				rowH = 7.5
			}

			if pdf.GetY()+rowH > 274 {
				pdf.AddPage()
				drawTimelineHeader()
			}

			yRow := pdf.GetY()
			if idx == 0 {
				pdf.SetFillColor(255, 247, 244)
			} else {
				pdf.SetFillColor(255, 255, 255)
			}
			pdf.SetDrawColor(210, 206, 196)
			pdf.Rect(14, yRow, 34, rowH, "DF")
			pdf.Rect(48, yRow, 46, rowH, "DF")
			pdf.Rect(94, yRow, 36, rowH, "DF")
			pdf.Rect(130, yRow, 66, rowH, "DF")

			pdf.SetTextColor(71, 85, 105)
			pdf.SetFont("Courier", "", 7.8)
			pdf.SetXY(15.5, yRow+1.6)
			pdf.MultiCell(31, 4.4, timeStr, "", "L", false)

			pdf.SetTextColor(13, 19, 33)
			pdf.SetFont("Helvetica", "B", 8)
			pdf.SetXY(49.5, yRow+1.6)
			pdf.MultiCell(43, 4.4, locStr, "", "L", false)

			pdf.SetFont("Helvetica", "", 8)
			pdf.SetXY(95.5, yRow+1.6)
			pdf.MultiCell(33, 4.4, statusStr, "", "L", false)

			pdf.SetXY(131.5, yRow+1.6)
			pdf.MultiCell(63, 4.4, descStr, "", "L", false)

			pdf.SetY(yRow + rowH)
		}
	}

	pdf.Ln(5)
	pdf.SetFont("Helvetica", "I", 7.8)
	pdf.SetTextColor(100, 116, 139)
	pdf.MultiCell(182, 4, fmt.Sprintf("Dokumen pelacakan publik ini diterbitkan oleh %s pada %s. Data harga dan detail kontak bersifat rahasia dan tidak dicantumkan.", safeStr(company.CompanyName, "Nusantara Xpedisi"), time.Now().Format("02 Jan 2006 15:04")), "", "L", false)

	return pdfBytes(pdf)
}

// BuildTariffQuotePDF builds an A4 portrait tariff simulation & quotation PDF for the public Cek Tarif page.
func BuildTariffQuotePDF(company models.CompanySetting, quotes []TariffQuote, originLabel, destLabel string, weightKg, lengthCm, widthCm, heightCm float64) ([]byte, error) {
	pdf := fpdf.New("P", "mm", "A4", "")
	pdf.AliasNbPages("")
	pdf.SetMargins(14, 14, 14)
	pdf.SetAutoPageBreak(true, 16)

	pdf.SetFooterFunc(func() {
		pdf.SetY(-11)
		pdf.SetFont("Helvetica", "", 8)
		pdf.SetTextColor(120, 125, 135)
		pdf.CellFormat(0, 5, fmt.Sprintf("%s  |  Estimasi Tarif Pengiriman  |  Halaman %d / {nb}", safeStr(company.CompanyName, "Nusantara Xpedisi"), pdf.PageNo()), "", 0, "C", false, 0, "")
	})

	pdf.AddPage()

	// Top header
	pdf.SetFillColor(13, 19, 33)
	pdf.Rect(14, 14, 134, 20, "F")
	logoShift := drawBrandLogoPDF(pdf, company, 17, 17, 14)
	pdf.SetTextColor(255, 255, 255)
	pdf.SetFont("Helvetica", "B", 12.5)
	pdf.SetXY(18+logoShift, 16.5)
	pdf.CellFormat(126-logoShift, 6, strings.ToUpper(safeStr(company.CompanyName, "NUSANTARA XPEDISI MANDIRI")), "", 1, "L", false, 0, "")
	pdf.SetFont("Helvetica", "", 7.8)
	pdf.SetTextColor(203, 213, 225)
	pdf.SetX(18 + logoShift)
	pdf.CellFormat(126-logoShift, 4.5, truncateRunes(safeStr(company.Address, "-"), 75), "", 1, "L", false, 0, "")
	pdf.SetX(18 + logoShift)
	pdf.CellFormat(126-logoShift, 4.5, fmt.Sprintf("Telp: %s  |  WA: %s", safeStr(company.Phone, "-"), safeStr(company.Whatsapp, "-")), "", 1, "L", false, 0, "")

	pdf.SetFillColor(255, 77, 28)
	pdf.Rect(148, 14, 48, 20, "F")
	pdf.SetTextColor(255, 255, 255)
	pdf.SetFont("Helvetica", "B", 8)
	pdf.SetXY(148, 17.5)
	pdf.CellFormat(48, 4.5, "ESTIMASI ONGKIR", "", 1, "C", false, 0, "")
	pdf.SetFont("Courier", "B", 9)
	pdf.SetX(148)
	pdf.CellFormat(48, 5.5, time.Now().Format("02/01/2006"), "", 1, "C", false, 0, "")

	// Simulation parameters box
	pdf.SetFillColor(246, 244, 239)
	pdf.SetDrawColor(210, 206, 196)
	pdf.Rect(14, 39, 182, 22, "DF")

	dimLabel := "Tidak dihitung"
	if lengthCm > 0 && widthCm > 0 && heightCm > 0 {
		dimLabel = fmt.Sprintf("%.0f x %.0f x %.0f cm", lengthCm, widthCm, heightCm)
	}

	pdf.SetTextColor(90, 96, 110)
	pdf.SetFont("Helvetica", "B", 7.5)
	pdf.SetXY(18, 41.5)
	pdf.CellFormat(100, 4, "PARAMETER SIMULASI RUTE & MUATAN", "", 1, "L", false, 0, "")

	pdf.SetTextColor(13, 19, 33)
	pdf.SetFont("Helvetica", "B", 10.5)
	pdf.SetXY(18, 46)
	pdf.CellFormat(115, 5.5, truncateRunes(fmt.Sprintf("%s -> %s", safeStr(originLabel, "-"), safeStr(destLabel, "-")), 54), "", 0, "L", false, 0, "")
	pdf.SetFont("Helvetica", "", 8.5)
	pdf.CellFormat(58, 5.5, fmt.Sprintf("Berat Timbangan: %.2f kg", weightKg), "", 1, "R", false, 0, "")

	pdf.SetTextColor(71, 85, 105)
	pdf.SetFont("Helvetica", "", 8)
	pdf.SetXY(18, 52.5)
	pdf.CellFormat(115, 4.5, "Dimensi Kemasan: "+dimLabel, "", 0, "L", false, 0, "")
	pdf.CellFormat(58, 4.5, "Dicetak: "+time.Now().Format("02 Jan 2006 15:04"), "", 1, "R", false, 0, "")

	// Quotes table
	pdf.SetY(67)
	pdf.SetFont("Helvetica", "B", 10)
	pdf.SetTextColor(13, 19, 33)
	pdf.CellFormat(182, 6, fmt.Sprintf("PERBANDINGAN TARIF LAYANAN (%d OPSI)", len(quotes)), "B", 1, "L", false, 0, "")
	pdf.Ln(2.5)

	drawQuoteHeader := func() {
		pdf.SetFillColor(13, 19, 33)
		pdf.SetTextColor(255, 255, 255)
		pdf.SetFont("Helvetica", "B", 7.8)
		pdf.CellFormat(36, 7, "Layanan", "1", 0, "L", true, 0, "")
		pdf.CellFormat(24, 7, "Estimasi SLA", "1", 0, "C", true, 0, "")
		pdf.CellFormat(20, 7, "Timb.", "1", 0, "R", true, 0, "")
		pdf.CellFormat(20, 7, "Volum.", "1", 0, "R", true, 0, "")
		pdf.CellFormat(22, 7, "Ditagih", "1", 0, "R", true, 0, "")
		pdf.CellFormat(30, 7, "Skema Tarif", "1", 0, "R", true, 0, "")
		pdf.CellFormat(30, 7, "Total Ongkir", "1", 1, "R", true, 0, "")
	}

	if len(quotes) == 0 {
		pdf.SetFont("Helvetica", "I", 8.5)
		pdf.SetTextColor(100, 116, 139)
		pdf.CellFormat(182, 7, "Tarif untuk rute yang dipilih belum tersedia.", "", 1, "L", false, 0, "")
	} else {
		drawQuoteHeader()
		pdf.SetDrawColor(210, 206, 196)
		for _, q := range quotes {
			if pdf.GetY() > 262 {
				pdf.AddPage()
				drawQuoteHeader()
			}
			pdf.SetTextColor(13, 19, 33)
			pdf.SetFont("Helvetica", "B", 8)
			pdf.CellFormat(36, 7.5, truncateRunes(safeStr(q.ServiceName, q.ServiceCode), 20), "1", 0, "L", false, 0, "")
			pdf.SetFont("Helvetica", "", 7.8)
			pdf.CellFormat(24, 7.5, truncateRunes(safeStr(q.EstimatedDays, "-"), 14), "1", 0, "C", false, 0, "")
			pdf.CellFormat(20, 7.5, fmt.Sprintf("%.1f kg", q.ActualWeightKg), "1", 0, "R", false, 0, "")
			pdf.CellFormat(20, 7.5, fmt.Sprintf("%.1f kg", q.VolumetricWeightKg), "1", 0, "R", false, 0, "")
			pdf.SetFont("Helvetica", "B", 8)
			pdf.CellFormat(22, 7.5, fmt.Sprintf("%.1f kg", q.ChargeableWeightKg), "1", 0, "R", false, 0, "")
			pdf.SetFont("Helvetica", "", 7.3)
			pdf.CellFormat(30, 7.5, fmt.Sprintf("%s +%s/kg", formatIDRPDF(q.BasePrice), formatIDRPDF(q.PricePerKg)), "1", 0, "R", false, 0, "")
			pdf.SetFont("Helvetica", "B", 8.5)
			pdf.CellFormat(30, 7.5, formatIDRPDF(q.TotalShippingCost), "1", 1, "R", false, 0, "")
		}
	}

	pdf.Ln(6)
	if pdf.GetY() > 248 {
		pdf.AddPage()
	}
	pdf.SetFillColor(248, 250, 252)
	pdf.SetDrawColor(210, 206, 196)
	yBox := pdf.GetY()
	pdf.Rect(14, yBox, 182, 22, "DF")
	pdf.SetTextColor(13, 19, 33)
	pdf.SetFont("Helvetica", "B", 8)
	pdf.SetXY(17, yBox+2.5)
	pdf.CellFormat(176, 4.5, "CATATAN & KONTAK PEMESANAN", "", 1, "L", false, 0, "")
	pdf.SetTextColor(71, 85, 105)
	pdf.SetFont("Helvetica", "", 7.8)
	pdf.SetX(17)
	pdf.MultiCell(176, 4, fmt.Sprintf("Estimasi di atas berlaku untuk berat & dimensi simulasi (min. charge berlaku per layanan). Biaya asuransi atau packing kayu dihitung terpisah saat serah-terima paket.\nHubungi CS %s: Telp %s | WhatsApp %s | Email %s", safeStr(company.CompanyName, "Nusantara Xpedisi"), safeStr(company.Phone, "-"), safeStr(company.Whatsapp, "-"), safeStr(company.Email, "-")), "", "L", false)

	return pdfBytes(pdf)
}
