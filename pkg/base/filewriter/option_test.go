package filewriter

import (
	"fmt"
	"io/ioutil"
	"path/filepath"
	"testing"
	"time"

	"github.com/stretchr/testify/assert"
)

func TestRotateFormat(t *testing.T) {
	t.Run("normal", func(t *testing.T) {
		dir := filepath.Join(testLogDir, "normal")
		idx := 1
		err := newTestFile(dir, fmt.Sprintf("info.log.%s.%03d", time.Now().Format("2006-01-02"), idx))
		assert.NoError(t, err)

		fw, err := New(
			filepath.Join(dir, "info.log"),
			MaxSize(1024*1024),
			RotateInterval(time.Millisecond),
			RotateFormat(time.RFC3339),
		)
		assert.NoError(t, err)

		err = writeTestData(fw, 5)
		assert.NoError(t, err)

		err = fw.Close()
		assert.NoError(t, err)

		time.Sleep(time.Second)
		fis, err := ioutil.ReadDir(dir)
		assert.NoError(t, err)
		var fileNames []string
		for _, fi := range fis {
			fileNames = append(fileNames, fi.Name())
		}
		assert.NotContains(t, fileNames,
			fmt.Sprintf("info.log.%s.%03d", time.Now().Format("2006-01-02"), idx+1))
	})

	t.Run("invalid", func(t *testing.T) {
		assert.Panics(t, func() {
			dir := filepath.Join(testLogDir, "invalid")

			fw, err := New(
				filepath.Join(dir, "info.log"),
				RotateFormat("2006.01"),
			)
			assert.NoError(t, err)

			err = fw.Close()
			assert.NoError(t, err)

			err = fw.Close()
			assert.Error(t, err)
		})
	})
}
