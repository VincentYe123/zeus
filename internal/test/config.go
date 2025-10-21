package test

import (
	"io"
	"os"

	"gopkg.in/yaml.v3"
)

// 单测配置文件目录
const UnitConfigPath = "./internal/test/unit.yaml"

// 单测代理配置
type UnitProxyConfig struct {
	// 监听地址
	Listen string `yaml:"listen"`
	// 上游地址
	Upstream string `yaml:"upstream"`
	// 是否开启
	Enabled bool `yaml:"enabled"`
}

// 单测配置
type UnitConfig struct {
	// 代理配置
	Proxy map[string]UnitProxyConfig `yaml:"proxy"`
	// queue包配置
	Queue struct {
		// 地址
		Address string `yaml:"address"`
		// 端口
		Port int `yaml:"port"`
		// 用户名
		UserName string `yaml:"userName"`
		// 密码
		Password string `yaml:"password"`
		// vhost
		VHost string `yaml:"vHost"`
	} `yaml:"queue"`
	Elasticsearch struct {
		EsV7 struct {
			// 地址
			Addresses []string `yaml:"addresses"`
			// 用户名
			UserName string `yaml:"userName"`
			// 密码
			Password string `yaml:"password"`
		} `yaml:"es_v7"`
		EsV6 struct {
			// 地址
			Addresses []string `yaml:"addresses"`
			// 用户名
			UserName string `yaml:"userName"`
			// 密码
			Password string `yaml:"password"`
		} `yaml:"es_v6"`
		IndexName string `yaml:"index_name"`
	} `yaml:"elasticsearch"`
	// net.httpclient包配置
	HTTPClient struct {
		// 服务端地址
		ServerEndpoint string `yaml:"serverEndpoint"`
		// 客户端地址
		ClientEndpoint string `yaml:"clientEndpoint"`
	} `yaml:"httpClient"`
	Agollo struct {
		// Apollo的appID
		AppID string `yaml:"appID"`
		// Apollo的cluster
		Cluster string `yaml:"cluster"`
		// Apollo的namespace
		PreloadNamespaces []string `yaml:"namespaceNames"`
		// Apollo的监听Ip
		ServerHost string `yaml:"serverHost"`

		// 开放api token
		OpenAPIToken string `yaml:"openAPIToken"`
		// 开放api host
		OpenAPIHost string `yaml:"openAPIHost"`
	} `yaml:"agollo"`
	Redis struct {
		// 连接协议
		Proto string `yaml:"proto"`
		// 数据库名
		DB      int    `yaml:"db"`
		Address string `yaml:"address"`
		Port    int    `yaml:"port"`
		// 校验密码
		Auth string `yaml:"auth"`
	} `yaml:"redis"`
	Redlock struct {
		// 连接协议
		Proto string `yaml:"proto"`
		// 数据库名
		DB      int    `yaml:"db"`
		Address string `yaml:"address"`
		Port    int    `yaml:"port"`
		// 校验密码
		Auth string `yaml:"auth"`
	} `yaml:"redlock"`
	Sentry struct {
		DSN string `yaml:"dsn"`
	} `yaml:"sentry"`
	Trace struct {
		ApiEndpoint       string `yaml:"apiEndpoint"`
		CollectorEndpoint string `yaml:"collectorEndpoint"`
	} `yaml:"trace"`
	Mysql struct {
		Address     string `yaml:"address"`
		Port        int    `yaml:"port"`
		ReadAddress string `yaml:"readAddress"`
		ReadPort    int    `yaml:"readPort"`
		UserName    string `yaml:"userName"`
		Password    string `yaml:"password"`
		DBName      string `yaml:"dbName"`
	} `yaml:"mysql"`
	Mongo struct {
		Endpoints []struct {
			Address string `yaml:"address"`
			Port    int    `yaml:"port"`
		} `yaml:"endpoints"`
		ReadEndpoints []struct {
			Address string `yaml:"address"`
			Port    int    `yaml:"port"`
		} `yaml:"readEndpoints"`
		UserName   string `yaml:"userName"`
		Password   string `yaml:"password"`
		DBName     string `yaml:"dbName"`
		ReplicaSet string `yaml:"replicaSet"`
	} `yaml:"mongo"`
	Etcd struct {
		Address string `yaml:"address"`
		Port    int    `yaml:"port"`
		// 用户名
		UserName string `yaml:"userName"`
		// 密码
		Password string `yaml:"password"`
		// Cert文件路径
		CertFilePath string `yaml:"certFilePath"`
		// Key文件路径
		KeyFilePath string `yaml:"keyFilePath"`
		// CA文件路径
		TrustedCAFilePath string `yaml:"trustedCAFilePath"`
	} `yaml:"etcd"`
	Kafka struct {
		Address string `yaml:"address"`
		Port    int    `yaml:"port"`
	} `yaml:"kafka"`
	Hbase struct {
		Address string `yaml:"address"`
		Port    int    `yaml:"port"`
	} `yaml:"hbase"`
	Postgres struct {
		Address     string `yaml:"address"`
		Port        int    `yaml:"port"`
		ReadAddress string `yaml:"readAddress"`
		ReadPort    int    `yaml:"readPort"`
		UserName    string `yaml:"userName"`
		Password    string `yaml:"password"`
		DBName      string `yaml:"dbName"`
	} `yaml:"postgres"`
}

// 从本地解析单测配置文件
func DecodeUnitConfigFromLocal(configPath string) *UnitConfig {
	configFile, err := os.Open(configPath)
	if err != nil {
		panic(err)
	}
	defer func(configFile *os.File) {
		_ = configFile.Close()
	}(configFile)

	configData, err := io.ReadAll(configFile)
	if err != nil {
		panic(err)
	}

	cfg := new(UnitConfig)
	err = yaml.Unmarshal(configData, cfg)
	if err != nil {
		panic(err)
	}

	return cfg
}
