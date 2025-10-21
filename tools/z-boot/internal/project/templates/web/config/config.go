package config

import (
	"gitlab.qomolo.com/changqing.ye/zeus/pkg/net/httpclient"
	"gitlab.qomolo.com/changqing.ye/zeus/pkg/zeus"
)

// Conf 全局配置文件
// 请勿删除
var Conf *Config

// Config 配置文件
// 请勿删除
type Config struct {
	// 基础配置文件
	// 请勿删除
	*zeus.Config `yaml:",inline"`

	// HTTPClient 配置文件
	HTTPClient *httpclient.Config `yaml:"httpClient"`
}

// Read 读取配置文件
// 请勿删除
// configPath为配置文件的所属位置，例如 ./config/config.yaml
func Read(configPath string) *Config {
	Conf = new(Config)

	// 解码yaml配置文件
	zeus.DecodeConfig(configPath, Conf)

	return Conf
}
