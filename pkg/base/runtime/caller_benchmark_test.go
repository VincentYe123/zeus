package runtime

import (
	"testing"

	"gitlab.qomolo.com/changqing.ye/zeus/internal/test"
)

func recursiveFunc(at, depth int) {
	if at >= depth {
		GetDefaultFilterCallers()
		return
	}
	recursiveFunc(at+1, depth)
}

func Benchmark_GetDefaultFilterCallers(b *testing.B) {
	testCases := []test.SyncBenchmarkUnitCase{
		{
			Name: "depth 10",
			Func: func(b *testing.B) {
				b.ResetTimer()
				for i := 0; i < b.N; i++ {
					recursiveFunc(0, 10)
				}
			},
		},
		{
			Name: "depth 20",
			Func: func(b *testing.B) {
				b.ResetTimer()
				for i := 0; i < b.N; i++ {
					recursiveFunc(0, 20)
				}
			},
		},
		{
			Name: "depth 40",
			Func: func(b *testing.B) {
				b.ResetTimer()
				for i := 0; i < b.N; i++ {
					recursiveFunc(0, 40)
				}
			},
		},
	}

	test.RunSyncBenchmarkCases(b, testCases...)
}
