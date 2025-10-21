package test

import (
	"fmt"
	"os"
	"testing"

	"github.com/stretchr/testify/assert"
)

func TestCaptureAllStdFile(t *testing.T) {
	t.Run("stdout", func(t *testing.T) {
		data := "this is a test"
		CaptureAllStdFile(func() {
			_, _ = fmt.Fprint(os.Stdout, data)
		}, func(inData, outData, errData []byte) {
			assert.Equal(t, data, string(outData))
		})
	})

	t.Run("stderr", func(t *testing.T) {
		data := "this is a test"
		CaptureAllStdFile(func() {
			_, _ = fmt.Fprint(os.Stderr, data)
		}, func(inData, outData, errData []byte) {
			assert.Equal(t, data, string(errData))
		})
	})

	t.Run("stdin", func(t *testing.T) {
		data := "this is a test"
		CaptureAllStdFile(func() {
			_, _ = os.Stdin.Write([]byte(data))
		}, func(inData, outData, errData []byte) {
			assert.Equal(t, data, string(inData))
		})
	})
}
