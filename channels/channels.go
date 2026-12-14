package channels

import (
	"fmt"
	"sync"
	"time"
)

func SendToNilChannelblocsforever() {
	c := make(chan string, 100)

	c <- "let's get started"
	// receive from closed channel receives the zero value
	close(c)
	// prints zero value -> emptry string
	// for i := 0; i < 3; i++ {
	// 	fmt.Printf("%q \n", <-c)
	// }

	for v := range c {
		fmt.Printf("using range : \n  %q \n", v)
	}
}

func task(name string) {
	for i := range 3 {
		fmt.Println(name, i)
		time.Sleep(time.Second)
	}
}

func ExampleOfconcurrency() {
	go task("A")
	go task("B")
	time.Sleep(4 * time.Second)
}

func ExampleOfconcurrencyWithWaitGroup() {
	var wg sync.WaitGroup
	wg.Add(2)
	go func() {
		defer wg.Done()
		task("A")
	}()
	go func() {
		defer wg.Done()
		task("B")
	}()
	wg.Wait()
}
