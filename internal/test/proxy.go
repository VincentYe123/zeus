package test

import (
	"fmt"
	"net"
	"net/http"
	"sync"
	"time"

	"github.com/Shopify/toxiproxy"
	proxyClient "github.com/Shopify/toxiproxy/client"
	"github.com/gorilla/mux"
)

const (
	// UnitProxyHost 单测代理Host
	UnitProxyHost = "localhost"
)

var (
	// InitClientDelay 初始化客户端延迟
	InitClientDelay = time.Second

	// proxyServerMutex 单测代理服务端的并发锁
	proxyServerMutex sync.Mutex
	// proxyServer 单测代理服务端
	proxyServer *toxiproxy.ApiServer
	// proxyServerAddress 单测代理服务端地址
	proxyServerAddress string
	// proxyHTTPServer 单测代理服务端的http监听服务
	proxyHTTPServer *http.Server
)

// 监听单测代理服务端
func listenUnitProxyServer() {
	// 随机分配端口
	address, err := net.ResolveTCPAddr("tcp", fmt.Sprintf("%s:0", UnitProxyHost))
	if err != nil {
		panic(err)
	}
	listener, err := net.ListenTCP("tcp", address)
	if err != nil {
		panic(err)
	}
	proxyServerAddress = listener.Addr().String()

	r := mux.NewRouter()
	r.HandleFunc("/reset", proxyServer.ResetState).Methods("POST")
	r.HandleFunc("/proxies", proxyServer.ProxyIndex).Methods("GET")
	r.HandleFunc("/proxies", proxyServer.ProxyCreate).Methods("POST")
	r.HandleFunc("/populate", proxyServer.Populate).Methods("POST")
	r.HandleFunc("/proxies/{proxy}", proxyServer.ProxyShow).Methods("GET")
	r.HandleFunc("/proxies/{proxy}", proxyServer.ProxyUpdate).Methods("POST")
	r.HandleFunc("/proxies/{proxy}", proxyServer.ProxyDelete).Methods("DELETE")
	r.HandleFunc("/proxies/{proxy}/toxics", proxyServer.ToxicIndex).Methods("GET")
	r.HandleFunc("/proxies/{proxy}/toxics", proxyServer.ToxicCreate).Methods("POST")
	r.HandleFunc("/proxies/{proxy}/toxics/{toxic}", proxyServer.ToxicShow).Methods("GET")
	r.HandleFunc("/proxies/{proxy}/toxics/{toxic}", proxyServer.ToxicUpdate).Methods("POST")
	r.HandleFunc("/proxies/{proxy}/toxics/{toxic}", proxyServer.ToxicDelete).Methods("DELETE")
	r.HandleFunc("/version", proxyServer.Version).Methods("GET")

	proxyHTTPServer = &http.Server{
		Handler: r,
	}
	go func() {
		err := proxyHTTPServer.Serve(listener)
		if err != nil && err != http.ErrServerClosed {
			panic(err)
		}
	}()
}

// 初始化单测代理服务端
func initUnitProxyServer() {
	if proxyServer != nil {
		return
	}

	// 避免多次调用创建多次server
	proxyServerMutex.Lock()
	defer proxyServerMutex.Unlock()
	if proxyServer == nil {
		proxyServer = toxiproxy.NewServer()
		listenUnitProxyServer()
	}
}

// 初始化单测代理客户端
func initUnitProxyClient(cfg map[string]UnitProxyConfig, pkgName string) (*proxyClient.Client, error) {
	toxiClient := proxyClient.NewClient(proxyServerAddress)

	proxyList := make([]proxyClient.Proxy, 0)
	for name, pc := range cfg {
		if name != pkgName {
			continue
		}
		proxyList = append(proxyList, proxyClient.Proxy{
			Name:     name,
			Listen:   pc.Listen,
			Upstream: pc.Upstream,
			Enabled:  pc.Enabled,
		})
	}

	_, err := toxiClient.Populate(proxyList)
	if err != nil {
		return nil, err
	}

	return toxiClient, nil
}

// 初始化单测代理
func InitUnitProxy(configPath, pkgName string) (*proxyClient.Proxy, *UnitConfig) {
	unitConfig := DecodeUnitConfigFromLocal(configPath)

	initUnitProxyServer()

	time.Sleep(InitClientDelay)

	toxiClient, err := initUnitProxyClient(unitConfig.Proxy, pkgName)
	if err != nil {
		panic(err)
	}
	proxy, err := toxiClient.Proxy(pkgName)
	if err != nil {
		panic(err)
	}

	return proxy, unitConfig
}

// 关闭单测代理
func CloseUnitProxy() {
	proxyServerMutex.Lock()
	defer proxyServerMutex.Unlock()

	if proxyServer != nil {
		for _, proxy := range proxyServer.Collection.Proxies() {
			proxy.Stop()
		}
		proxyServer = nil
	}
	if proxyHTTPServer != nil {
		_ = proxyHTTPServer.Close()
		proxyHTTPServer = nil
	}
	proxyServerAddress = ""
}
