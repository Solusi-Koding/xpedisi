package models

import "time"

type Shipment struct {
	ID                  int64      `db:"id" json:"id"`
	TrackingNumber      string     `db:"tracking_number" json:"tracking_number"`
	CustomerID          *int64     `db:"customer_id" json:"customer_id"`
	OriginBranchID      int64      `db:"origin_branch_id" json:"origin_branch_id"`
	DestinationBranchID int64      `db:"destination_branch_id" json:"destination_branch_id"`
	CurrentBranchID     *int64     `db:"current_branch_id" json:"current_branch_id"`
	ServiceTypeID       int64      `db:"service_type_id" json:"service_type_id"`
	InvoiceID           *int64     `db:"invoice_id" json:"invoice_id"`
	SenderName          string     `db:"sender_name" json:"sender_name"`
	SenderPhone         string     `db:"sender_phone" json:"sender_phone"`
	SenderAddress       string     `db:"sender_address" json:"sender_address"`
	ReceiverName        string     `db:"receiver_name" json:"receiver_name"`
	ReceiverPhone       string     `db:"receiver_phone" json:"receiver_phone"`
	ReceiverAddress     string     `db:"receiver_address" json:"receiver_address"`
	ItemDescription     string     `db:"item_description" json:"item_description"`
	CollyCount          int        `db:"colly_count" json:"colly_count"`
	ActualWeightKg      float64    `db:"actual_weight_kg" json:"actual_weight_kg"`
	LengthCm            float64    `db:"length_cm" json:"length_cm"`
	WidthCm             float64    `db:"width_cm" json:"width_cm"`
	HeightCm            float64    `db:"height_cm" json:"height_cm"`
	VolumetricWeightKg  float64    `db:"volumetric_weight_kg" json:"volumetric_weight_kg"`
	ChargeableWeightKg  float64    `db:"chargeable_weight_kg" json:"chargeable_weight_kg"`
	ShippingCost        int64      `db:"shipping_cost" json:"shipping_cost"`
	InsuranceCost       int64      `db:"insurance_cost" json:"insurance_cost"`
	PackingCost         int64      `db:"packing_cost" json:"packing_cost"`
	DiscountAmount      int64      `db:"discount_amount" json:"discount_amount"`
	TotalCost           int64      `db:"total_cost" json:"total_cost"`
	PaymentMethod       string     `db:"payment_method" json:"payment_method"`
	PaymentStatus       string     `db:"payment_status" json:"payment_status"`
	PaidAmount          int64      `db:"paid_amount" json:"paid_amount"`
	PaidAt              *time.Time `db:"paid_at" json:"paid_at"`
	Status              string     `db:"status" json:"status"`
	ReceivedBy          string     `db:"received_by" json:"received_by"`
	DeliveredAt         *time.Time `db:"delivered_at" json:"delivered_at"`
	Notes               string     `db:"notes" json:"notes"`
	CreatedBy           *int64     `db:"created_by" json:"created_by"`
	CreatedAt           time.Time  `db:"created_at" json:"created_at"`
	UpdatedAt           time.Time  `db:"updated_at" json:"updated_at"`
}

type ShipmentDetail struct {
	Shipment
	OriginBranchCode      string `db:"origin_branch_code" json:"origin_branch_code,omitempty"`
	OriginBranchName      string `db:"origin_branch_name" json:"origin_branch_name,omitempty"`
	OriginCity            string `db:"origin_city" json:"origin_city,omitempty"`
	DestinationBranchCode string `db:"destination_branch_code" json:"destination_branch_code,omitempty"`
	DestinationBranchName string `db:"destination_branch_name" json:"destination_branch_name,omitempty"`
	DestinationCity       string `db:"destination_city" json:"destination_city,omitempty"`
	CurrentBranchName     string `db:"current_branch_name" json:"current_branch_name,omitempty"`
	ServiceCode           string `db:"service_code" json:"service_code,omitempty"`
	ServiceName           string `db:"service_name" json:"service_name,omitempty"`
	CustomerName          string `db:"customer_name" json:"customer_name,omitempty"`
	InvoiceNumber         string `db:"invoice_number" json:"invoice_number,omitempty"`
}

type ShipmentTracking struct {
	ID            int64     `db:"id" json:"id"`
	ShipmentID    int64     `db:"shipment_id" json:"shipment_id"`
	BranchID      *int64    `db:"branch_id" json:"branch_id"`
	Status        string    `db:"status" json:"status"`
	Location      string    `db:"location" json:"location"`
	Description   string    `db:"description" json:"description"`
	UpdatedByName string    `db:"updated_by_name" json:"updated_by_name"`
	TrackedAt     time.Time `db:"tracked_at" json:"tracked_at"`
	CreatedAt     time.Time `db:"created_at" json:"created_at"`
	UpdatedAt     time.Time `db:"updated_at" json:"updated_at"`
}

type Invoice struct {
	ID             int64     `db:"id" json:"id"`
	InvoiceNumber  string    `db:"invoice_number" json:"invoice_number"`
	CustomerID     int64     `db:"customer_id" json:"customer_id"`
	IssueDate      string    `db:"issue_date" json:"issue_date"`
	DueDate        string    `db:"due_date" json:"due_date"`
	Subtotal       int64     `db:"subtotal" json:"subtotal"`
	TaxAmount      int64     `db:"tax_amount" json:"tax_amount"`
	DiscountAmount int64     `db:"discount_amount" json:"discount_amount"`
	TotalAmount    int64     `db:"total_amount" json:"total_amount"`
	PaidAmount     int64     `db:"paid_amount" json:"paid_amount"`
	Status         string    `db:"status" json:"status"`
	Notes          string    `db:"notes" json:"notes"`
	CreatedBy      *int64    `db:"created_by" json:"created_by"`
	CreatedAt      time.Time `db:"created_at" json:"created_at"`
	UpdatedAt      time.Time `db:"updated_at" json:"updated_at"`
}

type InvoiceDetail struct {
	Invoice
	CustomerName  string `db:"customer_name" json:"customer_name,omitempty"`
	CustomerPhone string `db:"customer_phone" json:"customer_phone,omitempty"`
	CustomerCity  string `db:"customer_city" json:"customer_city,omitempty"`
	ShipmentCount int64  `db:"shipment_count" json:"shipment_count,omitempty"`
}

type Payment struct {
	ID            int64     `db:"id" json:"id"`
	PaymentNumber string    `db:"payment_number" json:"payment_number"`
	ShipmentID    *int64    `db:"shipment_id" json:"shipment_id"`
	InvoiceID     *int64    `db:"invoice_id" json:"invoice_id"`
	CustomerID    *int64    `db:"customer_id" json:"customer_id"`
	BranchID      *int64    `db:"branch_id" json:"branch_id"`
	Amount        int64     `db:"amount" json:"amount"`
	Method        string    `db:"method" json:"method"`
	ReferenceNo   string    `db:"reference_no" json:"reference_no"`
	PaymentDate   string    `db:"payment_date" json:"payment_date"`
	Notes         string    `db:"notes" json:"notes"`
	RecordedBy    *int64    `db:"recorded_by" json:"recorded_by"`
	CreatedAt     time.Time `db:"created_at" json:"created_at"`
	UpdatedAt     time.Time `db:"updated_at" json:"updated_at"`
}

type PaymentDetail struct {
	Payment
	TrackingNumber string `db:"tracking_number" json:"tracking_number,omitempty"`
	InvoiceNumber  string `db:"invoice_number" json:"invoice_number,omitempty"`
	CustomerName   string `db:"customer_name" json:"customer_name,omitempty"`
}

type Expense struct {
	ID            int64     `db:"id" json:"id"`
	ExpenseNumber string    `db:"expense_number" json:"expense_number"`
	BranchID      *int64    `db:"branch_id" json:"branch_id"`
	Category      string    `db:"category" json:"category"`
	Description   string    `db:"description" json:"description"`
	Amount        int64     `db:"amount" json:"amount"`
	ExpenseDate   string    `db:"expense_date" json:"expense_date"`
	PaymentMethod string    `db:"payment_method" json:"payment_method"`
	ReferenceNo   string    `db:"reference_no" json:"reference_no"`
	RecordedBy    *int64    `db:"recorded_by" json:"recorded_by"`
	CreatedAt     time.Time `db:"created_at" json:"created_at"`
	UpdatedAt     time.Time `db:"updated_at" json:"updated_at"`
}

type ExpenseDetail struct {
	Expense
	BranchName string `db:"branch_name" json:"branch_name,omitempty"`
}
