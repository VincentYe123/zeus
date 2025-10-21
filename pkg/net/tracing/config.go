package tracing

import (
	render "gitlab.qomolo.com/changqing.ye/zeus/pkg/base/logrender"
)

type Type string

type Config struct {
	// 服务名
	AppName string `yaml:"appName"`
	// 采样器配置
	Sampler *SamplerConfig `yaml:"sampler"`
	// 报告器配置
	Reporter *ReporterConfig `yaml:"reporter"`

	// span配置
	Span *SpanConfig `yaml:"span"`

	// 日志配置
	*render.Config `yaml:",inline"`
}

// SpanConfig Span配置
type SpanConfig struct {
	// 详细模式
	Verbose bool `yaml:"verbose"`
	// 采样组件类型
	SampleComponentTypes []ComponentType `yaml:"sampleComponentTypes"`
}

// SamplerConfig 采样器配置
type SamplerConfig struct {
	// 采样器参数
	Param     float64  `yaml:"param"`
	WhiteList []string `yaml:"whiteList"`
	BlackList []string `yaml:"blackList"`
}

// ReporterConfig 报告器配置
type ReporterConfig struct {
	// 采样器地址
	CollectorEndpoint string `yaml:"collectorEndpoint"`
}
