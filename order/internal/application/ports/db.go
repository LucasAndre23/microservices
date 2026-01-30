package ports

import "github.com/lucasandre23/microservices/order/internal/application/core/domain"

type DBPort interface {
	Get(id string) (domain.Order, error)
	Save(*domain.Order) error
	UpdateStatus(orderID int64, status string) error
	ItemsExist(productCodes []string) ([]string, error)
}
