package services

import ("thepixpivot.com/erp/gst-module/internal/core/domain"
		"time"
		"github.com/google/uuid"
		"context") // Note the import

// EInvoiceService is a primary port that defines the application's behavior.
type EInvoiceService interface {
	GenerateEInvoice(ctx context.Context, req domain.GenerateEInvoiceRequest) (*domain.EInvoice, error)
}

// EInvoiceRepository is a secondary (driven) port for persistence.
type EInvoiceRepository interface {
	Save(ctx context.Context, invoice domain.EInvoice) error
}

// service implements the EInvoiceService.
type service struct {
	repo EInvoiceRepository
}

// NewService is a factory function that creates a new EInvoiceService.
func NewService(repo EInvoiceRepository) EInvoiceService {
	return &service{
		repo: repo,
	}
}

// GenerateEInvoice creates a new EInvoice, assigns an ID and date, and saves it.
func (s *service) GenerateEInvoice(ctx context.Context, req domain.GenerateEInvoiceRequest) (*domain.EInvoice, error) {
	newInvoice := &domain.EInvoice{
		ID:            uuid.NewString(), // Generate a new unique ID
		InvoiceNumber: req.InvoiceNumber,
		InvoiceDate:   time.Now(), // Use the current time
		SupplierGSTIN: req.SupplierGSTIN,
		ReceiverGSTIN: req.ReceiverGSTIN,
		TaxableValue:  req.TaxableValue,
		TaxAmount:     req.TaxAmount,
		HSNCode:       req.HSNCode,
		PlaceOfSupply: req.PlaceOfSupply,
	}

	// Call the repository to save the new invoice.
	err := s.repo.Save(ctx, *newInvoice)
	if err != nil {
		return nil, err // If saving fails, return the error.
	}

	return newInvoice, nil
}
