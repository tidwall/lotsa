package lotsa

import (
	"sync/atomic"
	"testing"
)

func TestOps(t *testing.T) {
	var threads = 4
	var N = threads * 10000
	var total int64
	Ops(N, threads, func(i, thread int) {
		atomic.AddInt64(&total, 1)
	})
	if total != int64(N) {
		t.Fatal("invalid total")
	}
}

func TestOpsBalancesWorkers(t *testing.T) {
	tests := []struct {
		name string
		want []int
	}{
		{"remainder", []int{3, 3, 2, 2}},
		{"fewer operations than workers", []int{1, 1, 1, 0, 0, 0, 0, 0}},
		{"divisible", []int{2, 2, 2}},
		{"zero operations", []int{0, 0}},
	}
	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			count := 0
			for _, want := range tt.want {
				count += want
			}
			perWorker := make([]int, len(tt.want))
			visits := make([]int32, count)
			Ops(count, len(tt.want), func(i, worker int) {
				perWorker[worker]++
				atomic.AddInt32(&visits[i], 1)
			})
			for i, want := range tt.want {
				if perWorker[i] != want {
					t.Errorf("worker %d executed %d operations, want %d", i, perWorker[i], want)
				}
			}
			for i, hits := range visits {
				if hits != 1 {
					t.Errorf("operation %d executed %d times, want 1", i, hits)
				}
			}
		})
	}
}
