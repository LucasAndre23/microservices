package payment_adapter

import (
	"context"
	"log"

	"github.com/lucasandre23/microservices-proto/golang/payment"
	"github.com/lucasandre23/microservices/order/internal/application/core/domain"
	"google.golang.org/grpc"
	"google.golang.org/grpc/credentials/insecure"
)

type Adapter struct {
	payment payment.PaymentClient // Cliente gerado pelo compilador Protobuf
}

func NewAdapter(paymentServiceUrl string) (*Adapter, error) {
	var opts []grpc.DialOption
	opts = append(opts, grpc.WithTransportCredentials(insecure.NewCredentials()))

	// Conecta ao microserviço de pagamento
	conn, err := grpc.Dial(paymentServiceUrl, opts...)
	if err != nil {
		log.Printf("Erro ao conectar ao serviço de pagamento: %v", err)
		return nil, err
	}

	client := payment.NewPaymentClient(conn) // Inicializa o stub (cliente)
	return &Adapter{payment: client}, nil
}

func (a *Adapter) Charge(order domain.Order) error {
	_, err := a.payment.Create(context.Background(), &payment.CreatePaymentRequest{
		UserId:     order.CustomerID,
		OrderId:    order.ID,
		TotalPrice: order.TotalPrice(),
	})

	if err != nil {
		log.Printf("Erro ao processar cobrança para o pedido %d: %v", order.ID, err)
	}

	return err
}
