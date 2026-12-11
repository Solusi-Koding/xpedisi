package models

import "time"

type CompanySetting struct {
	ID                int64     `db:"id" json:"id"`
	CompanyName       string    `db:"company_name" json:"company_name"`
	Tagline           string    `db:"tagline" json:"tagline"`
	Description       string    `db:"description" json:"description"`
	Address           string    `db:"address" json:"address"`
	City              string    `db:"city" json:"city"`
	Phone             string    `db:"phone" json:"phone"`
	Whatsapp          string    `db:"whatsapp" json:"whatsapp"`
	Email             string    `db:"email" json:"email"`
	Website           string    `db:"website" json:"website"`
	NPWP              string    `db:"npwp" json:"npwp"`
	BankName          string    `db:"bank_name" json:"bank_name"`
	BankAccountNumber string    `db:"bank_account_number" json:"bank_account_number"`
	BankAccountHolder string    `db:"bank_account_holder" json:"bank_account_holder"`
	LogoURL           string    `db:"logo_url" json:"logo_url"`
	LogoInDocs        bool      `db:"logo_in_docs" json:"logo_in_docs"`
	VolumetricDivisor int       `db:"volumetric_divisor" json:"volumetric_divisor"`
	ResiPrefix        string    `db:"resi_prefix" json:"resi_prefix"`
	InvoicePrefix     string    `db:"invoice_prefix" json:"invoice_prefix"`
	CreatedAt         time.Time `db:"created_at" json:"created_at"`
	UpdatedAt         time.Time `db:"updated_at" json:"updated_at"`
}

type Branch struct {
	ID        int64     `db:"id" json:"id"`
	Code      string    `db:"code" json:"code"`
	Name      string    `db:"name" json:"name"`
	City      string    `db:"city" json:"city"`
	Province  string    `db:"province" json:"province"`
	Address   string    `db:"address" json:"address"`
	Phone     string    `db:"phone" json:"phone"`
	IsHub     bool      `db:"is_hub" json:"is_hub"`
	IsActive  bool      `db:"is_active" json:"is_active"`
	CreatedAt time.Time `db:"created_at" json:"created_at"`
	UpdatedAt time.Time `db:"updated_at" json:"updated_at"`
}

type ServiceType struct {
	ID                int64     `db:"id" json:"id"`
	Code              string    `db:"code" json:"code"`
	Name              string    `db:"name" json:"name"`
	Description       string    `db:"description" json:"description"`
	SLADaysMin        int       `db:"sla_days_min" json:"sla_days_min"`
	SLADaysMax        int       `db:"sla_days_max" json:"sla_days_max"`
	VolumetricDivisor int       `db:"volumetric_divisor" json:"volumetric_divisor"`
	IsActive          bool      `db:"is_active" json:"is_active"`
	CreatedAt         time.Time `db:"created_at" json:"created_at"`
	UpdatedAt         time.Time `db:"updated_at" json:"updated_at"`
}

type Tariff struct {
	ID                  int64     `db:"id" json:"id"`
	OriginBranchID      int64     `db:"origin_branch_id" json:"origin_branch_id"`
	DestinationBranchID int64     `db:"destination_branch_id" json:"destination_branch_id"`
	ServiceTypeID       int64     `db:"service_type_id" json:"service_type_id"`
	BasePrice           int64     `db:"base_price" json:"base_price"`
	PricePerKg          int64     `db:"price_per_kg" json:"price_per_kg"`
	MinWeightKg         float64   `db:"min_weight_kg" json:"min_weight_kg"`
	EstimatedDays       string    `db:"estimated_days" json:"estimated_days"`
	IsActive            bool      `db:"is_active" json:"is_active"`
	CreatedAt           time.Time `db:"created_at" json:"created_at"`
	UpdatedAt           time.Time `db:"updated_at" json:"updated_at"`
}

type TariffDetail struct {
	Tariff
	OriginBranchCode      string `db:"origin_branch_code" json:"origin_branch_code,omitempty"`
	OriginBranchName      string `db:"origin_branch_name" json:"origin_branch_name,omitempty"`
	OriginCity            string `db:"origin_city" json:"origin_city,omitempty"`
	DestinationBranchCode string `db:"destination_branch_code" json:"destination_branch_code,omitempty"`
	DestinationBranchName string `db:"destination_branch_name" json:"destination_branch_name,omitempty"`
	DestinationCity       string `db:"destination_city" json:"destination_city,omitempty"`
	ServiceCode           string `db:"service_code" json:"service_code,omitempty"`
	ServiceName           string `db:"service_name" json:"service_name,omitempty"`
}

type Customer struct {
	ID               int64     `db:"id" json:"id"`
	Code             string    `db:"code" json:"code"`
	Name             string    `db:"name" json:"name"`
	Type             string    `db:"type" json:"type"`
	ContactPerson    string    `db:"contact_person" json:"contact_person"`
	Phone            string    `db:"phone" json:"phone"`
	Email            string    `db:"email" json:"email"`
	Address          string    `db:"address" json:"address"`
	City             string    `db:"city" json:"city"`
	NPWP             string    `db:"npwp" json:"npwp"`
	CreditLimit      int64     `db:"credit_limit" json:"credit_limit"`
	PaymentTermsDays int       `db:"payment_terms_days" json:"payment_terms_days"`
	IsActive         bool      `db:"is_active" json:"is_active"`
	CreatedAt        time.Time `db:"created_at" json:"created_at"`
	UpdatedAt        time.Time `db:"updated_at" json:"updated_at"`
}

type CustomerSummary struct {
	Customer
	OutstandingBalance int64 `db:"outstanding_balance" json:"outstanding_balance"`
	TotalOrders        int64 `db:"total_orders" json:"total_orders"`
}
