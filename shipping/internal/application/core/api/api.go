package api

import "github.com/lucasandre23/microservices/shipping/internal/application/core/domain"

type Application struct{}

func NewApplication() *Application { return &Application{} }

func (a *Application) EstimateDelivery(items []domain.Item) (int32, error) {
	return domain.CalculateDeliveryDays(items), nil
}
