package render

import (
	"bytes"
	"testing"
	"time"

	"gitlab.qomolo.com/changqing.ye/zeus/pkg/base/ctime"

	"github.com/pkg/errors"
	"github.com/stretchr/testify/assert"
)

var patternMap = map[string]PatternFunc{
	"T": longTime,
	"t": title,
	"R": sum,
	"S": skip,
}

func longTime(args PatternArgs) PatternResult {
	return NewPatternResult("time", args["time"].(time.Time).Format(ctime.FormatLayoutDefaultMillisecond))
}

func title(args PatternArgs) PatternResult {
	return NewPatternResult("PatternTitle", "RENDER")
}

func skip(args PatternArgs) PatternResult {
	if _, ok := args["skip"]; ok {
		return DefaultPatternResult()
	}
	return NewPatternResult("skip", "no")
}

func sum(args PatternArgs) PatternResult {
	return AggregatePatternFunc("render", []PatternFunc{
		longTime, title, skip,
	})(args)
}

type invalidMarshal string

func (m invalidMarshal) MarshalJSON() ([]byte, error) {
	return nil, errors.New("invalid struct")
}

func TestNewPatternRender(t *testing.T) {
	t.Run("json", func(t *testing.T) {
		tm, err := time.Parse(ctime.FormatLayoutDefaultSecond, "2019/01/02 11:36:28")
		assert.NoError(t, err)
		args := make(map[string]interface{})
		args["time"] = tm

		r := NewPatternRender(patternMap, "%J{TtR}")
		buf := new(bytes.Buffer)
		err = r.Render(buf, args)
		assert.NoError(t, err)
		assert.Equal(t,
			"{\"PatternTitle\":\"RENDER\",\"render\":{\"PatternTitle\":\"RENDER\",\"skip\":\"no\","+
				"\"time\":\"2019/01/02 11:36:28.000\"},\"time\":\"2019/01/02 11:36:28.000\"}\n",
			buf.String())

		err = r.Close()
		assert.NoError(t, err)
	})

	t.Run("mix", func(t *testing.T) {
		tm, err := time.Parse(ctime.FormatLayoutDefaultSecond, "2019/01/02 11:36:28")
		assert.NoError(t, err)
		args := make(map[string]interface{})
		args["time"] = tm

		r := NewPatternRender(patternMap, "[%T] PatternTitle:%t %J{R}")
		s := r.RenderString(args)
		assert.Equal(t,
			"[2019/01/02 11:36:28.000] PatternTitle:RENDER {\"render\":{\"PatternTitle\":\"RENDER\","+
				"\"skip\":\"no\",\"time\":\"2019/01/02 11:36:28.000\"}}\n",
			s)

		err = r.Close()
		assert.NoError(t, err)
	})

	t.Run("invalid map", func(t *testing.T) {
		assert.Panics(t, func() {
			_ = NewPatternRender(map[string]PatternFunc{
				"J": func(args PatternArgs) PatternResult {
					return NewPatternResult("PatternTitle", "RENDER")
				},
			}, "[%T] PatternTitle:%t %J{R}")
		})
	})

	t.Run("percent symbol", func(t *testing.T) {
		tm, err := time.Parse(ctime.FormatLayoutDefaultSecond, "2019/01/02 11:36:28")
		assert.NoError(t, err)
		args := make(map[string]interface{})
		args["time"] = tm

		r := NewPatternRender(patternMap, "%J{TtR} %")
		buf := new(bytes.Buffer)
		err = r.Render(buf, args)
		assert.NoError(t, err)
		assert.Equal(t,
			"{\"PatternTitle\":\"RENDER\",\"render\":{\"PatternTitle\":\"RENDER\",\"skip\":\"no\","+
				"\"time\":\"2019/01/02 11:36:28.000\"},\"time\":\"2019/01/02 11:36:28.000\"} %\n",
			buf.String())

		err = r.Close()
		assert.NoError(t, err)
	})

	t.Run("not exist", func(t *testing.T) {
		tm, err := time.Parse(ctime.FormatLayoutDefaultSecond, "2019/01/02 11:36:28")
		assert.NoError(t, err)
		args := make(map[string]interface{})
		args["time"] = tm

		r := NewPatternRender(patternMap, "%J{TtRd} %d")
		buf := new(bytes.Buffer)
		err = r.Render(buf, args)
		assert.NoError(t, err)
		assert.Equal(t,
			"{\"PatternTitle\":\"RENDER\",\"render\":{\"PatternTitle\":\"RENDER\",\"skip\":\"no\","+
				"\"time\":\"2019/01/02 11:36:28.000\"},\"time\":\"2019/01/02 11:36:28.000\"} %d\n",
			buf.String())

		err = r.Close()
		assert.NoError(t, err)
	})

	t.Run("invalid struct", func(t *testing.T) {
		args := make(map[string]interface{})
		args["PatternTitle"] = invalidMarshal("invalid")

		r := NewPatternRender(map[string]PatternFunc{
			"K": func(args PatternArgs) PatternResult {
				return NewPatternResult("PatternTitle", args["PatternTitle"])
			},
		}, "%J{K}")
		s := r.RenderString(args)
		assert.Equal(t, "map[PatternTitle:invalid]\n", s)

		err := r.Close()
		assert.NoError(t, err)
	})

	t.Run("skip", func(t *testing.T) {
		tm, err := time.Parse(ctime.FormatLayoutDefaultSecond, "2019/01/02 11:36:28")
		assert.NoError(t, err)
		args := make(map[string]interface{})
		args["time"] = tm
		args["skip"] = true

		r := NewPatternRender(patternMap, "%S%J{TR}")
		buf := new(bytes.Buffer)
		err = r.Render(buf, args)
		assert.NoError(t, err)
		assert.Equal(t,
			"{\"render\":{\"PatternTitle\":\"RENDER\",\"time\":\"2019/01/02 11:36:28.000\"},"+
				"\"time\":\"2019/01/02 11:36:28.000\"}\n",
			buf.String())

		err = r.Close()
		assert.NoError(t, err)
	})
}
