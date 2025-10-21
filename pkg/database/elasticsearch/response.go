package elasticsearch

import (
	"encoding/json"
	"fmt"
	"io"
	"net/http"

	"gitlab.qomolo.com/changqing.ye/zeus/pkg/base/deepcopy"
	"gitlab.qomolo.com/changqing.ye/zeus/pkg/net/errcode"

	"github.com/pkg/errors"
)

type Response struct {
	StatusCode int
	Header     http.Header
	Body       io.ReadCloser
}

func (db *DB) parseSearchResultV7(res *Response, inputErr error) (items []interface{}, total int, err error) {
	r, err := db.ParseEsResult(res, inputErr)
	if err != nil {
		return nil, 0, err
	}

	hits, ok := r["hits"].(map[string]interface{})
	if !ok {
		return nil, 0, errors.Wrapf(errcode.ElasticsearchError, "hits 断言错误")
	}

	totalMap, ok := hits["total"].(map[string]interface{})
	if !ok {
		return nil, 0, errors.Wrapf(errcode.ElasticsearchError, "total 断言错误")
	}

	count, ok := totalMap["value"].(float64)
	if !ok {
		return nil, 0, errors.Wrapf(errcode.ElasticsearchError, "count 断言错误")
	}

	total = int(count)
	items, ok = hits["hits"].([]interface{})
	if !ok {
		return nil, 0, errors.Wrapf(errcode.ElasticsearchError, "items 断言错误")
	}

	return items, total, nil
}

func (db *DB) parseSearchResultV6(res *Response, inputErr error) (items []interface{}, total int, err error) {
	r, err := db.ParseEsResult(res, inputErr)
	if err != nil {
		return nil, 0, err
	}

	hits, ok := r["hits"].(map[string]interface{})
	if !ok {
		return nil, 0, errors.Wrapf(errcode.ElasticsearchError, "hits 断言错误")
	}

	val, ok := hits["total"].(float64)
	if !ok {
		return nil, 0, errors.Wrapf(errcode.ElasticsearchError, "total 断言错误")
	}

	total = int(val)
	items, ok = hits["hits"].([]interface{})
	if !ok {
		return nil, 0, errors.Wrapf(errcode.ElasticsearchError, "items 断言错误")
	}

	return items, total, nil
}

func (db *DB) ParseEsResult(reply interface{}, inputErr error) (e map[string]interface{}, err error) {
	if inputErr != nil {
		return nil, errors.Wrap(errcode.ElasticsearchError, err.Error())
	}

	res := new(Response)
	err = deepcopy.Copy(reply).To(res)
	if err != nil {
		return nil, errors.Wrap(errcode.ElasticsearchError, err.Error())
	}

	defer func(Body io.ReadCloser) {
		_ = Body.Close()
	}(res.Body)

	if err = json.NewDecoder(res.Body).Decode(&e); err != nil {
		return e, errors.Wrapf(errcode.ElasticsearchError, "%s", err)
	}

	// 状态码 > 299
	if res.StatusCode > 299 {
		intErrMap, ok := e["error"].(map[string]interface{})
		if ok {
			return e, errors.Wrapf(errcode.ElasticsearchError, "[%d] %s: %s", res.StatusCode, intErrMap["type"], intErrMap["root_cause"])
		}
	}

	return e, nil
}

func (db *DB) ParseSearchResult(reply interface{}, inputErr error) (items []interface{}, total int, err error) {
	res := new(Response)
	err = deepcopy.Copy(reply).To(res)
	if err != nil {
		err = errors.Wrap(errcode.ElasticsearchError, err.Error())
		return
	}

	switch db.conf.Version {
	case VersionV6:
		return db.parseSearchResultV6(res, inputErr)
	case VersionV7:
		return db.parseSearchResultV7(res, inputErr)
	default:
		err = errors.New("version invalid")
		return
	}
}

func (db *DB) ParseDocBulkResult(reply interface{}, inputErr error) (e map[string]interface{}, err error) {
	e, err = db.ParseEsResult(reply, inputErr)
	if err != nil {
		return e, err
	}

	hasError, _ := e["errors"].(bool)

	if hasError {
		errMsg := ""
		items, ok := e["items"].([]interface{})

		if !ok {
			return e, errors.Wrapf(errcode.ElasticsearchError, "%s", e)
		}

		for _, i := range items {
			item, ok := i.(map[string]interface{})

			if !ok {
				return e, errors.Wrapf(errcode.ElasticsearchError, "%s", e)
			}

			for op := range item {
				opRes, ok := item[op].(map[string]interface{})

				if !ok {
					return e, errors.Wrapf(errcode.ElasticsearchError, "%s", e)
				}

				if intErr, ok := opRes["error"]; ok {
					intErrMap, ok := intErr.(map[string]interface{})
					if ok {
						errMsg += fmt.Sprintf("op:%s [%s] %s: %s;", op, opRes["status"], intErrMap["type"], intErrMap["reason"])
					}
				}
			}
		}

		return e, errors.Wrapf(errcode.ElasticsearchError, "%s", errMsg)
	}

	return e, nil
}

func (db *DB) ParseDocIndexResult(reply interface{}, inputErr error) (e map[string]interface{}, err error) {
	return db.ParseEsResult(reply, inputErr)
}

func (db *DB) ParseGetDocResult(reply interface{}, inputErr error) (item map[string]interface{}, err error) {
	e, err := db.ParseEsResult(reply, inputErr)
	if err != nil {
		return nil, err
	}

	if found := e["found"].(bool); !found {
		return nil, nil
	}

	item, ok := e["_source"].(map[string]interface{})
	if !ok {
		return nil, errors.Wrapf(errcode.ElasticsearchError, "_source type invalid %s", e["_source"])
	}

	return item, nil
}
