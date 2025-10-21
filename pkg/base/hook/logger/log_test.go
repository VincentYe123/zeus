package logger

import (
	"fmt"
	"os"
	"testing"
	"time"

	"gitlab.qomolo.com/changqing.ye/zeus/internal/test"
	render "gitlab.qomolo.com/changqing.ye/zeus/pkg/base/logrender"

	"github.com/stretchr/testify/assert"
)

var patternMap = map[string]render.PatternFunc{
	"S": render.PatternStartTime,
	"E": render.PatternEndTime,
	"s": render.PatternSource,
}

const (
	testLogDir = "./log"
)

func TestMain(m *testing.M) {
	ret := m.Run()
	_ = os.RemoveAll(testLogDir)
	os.Exit(ret)
}

func TestGetDefaultLogger(t *testing.T) {
	t.Run("normal", func(t *testing.T) {
		logger := GetDefaultLogger(&render.Config{
			Stdout:  true,
			OutDir:  testLogDir,
			OutFile: "info.log",
		}, patternMap)
		assert.NotNil(t, logger)
	})

	t.Run("io.writer", func(t *testing.T) {
		s := fmt.Sprintf("this is a writer test:%d\n", time.Now().UnixNano())
		test.CaptureAllStdFile(func() {
			logger := GetDefaultLogger(&render.Config{
				Stdout:  true,
				OutDir:  testLogDir,
				OutFile: "info.log",
			}, patternMap)

			_, err := logger.Write([]byte(s))
			assert.NoError(t, err)
		}, func(inData, outData, errData []byte) {
			assert.Equal(t, s, string(outData))
		})
	})
}
