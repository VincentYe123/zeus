package agollo

import (
	"bytes"
	"context"
	"encoding/json"
	"fmt"
	"net/http"
	"time"

	"github.com/pkg/errors"
)

func addConfig(namespace, key, value string) error {
	bodyMap := map[string]string{
		"key":                 key,
		"value":               value,
		"dataChangeCreatedBy": "apollo",
	}
	data, err := json.Marshal(bodyMap)
	if err != nil {
		return err
	}
	request, err := http.NewRequestWithContext(
		context.Background(),
		http.MethodPost,
		fmt.Sprintf("http://%s/openapi/v1/envs/DEV/apps/%s/clusters/%s/namespaces/%s/items",
			openAPIHost, globalConfig.AppID, globalConfig.Cluster, namespace),
		bytes.NewReader(data),
	)
	if err != nil {
		return err
	}
	request.Header.Add("Authorization", openAPIToken)
	request.Header.Add("Content-Type", "application/json")
	response, err := http.DefaultClient.Do(request)
	if err != nil {
		return err
	}
	if code := response.StatusCode; code != http.StatusOK {
		return errors.Errorf("status is %d not 200", code)
	}
	return nil
}

func releaseConfig(namespace string) error {
	bodyMap := map[string]string{
		"releaseTitle": fmt.Sprintf("z-boot ut %d", time.Now().Nanosecond()),
		"releasedBy":   "apollo",
	}
	data, err := json.Marshal(bodyMap)
	if err != nil {
		return err
	}
	request, err := http.NewRequestWithContext(
		context.Background(),
		http.MethodPost,
		fmt.Sprintf("http://%s/openapi/v1/envs/DEV/apps/%s/clusters/%s/namespaces/%s/releases",
			openAPIHost, globalConfig.AppID, globalConfig.Cluster, namespace),
		bytes.NewReader(data),
	)
	if err != nil {
		return err
	}
	request.Header.Add("Authorization", openAPIToken)
	request.Header.Add("Content-Type", "application/json")
	response, err := http.DefaultClient.Do(request)
	if err != nil {
		return err
	}
	if code := response.StatusCode; code != http.StatusOK {
		return errors.Errorf("status is %d not 200", code)
	}
	return nil
}

func deleteConfig(namespace, key string) error {
	request, err := http.NewRequestWithContext(
		context.Background(),
		http.MethodDelete,
		fmt.Sprintf("http://%s/openapi/v1/envs/DEV/apps/%s/clusters/%s/namespaces/%s/items/%s?operator=apollo",
			openAPIHost, globalConfig.AppID, globalConfig.Cluster, namespace, key),
		nil,
	)
	if err != nil {
		return err
	}
	request.Header.Add("Authorization", openAPIToken)
	response, err := http.DefaultClient.Do(request)
	if err != nil {
		return err
	}
	if code := response.StatusCode; code != http.StatusOK {
		return errors.Errorf("status is %d not 200", code)
	}
	return nil
}

func updateConfig(namespace, key, value string) error {
	bodyMap := map[string]string{
		"key":                      key,
		"value":                    value,
		"dataChangeLastModifiedBy": "apollo",
	}
	data, err := json.Marshal(bodyMap)
	if err != nil {
		return err
	}
	request, err := http.NewRequestWithContext(
		context.Background(),
		http.MethodPut,
		fmt.Sprintf("http://%s/openapi/v1/envs/DEV/apps/%s/clusters/%s/namespaces/%s/items/%s",
			openAPIHost, globalConfig.AppID, globalConfig.Cluster, namespace, key),
		bytes.NewReader(data),
	)
	if err != nil {
		return err
	}
	request.Header.Add("Authorization", openAPIToken)
	request.Header.Add("Content-Type", "application/json")
	response, err := http.DefaultClient.Do(request)
	if err != nil {
		return err
	}
	if code := response.StatusCode; code != http.StatusOK {
		return errors.Errorf("status is %d not 200", code)
	}
	return nil
}
