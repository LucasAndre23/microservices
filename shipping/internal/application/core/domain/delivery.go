package domain

type Item struct {
	ProductCode string
	Quantity    int32
}

func CalculateDeliveryDays(items []Item) int32 {
	var total int32
	for _, it := range items {
		total += it.Quantity
	}
	// min 1 day, +1 day per 5 units
	days := int32(1) + total/5
	return days
}
