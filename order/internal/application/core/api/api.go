package api

import (
	"github.com/lucasandre23/microservices/order/internal/application/core/domain"
	"github.com/lucasandre23/microservices/order/internal/application/ports"
	portsPkg "github.com/lucasandre23/microservices/order/internal/ports"
)

type Application struct {
	db      ports.DBPort
	payment portsPkg.PaymentPort
}

func NewApplication(db ports.DBPort, payment portsPkg.PaymentPort) *Application {
	return &Application{
		db:      db,
		payment: payment,
	}
}

func (a *Application) PlaceOrder(order domain.Order) (domain.Order, error) {
	err := a.db.Save(&order)
	if err != nil {
		return domain.Order{}, err
	}

	paymentErr := a.payment.Charge(order)
	if paymentErr != nil {
		return domain.Order{}, paymentErr
	}

	return order, nil
}
