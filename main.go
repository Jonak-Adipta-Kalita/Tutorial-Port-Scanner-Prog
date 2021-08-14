package main

import (
	"fmt"
	"github.com/Jonak-Adipta-Kalita/JAK-Port-Scanner-Prog/port"
)

func main() {
	fmt.Println("Scanning Port...")

	open := port.ScanPort("tcp", "localhost", 3000)
	fmt.Printf("Port Open: %t\n", open)
	
	results := port.InitialScan("localhost")
	fmt.Println(results)
}
