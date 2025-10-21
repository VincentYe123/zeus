package agollo

import (
	"fmt"
	"os"
	"path/filepath"
	"testing"
	"time"

	"gitlab.qomolo.com/changqing.ye/zeus/internal/test"
	render "gitlab.qomolo.com/changqing.ye/zeus/pkg/base/logrender"

	toxiproxy "github.com/Shopify/toxiproxy/client"
	"github.com/stretchr/testify/assert"
)

var (
	globalConfig Config
	toxiProxy    *toxiproxy.Proxy
	openAPIToken string
	openAPIHost  string
)

func TestMain(m *testing.M) {
	var unitConfig *test.UnitConfig
	toxiProxy, unitConfig = test.InitUnitProxy(
		filepath.Join("..", "..", "..", test.UnitConfigPath),
		"net.agollo",
	)
	openAPIToken = unitConfig.Agollo.OpenAPIToken
	openAPIHost = unitConfig.Agollo.OpenAPIHost

	globalConfig = Config{
		AppID:             unitConfig.Agollo.AppID,
		Cluster:           unitConfig.Agollo.Cluster,
		PreloadNamespaces: unitConfig.Agollo.PreloadNamespaces,
		ServerHost:        unitConfig.Agollo.ServerHost,
		Config: &render.Config{
			Stdout: true,
		},
	}

	code := m.Run()

	test.CloseUnitProxy()
	// 移除本地缓存
	_ = os.Remove(".agollo")

	os.Exit(code)
}

func TestNewClient(t *testing.T) {
	t.Run("normal", func(t *testing.T) {
		assert.NotPanics(t, func() {
			client := NewClient(&globalConfig)
			err := client.Close()
			assert.NoError(t, err)
		})
	})
	t.Run("invalid config", func(t *testing.T) {
		assert.Panics(t, func() {
			_ = NewClient(nil)
		})

		assert.Panics(t, func() {
			_ = NewClient(&Config{
				AppID:             globalConfig.AppID,
				Cluster:           globalConfig.Cluster,
				PreloadNamespaces: globalConfig.PreloadNamespaces,
				ServerHost:        "",
				Config: &render.Config{
					Stdout: true,
				},
			})
		})

		assert.Panics(t, func() {
			_ = NewClient(&Config{
				AppID:             globalConfig.AppID,
				Cluster:           "",
				PreloadNamespaces: globalConfig.PreloadNamespaces,
				ServerHost:        globalConfig.ServerHost,
				Config: &render.Config{
					Stdout: true,
				},
			})
		})
	})
	t.Run("nil render config", func(t *testing.T) {
		assert.NotPanics(t, func() {
			client := NewClient(&Config{
				AppID:             globalConfig.AppID,
				Cluster:           globalConfig.Cluster,
				PreloadNamespaces: globalConfig.PreloadNamespaces,
				ServerHost:        globalConfig.ServerHost,
				Config:            nil,
			})
			err := client.Close()
			assert.NoError(t, err)
		})
	})
	t.Run("disconnect", func(t *testing.T) {
		_ = toxiProxy.Disable()
		defer func() {
			_ = toxiProxy.Enable()
		}()
		assert.Panics(t, func() {
			_ = NewClient(&Config{
				AppID:             globalConfig.AppID,
				Cluster:           globalConfig.Cluster,
				PreloadNamespaces: globalConfig.PreloadNamespaces,
				ServerHost:        globalConfig.ServerHost,
				Config:            globalConfig.Config,
			})
		})
	})
}

func TestClient_Get(t *testing.T) {
	t.Run("normal", func(t *testing.T) {
		client := NewClient(&globalConfig)
		defer func() {
			err := client.Close()
			assert.NoError(t, err)
		}()
		m := client.Get(globalConfig.PreloadNamespaces[0])
		assert.Equal(t, "123", m["code"])
	})

	t.Run("add", func(t *testing.T) {
		client := NewClient(&globalConfig)
		defer func() {
			err := client.Close()
			assert.NoError(t, err)
		}()
		ns := globalConfig.PreloadNamespaces[0]
		key := fmt.Sprintf("get-add-%d", time.Now().Nanosecond())
		expected := time.Now().String()

		m := client.Get(ns)
		_, ok := m[key]
		assert.False(t, ok)

		// 新建
		err := addConfig(ns, key, expected)
		assert.NoError(t, err)
		err = releaseConfig(ns)
		assert.NoError(t, err)
		defer func() {
			err = deleteConfig(ns, key)
			assert.NoError(t, err)
			err = releaseConfig(ns)
			assert.NoError(t, err)
		}()

		time.Sleep(time.Second * 5)
		m = client.Get(ns)
		v, ok := m[key]
		assert.True(t, ok)
		assert.Equal(t, expected, v)
	})

	t.Run("update", func(t *testing.T) {
		client := NewClient(&globalConfig)
		defer func() {
			err := client.Close()
			assert.NoError(t, err)
		}()
		ns := globalConfig.PreloadNamespaces[0]
		key := fmt.Sprintf("get-update-%d", time.Now().Nanosecond())
		addValue := time.Now().String()

		m := client.Get(ns)
		_, ok := m[key]
		assert.False(t, ok)

		// 新建
		err := addConfig(ns, key, addValue)
		assert.NoError(t, err)
		err = releaseConfig(ns)
		assert.NoError(t, err)
		defer func() {
			err = deleteConfig(ns, key)
			assert.NoError(t, err)
			err = releaseConfig(ns)
			assert.NoError(t, err)
		}()

		time.Sleep(time.Second * 5)
		m = client.Get(ns)
		v, ok := m[key]
		assert.True(t, ok)
		assert.Equal(t, addValue, v)

		updateValue := time.Now().String()
		// 更新
		err = updateConfig(ns, key, updateValue)
		assert.NoError(t, err)
		err = releaseConfig(ns)
		assert.NoError(t, err)

		time.Sleep(time.Second * 5)
		m = client.Get(ns)
		v, ok = m[key]
		assert.True(t, ok)
		assert.Equal(t, updateValue, v)
	})
}

func TestClient_GetNamespace(t *testing.T) {
	t.Run("invalid namespace", func(t *testing.T) {
		client := NewClient(&Config{
			AppID:             globalConfig.AppID,
			Cluster:           globalConfig.Cluster,
			PreloadNamespaces: []string{},
			ServerHost:        globalConfig.ServerHost,
			Config: &render.Config{
				Stdout: true,
			},
		})
		defer func() {
			err := client.Close()
			assert.NoError(t, err)
		}()

		_, err := client.GetNamespace("")
		assert.Error(t, err)
		assert.Equal(t, "preload namespace must be set", err.Error())
	})

	t.Run("invalid mode", func(t *testing.T) {
		client := NewClient(&Config{
			AppID:             globalConfig.AppID,
			Cluster:           globalConfig.Cluster,
			PreloadNamespaces: globalConfig.PreloadNamespaces,
			ServerHost:        globalConfig.ServerHost,
			NotDaemon:         true,
			Config: &render.Config{
				Stdout: true,
			},
		})
		defer func() {
			err := client.Close()
			assert.NoError(t, err)
		}()

		_, err := client.GetNamespace("")
		assert.Error(t, err)
		assert.Equal(t, "your apollo config is not daemon pattern", err.Error())
	})

	t.Run("normal", func(t *testing.T) {
		client := NewClient(&Config{
			AppID:             globalConfig.AppID,
			Cluster:           globalConfig.Cluster,
			PreloadNamespaces: globalConfig.PreloadNamespaces,
			ServerHost:        globalConfig.ServerHost,
			Config: &render.Config{
				Stdout: true,
			},
		})
		defer func() {
			err := client.Close()
			assert.NoError(t, err)
		}()

		m, err := client.GetNamespace(globalConfig.PreloadNamespaces[0])
		assert.NoError(t, err)
		v, err := m.Load("code")
		assert.NoError(t, err)
		assert.Equal(t, "123", v)
	})

	t.Run("not preload", func(t *testing.T) {
		client := NewClient(&Config{
			AppID:             globalConfig.AppID,
			Cluster:           globalConfig.Cluster,
			PreloadNamespaces: globalConfig.PreloadNamespaces,
			ServerHost:        globalConfig.ServerHost,
			Config: &render.Config{
				Stdout: true,
			},
		})
		defer func() {
			err := client.Close()
			assert.NoError(t, err)
		}()

		_, err := client.GetNamespace(time.Now().String())
		assert.Error(t, err)
		assert.Equal(t, "target namespace is not preload", err.Error())
	})
}

func TestClient_GetNewValue(t *testing.T) {
	t.Run("invalid namespace", func(t *testing.T) {
		client := NewClient(&Config{
			AppID:             globalConfig.AppID,
			Cluster:           globalConfig.Cluster,
			PreloadNamespaces: []string{},
			ServerHost:        globalConfig.ServerHost,
			Config: &render.Config{
				Stdout: true,
			},
		})
		defer func() {
			err := client.Close()
			assert.NoError(t, err)
		}()

		_, err := client.GetNewValue("", "")
		assert.Error(t, err)
		assert.Equal(t, "preload namespace must be set", err.Error())
	})

	t.Run("invalid mode", func(t *testing.T) {
		client := NewClient(&Config{
			AppID:             globalConfig.AppID,
			Cluster:           globalConfig.Cluster,
			PreloadNamespaces: globalConfig.PreloadNamespaces,
			ServerHost:        globalConfig.ServerHost,
			NotDaemon:         true,
			Config: &render.Config{
				Stdout: true,
			},
		})
		defer func() {
			err := client.Close()
			assert.NoError(t, err)
		}()

		_, err := client.GetNewValue("", "")
		assert.Error(t, err)
		assert.Equal(t, "your apollo config is not daemon pattern", err.Error())
	})

	t.Run("normal", func(t *testing.T) {
		client := NewClient(&Config{
			AppID:             globalConfig.AppID,
			Cluster:           globalConfig.Cluster,
			PreloadNamespaces: globalConfig.PreloadNamespaces,
			ServerHost:        globalConfig.ServerHost,
			Config: &render.Config{
				Stdout: true,
			},
		})
		defer func() {
			err := client.Close()
			assert.NoError(t, err)
		}()

		v, err := client.GetNewValue(globalConfig.PreloadNamespaces[0], "code")
		assert.NoError(t, err)
		assert.Equal(t, "123", v)
	})

	t.Run("not preload", func(t *testing.T) {
		client := NewClient(&Config{
			AppID:             globalConfig.AppID,
			Cluster:           globalConfig.Cluster,
			PreloadNamespaces: globalConfig.PreloadNamespaces,
			ServerHost:        globalConfig.ServerHost,
			Config: &render.Config{
				Stdout: true,
			},
		})
		defer func() {
			err := client.Close()
			assert.NoError(t, err)
		}()

		_, err := client.GetNewValue(time.Now().String(), "code")
		assert.Error(t, err)
		assert.Equal(t, "namespace is not preload", err.Error())
	})

	t.Run("not exist", func(t *testing.T) {
		client := NewClient(&Config{
			AppID:             globalConfig.AppID,
			Cluster:           globalConfig.Cluster,
			PreloadNamespaces: globalConfig.PreloadNamespaces,
			ServerHost:        globalConfig.ServerHost,
			Config: &render.Config{
				Stdout: true,
			},
		})
		defer func() {
			err := client.Close()
			assert.NoError(t, err)
		}()

		_, err := client.GetNewValue(globalConfig.PreloadNamespaces[0], time.Now().String())
		assert.Error(t, err)
		assert.Equal(t, "getNewValue err: target key is not set", err.Error())
	})
}

func TestClient_Watch(t *testing.T) {
	t.Run("invalid namespace", func(t *testing.T) {
		client := NewClient(&Config{
			AppID:             globalConfig.AppID,
			Cluster:           globalConfig.Cluster,
			PreloadNamespaces: []string{},
			NotDaemon:         true,
			ServerHost:        globalConfig.ServerHost,
			Config: &render.Config{
				Stdout: true,
			},
		})
		defer func() {
			err := client.Close()
			assert.NoError(t, err)
		}()

		_, err := client.Watch([]string{"abc"})
		assert.Error(t, err)
		assert.Equal(t, "preload namespace must be set", err.Error())
	})

	t.Run("invalid mode", func(t *testing.T) {
		client := NewClient(&Config{
			AppID:             globalConfig.AppID,
			Cluster:           globalConfig.Cluster,
			PreloadNamespaces: globalConfig.PreloadNamespaces,
			ServerHost:        globalConfig.ServerHost,
			Config: &render.Config{
				Stdout: true,
			},
		})
		defer func() {
			err := client.Close()
			assert.NoError(t, err)
		}()

		_, err := client.Watch(globalConfig.PreloadNamespaces)
		assert.Error(t, err)
		assert.Equal(t, "your apollo config is daemon pattern, you dont need to watch", err.Error())
	})

	t.Run("nil namespace", func(t *testing.T) {
		client := NewClient(&Config{
			AppID:             globalConfig.AppID,
			Cluster:           globalConfig.Cluster,
			PreloadNamespaces: globalConfig.PreloadNamespaces,
			ServerHost:        globalConfig.ServerHost,
			NotDaemon:         true,
			Config: &render.Config{
				Stdout: true,
			},
		})
		defer func() {
			err := client.Close()
			assert.NoError(t, err)
		}()

		_, err := client.Watch(nil)
		assert.Error(t, err)
		assert.Equal(t, "watch namespace is empty", err.Error())
	})

	t.Run("normal", func(t *testing.T) {
		client := NewClient(&Config{
			AppID:             globalConfig.AppID,
			Cluster:           globalConfig.Cluster,
			PreloadNamespaces: globalConfig.PreloadNamespaces,
			ServerHost:        globalConfig.ServerHost,
			NotDaemon:         true,
			Config: &render.Config{
				Stdout: true,
			},
		})
		defer func() {
			err := client.Close()
			assert.NoError(t, err)
		}()
		rc, err := client.Watch(globalConfig.PreloadNamespaces)
		assert.NoError(t, err)
		ns := globalConfig.PreloadNamespaces[0]
		key := fmt.Sprintf("watch-normal-%d", time.Now().Nanosecond())
		expected := time.Now().String()

		// 监听
		isChanged := false
		go func() {
			watchResp := <-rc
			assert.Nil(t, watchResp.ErrInfo)
			isChanged = true
			v, ok := watchResp.NewValue[key]
			assert.True(t, ok)
			assert.Equal(t, expected, v)
		}()

		m := client.Get(ns)
		_, ok := m[key]
		assert.False(t, ok)

		// 新建
		err = addConfig(ns, key, expected)
		assert.NoError(t, err)
		err = releaseConfig(ns)
		assert.NoError(t, err)
		defer func() {
			err = deleteConfig(ns, key)
			assert.NoError(t, err)
			err = releaseConfig(ns)
			assert.NoError(t, err)
		}()

		time.Sleep(time.Second * 5)
		m = client.Get(ns)
		v, ok := m[key]
		assert.True(t, ok)
		assert.Equal(t, expected, v)
		assert.True(t, isChanged)
	})
}
