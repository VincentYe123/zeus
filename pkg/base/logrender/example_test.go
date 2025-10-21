package render

import (
	"bytes"
	"fmt"
	"time"

	"gitlab.qomolo.com/changqing.ye/zeus/pkg/base/ctime"
)

func ExampleNewPatternRender() {
	t, err := time.Parse(ctime.FormatLayoutDefaultSecond, "2019/01/02 11:36:28")
	if err != nil {
		return
	}
	args := make(map[string]interface{})
	args["time"] = t

	r := NewPatternRender(patternMap, "%J{TtR}")
	buf := &bytes.Buffer{}
	err = r.Render(buf, args)
	if err != nil {
		return
	}
	fmt.Printf("%s\n", buf.String())
	err = r.Close()
	if err != nil {
		return
	}

	r = NewPatternRender(patternMap, "[%T] PatternTitle:%t %J{R}")
	s := r.RenderString(args)
	fmt.Printf("%s\n", s)
	err = r.Close()
	if err != nil {
		return
	}

	// OutPut:
	//{"PatternTitle":"RENDER","render":{"PatternTitle":"RENDER","skip":"no","time":"2019/01/02 11:36:28.000"},"time":"2019/01/02 11:36:28.000"}
	//
	//[2019/01/02 11:36:28.000] PatternTitle:RENDER {"render":{"PatternTitle":"RENDER","skip":"no","time":"2019/01/02 11:36:28.000"}}
}
