package main

import (
	"bytes"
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

func TestCMParallelRoundtrip(t *testing.T) {
	data := bytes.Repeat([]byte("hcax parallel CM roundtrip 0123456789\n"), 120000)
	for _, groups := range []int{2, 4} {
		frame := cmCompressParallel(data, groups)
		if frame[0] != 2 {
			t.Fatalf("groups=%d: frame[0]=%d, want 2", groups, frame[0])
		}
		got := cmDecompress(frame, int64(len(data)))
		if !bytes.Equal(got, data) {
			t.Fatalf("groups=%d: roundtrip mismatch", groups)
		}
	}
	// Legacy single-frame format must still decode.
	single := cmCompress(data)
	got := cmDecompress(single, int64(len(data)))
	if !bytes.Equal(got, data) {
		t.Fatal("single-frame roundtrip mismatch")
	}
}

func TestWriteVerCMFrames(t *testing.T) {
	if got := writeVer(nil, false, true); got != verCMFrame {
		t.Fatalf("writeVer(cmFrames) = %d, want %d", got, verCMFrame)
	}
	if got := writeVer(nil, false); got == verCMFrame {
		t.Fatalf("writeVer(default) bumped to CM frames")
	}
}
