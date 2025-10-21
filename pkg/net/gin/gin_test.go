package gin

import (
	"os"
	"testing"
)

func TestMain(m *testing.M) {
	ret := m.Run()
	_ = os.RemoveAll(testLogDir)
	os.Exit(ret)
}
