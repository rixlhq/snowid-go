package snowid_test

import (
	"errors"
	"fmt"
	"log"
	"time"

	"github.com/rixlhq/snowid-go"
)

func Example() {
	node, err := snowid.NewNode(1)
	if err != nil {
		log.Fatal(err)
	}

	first := node.Generate()
	second := node.Generate()

	fmt.Println(second > first)
	// Output: true
}

func ExampleNewNode() {
	_, err := snowid.NewNode(5000)
	fmt.Println(err)
	fmt.Println(errors.Is(err, snowid.ErrInvalidNodeID))
	// Output:
	// snowid: invalid node ID: 5000 is not between 0 and 1023
	// true
}

func ExampleWithNodeBits() {
	node, err := snowid.NewNode(1, snowid.WithNodeBits(8))
	if err != nil {
		log.Fatal(err)
	}

	fmt.Println(node.MaxNodeID()+1, "nodes")
	fmt.Println(node.MaxSequence()+1, "IDs per millisecond")
	// Output:
	// 256 nodes
	// 16384 IDs per millisecond
}

func ExampleWithEpoch() {
	epoch := time.Date(2020, 1, 1, 0, 0, 0, 0, time.UTC)

	node, err := snowid.NewNode(1, snowid.WithEpoch(epoch))
	if err != nil {
		log.Fatal(err)
	}

	fmt.Println(node.Epoch())
	// Output: 2020-01-01 00:00:00 +0000 UTC
}

func ExampleNode_Decompose() {
	node, err := snowid.NewNode(1)
	if err != nil {
		log.Fatal(err)
	}

	parts := node.Decompose(151819733950271234)
	fmt.Println(parts.Timestamp, parts.NodeID, parts.Sequence)
	// Output: 36196645248 0 3842
}

func ExampleNode_Time() {
	node, err := snowid.NewNode(1)
	if err != nil {
		log.Fatal(err)
	}

	fmt.Println(node.Time(151819733950271234))
	// Output: 2025-02-22 22:37:25.248 +0000 UTC
}

func ExampleNode_GenerateBatch() {
	node, err := snowid.NewNode(1)
	if err != nil {
		log.Fatal(err)
	}

	ids := make([]uint64, 1024)
	node.GenerateBatch(ids)

	fmt.Println(ids[1023] > ids[0])
	// Output: true
}

func ExampleNode_TryGenerate() {
	node, err := snowid.NewNode(1)
	if err != nil {
		log.Fatal(err)
	}

	id, ok := node.TryGenerate()
	if !ok {
		fmt.Println("this millisecond is full, try again shortly")

		return
	}

	fmt.Println(node.Decompose(id).NodeID)
	// Output: 1
}

func ExampleNode_TryGenerateBatch() {
	node, err := snowid.NewNode(1)
	if err != nil {
		log.Fatal(err)
	}

	// A millisecond has 4,096 IDs, so this asks for more than it can get.
	ids := make([]uint64, 5000)
	written := node.TryGenerateBatch(ids)

	fmt.Println(len(ids[:written]))
	// Output: 4096
}

func ExampleEncodeBase62() {
	fmt.Println(snowid.EncodeBase62(151819733950271234))
	// Output: BDKpYLONVK
}

func ExampleAppendBase62() {
	buf := make([]byte, 0, snowid.MaxBase62Len)
	buf = snowid.AppendBase62(buf, 151819733950271234)

	fmt.Printf("%s\n", buf)
	// Output: BDKpYLONVK
}

func ExampleDecodeBase62() {
	id, err := snowid.DecodeBase62("BDKpYLONVK")
	fmt.Println(id, err)

	_, err = snowid.DecodeBase62("not an ID")
	fmt.Println(err)
	// Output:
	// 151819733950271234 <nil>
	// snowid: invalid Base62 character: ' ' at index 3
}
