package grpc

import (
	pb "thepixpivot.com/erp/gst-module/api/proto" // Import the generated proto code
	"thepixpivot.com/erp/gst-module/internal/core/services"
	"google.golang.org/protobuf/types/known/timestamppb"
	"context"
	"thepixpivot.com/erp/gst-module/internal/core/domain"

)

// GRPCAdapter implements the gRPC server interface.
type GRPCAdapter struct {
	pb.UnimplementedGstServiceServer
	service services.EInvoiceService
}

// NewGRPCAdapter creates a new gRPC adapter.
func NewGRPCAdapter(service services.EInvoiceService) *GRPCAdapter {
	return &GRPCAdapter{service: service}
}



func (a *GRPCAdapter) GenerateEInvoice(ctx context.Context, req *pb.GenerateEInvoiceRequest) (*pb.EInvoice, error) {
	// Step 1: Translate from gRPC request to domain request
	domainReq := domain.GenerateEInvoiceRequest{
		InvoiceNumber: req.InvoiceNumber,
		SupplierGSTIN: req.SupplierGstin,
		ReceiverGSTIN: req.ReceiverGstin,
		TaxableValue:  req.TaxableValue,
		TaxAmount:     req.TaxAmount,
		HSNCode:       req.HsnCode,
		PlaceOfSupply: req.PlaceOfSupply,
	}

	// Step 2: Call the core service
	newInvoice, err := a.service.GenerateEInvoice(ctx, domainReq)
	if err != nil {
		return nil, err // In a real app, you'd convert this to a gRPC error
	}

	// Step 3: Translate from domain response to gRPC response
	grpcRes := &pb.EInvoice{
		Id:            newInvoice.ID,
		InvoiceNumber: newInvoice.InvoiceNumber,
		InvoiceDate:   timestamppb.New(newInvoice.InvoiceDate), // Convert time.Time to a Protobuf Timestamp
		SupplierGstin: newInvoice.SupplierGSTIN,
		ReceiverGstin: newInvoice.ReceiverGSTIN,
		TaxableValue:  newInvoice.TaxableValue,
		TaxAmount:     newInvoice.TaxAmount,
		HsnCode:       newInvoice.HSNCode,
		PlaceOfSupply: newInvoice.PlaceOfSupply,
	}

	return grpcRes, nil
}