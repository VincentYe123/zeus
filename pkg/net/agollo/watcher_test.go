package agollo

import (
	"strings"
	"testing"
	"time"

	"gitlab.qomolo.com/changqing.ye/zeus/internal/test"
	render "gitlab.qomolo.com/changqing.ye/zeus/pkg/base/logrender"

	"github.com/stretchr/testify/assert"
)

func TestDaemonWatcher_Watch(t *testing.T) {
	t.Run("disconnect", func(t *testing.T) {
		test.CaptureAllStdFile(func() {
			client := NewClient(&globalConfig)
			defer func() {
				err := client.Close()
				assert.NoError(t, err)
			}()

			_ = toxiProxy.Disable()
			defer func() {
				_ = toxiProxy.Enable()
			}()

			time.Sleep(time.Second * 5)
		}, func(inData, outData, errData []byte) {
			assert.True(t,
				strings.Contains(string(outData), "Watch err"),
			)
		})
	})
}

func TestSimpleWatcher_Watch(t *testing.T) {
	t.Run("disconnect", func(t *testing.T) {
		test.CaptureAllStdFile(func() {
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

			// 监听
			isChanged := false
			go func() {
				watchResp := <-rc
				assert.NotNil(t, watchResp.ErrInfo)
				isChanged = true
			}()

			_ = toxiProxy.Disable()
			defer func() {
				_ = toxiProxy.Enable()
			}()

			time.Sleep(time.Second * 5)
			assert.True(t, isChanged)
		}, func(inData, outData, errData []byte) {
			assert.True(t,
				strings.Contains(string(outData), "Watch err"),
			)
		})
	})
}
