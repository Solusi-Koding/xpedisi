package routes

import (
	"net/http"
	"slices"

	"go.laravel.com/auth"
	"go.laravel.com/config"
	"go.laravel.com/routing"
	"go.laravel.com/web"

	"xpedisi/handlers/admin"
	authhandler "xpedisi/handlers/auth"
	"xpedisi/handlers/public"
	"xpedisi/models"
)

func requireRole(roles ...string) web.Middleware {
	return web.MiddlewareFunc(func(r *web.Request, next web.Next) *web.Response {
		user := models.CurrentUser(r)
		if user == nil {
			return web.Abort(http.StatusUnauthorized)
		}
		if !slices.Contains(roles, user.Role) {
			return web.JSON(map[string]any{"message": "Anda tidak memiliki izin untuk mengakses fitur ini."}).WithStatus(http.StatusForbidden)
		}
		return next(r)
	})
}

func API(route *routing.Router, cfg *config.Config) {
	// Public routes (Company Profile, Cek Tarif, Tracking)
	route.Get("/public/profile", public.Profile)
	route.Get("/public/media/brand/{file}", public.BrandMedia)
	route.Get("/public/master", public.Master)
	route.Post("/public/tariffs/check", public.CheckTariff)
	route.Get("/public/tariffs/pdf", public.TariffQuotePDF)
	route.Get("/public/tracking/{resi}", public.Tracking)
	route.Get("/public/tracking/{resi}/pdf", public.TrackingPDF)

	// Auth routes
	route.Post("/auth/login", authhandler.Login)
	route.Post("/auth/logout", authhandler.Logout)
	route.Middleware(auth.Authenticate{}).Get("/auth/me", authhandler.Me)

	// Protected Admin & Staff routes
	protected := route.Prefix("/admin").Middleware(auth.Authenticate{})

	protected.Get("/dashboard", admin.Dashboard)
	protected.Get("/settings", admin.GetSettings)

	// Branches, Services, Tariffs (read for all staff, write for admin)
	protected.Get("/branches", admin.ListBranches)
	protected.Get("/services", admin.ListServices)
	protected.Get("/tariffs", admin.ListTariffs)

	// Customers
	protected.Get("/customers", admin.ListCustomers)
	protected.Post("/customers", admin.CreateCustomer)
	protected.Put("/customers/{id}", admin.UpdateCustomer)
	protected.Delete("/customers/{id}", admin.DeleteCustomer)

	// Shipments / Orders
	protected.Get("/shipments", admin.ListShipments)
	protected.Post("/shipments", admin.CreateShipment)
	protected.Post("/shipments/bulk-tracking", admin.BulkTracking)
	protected.Get("/shipments/labels-pdf", admin.BulkShipmentLabelsPDF)
	protected.Get("/shipments/{id}", admin.GetShipment)
	protected.Put("/shipments/{id}", admin.UpdateShipment)
	protected.Get("/shipments/{id}/pdf", admin.ShipmentPDF)
	protected.Post("/shipments/{id}/tracking", admin.AddTracking)
	protected.Post("/shipments/{id}/payments", admin.RecordShipmentPayment)
	protected.Delete("/shipments/{id}", admin.DeleteShipment)

	// Finance & Accounting (admin & finance roles)
	finance := protected.Middleware(requireRole("admin", "finance"))
	finance.Get("/invoices", admin.ListInvoices)
	finance.Post("/invoices", admin.CreateInvoice)
	finance.Get("/invoices/{id}", admin.GetInvoice)
	finance.Get("/invoices/{id}/pdf", admin.InvoicePDF)
	finance.Post("/invoices/{id}/payments", admin.RecordInvoicePayment)
	finance.Post("/invoices/{id}/void", admin.VoidInvoice)

	finance.Get("/expenses", admin.ListExpenses)
	finance.Post("/expenses", admin.CreateExpense)
	finance.Put("/expenses/{id}", admin.UpdateExpense)
	finance.Delete("/expenses/{id}", admin.DeleteExpense)
	finance.Get("/payments", admin.ListPayments)

	finance.Get("/finance/report", admin.GetFinanceReport)
	finance.Get("/finance/pdf", admin.FinanceReportPDF)
	finance.Get("/finance/export", admin.ExportFinanceCSV)

	// Admin-only master configuration & user management
	adminOnly := protected.Middleware(requireRole("admin"))
	adminOnly.Post("/branches", admin.CreateBranch)
	adminOnly.Put("/branches/{id}", admin.UpdateBranch)
	adminOnly.Delete("/branches/{id}", admin.DeleteBranch)
	adminOnly.Post("/services", admin.CreateService)
	adminOnly.Put("/services/{id}", admin.UpdateService)
	adminOnly.Post("/tariffs", admin.CreateTariff)
	adminOnly.Put("/tariffs/{id}", admin.UpdateTariff)
	adminOnly.Delete("/tariffs/{id}", admin.DeleteTariff)
	adminOnly.Get("/users", admin.ListUsers)
	adminOnly.Post("/users", admin.CreateUser)
	adminOnly.Put("/users/{id}", admin.UpdateUser)
	adminOnly.Delete("/users/{id}", admin.DeleteUser)
	adminOnly.Put("/settings", admin.UpdateSettings)
	adminOnly.Post("/settings/logo", admin.UploadBrandLogo)
	adminOnly.Delete("/settings/logo", admin.DeleteBrandLogo)
}
