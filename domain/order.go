package domain

type OrderStatus string

const (
	OrderPending OrderStatus = "PENDING"
	OrderDone    OrderStatus = "DONE"
)

type Order struct {
	ID        int
	ProductID int
	Quantity  int
	Status    OrderStatus
}
