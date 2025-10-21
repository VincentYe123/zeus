package kafka

import (
	"fmt"

	hooklogger "gitlab.qomolo.com/changqing.ye/zeus/pkg/base/hook/logger"
)

const (
	title = "KAFKA"
)

type logger interface {
	Print(v ...interface{})
	Printf(format string, v ...interface{})
	Println(v ...interface{})
	Close()
}

type Logger struct {
	logger hooklogger.Logger
}

func (logger Logger) Print(v ...interface{}) {
	m := make(map[string]interface{})
	m["message"] = v
	m["title"] = title
	m["client_type"] = clientTyperSystem
	logger.logger.Print(m)
}

func (logger Logger) Printf(format string, v ...interface{}) {
	m := make(map[string]interface{})
	m["message"] = []string{fmt.Sprintf(format, v...)}
	m["title"] = title
	m["client_type"] = clientTyperSystem
	logger.logger.Print(m)
}

func (logger Logger) Println(v ...interface{}) {
	m := make(map[string]interface{})
	m["message"] = v
	m["title"] = title
	m["client_type"] = clientTyperSystem
	logger.logger.Print(m)
}

func (logger Logger) Close() {
	logger.logger.Close()
}

func newLogger(conf *Config) logger {
	return &Logger{
		logger: hooklogger.GetDefaultLogger(conf.Config, patternMap),
	}
}
