package main

import (
	"fmt"

	"github.com/YasminSouza21/patterns/patterns"
)

func main() {

	fmt.Println("=== FACTORY METHOD ===")
	patterns.RunFactoryMethod()

	fmt.Println()

	fmt.Println("=== ADAPTER ===")
	patterns.RunAdapter()

	fmt.Println()

	fmt.Println("=== OBSERVER ===")
	patterns.RunObserver()
}
