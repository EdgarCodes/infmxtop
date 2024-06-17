package main

import (
	"fmt"
	"walmart/infmxtop/internal/monitor"
)

func main() {
	err := monitor.Display()

	if err != nil {
		fmt.Println(err)
	}
}
