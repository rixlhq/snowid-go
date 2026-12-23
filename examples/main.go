// This program shows the main features of snowid.
package main

import (
	"fmt"
	"log"
	"sync"
	"time"

	"github.com/rixlhq/snowid-go"
)

func main() {
	// Give every node that runs at the same time its own node ID.
	node, err := snowid.NewNode(1)
	if err != nil {
		log.Fatal(err)
	}

	fmt.Println("=== One ID ===")

	id := node.Generate()
	parts := node.Decompose(id)

	fmt.Printf("ID:         %d\n", id)
	fmt.Printf("Created at: %s\n", node.Time(id).Format(time.RFC3339Nano))
	fmt.Printf("Node ID:    %d\n", parts.NodeID)
	fmt.Printf("Sequence:   %d\n", parts.Sequence)

	fmt.Println("\n=== Base62 ===")

	text := snowid.EncodeBase62(id)

	decoded, err := snowid.DecodeBase62(text)
	if err != nil {
		log.Fatal(err)
	}

	fmt.Printf("%d is %s and back to %d\n", id, text, decoded)

	fmt.Println("\n=== Goroutines ===")

	ids := make([]uint64, 10)

	var wg sync.WaitGroup

	for i := range ids {
		wg.Go(func() {
			ids[i] = node.Generate()
		})
	}

	wg.Wait()

	for _, id := range ids {
		fmt.Println(id)
	}

	fmt.Println("\n=== Batch ===")

	batch := make([]uint64, 100_000)
	start := time.Now()

	node.GenerateBatch(batch)

	fmt.Printf("Generated %d IDs in %v\n", len(batch), time.Since(start))

	fmt.Println("\n=== Never ahead of the clock ===")

	// The batch above used more IDs than fit in a millisecond, so the node is ahead of the clock.
	for {
		id, ok := node.TryGenerate()
		if ok {
			fmt.Printf("Got %d after the clock caught up\n", id)

			break
		}

		time.Sleep(time.Millisecond)
	}

	fmt.Println("\n=== Configuration ===")

	epoch := time.Date(2020, 1, 1, 0, 0, 0, 0, time.UTC)

	custom, err := snowid.NewNode(1, snowid.WithNodeBits(8), snowid.WithEpoch(epoch))
	if err != nil {
		log.Fatal(err)
	}

	fmt.Printf("%d nodes with %d IDs per millisecond each\n", custom.MaxNodeID()+1, custom.MaxSequence()+1)
	fmt.Printf("ID with an epoch of %s: %d\n", custom.Epoch().Format(time.DateOnly), custom.Generate())
}
