package shipping_adapter

import (
	"context"
	"time"

	shippingpb "github.com/lucasandre23/microservices-proto/golang/shipping"
	"github.com/lucasandre23/microservices/order/internal/application/core/domain"
	"google.golang.org/grpc"
	"google.golang.org/grpc/credentials/insecure"
)

type Adapter struct {
	client shippingpb.ShippingClient
}

func NewAdapter(shippingServiceUrl string) (*Adapter, error) {
	conn, err := grpc.Dial(shippingServiceUrl, grpc.WithTransportCredentials(insecure.NewCredentials()))
	if err != nil {
		return nil, err
	}
	return &Adapter{client: shippingpb.NewShippingClient(conn)}, nil
}

func (a *Adapter) EstimateDelivery(order *domain.Order) (int32, error) {
	ctx, cancel := context.WithTimeout(context.Background(), 3*time.Second)
	defer cancel()

	var items []*shippingpb.Item
	for _, it := range order.OrderItems {
		items = append(items, &shippingpb.Item{ProductCode: it.ProductCode, Quantity: it.Quantity})
	}

	resp, err := a.client.EstimateDelivery(ctx, &shippingpb.EstimateRequest{OrderId: order.ID, Items: items})
	if err != nil {
		return 0, err
	}
	return resp.GetDeliveryDays(), nil
}
