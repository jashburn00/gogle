package main

import(
	"fmt"
	"runtime"
)

func SayHello() string {
	foundOS := runtime.GOOS
	return fmt.Sprintf("hello %s world", foundOS)
}

func main() {
	fmt.Println(SayHello())
}
