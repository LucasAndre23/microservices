package api

import (
	"errors"
	"testing"

	"github.com/lucasandre23/microservices/order/internal/application/core/domain"
)

type fakeDB struct {
	SaveCalled bool
	Items      map[string]struct{}
}

func (f *fakeDB) Get(id string) (domain.Order, error)             { return domain.Order{}, nil }
func (f *fakeDB) Save(o *domain.Order) error                      { f.SaveCalled = true; o.ID = 1; return nil }
func (f *fakeDB) UpdateStatus(orderID int64, status string) error { return nil }
func (f *fakeDB) ItemsExist(productCodes []string) ([]string, error) {
	var missing []string
	for _, c := range productCodes {
		if _, ok := f.Items[c]; !ok {
			missing = append(missing, c)
		}
	}
	return missing, nil
}

type failingPayment struct{}

func (f *failingPayment) Charge(order *domain.Order) error { return errors.New("charge failed") }

type okPayment struct{}

func (p *okPayment) Charge(order *domain.Order) error { return nil }

type fakeShipping struct{}

func (f *fakeShipping) EstimateDelivery(order *domain.Order) (int32, error) { return 3, nil }

func TestPlaceOrder_MissingItem(t *testing.T) {
	fake := &fakeDB{Items: map[string]struct{}{"p1": {}}}
	app := NewApplication(fake, &okPayment{}, &fakeShipping{})

	ord := domain.NewOrder(1, []domain.OrderItem{{ProductCode: "pX", UnitPrice: 10, Quantity: 1}})

	_, err := app.PlaceOrder(ord)
	if err == nil {
		t.Fatalf("esperado erro para itens faltantes, obteve nil")
	}
}

func TestPlaceOrder_Success(t *testing.T) {
	fake := &fakeDB{Items: map[string]struct{}{"p1": {}, "p2": {}}}
	app := NewApplication(fake, &okPayment{}, &fakeShipping{})

	ord := domain.NewOrder(1, []domain.OrderItem{{ProductCode: "p1", UnitPrice: 10, Quantity: 1}})

	res, err := app.PlaceOrder(ord)
	if err != nil {
		t.Fatalf("erro inesperado: %v", err)
	}
	if res.Status != "Paid" {
		t.Fatalf("esperado status Paid, obteve %s", res.Status)
	}
	if !fake.SaveCalled {
		t.Fatalf("esperado Save ter sido chamado")
	}
	if res.DeliveryDays != 3 {
		t.Fatalf("esperado DeliveryDays 3, obteve %d", res.DeliveryDays)
	}
}
