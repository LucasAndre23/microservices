package grpc

import (
	"context"

	shippingpb "github.com/lucasandre23/microservices-proto/golang/shipping"
	"github.com/lucasandre23/microservices/shipping/internal/application/core/api"
	"github.com/lucasandre23/microservices/shipping/internal/application/core/domain"
)

type Server struct {
	shippingpb.UnimplementedShippingServer
	app *api.Application
}

func NewServer(app *api.Application) *Server { return &Server{app: app} }

func (s *Server) EstimateDelivery(ctx context.Context, req *shippingpb.EstimateRequest) (*shippingpb.EstimateResponse, error) {
	var items []domain.Item
	for _, it := range req.Items {
		items = append(items, domain.Item{ProductCode: it.ProductCode, Quantity: it.Quantity})
	}
	// Using app to calculate
	days, _ := s.app.EstimateDelivery(items)
	return &shippingpb.EstimateResponse{DeliveryDays: days}, nil
}
