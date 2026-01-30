package main

import (
	"log"
	"net"

	paymentpb "github.com/lucasandre23/microservices-proto/golang/payment"
	"github.com/lucasandre23/microservices/payment/config"
	dbadapter "github.com/lucasandre23/microservices/payment/internal/adapter/db"
	grpcadapter "github.com/lucasandre23/microservices/payment/internal/adapter/grpc"
	"github.com/lucasandre23/microservices/payment/internal/application/core/api"
	"google.golang.org/grpc"
)

func main() {
	db, err := dbadapter.NewAdapter(config.GetDataSourceURL())
	if err != nil {
		log.Fatalf("erro ao inicializar o banco: %v", err)
	}

	app := api.NewApplication(db)
	srv := grpcadapter.NewServer(app)

	lis, err := net.Listen("tcp", ":"+config.GetApplicationPort())
	if err != nil {
		log.Fatalf("falha ao escutar: %v", err)
	}

	grpcServer := grpc.NewServer()
	paymentpb.RegisterPaymentServer(grpcServer, srv)

	log.Printf("gRPC de Payment escutando em :%s", config.GetApplicationPort())
	if err := grpcServer.Serve(lis); err != nil {
		log.Fatalf("erro ao servir gRPC: %v", err)
	}
}
