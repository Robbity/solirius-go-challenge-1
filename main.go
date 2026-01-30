package main

import (
	"encoding/json"
	"fmt"
	"os"
	"time"
)

type Order struct {
	ID         int    `json:"id"`
	Type       string `json:"type"`
	PrepTimeMs int    `json:"prep_time_ms"`
}

// TODO: After implementing ProcessOrders, try adjusting NumBaristas!
const NumBaristas = 9

func ProcessOrders(orders []Order) {
	for _, order := range orders {
		prepTimeSimulation(order.PrepTimeMs)
	}

	// TODO: This function currently processes the orders one by one... far too slow!
	// - You must spawn "Barista" workers (Goroutines) to process orders in parallel.
	// - Use Channels to ensure no order is dropped or processed twice.
}

// DON'T TOUCH
func prepTimeSimulation(PrepTimeMs int) {
	time.Sleep(time.Duration(PrepTimeMs) * time.Millisecond)
}

func main() {
	// DON'T TOUCH :)
	data, err := os.ReadFile("orders.json")
	if err != nil {
		panic(err)
	}

	var orders []Order
	if err := json.Unmarshal(data, &orders); err != nil {
		panic(err)
	}

	totalWorkTime := 0
	for _, order := range orders {
		totalWorkTime += order.PrepTimeMs
	}
	totalWorkDuration := time.Duration(totalWorkTime) * time.Millisecond

	start := time.Now()
	ProcessOrders(orders)
	executionTime := time.Since(start)

	fmt.Printf("Execution time: %.2f seconds\n", executionTime.Seconds())
	fmt.Printf("Total Work time: %.2f seconds\n", totalWorkDuration.Seconds())

	optimal := totalWorkDuration / NumBaristas
	fmt.Printf("Optimal execution time: %.2f seconds\n", optimal.Seconds())
}
