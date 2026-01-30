package main

import (
	"log"

	"github.com/lucasandre23/microservices/order/config"
	"github.com/lucasandre23/microservices/order/internal/adapters/db"
	"github.com/lucasandre23/microservices/order/internal/adapters/grpc"
	payment "github.com/lucasandre23/microservices/order/internal/adapters/payment"
	shipping "github.com/lucasandre23/microservices/order/internal/adapters/shipping"
	"github.com/lucasandre23/microservices/order/internal/application/core/api"
)

func main() {
	dbAdapter, err := db.NewAdapter(config.GetDataSourceURL())
	if err != nil {
		log.Fatalf("Falha ao conectar ao banco de dados. Erro: %v", err)
	}

	paymentAdapter, err := payment.NewAdapter(config.GetPaymentServiceUrl())
	if err != nil {
		log.Fatalf("Falha ao inicializar o adaptador de pagamento. Erro: %v", err)
	}

	shippingAdapter, err := shipping.NewAdapter(config.GetShippingServiceUrl())
	if err != nil {
		log.Fatalf("Falha ao inicializar o adaptador de shipping. Erro: %v", err)
	}

	application := api.NewApplication(dbAdapter, paymentAdapter, shippingAdapter)

	grpcAdapter := grpc.NewAdapter(application, config.GetApplicationPort())
	grpcAdapter.Run()
}
