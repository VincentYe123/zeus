package test

import (
	"testing"
)

// SyncUnitCase 同步单元测试用例
type SyncUnitCase struct {
	// 单测名称
	Name string
	// 单测函数
	Func func(t *testing.T)
}

// RunSyncCases 同步运行单测用例
func RunSyncCases(t *testing.T, cases ...SyncUnitCase) {
	for _, c := range cases {
		t.Run(c.Name, c.Func)
	}
}

// SyncBenchmarkUnitCase 同步性能测试用例
type SyncBenchmarkUnitCase struct {
	// 单测名称
	Name string
	// 单测函数
	Func func(b *testing.B)
}

// RunSyncBenchmarkCases 同步运行性能测试用例
func RunSyncBenchmarkCases(b *testing.B, cases ...SyncBenchmarkUnitCase) {
	for _, c := range cases {
		b.Run(c.Name, c.Func)
	}
}
