package filewriter

import (
	"fmt"
	"io"
	"io/ioutil"
	"os"
	"path/filepath"
	"sync"
	"testing"
	"time"

	"github.com/stretchr/testify/assert"
)

// testLogDir 测试日志目录
const testLogDir = "testlog"

func newTestFile(dir, name string) error {
	err := os.MkdirAll(dir, 0o755)
	if err != nil {
		return err
	}
	fp, err := os.OpenFile(filepath.Join(dir, name), os.O_CREATE, 0o644)
	if err != nil {
		return err
	}
	err = fp.Close()
	if err != nil {
		return err
	}
	return nil
}

func writeTestData(fw io.Writer, count int) error {
	data := make([]byte, 1024)
	for i := range data {
		data[i] = byte(i)
	}

	for i := 0; i < count; i++ {
		for j := 0; j < 1024; j++ {
			_, err := fw.Write(data)
			if err != nil {
				return err
			}
		}
		time.Sleep(100 * time.Millisecond)
	}
	return nil
}

func TestMain(m *testing.M) {
	ret := m.Run()
	_ = os.RemoveAll(testLogDir)
	os.Exit(ret)
}

func TestNewSingleFileWriter(t *testing.T) {
	t.Run("empty dir", func(t *testing.T) {
		assert.Panics(t, func() {
			_ = NewSingleFileWriter("", 1024*1024, 1024*1024, 5)
		})
	})
}

func TestFileWriter_Write(t *testing.T) {
	t.Run("write error", func(t *testing.T) {
		dir := filepath.Join(testLogDir, "write-error")

		fw, err := New(
			filepath.Join(dir, "info.log"),
			MaxSize(1024*1024),
			WriteBufferSize(1),
			WriteTimeout(time.Second*10),
			MaxCount(1),
			RotateInterval(time.Second),
			FlushInterval(time.Nanosecond),
		)
		assert.NoError(t, err)

		wg := new(sync.WaitGroup)
		wg.Add(1)
		go func() {
			defer wg.Done()
			time.Sleep(time.Millisecond * 5)
			err = fw.Close()
			assert.NoError(t, err)
		}()

		fw.currentFile = nil
		err = writeTestData(fw, 10)
		assert.Error(t, err)

		wg.Wait()
	})

	t.Run("write after close", func(t *testing.T) {
		dir := filepath.Join(testLogDir, "write-after-close")

		fw, err := New(
			filepath.Join(dir, "info.log"),
			MaxSize(1024*1024),
			WriteBufferSize(1),
			WriteTimeout(time.Second*10),
			MaxCount(1),
			RotateInterval(time.Second),
		)
		assert.NoError(t, err)

		wg := new(sync.WaitGroup)
		wg.Add(1)
		go func() {
			defer wg.Done()
			time.Sleep(time.Millisecond * 5)
			err = fw.Close()
			assert.NoError(t, err)
		}()

		err = writeTestData(fw, 10)
		assert.Error(t, err)

		wg.Wait()
	})

	t.Run("already close", func(t *testing.T) {
		dir := filepath.Join(testLogDir, "already-close")

		fw, err := New(
			filepath.Join(dir, "info.log"),
			MaxSize(1024*1024),
			MaxCount(2),
		)
		assert.NoError(t, err)

		err = fw.Close()
		assert.NoError(t, err)

		err = writeTestData(fw, 10)
		assert.Error(t, err)
	})

	t.Run("channel full", func(t *testing.T) {
		dir := filepath.Join(testLogDir, "channel-full")

		fw, err := New(
			filepath.Join(dir, "info.log"),
			MaxSize(1024*1024),
			WriteBufferSize(1),
		)
		assert.NoError(t, err)

		err = writeTestData(fw, 10)
		assert.Error(t, err)

		err = fw.Close()
		assert.NoError(t, err)
	})

	t.Run("channel full with timeout", func(t *testing.T) {
		dir := filepath.Join(testLogDir, "channel-full-timeout")

		fw, err := New(
			filepath.Join(dir, "info.log"),
			MaxSize(1024*1024),
			WriteBufferSize(1),
			WriteTimeout(time.Nanosecond),
		)
		assert.NoError(t, err)

		err = writeTestData(fw, 10)
		assert.Error(t, err)

		err = fw.Close()
		assert.NoError(t, err)
	})

	t.Run("write timeout", func(t *testing.T) {
		dir := filepath.Join(testLogDir, "write-timeout")

		fw, err := New(
			filepath.Join(dir, "info.log"),
			MaxSize(1024*1024),
			WriteTimeout(time.Second),
		)
		assert.NoError(t, err)

		err = writeTestData(fw, 10)
		assert.NoError(t, err)

		err = fw.Close()
		assert.NoError(t, err)
	})

	t.Run("rotate max count", func(t *testing.T) {
		dir := filepath.Join(testLogDir, "rotate-max-count")

		fw, err := New(
			filepath.Join(dir, "info.log"),
			MaxSize(1024*1024),
			MaxCount(2),
			RotateInterval(time.Millisecond),
		)
		assert.NoError(t, err)

		err = writeTestData(fw, 10)
		assert.NoError(t, err)

		time.Sleep(time.Second)
		err = fw.Close()
		assert.NoError(t, err)

		fis, err := ioutil.ReadDir(dir)
		assert.NoError(t, err)
		assert.LessOrEqual(t, len(fis), 3)
	})

	t.Run("rotate continue", func(t *testing.T) {
		dir := filepath.Join(testLogDir, "rotate-continue")
		idx := 1
		err := newTestFile(dir, fmt.Sprintf("info.log.%s.%03d", time.Now().Format("2006-01-02"), idx))
		assert.NoError(t, err)

		fw, err := New(
			filepath.Join(dir, "info.log"),
			MaxSize(1024*1024),
			RotateInterval(time.Millisecond),
		)
		assert.NoError(t, err)

		err = writeTestData(fw, 10)
		assert.NoError(t, err)

		time.Sleep(time.Second)
		err = fw.Close()
		assert.NoError(t, err)

		fis, err := ioutil.ReadDir(dir)
		assert.NoError(t, err)
		var fileNames []string
		for _, fi := range fis {
			fileNames = append(fileNames, fi.Name())
		}
		assert.Contains(t, fileNames,
			fmt.Sprintf("info.log.%s.%03d", time.Now().Format("2006-01-02"), idx+1))
	})

	t.Run("rotate exist", func(t *testing.T) {
		dir := filepath.Join(testLogDir, "rotate-exist")
		files := []string{
			"info.log.2019-07-25",
			"info.log.2019-07-28",
			"info.log.2019-07-26",
			"info.log.2019-07-30.001",
			"info.log.2019-07-27",
			"info.log.2019-07-29",
			"info.log.2019-07-30.002",
		}
		for _, file := range files {
			err := newTestFile(dir, file)
			assert.NoError(t, err)
		}

		fw, err := New(
			filepath.Join(dir, "info.log"),
			MaxSize(1024*1024),
			MaxCount(2),
			RotateInterval(time.Millisecond),
		)
		assert.NoError(t, err)

		err = writeTestData(fw, 10)
		assert.NoError(t, err)

		time.Sleep(time.Second)
		err = fw.Close()
		assert.NoError(t, err)

		fis, err := ioutil.ReadDir(dir)
		assert.NoError(t, err)
		assert.LessOrEqual(t, len(fis), 3)
	})

	t.Run("rotate not exist", func(t *testing.T) {
		dir := filepath.Join(testLogDir, "rotate-not-exist")
		err := newTestFile(dir, fmt.Sprintf("info.log.%s", time.Now().Format("2006-01-02")))
		assert.NoError(t, err)

		fw, err := New(
			filepath.Join(dir, "info.log"),
			MaxSize(1024),
			MaxCount(1),
			RotateInterval(time.Millisecond),
		)
		assert.NoError(t, err)

		data := make([]byte, 1024)
		for i := range data {
			data[i] = byte(i)
		}
		for i := 0; i < 2; i++ {
			for j := 0; j < 1024; j++ {
				_, err = fw.Write(data)
				assert.NoError(t, err)
			}
			time.Sleep(time.Millisecond * 10)
			rt := fw.rotateFileList.Remove(fw.rotateFileList.Back()).(rotateFile)
			rt.name = "xxxxx.log"
			fw.rotateFileList.PushBack(rt)
		}

		err = fw.Close()
		assert.NoError(t, err)
	})

	t.Run("rotate next day", func(t *testing.T) {
		dir := filepath.Join(testLogDir, "rotate-next-day")

		fw, err := New(
			filepath.Join(dir, "info.log"),
			MaxSize(1024*512),
			MaxCount(2),
			RotateInterval(time.Millisecond),
		)
		assert.NoError(t, err)

		data := make([]byte, 1024)
		for i := range data {
			data[i] = byte(i)
		}
		for i := 0; i < 2; i++ {
			for j := 0; j < 1024; j++ {
				_, err = fw.Write(data)
				assert.NoError(t, err)
			}
			time.Sleep(time.Millisecond * 10)
			fw.curRotateFormat = time.Now().Add(-time.Hour * 24).Format(fw.opt.RotateFormat)
		}

		err = fw.Close()
		assert.NoError(t, err)
	})

	t.Run("rotate invalid file", func(t *testing.T) {
		dir := filepath.Join(testLogDir, "rotate-invalid-file")
		err := newTestFile(dir, fmt.Sprintf("info.log.%s.abc", time.Now().Format("2006-01-02")))
		assert.NoError(t, err)

		fw, err := New(
			filepath.Join(dir, "info.log"),
			MaxSize(1024*1024),
			MaxCount(2),
			RotateInterval(time.Millisecond),
		)
		assert.NoError(t, err)

		err = writeTestData(fw, 10)
		assert.NoError(t, err)

		time.Sleep(time.Second)
		err = fw.Close()
		assert.NoError(t, err)

		fis, err := ioutil.ReadDir(dir)
		assert.NoError(t, err)
		assert.LessOrEqual(t, len(fis), 4)
	})
}

func TestFileWriter_Close(t *testing.T) {
	t.Run("repeat", func(t *testing.T) {
		dir := filepath.Join(testLogDir, "repeat")

		fw, err := New(
			filepath.Join(dir, "info.log"),
			MaxSize(1024*1024),
			MaxCount(2),
		)
		assert.NoError(t, err)

		err = fw.Close()
		assert.NoError(t, err)

		err = fw.Close()
		assert.Error(t, err)
	})
}
