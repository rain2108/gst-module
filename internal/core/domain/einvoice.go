package domain

import "time"

// EInvoice represents the core e-invoice entity in our domain.
type EInvoice struct {
	ID            string
	InvoiceNumber string
	InvoiceDate   time.Time
	SupplierGSTIN string
	ReceiverGSTIN string
	TaxableValue  float64
	TaxAmount     float64
	HSNCode       string
	PlaceOfSupply string
}

// GenerateEInvoiceRequest contains the data needed to create a new EInvoice.
type GenerateEInvoiceRequest struct {
	InvoiceNumber string
	SupplierGSTIN string
	ReceiverGSTIN string
	TaxableValue  float64
	TaxAmount     float64
	HSNCode       string
	PlaceOfSupply string
}

