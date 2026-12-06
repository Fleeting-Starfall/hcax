package main

import (
	"runtime"
	"testing"
)

func TestWorkers(t *testing.T) {
	old := workerLimit
	defer func() { workerLimit = old }()

	workerLimit = 0
	auto := workers()
	if auto < 1 || auto > 8 {
		t.Fatalf("auto workers = %d, want 1..8", auto)
	}
	if runtime.NumCPU() >= 1 && auto > runtime.NumCPU() {
		t.Fatalf("auto workers %d exceeds NumCPU %d", auto, runtime.NumCPU())
	}
	workerLimit = 1
	if got := workers(); got != 1 {
		t.Fatalf("workers(1) = %d", got)
	}
	workerLimit = 99
	if got := workers(); got != 8 {
		t.Fatalf("workers cap = %d, want 8", got)
	}
}
