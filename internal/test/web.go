package test

import (
	"bytes"
	"encoding/json"
	"fmt"
	"io"
	"io/ioutil"
	"net/http"
	"net/http/httptest"
	"net/url"
	"os"
	"strconv"
	"time"

	"github.com/gin-gonic/gin"
	"github.com/gin-gonic/gin/binding"
)

type JSONResponse struct {
	RelativePath string `json:"relative_path,omitempty"`
	URL          string `json:"url,omitempty"`
	Method       string `json:"method,omitempty"`
	Size         int    `json:"size,omitempty"`
	Index        int    `json:"index,omitempty"`
	ID           string `json:"id,omitempty"`
}

type JSONRequest struct {
	ID          string `json:"id"`
	SleepSecond int    `json:"sleep_second"`
}

type FormRequest struct {
	ID          string `form:"id"`
	SleepSecond int    `form:"sleep_second"`
}

var (
	DefaultRouteList = []struct {
		Method       string
		RelativePath string
		Handler      gin.HandlerFunc
	}{
		{
			Method:       "GET",
			RelativePath: "/v1/json",
			Handler: func(c *gin.Context) {
				s := c.Query("size")
				size, err := strconv.Atoi(s)
				if err != nil {
					c.JSON(http.StatusInternalServerError, nil)
					return
				}

				res := make([]JSONResponse, size)
				for i := 0; i < size; i++ {
					res[i] = JSONResponse{
						RelativePath: c.FullPath(),
						URL:          c.Request.URL.String(),
						Method:       c.Request.Method,
						Size:         size,
						Index:        i,
					}
				}
				c.JSON(http.StatusOK, res)
			},
		},
		{
			Method:       "POST",
			RelativePath: "/v1/form",
			Handler: func(c *gin.Context) {
				f := new(FormRequest)
				err := c.ShouldBindWith(f, binding.FormPost)
				if err != nil {
					c.JSON(http.StatusInternalServerError, nil)
					return
				}
				time.Sleep(time.Second * time.Duration(f.SleepSecond))

				c.JSON(http.StatusOK, JSONResponse{
					RelativePath: c.FullPath(),
					URL:          c.Request.URL.String(),
					Method:       c.Request.Method,
					ID:           f.ID,
				})
			},
		},
		{
			Method:       "PATCH",
			RelativePath: "/v1/form",
			Handler: func(c *gin.Context) {
				f := new(FormRequest)
				err := c.ShouldBindWith(f, binding.FormPost)
				if err != nil {
					c.JSON(http.StatusInternalServerError, nil)
					return
				}
				time.Sleep(time.Second * time.Duration(f.SleepSecond))

				c.JSON(http.StatusOK, JSONResponse{
					RelativePath: c.FullPath(),
					URL:          c.Request.URL.String(),
					Method:       c.Request.Method,
					ID:           f.ID,
				})
			},
		},
		{
			Method:       "PUT",
			RelativePath: "/v1/form",
			Handler: func(c *gin.Context) {
				f := new(FormRequest)
				err := c.ShouldBindWith(f, binding.FormPost)
				if err != nil {
					c.JSON(http.StatusInternalServerError, nil)
					return
				}
				time.Sleep(time.Second * time.Duration(f.SleepSecond))

				c.JSON(http.StatusOK, JSONResponse{
					RelativePath: c.FullPath(),
					URL:          c.Request.URL.String(),
					Method:       c.Request.Method,
					ID:           f.ID,
				})
			},
		},
		{
			Method:       "POST",
			RelativePath: "/v1/json",
			Handler: func(c *gin.Context) {
				r := new(JSONRequest)
				err := c.ShouldBindJSON(r)
				if err != nil {
					c.JSON(http.StatusInternalServerError, nil)
					return
				}
				time.Sleep(time.Second * time.Duration(r.SleepSecond))

				c.JSON(http.StatusOK, JSONResponse{
					RelativePath: c.FullPath(),
					URL:          c.Request.URL.String(),
					Method:       c.Request.Method,
					ID:           r.ID,
				})
			},
		},
		{
			Method:       "PATCH",
			RelativePath: "/v1/json",
			Handler: func(c *gin.Context) {
				r := new(JSONRequest)
				err := c.ShouldBindJSON(r)
				if err != nil {
					c.JSON(http.StatusInternalServerError, nil)
					return
				}
				time.Sleep(time.Second * time.Duration(r.SleepSecond))

				c.JSON(http.StatusOK, JSONResponse{
					RelativePath: c.FullPath(),
					URL:          c.Request.URL.String(),
					Method:       c.Request.Method,
					ID:           r.ID,
				})
			},
		},
		{
			Method:       "PUT",
			RelativePath: "/v1/json",
			Handler: func(c *gin.Context) {
				r := new(JSONRequest)
				err := c.ShouldBindJSON(r)
				if err != nil {
					c.JSON(http.StatusInternalServerError, nil)
					return
				}
				time.Sleep(time.Second * time.Duration(r.SleepSecond))

				c.JSON(http.StatusOK, JSONResponse{
					RelativePath: c.FullPath(),
					URL:          c.Request.URL.String(),
					Method:       c.Request.Method,
					ID:           r.ID,
				})
			},
		},
		{
			Method:       "DELETE",
			RelativePath: "/v1/json",
			Handler: func(c *gin.Context) {
				c.JSON(http.StatusOK, JSONResponse{
					RelativePath: c.FullPath(),
					URL:          c.Request.URL.String(),
					Method:       c.Request.Method,
				})
			},
		},
		{
			Method:       "HEAD",
			RelativePath: "/v1/json",
			Handler: func(c *gin.Context) {
				c.JSON(http.StatusOK, JSONResponse{
					RelativePath: c.FullPath(),
					URL:          c.Request.URL.String(),
					Method:       c.Request.Method,
				})
			},
		},
		{
			Method:       "GET",
			RelativePath: "/v1/redirect",
			Handler: func(c *gin.Context) {
				u := url.URL{
					Path:     "/v1/json",
					RawQuery: c.Request.URL.RawQuery,
				}
				c.Redirect(http.StatusFound, u.String())
			},
		},
	}

	FunctionalRouteList = []struct {
		Method       string
		RelativePath string
		Handler      gin.HandlerFunc
	}{
		{
			Method:       "GET",
			RelativePath: "/v1/retry/:statusCode",
			Handler: func(c *gin.Context) {
				u := url.URL{
					Path:     "/v1/retry/:statusCode",
					RawQuery: c.Request.URL.RawQuery,
				}
				s := c.Param("statusCode")
				code, err := strconv.Atoi(s)
				if err != nil {
					c.JSON(http.StatusInternalServerError, u.String())
					return
				}
				c.JSON(code, u.String())
			},
		},
		{
			Method:       "GET",
			RelativePath: "/v1/retry/sleep/:statusCode",
			Handler: func(c *gin.Context) {
				u := url.URL{
					Path:     "/v1/retry/:statusCode",
					RawQuery: c.Request.URL.RawQuery,
				}
				time.Sleep(500 * time.Millisecond)
				s := c.Param("statusCode")
				code, err := strconv.Atoi(s)
				if err != nil {
					c.JSON(http.StatusInternalServerError, u.String())
					return
				}
				if time.Now().Second()%3 == 0 {
					c.JSON(http.StatusOK, u.String())
					return
				}
				c.JSON(code, u.String())
			},
		},
		{
			Method:       "GET",
			RelativePath: "/v1/delay/:delayTime",
			Handler: func(c *gin.Context) {
				u := url.URL{
					Path:     "/v1/delay/:delayTime",
					RawQuery: c.Request.URL.RawQuery,
				}
				s := c.Param("delayTime")
				delayTime, err := strconv.Atoi(s)
				if err != nil {
					c.JSON(http.StatusInternalServerError, u.String())
					return
				}
				time.Sleep(time.Duration(delayTime) * time.Millisecond)
				c.JSON(http.StatusOK, u.String())
			},
		},
	}

	FileUploadRouteList = []struct {
		Method       string
		RelativePath string
		Handler      gin.HandlerFunc
	}{
		{
			Method:       "POST",
			RelativePath: "fileUpload",
			Handler: func(c *gin.Context) {
				r, err := c.Request.MultipartReader()
				if err != nil {
					c.JSON(http.StatusInternalServerError, err.Error())
					return
				}

				for {
					part, err := r.NextPart()
					if err == io.EOF {
						break
					}
					if part.FileName() == "" {
						key := part.FormName()
						data, err := ioutil.ReadAll(part)
						if err != nil {
							c.JSON(http.StatusInternalServerError, err.Error())
							return
						}
						fmt.Printf("FormData=[%s %s]\n", key, string(data))
					} else {
						dst, err := os.OpenFile("./copy"+part.FileName(), os.O_WRONLY|os.O_CREATE|os.O_TRUNC, os.ModePerm)
						if err != nil {
							c.JSON(http.StatusInternalServerError, err.Error())
							return
						}
						defer dst.Close()
						_, err = io.Copy(dst, part)
						if err != nil {
							c.JSON(http.StatusInternalServerError, err.Error())
							return
						}
					}
				}
			},
		},
	}
)

func RunWebServerInBackground(addr string) *gin.Engine {
	router := gin.New()
	list := append(DefaultRouteList, FunctionalRouteList...)
	list = append(list, FileUploadRouteList...)
	for _, item := range list {
		router.Handle(item.Method, item.RelativePath, item.Handler)
	}

	go func() {
		_ = router.Run(addr)
	}()

	return router
}

// GinJSONRequest 用于进行gin请求测试
func GinJSONRequest(e http.Handler, method, path string, headers http.Header,
	requestBody interface{}, requestForm url.Values,
) (*httptest.ResponseRecorder, error) {
	var bodyReader io.Reader
	if requestBody != nil {
		requestJSON, err := json.Marshal(requestBody)
		if err != nil {
			return nil, err
		}
		bodyReader = bytes.NewReader(requestJSON)
	}

	req := httptest.NewRequest(method, path, bodyReader)

	if headers == nil {
		headers = make(http.Header)
	}
	req.Header = headers

	if requestForm == nil {
		requestForm = make(url.Values)
	}
	req.PostForm = requestForm

	w := httptest.NewRecorder()
	e.ServeHTTP(w, req)

	return w, nil
}
