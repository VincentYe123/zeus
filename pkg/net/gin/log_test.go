package gin

import (
	"io/ioutil"
	"net/http"
	"os"
	"path/filepath"
	"strings"
	"testing"
	"time"

	"github.com/gin-gonic/gin"
	"github.com/stretchr/testify/assert"

	"gitlab.qomolo.com/changqing.ye/zeus/internal/test"
	"gitlab.qomolo.com/changqing.ye/zeus/pkg/base/ctime"
	render "gitlab.qomolo.com/changqing.ye/zeus/pkg/base/logrender"
)

const testLogDir = "testlog"

func TestGetDefaultRouterPrintFunc(t *testing.T) {
	t.Run("nil config", func(t *testing.T) {
		c := Config{
			Endpoint: &EndpointConfig{
				Address: "0.0.0.0",
				Port:    80,
			},
			Timeout: ctime.Duration(time.Second * 2),
			Config:  nil,
		}

		gin.DebugPrintRouteFunc = GetDefaultRouterPrintFunc(&c)
		engine := New()
		engine.Use(GetDefaultFormatter(&c))
		engine.GET("/:id", func(c *Context) {
			c.JSON(http.StatusOK, nil)
		})

		r, err := test.GinJSONRequest(engine, "GET", "/123", nil, nil, nil)
		assert.Nil(t, err)
		assert.Equal(t, http.StatusOK, r.Code)
	})

	t.Run("out dir", func(t *testing.T) {
		dir := filepath.Join(testLogDir, "GetDefaultRouterPrintFunc")
		c := Config{
			Endpoint: &EndpointConfig{
				Address: "0.0.0.0",
				Port:    80,
			},
			Timeout: ctime.Duration(time.Second * 2),
			Config: &render.Config{
				OutDir: dir,
			},
		}

		gin.DebugPrintRouteFunc = GetDefaultRouterPrintFunc(&c)
		engine := New()
		engine.Use(GetDefaultFormatter(&c))
		engine.GET("/:id", func(c *Context) {
			c.JSON(http.StatusOK, nil)
		})

		r, err := test.GinJSONRequest(engine, "GET", "/123", nil, nil, nil)
		assert.Nil(t, err)
		assert.Equal(t, http.StatusOK, r.Code)

		fis, err := ioutil.ReadDir(dir)
		assert.NoError(t, err)
		assert.Equal(t, len(fis), 1)
	})
}

func TestGetInfoWriter(t *testing.T) {
	t.Run("nil config", func(t *testing.T) {
		c := Config{
			Endpoint: &EndpointConfig{
				Address: "0.0.0.0",
				Port:    80,
			},
			Timeout: ctime.Duration(time.Second * 2),
			Config:  nil,
		}

		test.CaptureAllStdFile(func() {
			gin.DefaultWriter = GetInfoWriter(&c)
			engine := New()
			engine.Use(GetDefaultFormatter(&c))
			engine.GET("/:id", func(c *Context) {
				c.JSON(http.StatusOK, nil)
			})

			r, err := test.GinJSONRequest(engine, "GET", "/123", nil, nil, nil)
			assert.Nil(t, err)
			assert.Equal(t, http.StatusOK, r.Code)
		}, func(inData, outData, errData []byte) {
			assert.False(t, strings.Contains(string(outData),
				"\"method\":\"GET\",\"path\":\"/123\",\"relative_path\":\"/:id\""))
		})
	})

	t.Run("out dir", func(t *testing.T) {
		dir := filepath.Join(testLogDir, "GetInfoWriter")
		c := Config{
			Endpoint: &EndpointConfig{
				Address: "0.0.0.0",
				Port:    80,
			},
			Timeout: ctime.Duration(time.Second * 2),
			Config: &render.Config{
				OutDir: dir,
			},
		}

		gin.DefaultWriter = GetInfoWriter(&c)
		engine := New()
		engine.Use(GetDefaultFormatter(&c))
		engine.GET("/:id", func(c *Context) {
			c.JSON(http.StatusOK, nil)
		})

		r, err := test.GinJSONRequest(engine, "GET", "/123", nil, nil, nil)
		assert.Nil(t, err)
		assert.Equal(t, http.StatusOK, r.Code)

		fis, err := ioutil.ReadDir(dir)
		assert.NoError(t, err)
		assert.Equal(t, len(fis), 1)
	})
}

func TestGetDefaultFormatter(t *testing.T) {
	t.Run("normal", func(t *testing.T) {
		c := Config{
			Endpoint: &EndpointConfig{
				Address: "0.0.0.0",
				Port:    80,
			},
			Timeout:        ctime.Duration(time.Second * 2),
			RequestBodyOut: true,
			Config: &render.Config{
				Stdout: true,
			},
		}

		test.CaptureAllStdFile(func() {
			gin.DefaultWriter = GetInfoWriter(&c)
			gin.DefaultErrorWriter = GetErrorWriter(&c)
			gin.DebugPrintRouteFunc = GetDefaultRouterPrintFunc(&c)

			engine := New()
			engine.Use(GetDefaultFormatter(&c))
			engine.POST("/:id", func(c *Context) {
				var i interface{}
				err := c.ShouldBindJSON(&i)
				assert.Nil(t, err)
				time.Sleep(time.Second)
				c.JSON(http.StatusOK, nil)
			})

			header := http.Header{}
			header.Add("agent", "123")
			header.Add(ZeusHeaderUserIDKey, "160aeddd3d13444ea735ca8099104562")
			header.Add(ZeusHeaderDeviceIDKey, "41160d3b-8734-33fa-af23-24718bb72a85")

			r, err := test.GinJSONRequest(engine, "POST",
				"/123?a=123", header, header, nil)
			assert.Nil(t, err)
			assert.Equal(t, http.StatusOK, r.Code)
		}, func(inData, outData, errData []byte) {
			assert.True(t, strings.Contains(string(outData),
				"\"handler_length\":2,"))
			assert.True(t, strings.Contains(string(outData),
				"\"error_code\":0"))
			assert.True(t, strings.Contains(string(outData),
				"\"error_message\":\"success\""))
			assert.True(t, strings.Contains(string(outData),
				"\"method\":\"POST\""))
			assert.True(t, strings.Contains(string(outData),
				"\"path\":\"/123?a=123\""))
			assert.True(t, strings.Contains(string(outData),
				"\"relative_path\":\"/:id\""))
			assert.True(t, strings.Contains(string(outData),
				"\"request_body\":\"{"+
					"\\\"Agent\\\":[\\\"123\\\"],"+
					"\\\"Zeus-Device-Id\\\":[\\\"41160d3b-8734-33fa-af23-24718bb72a85\\\"],"+
					"\\\"Zeus-User-Id\\\":[\\\"160aeddd3d13444ea735ca8099104562\\\"]"+
					"}\""))
			assert.True(t, strings.Contains(string(outData),
				"\"status_code\":200"))
			assert.True(t, strings.Contains(string(outData),
				"\"header\":{\"Agent\":[\"123\"],"+
					"\"Zeus-Device-Id\":[\"41160d3b-8734-33fa-af23-24718bb72a85\"],"+
					"\"Zeus-User-Id\":[\"160aeddd3d13444ea735ca8099104562\"]}"))
		})
	})

	t.Run("nil config", func(t *testing.T) {
		c := Config{
			Endpoint: &EndpointConfig{
				Address: "0.0.0.0",
				Port:    80,
			},
			Timeout: ctime.Duration(time.Second * 2),
			Config:  nil,
		}

		test.CaptureAllStdFile(func() {
			// 不再依赖于gin默认的formatter
			// 如果不手动设置输出，则不会再默认输出
			gin.DefaultWriter = os.Stdout
			engine := New()
			engine.Use(GetDefaultFormatter(&c))
			engine.GET("/:id", func(c *Context) {
				c.JSON(http.StatusOK, nil)
			})

			r, err := test.GinJSONRequest(engine, "GET", "/123", nil, nil, nil)
			assert.Nil(t, err)
			assert.Equal(t, http.StatusOK, r.Code)
		}, func(inData, outData, errData []byte) {
			assert.False(t, strings.Contains(string(outData),
				"\"method\":\"GET\",\"path\":\"/123\",\"relative_path\":\"/:id\""))
		})
	})
}

func TestSetCustomLog(t *testing.T) {
	t.Run("normal", func(t *testing.T) {
		c := Config{
			Endpoint: &EndpointConfig{
				Address: "0.0.0.0",
				Port:    80,
			},
			Timeout:        ctime.Duration(time.Second * 2),
			RequestBodyOut: true,
			Config: &render.Config{
				Stdout: true,
			},
		}

		gin.DefaultWriter = GetInfoWriter(&c)
		gin.DefaultErrorWriter = GetErrorWriter(&c)
		gin.DebugPrintRouteFunc = GetDefaultRouterPrintFunc(&c)

		engine := New()
		engine.Use(GetDefaultFormatter(&c))
		engine.POST("/:id", func(c *Context) {
			var i interface{}
			err := c.ShouldBindJSON(&i)
			assert.Nil(t, err)
			time.Sleep(time.Second)
			SetCustomLog(c, i)
			c.JSON(http.StatusOK, nil)
		})

		header := http.Header{}
		header.Add("agent", "123")
		header.Add(ZeusHeaderUserIDKey, "160aeddd3d13444ea735ca8099104562")
		header.Add(ZeusHeaderDeviceIDKey, "41160d3b-8734-33fa-af23-24718bb72a85")
		r, err := test.GinJSONRequest(engine, "POST",
			"/123", header, header, nil)
		assert.Nil(t, err)
		assert.Equal(t, http.StatusOK, r.Code)
	})
}
