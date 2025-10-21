package elasticsearch

import (
	"bytes"
	"context"
	"encoding/json"
	"fmt"

	"github.com/elastic/go-elasticsearch/v7/esapi"

	render "gitlab.qomolo.com/changqing.ye/zeus/pkg/base/logrender"
)

func ExampleNew() {
	cfg := &Config{
		DSN: &DSNConfig{
			Addresses: []string{
				"http://es-cn-zz11zbjf10006io74.elasticsearch.aliyuncs.com:9200",
			},
			Password: "password",
			UserName: "username",
		},
		Config: &render.Config{
			Stdout: true,
		},
		Version: "v7",
	}

	es := New(cfg)

	// example 1: search
	//  方式1
	query := map[string]interface{}{
		"query": map[string]interface{}{
			"term": map[string]interface{}{
				"issue_id": 1,
			},
		},
	}

	var buf bytes.Buffer

	if err := json.NewEncoder(&buf).Encode(query); err != nil {
		return
	}

	req := &esapi.SearchRequest{
		Index: []string{"index-1"},
		Body:  &buf,
	}

	items, total, err := es.ParseSearchResult(req.Do(context.Background(), es))
	if err != nil {
		return
	}

	fmt.Printf("%v\n", items)
	fmt.Printf("%d\n", total)
}
