package main

import(
	"fmt"
	"runtime"
)

func main() {
	foundOS := runtime.GOOS

	fmt.Printf("hello %s world", foundOS)
}
