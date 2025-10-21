package logger

import (
	"io"
	"os"
	"path/filepath"

	"gitlab.qomolo.com/changqing.ye/zeus/pkg/base/filewriter"
	render "gitlab.qomolo.com/changqing.ye/zeus/pkg/base/logrender"
)

// Logger 日志记录器接口
type Logger interface {
	io.Writer
	// Print 打印日志
	Print(m map[string]interface{})
	// Close 关闭日志
	Close()
}

// 简单日志写入
type SampleLogWriter struct {
	io.Writer
	render.Render
}

// 简单日志记录器
type SampleLogger struct {
	writers []SampleLogWriter
}

func (logger SampleLogger) Write(p []byte) (n int, err error) {
	writers := make([]io.Writer, len(logger.writers))
	for i, w := range logger.writers {
		writers[i] = w.Writer
	}
	return io.MultiWriter(writers...).Write(p)
}

func (logger SampleLogger) Print(m map[string]interface{}) {
	for _, writer := range logger.writers {
		_ = writer.Render.Render(writer.Writer, m)
	}
}

func (logger SampleLogger) Close() {
	for _, writer := range logger.writers {
		writer.Render.Close()
	}
}

// 获取默认日志记录器
func GetDefaultLogger(conf *render.Config, patternMap map[string]render.PatternFunc) Logger {
	var writers []SampleLogWriter
	if conf.Stdout {
		writers = append(writers, SampleLogWriter{
			Writer: os.Stdout,
			Render: render.NewPatternRender(patternMap, conf.StdoutPattern),
		})
	}
	if conf.OutDir != "" {
		fw := filewriter.NewSingleFileWriter(
			filepath.Join(conf.OutDir, conf.OutFile),
			conf.FileBufferSize, conf.RotateSize, conf.MaxLogFile,
		)
		writers = append(writers, SampleLogWriter{
			Writer: fw,
			Render: render.NewPatternRender(patternMap, conf.OutPattern),
		})
	}

	return &SampleLogger{
		writers: writers,
	}
}
