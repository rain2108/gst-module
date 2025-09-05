package database

import (
	"context"
	"database/sql" // A standard library for DB connections
	"strconv"
	"thepixpivot.com/erp/gst-module/internal/core/services"
	"thepixpivot.com/erp/gst-module/internal/core/domain"
)

import db "thepixpivot.com/erp/gst-module/internal/adapters/database/sqlc"

// eInvoiceRepository implements the services.EInvoiceRepository interface.
type eInvoiceRepository struct {
	db      *sql.DB
	queries *db.Queries
}

// NewEInvoiceRepository creates a new repository for e-invoices.
func NewEInvoiceRepository(conn *sql.DB) services.EInvoiceRepository {
	queries := db.New(conn)
	return &eInvoiceRepository{
		db:      conn,
		queries: queries,
	}
}

// Save persists a new e-invoice to the database.
func (r *eInvoiceRepository) Save(ctx context.Context, invoice domain.EInvoice) error {
	// Translate from the domain model to the sqlc-generated params model
	params := db.CreateEInvoiceParams{
		ID:            invoice.ID,
		InvoiceNumber: invoice.InvoiceNumber,
		InvoiceDate:   invoice.InvoiceDate,
		SupplierGstin: invoice.SupplierGSTIN,
		ReceiverGstin: invoice.ReceiverGSTIN,
		TaxableValue:  strconv.FormatFloat(invoice.TaxableValue, 'f', 2, 64),
		TaxAmount:     strconv.FormatFloat(invoice.TaxAmount, 'f', 2, 64),
		HsnCode:       invoice.HSNCode,
		PlaceOfSupply: invoice.PlaceOfSupply,
	}

	// Call the sqlc-generated method to execute the INSERT query
	return r.queries.CreateEInvoice(ctx, params)
}