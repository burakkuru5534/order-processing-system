package main

import (
	"context"
	"fmt"
	"net/http"
	"time"

	"github.com/gorilla/mux"

	"github.com/burakkuru5534/order-processing-system/api/handler"
	"github.com/burakkuru5534/order-processing-system/service"
	"github.com/burakkuru5534/order-processing-system/store"
	"github.com/burakkuru5534/order-processing-system/worker"
)

func main() {

	ctx, cancel := context.WithCancel(context.Background())
	defer cancel()

	// store
	orderStore := store.NewOrderStore()

	// service
	orderService := service.NewOrderService(orderStore)

	// worker pool
	pool := worker.NewWorkerPool(3, 10, orderService)
	pool.Start(ctx)

	// handler (API layer)
	orderHandler := handler.NewOrderHandler(pool, orderService)

	// router
	r := mux.NewRouter()

	r.HandleFunc("/orders", orderHandler.CreateOrder).Methods("POST")
	r.HandleFunc("/orders", orderHandler.GetOrders).Methods("GET")

	// server
	server := &http.Server{
		Addr:    ":8080",
		Handler: r,
	}

	fmt.Println("server started on :8080")

	go func() {
		if err := server.ListenAndServe(); err != nil {
			fmt.Println("server error:", err)
		}
	}()

	// graceful shutdown demo
	time.Sleep(60 * time.Second)
	cancel()
	pool.Stop()
	server.Shutdown(context.Background())
}
