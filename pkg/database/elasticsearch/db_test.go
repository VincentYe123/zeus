package elasticsearch

import (
	"context"
	"encoding/json"
	"strings"
	"testing"

	"github.com/gofrs/uuid/v5"

	esapiV6 "github.com/elastic/go-elasticsearch/v6/esapi"
	esapiV7 "github.com/elastic/go-elasticsearch/v7/esapi"
	"github.com/stretchr/testify/assert"

	"gitlab.qomolo.com/changqing.ye/zeus/internal/test"
)

var doc = map[string]interface{}{
	"field1": "value1",
	"field2": "value2",
}

var testDoWithV7 = []test.SyncUnitCase{
	{
		Name: "index and get",
		Func: func(t *testing.T) {
			id := uuid.Must(uuid.NewV4()).String()

			info, err := json.Marshal(doc)
			assert.Nil(t, err)

			req := esapiV7.IndexRequest{
				Index:      testIndexName,
				Body:       strings.NewReader(string(info)),
				DocumentID: id,
				Refresh:    "true",
			}

			reply, err := req.Do(context.Background(), dbV7)
			assert.Nil(t, err)

			ret, err := dbV7.ParseEsResult(reply, err)
			assert.Nil(t, err)
			assert.Equal(t, "created", ret["result"].(string))

			getReq := esapiV7.GetRequest{
				Index:      testIndexName,
				DocumentID: id,
			}

			ret, err = dbV7.ParseGetDocResult(getReq.Do(context.Background(), dbV7))
			assert.Nil(t, err)

			assert.Equal(t, doc["field1"], ret["field1"])
			assert.Equal(t, doc["field2"], ret["field2"])
		},
	},
}

var testDoWithV6 = []test.SyncUnitCase{
	{
		Name: "index and get",
		Func: func(t *testing.T) {
			id := uuid.Must(uuid.NewV4()).String()

			info, err := json.Marshal(doc)
			assert.Nil(t, err)

			req := esapiV6.IndexRequest{
				Index:      testIndexName,
				Body:       strings.NewReader(string(info)),
				DocumentID: id,
				Refresh:    "true",
			}

			reply, err := req.Do(context.Background(), dbV6)
			assert.Nil(t, err)

			ret, err := dbV6.ParseEsResult(reply, err)
			assert.Nil(t, err)
			assert.Equal(t, "created", ret["result"].(string))

			getReq := esapiV6.GetRequest{
				Index:      testIndexName,
				DocumentID: id,
			}

			ret, err = dbV6.ParseGetDocResult(getReq.Do(context.Background(), dbV6))
			assert.Nil(t, err)

			assert.Equal(t, doc["field1"], ret["field1"])
			assert.Equal(t, doc["field2"], ret["field2"])
		},
	},
}
