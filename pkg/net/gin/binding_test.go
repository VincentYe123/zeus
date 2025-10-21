package gin

import (
	"net/http"
	"net/url"
	"testing"
	"time"

	"gitlab.qomolo.com/changqing.ye/zeus/internal/test"
	"gitlab.qomolo.com/changqing.ye/zeus/pkg/base/null"

	"github.com/gin-gonic/gin/binding"
	"github.com/stretchr/testify/assert"
)

type nullInStruct struct {
	String     null.String `form:"string" json:"string,omitempty"`
	Time       null.Time   `form:"time" json:"time,omitempty"`
	Bool       null.Bool   `form:"bool" json:"bool,omitempty"`
	Float      null.Float  `form:"float" json:"float,omitempty"`
	Int        null.Int    `form:"int" json:"int,omitempty"`
	Int64      null.Int64  `form:"int64" json:"int64,omitempty"`
	FormatTime null.Time   `form:"format_time" json:"format_time,omitempty" time_format:"2006-01-0215:04:05"`
	UnixTime   null.Time   `form:"unix_time" json:"unix_time,omitempty" time_format:"unix"`
	NoneString null.String `form:"-" json:"-"`
}

type nullInJSONDefaultStruct struct {
	String     null.String `form:"string" json:"string,omitempty,default=string"`
	Time       null.Time   `form:"time" json:"time,omitempty,default=2019-11-28T07:16:12.000Z"`
	Bool       null.Bool   `form:"bool" json:"bool,omitempty,default=true"`
	Float      null.Float  `form:"float" json:"float,omitempty,default=1.23"`
	Int        null.Int    `form:"int" json:"int,omitempty,default=123"`
	Int64      null.Int64  `form:"int64" json:"int64,omitempty,default=456"`
	FormatTime null.Time   `form:"format_time" json:"format_time,omitempty,default=2019-11-2915:42:00" time_format:"2006-01-0215:04:05"`
	UnixTime   null.Time   `form:"unix_time" json:"unix_time,omitempty,default=1575302400" time_format:"unix"`
	NoneString null.String `form:"-" json:"-"`
}

type normalInStruct struct {
	String        string            `form:"string" json:"string,omitempty"`
	TimePtr       *time.Time        `form:"time_ptr" json:"time_ptr,omitempty"`
	Bool          bool              `form:"bool" json:"bool,omitempty"`
	Float64       float64           `form:"float64" json:"float64,omitempty"`
	Int           int               `form:"int" json:"int,omitempty"`
	Int64         int64             `form:"int64" json:"int64,omitempty"`
	TimeFormat    *time.Time        `form:"time_format" json:"time_format,omitempty" time_format:"2006-01-0215:04:05"`
	TimeUnix      *time.Time        `form:"time_unix" json:"time_unix,omitempty" time_format:"unix"`
	TimeUnixNano  *time.Time        `form:"time_unix_nano" json:"time_unix_nano,omitempty" time_format:"unixnano"`
	TimeUTC       *time.Time        `form:"time_utc" json:"time_utc,omitempty" time_utc:"true"`
	TimeLocation  *time.Time        `form:"time_location" json:"time_location" time_location:"Asia/Shanghai" time_format:"2006-01-0215:04:05"`
	NoneString    string            `form:"-" json:"-"`
	IntPtr        *int              `form:"int_ptr" json:"int_ptr,omitempty"`
	Int8          int8              `form:"int8" json:"int8,omitempty"`
	Int16         int16             `form:"int16" json:"int16,omitempty"`
	Int32         int32             `form:"int32" json:"int32,omitempty"`
	Uint          uint              `form:"uint" json:"uint,omitempty"`
	Uint8         uint8             `form:"uint8" json:"uint8,omitempty"`
	Uint16        uint16            `form:"uint16" json:"uint16,omitempty"`
	Uint32        uint32            `form:"uint32" json:"uint32,omitempty"`
	Uint64        uint64            `form:"uint64" json:"uint64,omitempty"`
	Float32       float32           `form:"float32" json:"float32,omitempty"`
	Map           map[string]string `form:"map" json:"map,omitempty"`
	Int64Duration time.Duration     `form:"int64_duration" json:"int64_duration,omitempty"`
}

type anonymousStruct struct {
	Test null.String `form:"test" json:"test,omitempty"`
	nullInStruct
}

type jsonDefaultValueStruct struct {
	String        string            `form:"string" json:"string,omitempty,default=string"`
	TimePtr       *time.Time        `form:"time_ptr" json:"time_ptr,omitempty,default=2019-11-28T07:16:12.000Z"`
	Bool          bool              `form:"bool" json:"bool,omitempty,default=true"`
	Float64       float64           `form:"float64" json:"float64,omitempty,default=1.23"`
	Int           int               `form:"int" json:"int,omitempty,default=123"`
	Int64         int64             `form:"int64" json:"int64,omitempty,default=456"`
	TimeFormat    *time.Time        `form:"time_format" json:"time_format,omitempty,default=2019-11-2915:42:00" time_format:"2006-01-0215:04:05"`
	TimeUnix      *time.Time        `form:"time_unix" json:"time_unix,omitempty,default=1575302400" time_format:"unix"`
	TimeUnixNano  *time.Time        `form:"time_unix_nano" json:"time_unix_nano,omitempty,default=1615132800000000000" time_format:"unixnano"`
	TimeUTC       *time.Time        `form:"time_utc" json:"time_utc,omitempty,default=2019-11-29T15:42:00Z" time_utc:"true"`
	TimeLocation  *time.Time        `form:"time_location" json:"time_location,default=2019-11-2915:42:00" time_location:"Asia/Shanghai" time_format:"2006-01-0215:04:05"`
	NoneString    string            `form:"-" json:"-"`
	IntPtr        *int              `form:"int_ptr" json:"int_ptr,omitempty,default=123"`
	Int8          int8              `form:"int8" json:"int8,omitempty,default=1"`
	Int16         int16             `form:"int16" json:"int16,omitempty,default=2"`
	Int32         int32             `form:"int32" json:"int32,omitempty,default=3"`
	Uint          uint              `form:"uint" json:"uint,omitempty,default=1"`
	Uint8         uint8             `form:"uint8" json:"uint8,omitempty,default=2"`
	Uint16        uint16            `form:"uint16" json:"uint16,omitempty,default=3"`
	Uint32        uint32            `form:"uint32" json:"uint32,omitempty,default=4"`
	Uint64        uint64            `form:"uint64" json:"uint64,omitempty,default=5"`
	Float32       float32           `form:"float32" json:"float32,omitempty,default=1.23"`
	Map           map[string]string `form:"map" json:"map,omitempty,default={\"a\":\"123\"}"`
	Array         [1]string         `form:"array,default=array" json:"array,omitempty,default=array"`
	Slice         []string          `form:"slice,default=slice" json:"slice,omitempty,default=slice"`
	Int64Duration time.Duration     `form:"int64_duration" json:"int64_duration,omitempty,default=1s"`
	jsonDefaultValueAnonymousStruct
}

type jsonDefaultValueAnonymousStruct struct {
	String        string            `form:"string" json:"string,omitempty,default=string"`
	TimePtr       *time.Time        `form:"time_ptr" json:"time_ptr,omitempty,default=2019-11-28T07:16:12.000Z"`
	Bool          bool              `form:"bool" json:"bool,omitempty,default=true"`
	Float64       float64           `form:"float64" json:"float64,omitempty,default=1.23"`
	Int           int               `form:"int" json:"int,omitempty,default=123"`
	Int64         int64             `form:"int64" json:"int64,omitempty,default=456"`
	TimeFormat    *time.Time        `form:"time_format" json:"time_format,omitempty,default=2019-11-2915:42:00" time_format:"2006-01-0215:04:05"`
	TimeUnix      *time.Time        `form:"time_unix" json:"time_unix,omitempty,default=1575302400" time_format:"unix"`
	TimeUnixNano  *time.Time        `form:"time_unix_nano" json:"time_unix_nano,omitempty,default=1615132800000000000" time_format:"unixnano"`
	TimeUTC       *time.Time        `form:"time_utc" json:"time_utc,omitempty,default=2019-11-29T15:42:00Z" time_utc:"true"`
	TimeLocation  *time.Time        `form:"time_location" json:"time_location,default=2019-11-2915:42:00" time_location:"Asia/Shanghai" time_format:"2006-01-0215:04:05"`
	NoneString    string            `form:"-" json:"-"`
	IntPtr        *int              `form:"int_ptr" json:"int_ptr,omitempty,default=123"`
	Int8          int8              `form:"int8" json:"int8,omitempty,default=1"`
	Int16         int16             `form:"int16" json:"int16,omitempty,default=2"`
	Int32         int32             `form:"int32" json:"int32,omitempty,default=3"`
	Uint          uint              `form:"uint" json:"uint,omitempty,default=1"`
	Uint8         uint8             `form:"uint8" json:"uint8,omitempty,default=2"`
	Uint16        uint16            `form:"uint16" json:"uint16,omitempty,default=3"`
	Uint32        uint32            `form:"uint32" json:"uint32,omitempty,default=4"`
	Uint64        uint64            `form:"uint64" json:"uint64,omitempty,default=5"`
	Float32       float32           `form:"float32" json:"float32,omitempty,default=1.23"`
	Map           map[string]string `form:"map" json:"map,omitempty,default={\"a\":\"123\"}"`
	Array         [1]string         `form:"array,default=array" json:"array,omitempty,default=array"`
	Slice         []string          `form:"slice,default=slice" json:"slice,omitempty,default=slice"`
	Int64Duration time.Duration     `form:"int64_duration" json:"int64_duration,omitempty,default=1s"`
}

func TestBindingDefault(t *testing.T) {
	t.Run("get", func(t *testing.T) {
		router := New()
		router.GET("/", func(c *Context) {
			s := new(nullInStruct)
			err := c.ShouldBindWith(s, BindingDefault(c.Request.Method, c.ContentType()))
			if err != nil {
				c.JSON(http.StatusInternalServerError, nil)
				return
			}
			assert.Equal(t, "test", s.String.ValueOrZero())
			assert.Equal(t, true, s.Time.ValueOrZero().Equal(time.Date(2019, 11, 28, 7, 16, 12, 0, time.UTC)))
			assert.Equal(t, true, s.Bool.ValueOrZero())
			assert.Equal(t, 1.23, s.Float.ValueOrZero())
			assert.Equal(t, 123, s.Int.ValueOrZero())
			assert.Equal(t, int64(234), s.Int64.ValueOrZero())
			assert.Equal(t, false, s.NoneString.Valid)

			c.JSON(http.StatusOK, nil)
		})

		r, err := test.GinJSONRequest(router, "GET",
			"/?string=test&time=2019-11-28T07:16:12.000Z&bool=true&float=1.23&int=123&int64=234&none_string=test",
			nil, nil, nil)
		assert.Nil(t, err)
		assert.Equal(t, http.StatusOK, r.Code)
	})

	t.Run("post form", func(t *testing.T) {
		router := New()
		router.POST("/", func(c *Context) {
			s := new(nullInStruct)
			err := c.ShouldBindWith(s, BindingDefault(c.Request.Method, c.ContentType()))
			if err != nil {
				c.JSON(http.StatusInternalServerError, nil)
				return
			}
			assert.Equal(t, "test", s.String.ValueOrZero())
			assert.Equal(t, true, s.Time.ValueOrZero().Equal(time.Date(2019, 11, 28, 7, 16, 12, 0, time.UTC)))
			assert.Equal(t, true, s.Bool.ValueOrZero())
			assert.Equal(t, 1.23, s.Float.ValueOrZero())
			assert.Equal(t, 123, s.Int.ValueOrZero())
			assert.Equal(t, int64(234), s.Int64.ValueOrZero())

			c.JSON(http.StatusOK, nil)
		})

		forms := make(url.Values)
		forms.Add("string", "test")
		forms.Add("time", "2019-11-28T07:16:12.000Z")
		forms.Add("bool", "true")
		forms.Add("float", "1.23")
		forms.Add("int", "123")
		forms.Add("int64", "234")
		r, err := test.GinJSONRequest(router, "POST",
			"/", nil, nil, forms)
		assert.Nil(t, err)
		assert.Equal(t, http.StatusOK, r.Code)
	})

	t.Run("post json", func(t *testing.T) {
		router := New()
		router.POST("/", func(c *Context) {
			s := new(nullInStruct)
			err := c.ShouldBindWith(s, BindingDefault(c.Request.Method, c.ContentType()))
			if err != nil {
				c.JSON(http.StatusInternalServerError, nil)
				return
			}
			assert.Equal(t, "test", s.String.ValueOrZero())
			assert.Equal(t, true, s.Time.ValueOrZero().Equal(time.Date(2019, 11, 28, 7, 16, 12, 0, time.UTC)))
			assert.Equal(t, true, s.Bool.ValueOrZero())
			assert.Equal(t, 1.23, s.Float.ValueOrZero())
			assert.Equal(t, 123, s.Int.ValueOrZero())
			assert.Equal(t, int64(234), s.Int64.ValueOrZero())

			c.JSON(http.StatusOK, nil)
		})

		hd := http.Header{}
		hd.Set("Content-Type", "application/json")
		r, err := test.GinJSONRequest(router, "POST",
			"/", hd, nullInStruct{
				String: null.StringFrom("test"),
				Time:   null.TimeFrom(time.Date(2019, 11, 28, 7, 16, 12, 0, time.UTC)),
				Bool:   null.BoolFrom(true),
				Float:  null.FloatFrom(1.23),
				Int:    null.IntFrom(123),
				Int64:  null.Int64From(234),
			}, nil)
		assert.Nil(t, err)
		assert.Equal(t, http.StatusOK, r.Code)
	})
}

func TestQueryBinding_Bind(t *testing.T) {
	t.Run("normal", func(t *testing.T) {
		router := New()
		router.GET("/", func(c *Context) {
			s := new(normalInStruct)
			err := c.ShouldBindWith(s, Query)
			if err != nil {
				c.JSON(http.StatusInternalServerError, nil)
				return
			}
			assert.Equal(t, "test", s.String)
			assert.Equal(t, true, s.TimePtr.Equal(time.Date(2019, 11, 28, 7, 16, 12, 0, time.UTC)))
			assert.Equal(t, true, s.Bool)
			assert.Equal(t, 1.23, s.Float64)
			assert.Equal(t, 123, s.Int)
			assert.Equal(t, int64(234), s.Int64)
			assert.Equal(t, "", s.NoneString)
			assert.Equal(t, true, s.IntPtr != nil)
			assert.Equal(t, 123, *s.IntPtr)
			assert.Equal(t, int8(1), s.Int8)
			assert.Equal(t, int16(2), s.Int16)
			assert.Equal(t, int32(3), s.Int32)
			assert.Equal(t, uint(1), s.Uint)
			assert.Equal(t, uint8(2), s.Uint8)
			assert.Equal(t, uint16(3), s.Uint16)
			assert.Equal(t, uint32(4), s.Uint32)
			assert.Equal(t, uint64(5), s.Uint64)
			assert.Equal(t, float32(1.23), s.Float32)
			assert.Equal(t, "123", s.Map["a"])
			assert.Equal(t, time.Second, s.Int64Duration)

			c.JSON(http.StatusOK, nil)
		})

		r, err := test.GinJSONRequest(router, "GET",
			"/?string=test&time_ptr=2019-11-28T07:16:12.000Z&bool=true&"+
				"float64=1.23&int=123&int64=234&none_string=test&int_ptr=123&"+
				"int8=1&int16=2&int32=3&uint=1&uint8=2&uint16=3&uint32=4&uint64=5&float32=1.23&"+
				"map={\"a\":\"123\"}&int64_duration=1s",
			nil, nil, nil)
		assert.Nil(t, err)
		assert.Equal(t, http.StatusOK, r.Code)
	})

	t.Run("empty", func(t *testing.T) {
		router := New()
		router.POST("/", func(c *Context) {
			s := new(normalInStruct)
			err := c.ShouldBindWith(s, Query)
			if err != nil {
				c.JSON(http.StatusInternalServerError, nil)
				return
			}
			assert.Equal(t, "", s.String)
			assert.Equal(t, true, s.TimePtr.IsZero())
			assert.Equal(t, false, s.Bool)
			assert.Equal(t, float64(0), s.Float64)
			assert.Equal(t, 0, s.Int)
			assert.Equal(t, int64(0), s.Int64)
			assert.Equal(t, true, s.IntPtr != nil)
			assert.Equal(t, uint(0), s.Uint)

			c.JSON(http.StatusOK, nil)
		})

		r, err := test.GinJSONRequest(router, "POST", "/?string=&time_ptr=&bool=&float64=&int=&int64=&int_ptr=&uint",
			nil, nil, nil)
		assert.Nil(t, err)
		assert.Equal(t, http.StatusOK, r.Code)
	})

	t.Run("nil", func(t *testing.T) {
		router := New()
		router.POST("/", func(c *Context) {
			s := new(normalInStruct)
			err := c.ShouldBindWith(s, Query)
			if err != nil {
				c.JSON(http.StatusInternalServerError, nil)
				return
			}
			assert.Equal(t, "", s.String)
			assert.Nil(t, s.TimePtr)
			assert.Equal(t, false, s.Bool)
			assert.Equal(t, float64(0), s.Float64)
			assert.Equal(t, 0, s.Int)
			assert.Equal(t, int64(0), s.Int64)
			assert.Equal(t, false, s.IntPtr != nil)

			c.JSON(http.StatusOK, nil)
		})

		r, err := test.GinJSONRequest(router, "POST", "/", nil, nil, nil)
		assert.Nil(t, err)
		assert.Equal(t, http.StatusOK, r.Code)
	})

	t.Run("time_format", func(t *testing.T) {
		router := New()
		router.POST("/", func(c *Context) {
			s := new(normalInStruct)
			err := c.ShouldBindWith(s, Query)
			if err != nil {
				c.JSON(http.StatusInternalServerError, nil)
				return
			}
			assert.Equal(t, true, s.TimeFormat.Equal(time.Date(2019, 11, 29, 15, 42, 0, 0, time.Local)))
			assert.Equal(t, true, s.TimeUnix.Equal(time.Date(2019, 12, 2, 16, 0, 0, 0, time.UTC)))
			assert.Equal(t, true, s.TimeUnixNano.Equal(time.Date(2021, 3, 7, 16, 0, 0, 0, time.UTC)))
			assert.Equal(t, true, s.TimeUTC.Equal(time.Date(2019, 11, 29, 15, 42, 0, 0, time.UTC)))
			l, err := time.LoadLocation("Asia/Shanghai")
			assert.NoError(t, err)
			assert.Equal(t, true, s.TimeLocation.Equal(time.Date(2019, 11, 29, 15, 42, 0, 0, l)))

			c.JSON(http.StatusOK, nil)
		})

		r, err := test.GinJSONRequest(router, "POST", "/?time_format=2019-11-2915:42:00&time_unix=1575302400&"+
			"time_unix_nano=1615132800000000000&time_utc=2019-11-29T15:42:00Z&time_location=2019-11-2915:42:00",
			nil, nil, nil)
		assert.Nil(t, err)
		assert.Equal(t, http.StatusOK, r.Code)
	})

	t.Run("invalid time location", func(t *testing.T) {
		type invalidInStruct struct {
			TimeLocation *time.Time `form:"time_location" json:"time_location,omitempty" time_location:"abc" time_format:"2006-01-0215:04:05"`
		}
		router := New()
		router.POST("/", func(c *Context) {
			s := new(invalidInStruct)
			err := c.ShouldBindWith(s, Query)
			if err != nil {
				c.JSON(http.StatusInternalServerError, nil)
				return
			}

			c.JSON(http.StatusOK, nil)
		})

		r, err := test.GinJSONRequest(router, "POST", "/?time_location=2019-11-2915:42:00",
			nil, nil, nil)
		assert.Nil(t, err)
		assert.Equal(t, http.StatusInternalServerError, r.Code)
	})

	t.Run("invalid time format", func(t *testing.T) {
		type invalidInStruct struct {
			TimeFormat *time.Time `form:"time_format" json:"time_format,omitempty" time_format:"2006-01-0215:04:05"`
		}
		router := New()
		router.POST("/", func(c *Context) {
			s := new(invalidInStruct)
			err := c.ShouldBindWith(s, Query)
			if err != nil {
				c.JSON(http.StatusInternalServerError, nil)
				return
			}

			c.JSON(http.StatusOK, nil)
		})

		r, err := test.GinJSONRequest(router, "POST", "/?time_format=2019-11-29T15:42:00Z",
			nil, nil, nil)
		assert.Nil(t, err)
		assert.Equal(t, http.StatusInternalServerError, r.Code)
	})

	t.Run("invalid null time format", func(t *testing.T) {
		type invalidInStruct struct {
			TimeFormat null.Time `form:"time_format" json:"time_format,omitempty" time_format:"2006-01-0215:04:05"`
		}
		router := New()
		router.POST("/", func(c *Context) {
			s := new(invalidInStruct)
			err := c.ShouldBindWith(s, Query)
			if err != nil {
				c.JSON(http.StatusInternalServerError, nil)
				return
			}

			c.JSON(http.StatusOK, nil)
		})

		r, err := test.GinJSONRequest(router, "POST", "/?time_format=2019-11-29T15:42:00Z",
			nil, nil, nil)
		assert.Nil(t, err)
		assert.Equal(t, http.StatusInternalServerError, r.Code)
	})

	t.Run("invalid time duration", func(t *testing.T) {
		type invalidInStruct struct {
			TimeDuration time.Duration `form:"time_duration" json:"time_duration,omitempty"`
		}
		router := New()
		router.POST("/", func(c *Context) {
			s := new(invalidInStruct)
			err := c.ShouldBindWith(s, Query)
			if err != nil {
				c.JSON(http.StatusInternalServerError, nil)
				return
			}

			c.JSON(http.StatusOK, nil)
		})

		r, err := test.GinJSONRequest(router, "POST", "/?time_duration=100000000",
			nil, nil, nil)
		assert.Nil(t, err)
		assert.Equal(t, http.StatusInternalServerError, r.Code)
	})

	t.Run("custom struct", func(t *testing.T) {
		type customChildStruct struct {
			String string `form:"string" json:"string,omitempty"`
		}
		type customStruct struct {
			Child customChildStruct `form:"child" json:"child,omitempty"`
		}
		router := New()
		router.POST("/", func(c *Context) {
			s := new(customStruct)
			err := c.ShouldBindWith(s, Query)
			if err != nil {
				c.JSON(http.StatusInternalServerError, nil)
				return
			}

			c.JSON(http.StatusOK, nil)
		})

		r, err := test.GinJSONRequest(router, "POST", "/?child={\"string\":\"abc\"}",
			nil, nil, nil)
		assert.Nil(t, err)
		assert.Equal(t, http.StatusOK, r.Code)
	})

	t.Run("time_unix error", func(t *testing.T) {
		router := New()
		router.POST("/", func(c *Context) {
			s := new(normalInStruct)
			err := c.ShouldBindWith(s, Query)
			if err != nil {
				c.JSON(http.StatusInternalServerError, nil)
				return
			}
			assert.Nil(t, s.TimeFormat)
			assert.Nil(t, s.TimeUnix)

			c.JSON(http.StatusOK, nil)
		})

		r, err := test.GinJSONRequest(router, "POST", "/?time_unix=abc", nil, nil, nil)
		assert.Nil(t, err)
		assert.Equal(t, http.StatusInternalServerError, r.Code)
	})

	t.Run("null normal", func(t *testing.T) {
		router := New()
		router.GET("/", func(c *Context) {
			s := new(nullInStruct)
			err := c.ShouldBindWith(s, Query)
			if err != nil {
				c.JSON(http.StatusInternalServerError, nil)
				return
			}
			assert.Equal(t, "test", s.String.ValueOrZero())
			assert.Equal(t, true, s.Time.ValueOrZero().Equal(time.Date(2019, 11, 28, 7, 16, 12, 0, time.UTC)))
			assert.Equal(t, true, s.Bool.ValueOrZero())
			assert.Equal(t, 1.23, s.Float.ValueOrZero())
			assert.Equal(t, 123, s.Int.ValueOrZero())
			assert.Equal(t, int64(234), s.Int64.ValueOrZero())
			assert.Equal(t, false, s.NoneString.Valid)

			c.JSON(http.StatusOK, nil)
		})

		r, err := test.GinJSONRequest(router, "GET",
			"/?string=test&time=2019-11-28T07:16:12.000Z&bool=true&float=1.23&int=123&int64=234&none_string=test",
			nil, nil, nil)
		assert.Nil(t, err)
		assert.Equal(t, http.StatusOK, r.Code)
	})

	t.Run("null empty", func(t *testing.T) {
		router := New()
		router.POST("/", func(c *Context) {
			s := new(nullInStruct)
			err := c.ShouldBindWith(s, Query)
			if err != nil {
				c.JSON(http.StatusInternalServerError, nil)
				return
			}
			assert.Equal(t, true, s.String.Valid)
			assert.Equal(t, false, s.Time.Valid)
			assert.Equal(t, false, s.Bool.Valid)
			assert.Equal(t, false, s.Float.Valid)
			assert.Equal(t, false, s.Int.Valid)
			assert.Equal(t, false, s.Int64.Valid)

			c.JSON(http.StatusOK, nil)
		})

		r, err := test.GinJSONRequest(router, "POST", "/?string=&time=&bool=&float=&int=&int64=",
			nil, nil, nil)
		assert.Nil(t, err)
		assert.Equal(t, http.StatusOK, r.Code)
	})

	t.Run("null nil", func(t *testing.T) {
		router := New()
		router.POST("/", func(c *Context) {
			s := new(nullInStruct)
			err := c.ShouldBindWith(s, Query)
			if err != nil {
				c.JSON(http.StatusInternalServerError, nil)
				return
			}
			assert.Equal(t, false, s.String.Valid)
			assert.Equal(t, false, s.Time.Valid)
			assert.Equal(t, false, s.Bool.Valid)
			assert.Equal(t, false, s.Float.Valid)
			assert.Equal(t, false, s.Int.Valid)
			assert.Equal(t, false, s.Int64.Valid)

			c.JSON(http.StatusOK, nil)
		})

		r, err := test.GinJSONRequest(router, "POST", "/", nil, nil, nil)
		assert.Nil(t, err)
		assert.Equal(t, http.StatusOK, r.Code)
	})

	t.Run("null time_format", func(t *testing.T) {
		router := New()
		router.POST("/", func(c *Context) {
			s := new(nullInStruct)
			err := c.ShouldBindWith(s, Query)
			if err != nil {
				c.JSON(http.StatusInternalServerError, nil)
				return
			}
			assert.Equal(t, true, s.FormatTime.ValueOrZero().Equal(time.Date(2019, 11, 29, 15, 42, 0, 0, time.Local)))
			assert.Equal(t, true, s.UnixTime.ValueOrZero().Equal(time.Date(2019, 12, 2, 16, 0, 0, 0, time.UTC)))

			c.JSON(http.StatusOK, nil)
		})

		r, err := test.GinJSONRequest(router, "POST", "/?format_time=2019-11-2915:42:00&unix_time=1575302400", nil, nil, nil)
		assert.Nil(t, err)
		assert.Equal(t, http.StatusOK, r.Code)
	})

	t.Run("null anonymous", func(t *testing.T) {
		router := New()
		router.GET("/", func(c *Context) {
			s := new(anonymousStruct)
			err := c.ShouldBindWith(s, Query)
			if err != nil {
				c.JSON(http.StatusInternalServerError, nil)
				return
			}
			assert.Equal(t, "123", s.Test.ValueOrZero())
			assert.Equal(t, "test", s.String.ValueOrZero())
			assert.Equal(t, true, s.Time.ValueOrZero().Equal(time.Date(2019, 11, 28, 7, 16, 12, 0, time.UTC)))
			assert.Equal(t, true, s.Bool.ValueOrZero())
			assert.Equal(t, 1.23, s.Float.ValueOrZero())
			assert.Equal(t, 123, s.Int.ValueOrZero())
			assert.Equal(t, int64(234), s.Int64.ValueOrZero())

			c.JSON(http.StatusOK, nil)
		})

		r, err := test.GinJSONRequest(router, "GET",
			"/?test=123&string=test&time=2019-11-28T07:16:12.000Z&bool=true&float=1.23&int=123&int64=234",
			nil, nil, nil)
		assert.Nil(t, err)
		assert.Equal(t, http.StatusOK, r.Code)
	})

	t.Run("unsupported type", func(t *testing.T) {
		type unsupportedInStruct struct {
			Func func() `form:"func" json:"func,omitempty"`
		}

		router := New()
		router.GET("/", func(c *Context) {
			s := &unsupportedInStruct{}
			err := c.ShouldBindWith(s, Query)
			if err != nil {
				assert.Equal(t, errUnknownType, err)
				c.JSON(http.StatusInternalServerError, nil)
				return
			}
			assert.Nil(t, s.Func)

			c.JSON(http.StatusOK, nil)
		})

		r, err := test.GinJSONRequest(router, "GET", "/?func=1", nil, nil, nil)
		assert.Nil(t, err)
		assert.Equal(t, http.StatusInternalServerError, r.Code)
	})

	t.Run("unsupported slice type", func(t *testing.T) {
		type unsupportedInStruct struct {
			Fs []func() `form:"fs" json:"fs,omitempty"`
		}

		router := New()
		router.GET("/", func(c *Context) {
			s := &unsupportedInStruct{}
			err := c.ShouldBindWith(s, Query)
			if err != nil {
				assert.Equal(t, errUnknownType, err)
				c.JSON(http.StatusInternalServerError, nil)
				return
			}
			assert.Nil(t, s.Fs)

			c.JSON(http.StatusOK, nil)
		})

		r, err := test.GinJSONRequest(router, "GET", "/?fs=1", nil, nil, nil)
		assert.Nil(t, err)
		assert.Equal(t, http.StatusInternalServerError, r.Code)
	})

	t.Run("nil validator", func(t *testing.T) {
		type validateInStruct struct {
			String string `form:"string" json:"string,omitempty" binding:"required"`
		}

		router := New()
		router.GET("/", func(c *Context) {
			s := &validateInStruct{}
			err := c.ShouldBindWith(s, Query)
			if err != nil {
				c.JSON(http.StatusInternalServerError, nil)
				return
			}
			assert.Empty(t, s.String)

			c.JSON(http.StatusOK, nil)
		})
		binding.Validator = nil

		r, err := test.GinJSONRequest(router, "GET", "/", nil, nil, nil)
		assert.Nil(t, err)
		assert.Equal(t, http.StatusOK, r.Code)
	})

	t.Run("map", func(t *testing.T) {
		router := New()
		router.GET("/", func(c *Context) {
			m := make(map[string]string)
			err := c.ShouldBindWith(&m, Query)
			if err != nil {
				c.JSON(http.StatusInternalServerError, nil)
				return
			}
			assert.Equal(t, "test", m["string"])
			assert.Equal(t, "2019-11-28T07:16:12.000Z", m["time_ptr"])
			assert.Equal(t, "true", m["bool"])
			assert.Equal(t, "1.23", m["float64"])
			assert.Equal(t, "123", m["int"])
			assert.Equal(t, "234", m["int64"])
			assert.Equal(t, "test", m["none_string"])
			assert.Equal(t, "123", m["int_ptr"])
			assert.Equal(t, "1.23", m["float32"])
			assert.Equal(t, "2", m["int16"])
			assert.Equal(t, "3", m["int32"])
			assert.Equal(t, "1s", m["int64_duration"])
			assert.Equal(t, "1", m["int8"])
			assert.Equal(t, "{\"a\":\"123\"}", m["map"])
			assert.Equal(t, "1", m["uint"])
			assert.Equal(t, "3", m["uint16"])
			assert.Equal(t, "4", m["uint32"])
			assert.Equal(t, "5", m["uint64"])
			assert.Equal(t, "2", m["uint8"])

			c.JSON(http.StatusOK, nil)
		})

		r, err := test.GinJSONRequest(router, "GET",
			"/?string=test&time_ptr=2019-11-28T07:16:12.000Z&bool=true&"+
				"float64=1.23&int=123&int64=234&none_string=test&int_ptr=123&"+
				"int8=1&int16=2&int32=3&uint=1&uint8=2&uint16=3&uint32=4&uint64=5&float32=1.23&"+
				"map={\"a\":\"123\"}&int64_duration=1s",
			nil, nil, nil)
		assert.Nil(t, err)
		assert.Equal(t, http.StatusOK, r.Code)
	})

	t.Run("invalid map type", func(t *testing.T) {
		router := New()
		router.GET("/", func(c *Context) {
			m := make(map[string]int)
			err := c.ShouldBindWith(m, Query)
			if err != nil {
				c.JSON(http.StatusInternalServerError, nil)
				return
			}

			c.JSON(http.StatusOK, nil)
		})

		r, err := test.GinJSONRequest(router, "GET",
			"/?string=test&time_ptr=2019-11-28T07:16:12.000Z&bool=true&"+
				"float64=1.23&int=123&int64=234&none_string=test&int_ptr=123&"+
				"int8=1&int16=2&int32=3&uint=1&uint8=2&uint16=3&uint32=4&uint64=5&float32=1.23&"+
				"map={\"a\":\"123\"}&int64_duration=1s",
			nil, nil, nil)
		assert.Nil(t, err)
		assert.Equal(t, http.StatusInternalServerError, r.Code)
	})

	t.Run("invalid map slice type", func(t *testing.T) {
		router := New()
		router.GET("/", func(c *Context) {
			m := make(map[string][]int)
			err := c.ShouldBindWith(m, Query)
			if err != nil {
				c.JSON(http.StatusInternalServerError, nil)
				return
			}

			c.JSON(http.StatusOK, nil)
		})

		r, err := test.GinJSONRequest(router, "GET",
			"/?string=test&time_ptr=2019-11-28T07:16:12.000Z&bool=true&"+
				"float64=1.23&int=123&int64=234&none_string=test&int_ptr=123&"+
				"int8=1&int16=2&int32=3&uint=1&uint8=2&uint16=3&uint32=4&uint64=5&float32=1.23&"+
				"map={\"a\":\"123\"}&int64_duration=1s",
			nil, nil, nil)
		assert.Nil(t, err)
		assert.Equal(t, http.StatusInternalServerError, r.Code)
	})

	t.Run("map slice", func(t *testing.T) {
		router := New()
		router.GET("/", func(c *Context) {
			m := make(map[string][]string)
			err := c.ShouldBindWith(m, Query)
			if err != nil {
				c.JSON(http.StatusInternalServerError, nil)
				return
			}
			assert.Equal(t, "test", m["string"][0])
			assert.Equal(t, "2019-11-28T07:16:12.000Z", m["time_ptr"][0])
			assert.Equal(t, "true", m["bool"][0])
			assert.Equal(t, "1.23", m["float64"][0])
			assert.Equal(t, "123", m["int"][0])
			assert.Equal(t, "234", m["int64"][0])
			assert.Equal(t, "test", m["none_string"][0])
			assert.Equal(t, "123", m["int_ptr"][0])
			assert.Equal(t, "1.23", m["float32"][0])
			assert.Equal(t, "2", m["int16"][0])
			assert.Equal(t, "3", m["int32"][0])
			assert.Equal(t, "1s", m["int64_duration"][0])
			assert.Equal(t, "1", m["int8"][0])
			assert.Equal(t, "{\"a\":\"123\"}", m["map"][0])
			assert.Equal(t, "1", m["uint"][0])
			assert.Equal(t, "3", m["uint16"][0])
			assert.Equal(t, "4", m["uint32"][0])
			assert.Equal(t, "5", m["uint64"][0])
			assert.Equal(t, "2", m["uint8"][0])

			c.JSON(http.StatusOK, nil)
		})

		r, err := test.GinJSONRequest(router, "GET",
			"/?string=test&time_ptr=2019-11-28T07:16:12.000Z&bool=true&"+
				"float64=1.23&int=123&int64=234&none_string=test&int_ptr=123&"+
				"int8=1&int16=2&int32=3&uint=1&uint8=2&uint16=3&uint32=4&uint64=5&float32=1.23&"+
				"map={\"a\":\"123\"}&int64_duration=1s",
			nil, nil, nil)
		assert.Nil(t, err)
		assert.Equal(t, http.StatusOK, r.Code)
	})
}

func TestFormPostBinding_Bind(t *testing.T) {
	t.Run("null normal", func(t *testing.T) {
		router := New()
		router.POST("/", func(c *Context) {
			s := new(nullInStruct)
			err := c.ShouldBindWith(s, FormPost)
			if err != nil {
				c.JSON(http.StatusInternalServerError, nil)
				return
			}
			assert.Equal(t, "test", s.String.ValueOrZero())
			assert.Equal(t, true, s.Time.ValueOrZero().Equal(time.Date(2019, 11, 28, 7, 16, 12, 0, time.UTC)))
			assert.Equal(t, true, s.Bool.ValueOrZero())
			assert.Equal(t, 1.23, s.Float.ValueOrZero())
			assert.Equal(t, 123, s.Int.ValueOrZero())
			assert.Equal(t, int64(234), s.Int64.ValueOrZero())

			c.JSON(http.StatusOK, nil)
		})

		forms := make(url.Values)
		forms.Add("string", "test")
		forms.Add("time", "2019-11-28T07:16:12.000Z")
		forms.Add("bool", "true")
		forms.Add("float", "1.23")
		forms.Add("int", "123")
		forms.Add("int64", "234")
		r, err := test.GinJSONRequest(router, "POST", "/", nil, nil, forms)
		assert.Nil(t, err)
		assert.Equal(t, http.StatusOK, r.Code)
	})

	t.Run("null empty", func(t *testing.T) {
		router := New()
		router.POST("/", func(c *Context) {
			s := new(nullInStruct)
			err := c.ShouldBindWith(s, FormPost)
			if err != nil {
				c.JSON(http.StatusInternalServerError, nil)
				return
			}
			assert.Equal(t, true, s.String.Valid)
			assert.Equal(t, false, s.Time.Valid)
			assert.Equal(t, false, s.Bool.Valid)
			assert.Equal(t, false, s.Float.Valid)
			assert.Equal(t, false, s.Int.Valid)
			assert.Equal(t, false, s.Int64.Valid)

			c.JSON(http.StatusOK, nil)
		})

		forms := make(url.Values)
		forms.Add("string", "")
		forms.Add("time", "")
		forms.Add("bool", "")
		forms.Add("float", "")
		forms.Add("int", "")
		forms.Add("int64", "")
		r, err := test.GinJSONRequest(router, "POST", "/", nil, nil, forms)
		assert.Nil(t, err)
		assert.Equal(t, http.StatusOK, r.Code)
	})

	t.Run("null nil", func(t *testing.T) {
		router := New()
		router.POST("/", func(c *Context) {
			s := new(nullInStruct)
			err := c.ShouldBindWith(s, FormPost)
			if err != nil {
				c.JSON(http.StatusInternalServerError, nil)
				return
			}
			assert.Equal(t, false, s.String.Valid)
			assert.Equal(t, false, s.Time.Valid)
			assert.Equal(t, false, s.Bool.Valid)
			assert.Equal(t, false, s.Float.Valid)
			assert.Equal(t, false, s.Int.Valid)
			assert.Equal(t, false, s.Int64.Valid)

			c.JSON(http.StatusOK, nil)
		})

		forms := make(url.Values)
		r, err := test.GinJSONRequest(router, "POST", "/", nil, nil, forms)
		assert.Nil(t, err)
		assert.Equal(t, http.StatusOK, r.Code)
	})

	t.Run("unsupported type", func(t *testing.T) {
		type unsupportedInStruct struct {
			Func func() `form:"func" json:"func,omitempty"`
		}

		router := New()
		router.POST("/", func(c *Context) {
			s := &unsupportedInStruct{}
			err := c.ShouldBindWith(s, FormPost)
			if err != nil {
				assert.Equal(t, errUnknownType, err)
				c.JSON(http.StatusInternalServerError, nil)
				return
			}
			assert.Nil(t, s.Func)

			c.JSON(http.StatusOK, nil)
		})

		forms := make(url.Values)
		forms.Add("func", "1")
		r, err := test.GinJSONRequest(router, "POST", "/", nil, nil, forms)
		assert.Nil(t, err)
		assert.Equal(t, http.StatusInternalServerError, r.Code)
	})

	t.Run("invalid query param", func(t *testing.T) {
		router := New()
		router.POST("/", func(c *Context) {
			s := new(nullInStruct)
			err := c.ShouldBindWith(s, FormPost)
			if err != nil {
				c.JSON(http.StatusInternalServerError, nil)
				return
			}

			c.JSON(http.StatusOK, nil)
		})

		r, err := test.GinJSONRequest(router, "POST", "/?%gh&%ij", nil, nil, nil)
		assert.Nil(t, err)
		assert.Equal(t, http.StatusInternalServerError, r.Code)
	})
}

func TestHeaderBinding_Bind(t *testing.T) {
	t.Run("null normal", func(t *testing.T) {
		router := New()
		router.POST("/", func(c *Context) {
			s := new(nullInStruct)
			err := c.ShouldBindWith(s, Header)
			if err != nil {
				c.JSON(http.StatusInternalServerError, nil)
				return
			}
			assert.Equal(t, "test", s.String.ValueOrZero())
			assert.Equal(t, true, s.Time.ValueOrZero().Equal(time.Date(2019, 11, 28, 7, 16, 12, 0, time.UTC)))
			assert.Equal(t, true, s.Bool.ValueOrZero())
			assert.Equal(t, 1.23, s.Float.ValueOrZero())
			assert.Equal(t, 123, s.Int.ValueOrZero())
			assert.Equal(t, int64(234), s.Int64.ValueOrZero())

			c.JSON(http.StatusOK, nil)
		})

		headers := http.Header{}
		headers.Add("string", "test")
		headers.Add("time", "2019-11-28T07:16:12.000Z")
		headers.Add("bool", "true")
		headers.Add("float", "1.23")
		headers.Add("int", "123")
		headers.Add("int64", "234")
		r, err := test.GinJSONRequest(router, "POST", "/", headers, nil, nil)
		assert.Nil(t, err)
		assert.Equal(t, http.StatusOK, r.Code)
	})

	t.Run("null empty", func(t *testing.T) {
		router := New()
		router.POST("/", func(c *Context) {
			s := new(nullInStruct)
			err := c.ShouldBindWith(s, Header)
			if err != nil {
				c.JSON(http.StatusInternalServerError, nil)
				return
			}
			assert.Equal(t, true, s.String.Valid)
			assert.Equal(t, false, s.Time.Valid)
			assert.Equal(t, false, s.Bool.Valid)
			assert.Equal(t, false, s.Float.Valid)
			assert.Equal(t, false, s.Int.Valid)
			assert.Equal(t, false, s.Int64.Valid)

			c.JSON(http.StatusOK, nil)
		})

		headers := http.Header{}
		headers.Add("string", "")
		headers.Add("time", "")
		headers.Add("bool", "")
		headers.Add("float", "")
		headers.Add("int", "")
		headers.Add("int64", "")
		r, err := test.GinJSONRequest(router, "POST", "/", headers, nil, nil)
		assert.Nil(t, err)
		assert.Equal(t, http.StatusOK, r.Code)
	})

	t.Run("null nil", func(t *testing.T) {
		router := New()
		router.POST("/", func(c *Context) {
			s := new(nullInStruct)
			err := c.ShouldBindWith(s, Header)
			if err != nil {
				c.JSON(http.StatusInternalServerError, nil)
				return
			}
			assert.Equal(t, false, s.String.Valid)
			assert.Equal(t, false, s.Time.Valid)
			assert.Equal(t, false, s.Bool.Valid)
			assert.Equal(t, false, s.Float.Valid)
			assert.Equal(t, false, s.Int.Valid)
			assert.Equal(t, false, s.Int64.Valid)

			c.JSON(http.StatusOK, nil)
		})

		headers := http.Header{}
		r, err := test.GinJSONRequest(router, "POST", "/", headers, nil, nil)
		assert.Nil(t, err)
		assert.Equal(t, http.StatusOK, r.Code)
	})

	t.Run("unsupported type", func(t *testing.T) {
		type unsupportedInStruct struct {
			Func func() `form:"func" json:"func,omitempty"`
		}

		router := New()
		router.POST("/", func(c *Context) {
			s := &unsupportedInStruct{}
			err := c.ShouldBindWith(s, Header)
			if err != nil {
				assert.Equal(t, errUnknownType, err)
				c.JSON(http.StatusInternalServerError, nil)
				return
			}
			assert.Nil(t, s.Func)

			c.JSON(http.StatusOK, nil)
		})

		headers := http.Header{}
		headers.Add("func", "1")
		r, err := test.GinJSONRequest(router, "POST", "/", headers, nil, nil)
		assert.Nil(t, err)
		assert.Equal(t, http.StatusInternalServerError, r.Code)
	})
}

func TestFormBinding_Bind(t *testing.T) {
	t.Run("query normal", func(t *testing.T) {
		router := New()
		router.GET("/", func(c *Context) {
			s := new(nullInStruct)
			err := c.ShouldBindWith(s, Form)
			if err != nil {
				c.JSON(http.StatusInternalServerError, nil)
				return
			}
			assert.Equal(t, "test", s.String.ValueOrZero())
			assert.Equal(t, true, s.Time.ValueOrZero().Equal(time.Date(2019, 11, 28, 7, 16, 12, 0, time.UTC)))
			assert.Equal(t, true, s.Bool.ValueOrZero())
			assert.Equal(t, 1.23, s.Float.ValueOrZero())
			assert.Equal(t, 123, s.Int.ValueOrZero())
			assert.Equal(t, int64(234), s.Int64.ValueOrZero())
			assert.Equal(t, false, s.NoneString.Valid)

			c.JSON(http.StatusOK, nil)
		})

		r, err := test.GinJSONRequest(router, "GET",
			"/?string=test&time=2019-11-28T07:16:12.000Z&bool=true&float=1.23&int=123&int64=234&none_string=test",
			nil, nil, nil)
		assert.Nil(t, err)
		assert.Equal(t, http.StatusOK, r.Code)
	})

	t.Run("form normal", func(t *testing.T) {
		router := New()
		router.GET("/", func(c *Context) {
			s := new(nullInStruct)
			err := c.ShouldBindWith(s, Form)
			if err != nil {
				c.JSON(http.StatusInternalServerError, nil)
				return
			}
			assert.Equal(t, "test", s.String.ValueOrZero())
			assert.Equal(t, true, s.Time.ValueOrZero().Equal(time.Date(2019, 11, 28, 7, 16, 12, 0, time.UTC)))
			assert.Equal(t, true, s.Bool.ValueOrZero())
			assert.Equal(t, 1.23, s.Float.ValueOrZero())
			assert.Equal(t, 123, s.Int.ValueOrZero())
			assert.Equal(t, int64(234), s.Int64.ValueOrZero())
			assert.Equal(t, false, s.NoneString.Valid)

			c.JSON(http.StatusOK, nil)
		})

		fb := url.Values{}
		fb.Add("string", "test")
		fb.Add("time", "2019-11-28T07:16:12.000Z")
		fb.Add("bool", "true")
		fb.Add("float", "1.23")
		fb.Add("int", "123")
		fb.Add("int64", "234")
		fb.Add("none_string", "test")
		r, err := test.GinJSONRequest(router, "GET", "/",
			nil, nil, fb)
		assert.Nil(t, err)
		assert.Equal(t, http.StatusOK, r.Code)
	})

	t.Run("invalid len", func(t *testing.T) {
		type invalidInStruct struct {
			Array [2]string `form:"array" json:"array,omitempty"`
		}

		router := New()
		router.POST("/", func(c *Context) {
			s := &invalidInStruct{
				Array: [2]string{"", ""},
			}
			err := c.ShouldBindWith(s, Form)
			if err != nil {
				c.JSON(http.StatusInternalServerError, nil)
				return
			}
			assert.Nil(t, s.Array)

			c.JSON(http.StatusOK, nil)
		})

		forms := make(url.Values)
		forms.Add("array", "1")
		r, err := test.GinJSONRequest(router, "POST", "/", nil, nil, forms)
		assert.Nil(t, err)
		assert.Equal(t, http.StatusInternalServerError, r.Code)
	})

	t.Run("default", func(t *testing.T) {
		router := New()
		router.POST("/", func(c *Context) {
			type defaultInStruct struct {
				String string    `form:"string,default=string" json:"string,omitempty"`
				Array  [1]string `form:"array,default=array" json:"array,omitempty"`
				Slice  []string  `form:"slice,default=slice" json:"slice,omitempty"`
			}

			s := &defaultInStruct{}
			err := c.ShouldBindWith(s, Form)
			if err != nil {
				c.JSON(http.StatusInternalServerError, nil)
				return
			}
			assert.Equal(t, "string", s.String)
			assert.Equal(t, "array", s.Array[0])
			assert.Equal(t, "slice", s.Slice[0])

			c.JSON(http.StatusOK, nil)
		})

		forms := make(url.Values)
		r, err := test.GinJSONRequest(router, "POST", "/", nil, nil, forms)
		assert.Nil(t, err)
		assert.Equal(t, http.StatusOK, r.Code)
	})

	t.Run("null default json", func(t *testing.T) {
		router := New()
		router.POST("/", func(c *Context) {
			s := new(nullInJSONDefaultStruct)
			err := c.ShouldBindWith(s, BindingDefault(c.Request.Method, c.ContentType()))
			if err != nil {
				c.JSON(http.StatusInternalServerError, nil)
				return
			}
			assert.Equal(t, "string", s.String.ValueOrZero())
			assert.Equal(t, true, s.Time.ValueOrZero().Equal(time.Date(2019, 11, 28, 7, 16, 12, 0, time.UTC)))
			assert.Equal(t, true, s.Bool.ValueOrZero())
			assert.Equal(t, 1.23, s.Float.ValueOrZero())
			assert.Equal(t, 123, s.Int.ValueOrZero())
			assert.Equal(t, int64(456), s.Int64.ValueOrZero())
			assert.Equal(t, true, s.FormatTime.ValueOrZero().Equal(time.Date(2019, 11, 29, 15, 42, 0, 0, time.Local)))
			assert.Equal(t, true, s.UnixTime.ValueOrZero().Equal(time.Date(2019, 12, 2, 16, 0, 0, 0, time.UTC)))
			assert.Equal(t, "", s.NoneString.String)

			c.JSON(http.StatusOK, nil)
		})
		hd := http.Header{}
		hd.Set("Content-Type", "application/json")
		r, err := test.GinJSONRequest(router, "POST", "/", hd, new(nullInJSONDefaultStruct), nil)
		assert.Nil(t, err)
		assert.Equal(t, http.StatusOK, r.Code)
	})

	t.Run("default json", func(t *testing.T) {
		router := New()
		router.POST("/", func(c *Context) {
			s := new(jsonDefaultValueStruct)
			err := c.ShouldBindWith(s, BindingDefault(c.Request.Method, c.ContentType()))
			if err != nil {
				c.JSON(http.StatusInternalServerError, nil)
				return
			}
			l, err := time.LoadLocation("Asia/Shanghai")
			assert.Nil(t, err)
			assert.Equal(t, "string", s.String)
			assert.Equal(t, true, s.TimePtr.Equal(time.Date(2019, 11, 28, 7, 16, 12, 0, time.UTC)))
			assert.Equal(t, true, s.Bool)
			assert.Equal(t, 1.23, s.Float64)
			assert.Equal(t, 123, s.Int)
			assert.Equal(t, int64(456), s.Int64)
			assert.Equal(t, true, s.TimeFormat.Equal(time.Date(2019, 11, 29, 15, 42, 0, 0, time.Local)))
			assert.Equal(t, true, s.TimeUnix.Equal(time.Date(2019, 12, 2, 16, 0, 0, 0, time.UTC)))
			assert.Equal(t, true, s.TimeUnixNano.Equal(time.Date(2021, 3, 7, 16, 0, 0, 0, time.UTC)))
			assert.Equal(t, true, s.TimeUTC.Equal(time.Date(2019, 11, 29, 15, 42, 0, 0, time.UTC)))
			assert.Equal(t, true, s.TimeLocation.Equal(time.Date(2019, 11, 29, 15, 42, 0, 0, l)))
			assert.Equal(t, "", s.NoneString)
			assert.Equal(t, 123, *s.IntPtr)
			assert.Equal(t, int8(1), s.Int8)
			assert.Equal(t, int16(2), s.Int16)
			assert.Equal(t, int32(3), s.Int32)
			assert.Equal(t, uint(1), s.Uint)
			assert.Equal(t, uint8(2), s.Uint8)
			assert.Equal(t, uint16(3), s.Uint16)
			assert.Equal(t, uint32(4), s.Uint32)
			assert.Equal(t, uint64(5), s.Uint64)
			assert.Equal(t, float32(1.23), s.Float32)
			assert.Equal(t, "123", s.Map["a"])
			assert.Equal(t, "array", s.Array[0])
			assert.Equal(t, "slice", s.Slice[0])
			assert.Equal(t, time.Second, s.Int64Duration)
			assert.Equal(t, "string", s.jsonDefaultValueAnonymousStruct.String)
			assert.Equal(t, true, s.jsonDefaultValueAnonymousStruct.TimePtr.Equal(time.Date(2019, 11, 28, 7, 16, 12, 0, time.UTC)))
			assert.Equal(t, true, s.jsonDefaultValueAnonymousStruct.Bool)
			assert.Equal(t, 1.23, s.jsonDefaultValueAnonymousStruct.Float64)
			assert.Equal(t, 123, s.jsonDefaultValueAnonymousStruct.Int)
			assert.Equal(t, int64(456), s.jsonDefaultValueAnonymousStruct.Int64)
			assert.Equal(t, true, s.jsonDefaultValueAnonymousStruct.TimeFormat.Equal(time.Date(2019, 11, 29, 15, 42, 0, 0, time.Local)))
			assert.Equal(t, true, s.jsonDefaultValueAnonymousStruct.TimeUnix.Equal(time.Date(2019, 12, 2, 16, 0, 0, 0, time.UTC)))
			assert.Equal(t, true, s.jsonDefaultValueAnonymousStruct.TimeUnixNano.Equal(time.Date(2021, 3, 7, 16, 0, 0, 0, time.UTC)))
			assert.Equal(t, true, s.jsonDefaultValueAnonymousStruct.TimeUTC.Equal(time.Date(2019, 11, 29, 15, 42, 0, 0, time.UTC)))
			assert.Equal(t, true, s.jsonDefaultValueAnonymousStruct.TimeLocation.Equal(time.Date(2019, 11, 29, 15, 42, 0, 0, l)))
			assert.Equal(t, "", s.jsonDefaultValueAnonymousStruct.NoneString)
			assert.Equal(t, 123, *s.jsonDefaultValueAnonymousStruct.IntPtr)
			assert.Equal(t, int8(1), s.jsonDefaultValueAnonymousStruct.Int8)
			assert.Equal(t, int16(2), s.jsonDefaultValueAnonymousStruct.Int16)
			assert.Equal(t, int32(3), s.jsonDefaultValueAnonymousStruct.Int32)
			assert.Equal(t, uint(1), s.jsonDefaultValueAnonymousStruct.Uint)
			assert.Equal(t, uint8(2), s.jsonDefaultValueAnonymousStruct.Uint8)
			assert.Equal(t, uint16(3), s.jsonDefaultValueAnonymousStruct.Uint16)
			assert.Equal(t, uint32(4), s.jsonDefaultValueAnonymousStruct.Uint32)
			assert.Equal(t, uint64(5), s.jsonDefaultValueAnonymousStruct.Uint64)
			assert.Equal(t, float32(1.23), s.jsonDefaultValueAnonymousStruct.Float32)
			assert.Equal(t, "123", s.jsonDefaultValueAnonymousStruct.Map["a"])
			assert.Equal(t, "array", s.jsonDefaultValueAnonymousStruct.Array[0])
			assert.Equal(t, "slice", s.jsonDefaultValueAnonymousStruct.Slice[0])
			assert.Equal(t, time.Second, s.jsonDefaultValueAnonymousStruct.Int64Duration)

			c.JSON(http.StatusOK, nil)
		})

		hd := http.Header{}
		hd.Set("Content-Type", "application/json")
		r, err := test.GinJSONRequest(router, "POST", "/", hd, new(jsonDefaultValueStruct), nil)
		assert.Nil(t, err)
		assert.Equal(t, http.StatusOK, r.Code)
	})

	t.Run("invalid query param", func(t *testing.T) {
		router := New()
		router.POST("/", func(c *Context) {
			s := new(nullInStruct)
			err := c.ShouldBindWith(s, Form)
			if err != nil {
				c.JSON(http.StatusInternalServerError, nil)
				return
			}

			c.JSON(http.StatusOK, nil)
		})

		r, err := test.GinJSONRequest(router, "POST", "/?%gh&%ij", nil, nil, nil)
		assert.Nil(t, err)
		assert.Equal(t, http.StatusInternalServerError, r.Code)
	})
}
