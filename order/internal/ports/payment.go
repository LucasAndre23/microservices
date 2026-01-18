package ports

import (
	"github.com/lucasandre23/microservices/order/internal/application/core/domain"
)

type PaymentPort interface {
	Charge(order *domain.Order) error
}