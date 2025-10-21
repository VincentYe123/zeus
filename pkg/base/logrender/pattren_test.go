package render

import (
	"bytes"
	"fmt"
	"testing"
	"time"

	"gitlab.qomolo.com/changqing.ye/zeus/pkg/base/ctime"

	"github.com/pkg/errors"
	"github.com/stretchr/testify/assert"
)

func TestPatternArgs_GetOrDefault(t *testing.T) {
	t.Run("normal", func(t *testing.T) {
		args := PatternArgs{
			"PatternTitle": "normal",
		}
		assert.Equal(t, "normal", args.GetOrDefault("PatternTitle", ""))
	})
	t.Run("default", func(t *testing.T) {
		args := PatternArgs{}
		assert.Equal(t, "default", args.GetOrDefault("PatternTitle", "default"))
	})
}

func TestNewPatternResultMap(t *testing.T) {
	t.Run("normal", func(t *testing.T) {
		m := NewPatternResultMap()
		m.Add(NewPatternResult("PatternTitle", "unit"))
		v, ok := m.Get("PatternTitle")
		assert.Equal(t, true, ok)
		assert.Equal(t, "unit", v)
	})
}

func TestNewPatternResult(t *testing.T) {
	t.Run("time", func(t *testing.T) {
		expect := time.Now()
		r := NewPatternResult("value", expect)
		assert.Equal(t, expect, r.TimeValue())

		r = NewPatternResult("value", 1)
		assert.Equal(t, time.Time{}, r.TimeValue())
	})

	t.Run("bool", func(t *testing.T) {
		r := NewPatternResult("value", true)
		assert.Equal(t, true, r.BoolValue())

		r = NewPatternResult("value", 1)
		assert.Equal(t, false, r.BoolValue())
	})

	t.Run("int", func(t *testing.T) {
		r := NewPatternResult("value", 1)
		assert.Equal(t, 1, r.IntValue())
		r = NewPatternResult("value", true)
		assert.Equal(t, 0, r.IntValue())

		r = NewPatternResult("value", int32(1))
		assert.Equal(t, int32(1), r.Int32Value())
		r = NewPatternResult("value", true)
		assert.Equal(t, int32(0), r.Int32Value())

		r = NewPatternResult("value", int64(1))
		assert.Equal(t, int64(1), r.Int64Value())
		r = NewPatternResult("value", true)
		assert.Equal(t, int64(0), r.Int64Value())
	})

	t.Run("string", func(t *testing.T) {
		r := NewPatternResult("value", "abc")
		assert.Equal(t, "abc", r.StringValue())

		r = NewPatternResult("value", true)
		assert.Equal(t, "", r.StringValue())
	})

	t.Run("float64", func(t *testing.T) {
		r := NewPatternResult("value", 1.1)
		assert.Equal(t, 1.1, r.Float64Value())

		r = NewPatternResult("value", true)
		assert.Equal(t, float64(0), r.Float64Value())
	})

	t.Run("PatternWebURL", func(t *testing.T) {
		r := PatternWebURL(PatternArgs{
			WebURLArgKey: "abc",
		})
		assert.Equal(t, "abc", r.StringValue())

		r = PatternWebURL(PatternArgs{})
		assert.Equal(t, "", r.StringValue())
	})

	t.Run("PatternWebMethod", func(t *testing.T) {
		r := PatternWebMethod(PatternArgs{
			WebMethodArgKey: "abc",
		})
		assert.Equal(t, "abc", r.StringValue())

		r = PatternWebMethod(PatternArgs{})
		assert.Equal(t, "", r.StringValue())
	})

	t.Run("PatternDuration", func(t *testing.T) {
		r := PatternDuration(PatternArgs{
			DurationArgKey: time.Microsecond * 1234,
		})
		assert.Equal(t, 1.23, r.Float64Value())

		r = PatternDuration(PatternArgs{})
		assert.Equal(t, float64(-1), r.Float64Value())
	})

	t.Run("PatternTime", func(t *testing.T) {
		cur := time.Now()
		time.Sleep(time.Second)

		r := PatternTime(PatternArgs{})
		tm, err := time.Parse(ctime.FormatLayoutDefaultMillisecond, r.StringValue())
		assert.NoError(t, err)
		assert.GreaterOrEqual(t, tm.UnixNano(), cur.UnixNano())
	})

	t.Run("PatternEndTime", func(t *testing.T) {
		tm := time.Now()
		r := PatternEndTime(PatternArgs{
			EndTimeArgKey: tm,
		})
		assert.Equal(t, tm.Format(ctime.FormatLayoutDefaultMillisecond), r.StringValue())

		r = PatternEndTime(PatternArgs{})
		assert.Equal(t, "", r.StringValue())
	})

	t.Run("PatternStartTime", func(t *testing.T) {
		tm := time.Now()
		r := PatternStartTime(PatternArgs{
			StartTimeArgKey: tm,
		})
		assert.Equal(t, tm.Format(ctime.FormatLayoutDefaultMillisecond), r.StringValue())

		r = PatternStartTime(PatternArgs{})
		assert.Equal(t, "", r.StringValue())
	})

	t.Run("PatternSource", func(t *testing.T) {
		r := PatternSource(PatternArgs{
			SourceArgKey: "abc",
		})
		assert.Equal(t, "abc", r.StringValue())

		r = PatternSource(PatternArgs{})
		assert.Equal(t, "", r.StringValue())
	})

	t.Run("PatternUUID", func(t *testing.T) {
		r := PatternUUID(PatternArgs{
			UUIDArgKey: "abc",
		})
		assert.Equal(t, "abc", r.StringValue())

		r = PatternUUID(PatternArgs{})
		assert.Equal(t, "unknown", r.StringValue())
	})

	t.Run("PatternError", func(t *testing.T) {
		e := errors.New("this is a error")
		r := PatternError(PatternArgs{
			ErrorArgKey: e,
		})
		assert.Equal(t, e.Error(), r.StringValue())

		r = PatternError(PatternArgs{})
		assert.Equal(t, true, r.IsSkip())
	})
}

func TestAggregatePatternFunc(t *testing.T) {
	t.Run("normal", func(t *testing.T) {
		res := AggregatePatternFunc("normal", []PatternFunc{
			PatternUUID, PatternSource, PatternDuration,
		})(PatternArgs{
			UUIDArgKey:     "abc",
			SourceArgKey:   "bcd",
			DurationArgKey: time.Microsecond * 1234,
		})
		m, ok := res.Value.(map[string]interface{})
		assert.Equal(t, true, ok)
		assert.Equal(t, 1.23, m["duration"])
		assert.Equal(t, "bcd", m["source"])
		assert.Equal(t, "abc", m["uuid"])
	})
}

func BenchmarkPattern_Render(b *testing.B) {
	b.Run("json", func(b *testing.B) {
		t, err := time.Parse(ctime.FormatLayoutDefaultSecond, "2019/01/02 11:36:28")
		if err != nil {
			return
		}
		args := make(map[string]interface{})
		args["time"] = t

		r := NewPatternRender(patternMap, "%J{Tt}")
		for i := 0; i < 200000; i++ {
			buf := &bytes.Buffer{}
			err = r.Render(buf, args)
			if err != nil {
				return
			}
			fmt.Printf("%s\n", buf.String())
		}
		err = r.Close()
		if err != nil {
			return
		}
	})

	b.Run("text", func(b *testing.B) {
		t, err := time.Parse(ctime.FormatLayoutDefaultSecond, "2019/01/02 11:36:28")
		if err != nil {
			return
		}
		args := make(map[string]interface{})
		args["time"] = t

		r := NewPatternRender(patternMap, "%T %t")
		for i := 0; i < 200000; i++ {
			buf := &bytes.Buffer{}
			err = r.Render(buf, args)
			if err != nil {
				return
			}
			fmt.Printf("%s\n", buf.String())
		}
		err = r.Close()
		if err != nil {
			return
		}
	})
}

func BenchmarkPattern_RenderString(b *testing.B) {
	b.Run("json", func(b *testing.B) {
		t, err := time.Parse(ctime.FormatLayoutDefaultSecond, "2019/01/02 11:36:28")
		if err != nil {
			return
		}
		args := make(map[string]interface{})
		args["time"] = t

		r := NewPatternRender(patternMap, "%J{Tt}")
		for i := 0; i < 200000; i++ {
			s := r.RenderString(args)
			fmt.Printf("%s\n", s)
		}
		err = r.Close()
		if err != nil {
			return
		}
	})

	b.Run("text", func(b *testing.B) {
		t, err := time.Parse(ctime.FormatLayoutDefaultSecond, "2019/01/02 11:36:28")
		if err != nil {
			return
		}
		args := make(map[string]interface{})
		args["time"] = t

		r := NewPatternRender(patternMap, "%T %t")
		for i := 0; i < 200000; i++ {
			s := r.RenderString(args)
			fmt.Printf("%s\n", s)
		}
		err = r.Close()
		if err != nil {
			return
		}
	})
}
