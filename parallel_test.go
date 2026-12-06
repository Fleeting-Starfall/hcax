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

func TestCMParallelDecodeRoundtrip(t *testing.T) {
	data := bytes.Repeat([]byte("hcax parallel CM decode 0123456789\n"), 60000)
	frame := cmCompressParallel(data, 4)
	out, ok, err := cmDecompressParallel(frame, int64(len(data)), 4)
	if err != nil || !ok {
		t.Fatalf("parallel decode ok=%v err=%v", ok, err)
	}
	if !bytes.Equal(out, data) {
		t.Fatal("parallel decode mismatch")
	}
	if _, _, err := cmDecompressParallel(frame, int64(len(data)-1), 4); err == nil {
		t.Fatal("parallel decode accepted an over-bound frame")
	}
	single := cmCompress(data)
	if _, ok, err := cmDecompressParallel(single, int64(len(data)), 4); err != nil || ok {
		t.Fatalf("single frame should fall back: ok=%v err=%v", ok, err)
	}
}

func TestCMParallelDecodeCorrupt(t *testing.T) {
	data := bytes.Repeat([]byte("corrupt frame test"), 40000)
	frame := cmCompressParallel(data, 2)
	if _, _, err := cmDecompressParallel(frame[:len(frame)-1], int64(len(data)), 2); err == nil {
		t.Fatal("truncated CM frame decoded without error")
	}
}

func TestDefaultMode(t *testing.T) {
	if got := defaultMode(); got != "max" && got != "best" {
		t.Fatalf("defaultMode() = %q, want max or best", got)
	}
}
