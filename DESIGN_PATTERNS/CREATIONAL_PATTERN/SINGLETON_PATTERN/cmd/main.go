package main

import (
	"fmt"

	singletonpattern "github.com/Stingknight/lld/DESIGN_PATTERNS/CREATIONAL_PATTERN/SINGLETON_PATTERN"
)

func main() {

    for i := 0; i < 30; i++ {
        go singletonpattern.GetInstance()
    }

    // Scanln is similar to Scan, but stops scanning at a newline and
    // after the final item there must be a newline or EOF.
    fmt.Scanln()
}