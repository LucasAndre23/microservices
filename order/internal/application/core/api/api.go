package api

import (
	"log"

	"github.com/lucasandre23/microservices/order/internal/application/core/domain"
	"github.com/lucasandre23/microservices/order/internal/application/ports"
	portsPkg "github.com/lucasandre23/microservices/order/internal/ports"
	"google.golang.org/grpc/codes"
	"google.golang.org/grpc/status"
)

type Application struct {
	db       ports.DBPort
	payment  portsPkg.PaymentPort
	shipping portsPkg.ShippingPort
}

func NewApplication(db ports.DBPort, payment portsPkg.PaymentPort, shipping portsPkg.ShippingPort) *Application {
	return &Application{
		db:       db,
		payment:  payment,
		shipping: shipping,
	}
}

func (a Application) PlaceOrder(order domain.Order) (domain.Order, error) {
	
	if err := validateItemLimit(order); err != nil {
		return domain.Order{}, err
	}

	
	var productCodes []string
	for _, it := range order.OrderItems {
		productCodes = append(productCodes, it.ProductCode)
	}
	missing, err := a.db.ItemsExist(productCodes)
	if err != nil {
		return domain.Order{}, err
	}
	if len(missing) > 0 {
		return domain.Order{}, status.Errorf(codes.NotFound, "items not found: %v", missing)
	}

	
	if err := a.db.Save(&order); err != nil {
		return domain.Order{}, err
	}

	if err := a.payment.Charge(&order); err != nil {
		_ = a.db.UpdateStatus(order.ID, "Canceled")
		order.Status = "Canceled"
		return domain.Order{}, err
	}

	if err := a.db.UpdateStatus(order.ID, "Paid"); err != nil {
		return domain.Order{}, err
	}

	order.Status = "Paid"

	
	if a.shipping != nil {
		days, err := a.shipping.EstimateDelivery(&order)
		if err == nil {
			order.DeliveryDays = days
		} else {
			log.Printf("Falha ao estimar entrega para pedido %d: %v", order.ID, err)
		}
	}

	return order, nil
}

func validateItemLimit(order domain.Order) error {
	var totalItems int32
	for _, item := range order.OrderItems {
		totalItems += item.Quantity
	}

	if totalItems > 50 {
		return status.Errorf(codes.InvalidArgument, "Order cannot contain more than 50 items in total.")
	}

	return nil
}
