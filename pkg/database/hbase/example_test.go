package hbase

import (
	"context"
	"fmt"

	"github.com/tsuna/gohbase/hrpc"
)

func ExampleNew() {
	cfg := &Config{
		Endpoint: []string{
			"localhost:2181",
		},
	}

	db := NewHbase(cfg)

	values := map[string]map[string][]byte{"cf": {"test": []byte("test")}}
	putRequest, err := hrpc.NewPutStr(context.Background(), "table", "key", values)
	if err != nil {
		fmt.Println(err)
		return
	}

	rsp, err := db.Put(putRequest)
	if err != nil {
		fmt.Println(err)
	}

	fmt.Println(rsp)
}
