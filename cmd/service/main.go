package main

import (
	"database/sql"
	"fmt"
	"log"
	"net"
	"os"

	// Database driver for PostgreSQL
	_ "github.com/jackc/pgx/v5/stdlib"

	// Our packages (make sure these paths match your project)
	pb "thepixpivot.com/erp/gst-module/api/proto"
	database_adapter "thepixpivot.com/erp/gst-module/internal/adapters/database"
	grpc_adapter "thepixpivot.com/erp/gst-module/internal/adapters/grpc"
	services "thepixpivot.com/erp/gst-module/internal/core/services"

	// gRPC
	"google.golang.org/grpc"
	"google.golang.org/grpc/reflection"
)

func main() {
	// --- 1. Connect to the Database ---
	// We'll get the connection string from an environment variable for security.
	dbURL := os.Getenv("DATABASE_URL")
	if dbURL == "" {
		// A default for local development
		dbURL = "postgres://postgres:mysecretpassword@localhost:5432/postgres?sslmode=disable"
	}
	conn, err := sql.Open("pgx", dbURL)
	if err != nil {
		log.Fatalf("failed to connect to database: %v", err)
	}
	defer conn.Close()

	// --- 2. Initialize Adapters and Services (The "Wiring") ---
	// The hexagonal architecture comes to life here.
	dbAdapter := database_adapter.NewEInvoiceRepository(conn)
	coreService := services.NewService(dbAdapter)
	grpcAdapter := grpc_adapter.NewGRPCAdapter(coreService)

	// --- 3. Start the gRPC Server ---
	lis, err := net.Listen("tcp", ":50051") // Listen on port 50051
	if err != nil {
		log.Fatalf("failed to listen: %v", err)
	}

	grpcServer := grpc.NewServer()
	// Register our gRPC adapter with the server.
	pb.RegisterGstServiceServer(grpcServer, grpcAdapter)

	reflection.Register(grpcServer)

	fmt.Println("gRPC server listening on :50051")
	if err := grpcServer.Serve(lis); err != nil {
		log.Fatalf("failed to serve: %v", err)
	}
}