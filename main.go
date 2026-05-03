package main

import (
	"context"
	"fmt"
	"time"

	"github.com/burakkuru5534/order-processing-system/domain"
	"github.com/burakkuru5534/order-processing-system/service"
	"github.com/burakkuru5534/order-processing-system/store"
	"github.com/burakkuru5534/order-processing-system/worker"
)

func main() {

	// =========================
	// 1. CONTEXT (shutdown control)
	// =========================
	ctx, cancel := context.WithCancel(context.Background())
	defer cancel()

	// =========================
	// 2. STORE (in-memory DB)
	// =========================
	orderStore := store.NewOrderStore()

	// =========================
	// 3. SERVICE (business layer)
	// =========================
	orderService := service.NewOrderService(orderStore)

	// =========================
	// 4. WORKER POOL
	// =========================
	pool := worker.NewWorkerPool(
		3,  // worker count
		10, // queue buffer size
		orderService,
	)

	// start workers
	pool.Start(ctx)

	// =========================
	// 5. SIMULATE API TRAFFIC
	// =========================
	go func() {

		for i := 1; i <= 10; i++ {

			order := domain.Order{
				ID:        i,
				ProductID: i * 100,
				Quantity:  i,
				Status:    domain.OrderPending,
			}

			fmt.Println("submitted order:", order.ID)

			pool.Submit(order)

			time.Sleep(200 * time.Millisecond)
		}
	}()

	// =========================
	// 6. RUN SYSTEM
	// =========================
	time.Sleep(3 * time.Second)

	// =========================
	// 7. GRACEFUL SHUTDOWN
	// =========================
	fmt.Println("shutting down system...")
	cancel()

	pool.Stop()

	// =========================
	// 8. FINAL OUTPUT
	// =========================
	fmt.Println("final orders in store:")
	orders := orderService.GetOrders()

	for _, o := range orders {
		fmt.Printf("OrderID=%d Status=%s Qty=%d\n", o.ID, o.Status, o.Quantity)
	}
}
