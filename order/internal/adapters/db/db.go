package db

import (
	"fmt"

	"github.com/lucasandre23/microservices/order/internal/application/core/domain"
	"gorm.io/driver/mysql"
	"gorm.io/gorm"
)

type Order struct {
	gorm.Model
	CustomerID int64
	Status     string
	OrderItems []OrderItem
}

type OrderItem struct {
	gorm.Model
	ProductCode string
	UnitPrice   float32
	Quantity    int32
	OrderID     uint
}

// Item represents a product in stock
type Item struct {
	gorm.Model
	ProductCode string `gorm:"uniqueIndex"`
	Name        string
	UnitPrice   float32
	Stock       int32
}

type Adapter struct {
	db *gorm.DB
}

func NewAdapter(dataSourceUrl string) (*Adapter, error) {
	db, openErr := gorm.Open(mysql.Open(dataSourceUrl), &gorm.Config{})
	if openErr != nil {
		return nil, fmt.Errorf("db connection error: %v", openErr)
	}

	err := db.AutoMigrate(&Order{}, &OrderItem{}, &Item{})
	if err != nil {
		return nil, fmt.Errorf("db migration error: %v", err)
	}

	// Seed some sample items if table is empty
	var count int64
	db.Model(&Item{}).Count(&count)
	if count == 0 {
		seed := []Item{
			{ProductCode: "p1", Name: "Product 1", UnitPrice: 10.0, Stock: 100},
			{ProductCode: "p2", Name: "Product 2", UnitPrice: 20.0, Stock: 50},
			{ProductCode: "p3", Name: "Product 3", UnitPrice: 5.0, Stock: 200},
		}
		db.Create(&seed)
	}

	return &Adapter{db: db}, nil
}

// ItemsExist checks which product codes from the input are missing in the Items table
func (a *Adapter) ItemsExist(productCodes []string) ([]string, error) {
	if len(productCodes) == 0 {
		return nil, nil
	}

	var items []Item
	res := a.db.Where("product_code IN ?", productCodes).Find(&items)
	if res.Error != nil {
		return nil, res.Error
	}

	found := make(map[string]struct{})
	for _, it := range items {
		found[it.ProductCode] = struct{}{}
	}

	var missing []string
	for _, code := range productCodes {
		if _, ok := found[code]; !ok {
			missing = append(missing, code)
		}
	}

	return missing, nil
}

func (a *Adapter) Get(id string) (domain.Order, error) {
	var entity Order
	res := a.db.Preload("OrderItems").First(&entity, id)
	if res.Error != nil {
		return domain.Order{}, res.Error
	}

	var items []domain.OrderItem
	for _, it := range entity.OrderItems {
		items = append(items, domain.OrderItem{
			ProductCode: it.ProductCode,
			UnitPrice:   it.UnitPrice,
			Quantity:    it.Quantity,
		})
	}

	return domain.Order{
		ID:         int64(entity.ID),
		CustomerID: entity.CustomerID,
		Status:     entity.Status,
		OrderItems: items,
		CreatedAt:  entity.CreatedAt.Unix(),
	}, nil
}

func (a *Adapter) Save(order *domain.Order) error {
	var items []OrderItem
	for _, it := range order.OrderItems {
		items = append(items, OrderItem{
			ProductCode: it.ProductCode,
			UnitPrice:   it.UnitPrice,
			Quantity:    it.Quantity,
		})
	}

	entity := Order{
		CustomerID: order.CustomerID,
		Status:     order.Status,
		OrderItems: items,
	}

	res := a.db.Create(&entity)
	if res.Error == nil {
		order.ID = int64(entity.ID)
	}

	return res.Error
}
func (a *Adapter) UpdateStatus(orderID int64, status string) error {
	return a.db.Model(&Order{}).Where("id = ?", orderID).Update("status", status).Error
}
