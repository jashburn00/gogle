package main

import (
	"testing"
	"fmt"
	"runtime"
)

func TestSayHello(t *testing.T) {
	got := SayHello()
	want:= fmt.Sprintf("hello %s world", runtime.GOOS)

	if got != want {
		t.Errorf("got %q want %q", got, want)
	}
}
