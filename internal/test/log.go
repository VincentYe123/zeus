package test

import (
	"bytes"
	"io"
	"os"
)

type CaptureStdFileMode int

const (
	CaptureStdFileModeStdin CaptureStdFileMode = 1 << iota
	CaptureStdFileModeStdout
	CaptureStdFileModeStderr
)

type CaptureStdFile struct {
	Mode CaptureStdFileMode

	originOut  *os.File
	currentOut *os.File
	outChan    chan []byte
	captureOut []byte
}

func NewCaptureStdFile(mode CaptureStdFileMode) *CaptureStdFile {
	return &CaptureStdFile{
		Mode: mode,
	}
}

func (c *CaptureStdFile) Start() {
	c.outChan = make(chan []byte)
	if c.Mode == CaptureStdFileModeStdout {
		c.originOut = os.Stdout
	} else if c.Mode == CaptureStdFileModeStderr {
		c.originOut = os.Stderr
	} else if c.Mode == CaptureStdFileModeStdin {
		c.originOut = os.Stdin
	}

	fr, fw, _ := os.Pipe()
	c.currentOut = fw
	if c.Mode == CaptureStdFileModeStdout {
		os.Stdout = fw
	} else if c.Mode == CaptureStdFileModeStderr {
		os.Stderr = fw
	} else if c.Mode == CaptureStdFileModeStdin {
		os.Stdin = fw
	}

	go func() {
		defer fr.Close()
		buf := new(bytes.Buffer)
		_, _ = io.Copy(buf, fr)
		c.outChan <- buf.Bytes()
	}()
}

func (c *CaptureStdFile) Stop() {
	if c.currentOut == nil {
		return
	}
	_ = c.currentOut.Close()
	if c.Mode == CaptureStdFileModeStdout {
		os.Stdout = c.originOut
	} else if c.Mode == CaptureStdFileModeStderr {
		os.Stderr = c.originOut
	} else if c.Mode == CaptureStdFileModeStdin {
		os.Stdin = c.originOut
	}
	c.captureOut = <-c.outChan
}

func (c *CaptureStdFile) CapturedData() []byte {
	return c.captureOut
}

// CaptureAllStdFile 捕获所有标准类文件，包含标准输入、输出、错误
func CaptureAllStdFile(capturedFunc func(), compareFunc func(inData, outData, errData []byte)) {
	stdIn := NewCaptureStdFile(CaptureStdFileModeStdin)
	stdIn.Start()
	stdOut := NewCaptureStdFile(CaptureStdFileModeStdout)
	stdOut.Start()
	stdErr := NewCaptureStdFile(CaptureStdFileModeStderr)
	stdErr.Start()

	capturedFunc()

	stdIn.Stop()
	stdOut.Stop()
	stdErr.Stop()

	compareFunc(stdIn.CapturedData(), stdOut.CapturedData(), stdErr.CapturedData())
}
