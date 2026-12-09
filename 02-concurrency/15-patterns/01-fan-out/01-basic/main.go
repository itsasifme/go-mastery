// Basic: several workers share the work from one channel.
//
// A warehouse gets orders, and packers pack them.
//
// Problem: one packer packs every order alone, one after another. The
// orders wait in line, and it takes a long time.
//
// Fix: start a few packers that take orders from the same channel. Each
// order goes to one packer only: the first one that's free. They finish
// much sooner. A fast packer is free more often, so it packs more orders.
// main runs both, so you can compare.
//
// Try: in pack, set packTime to packTimeUnit. Now all packers are equally
// fast, and each packs about the same number of orders.
//
// Real use:
//   - workers reading the same SQS queue, or a Kafka consumer group. Each
//     message is handled once.
//   - sharing CPU-heavy work across runtime.NumCPU() goroutines.
//
// Run: go run ./02-concurrency/15-patterns/01-fan-out/01-basic
package main

import (
	"fmt"
	"sync"
	"time"
)

const (
	orderCount   = 12
	packTimeUnit = 20 * time.Millisecond // packer 1's time per order. Packer 2 takes twice as long, and so on
	roundTo      = 10 * time.Millisecond
)

func main() {
	const packerCount = 3

	fmt.Println("problem, one packer:")
	packOrders(1)

	fmt.Println("fix, several packers share the orders:")
	packOrders(packerCount)
}

// packOrders starts packerCount packers that read the same orders channel,
// waits for them, and prints how many orders each packed and how long it
// took.
func packOrders(packerCount int) {
	start := time.Now()
	orders := make(chan int) // queueOrders -> packers: order numbers

	go queueOrders(orderCount, orders)

	packed := make([]int, packerCount) // each packer writes only its own index
	var wg sync.WaitGroup
	wg.Add(packerCount)
	for id := range packerCount {
		go pack(id+1, orders, &packed[id], &wg)
	}
	wg.Wait()

	for id, n := range packed {
		fmt.Printf("  packer %d packed %d orders\n", id+1, n)
	}
	fmt.Println("  took", time.Since(start).Round(roundTo))
}

// queueOrders sends order numbers 1 to count, then closes orders.
func queueOrders(count int, orders chan<- int) {
	defer close(orders)
	for i := range count {
		orders <- i + 1
	}
}

// pack packs orders until the channel is closed, and counts them in packed.
func pack(id int, orders <-chan int, packed *int, wg *sync.WaitGroup) {
	defer wg.Done()

	packTime := time.Duration(id) * packTimeUnit // higher id = slower packer
	for range orders {
		time.Sleep(packTime) // simulate packing one order
		*packed++
	}
}
