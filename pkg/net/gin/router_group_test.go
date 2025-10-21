package gin

import (
	"io/ioutil"
	"net/http"
	"os"
	"path/filepath"
	"testing"
	"time"

	"gitlab.qomolo.com/changqing.ye/zeus/internal/test"

	"github.com/gin-gonic/gin"
	"github.com/stretchr/testify/assert"
)

func TestNewRouterGroup(t *testing.T) {
	t.Run("normal", func(t *testing.T) {
		e := New()
		isAccess := false

		e.Any("/any", func(c *Context) {
			c.JSON(http.StatusCreated, nil)
		})
		r, err := test.GinJSONRequest(e, "POST", "/any", nil, nil, nil)
		assert.Nil(t, err)
		assert.Equal(t, http.StatusCreated, r.Code)
		r, err = test.GinJSONRequest(e, "GET", "/any", nil, nil, nil)
		assert.Nil(t, err)
		assert.Equal(t, http.StatusCreated, r.Code)

		v1 := e.Group("/v1")
		v1.Use(func(c *Context) {
			isAccess = true
			c.Next()
		})
		v1.Handle("GET", "", func(c *Context) {
			c.JSON(http.StatusOK, nil)
		})
		r, err = test.GinJSONRequest(e, "GET", "/v1", nil, nil, nil)
		assert.Nil(t, err)
		assert.Equal(t, http.StatusOK, r.Code)
		assert.True(t, isAccess)

		v1.DELETE("", func(c *Context) {
			c.JSON(http.StatusAccepted, nil)
		})
		r, err = test.GinJSONRequest(e, "DELETE", "/v1", nil, nil, nil)
		assert.Nil(t, err)
		assert.Equal(t, http.StatusAccepted, r.Code)

		v1.PATCH("", func(c *Context) {
			c.JSON(http.StatusNonAuthoritativeInfo, nil)
		})
		r, err = test.GinJSONRequest(e, "PATCH", "/v1", nil, nil, nil)
		assert.Nil(t, err)
		assert.Equal(t, http.StatusNonAuthoritativeInfo, r.Code)

		v1.PUT("", func(c *Context) {
			c.JSON(http.StatusNoContent, nil)
		})
		r, err = test.GinJSONRequest(e, "PUT", "/v1", nil, nil, nil)
		assert.Nil(t, err)
		assert.Equal(t, http.StatusNoContent, r.Code)

		v1.OPTIONS("", func(c *Context) {
			c.JSON(http.StatusResetContent, nil)
		})
		r, err = test.GinJSONRequest(e, "OPTIONS", "/v1", nil, nil, nil)
		assert.Nil(t, err)
		assert.Equal(t, http.StatusResetContent, r.Code)

		v1.HEAD("", func(c *Context) {
			c.JSON(http.StatusPartialContent, nil)
		})
		r, err = test.GinJSONRequest(e, "HEAD", "/v1", nil, nil, nil)
		assert.Nil(t, err)
		assert.Equal(t, http.StatusPartialContent, r.Code)
	})
}

func TestRouterGroup_StaticFile(t *testing.T) {
	t.Run("normal", func(t *testing.T) {
		dir := t.TempDir()
		name := filepath.Join(dir, "log")
		f, err := os.Create(name)
		assert.NoError(t, err)
		defer f.Close()
		expectedData := time.Now().String()
		_, err = f.WriteString(expectedData)
		assert.NoError(t, err)

		e := New()
		e.StaticFile("/log", name)

		r, err := test.GinJSONRequest(e, "GET", "/log", nil, nil, nil)
		assert.Nil(t, err)
		assert.Equal(t, http.StatusOK, r.Code)

		data, err := ioutil.ReadAll(r.Result().Body)
		assert.Nil(t, err)
		defer r.Result().Body.Close()
		assert.Equal(t, expectedData, string(data))
	})
}

func TestRouterGroup_Static(t *testing.T) {
	t.Run("normal", func(t *testing.T) {
		dir := t.TempDir()
		f, err := os.Create(filepath.Join(dir, "log"))
		assert.NoError(t, err)
		defer f.Close()
		expectedData := time.Now().String()
		_, err = f.WriteString(expectedData)
		assert.NoError(t, err)

		e := New()
		e.Static("/static", dir)

		r, err := test.GinJSONRequest(e, "GET", "/static/log", nil, nil, nil)
		assert.Nil(t, err)
		assert.Equal(t, http.StatusOK, r.Code)

		data, err := ioutil.ReadAll(r.Result().Body)
		assert.Nil(t, err)
		defer r.Result().Body.Close()
		assert.Equal(t, expectedData, string(data))
	})
}

func TestRouterGroup_StaticFS(t *testing.T) {
	t.Run("normal", func(t *testing.T) {
		dir := t.TempDir()
		f, err := os.Create(filepath.Join(dir, "log"))
		assert.NoError(t, err)
		defer f.Close()
		expectedData := time.Now().String()
		_, err = f.WriteString(expectedData)
		assert.NoError(t, err)

		e := New()
		e.StaticFS("/static", http.Dir(dir))

		r, err := test.GinJSONRequest(e, "GET", "/static/log", nil, nil, nil)
		assert.Nil(t, err)
		assert.Equal(t, http.StatusOK, r.Code)

		data, err := ioutil.ReadAll(r.Result().Body)
		assert.Nil(t, err)
		defer r.Result().Body.Close()
		assert.Equal(t, expectedData, string(data))
	})
}

func TestRouterGroup_GetOriginRouterGroup(t *testing.T) {
	t.Run("normal", func(t *testing.T) {
		e := New()
		og := e.GetOriginRouterGroup()
		og.GET("/", func(c *gin.Context) {
			c.JSON(http.StatusOK, nil)
		})

		r, err := test.GinJSONRequest(e, "GET", "/", nil, nil, nil)
		assert.Nil(t, err)
		assert.Equal(t, http.StatusOK, r.Code)
	})
}
