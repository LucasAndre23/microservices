package ports

import "github.com/lucasandre23/microservices/order/internal/application/core/domain"

// ShippingPort is an outbound port to communicate with the Shipping service
type ShippingPort interface {
	EstimateDelivery(order *domain.Order) (int32, error)
}
