package context

import (
	"context"
	"net/http"
	"testing"

	"github.com/stretchr/testify/assert"
)

func TestGetStringOrDefault(t *testing.T) {
	t.Run("normal", func(t *testing.T) {
		ctx := context.WithValue(context.Background(), KeyRequestMethod, http.MethodGet)

		value := GetStringOrDefault(ctx, KeyRequestMethod, "")

		assert.Equal(t, http.MethodGet, value)
	})

	t.Run("not exist", func(t *testing.T) {
		value := GetStringOrDefault(context.Background(), KeyRequestMethod, http.MethodGet)

		assert.Equal(t, http.MethodGet, value)
	})

	t.Run("different type", func(t *testing.T) {
		ctx := context.WithValue(context.Background(), string(KeyRequestMethod), http.MethodGet)

		dft := "default"
		value := GetStringOrDefault(ctx, KeyRequestMethod, dft)

		assert.Equal(t, dft, value)
	})

	t.Run("not string value", func(t *testing.T) {
		ctx := context.WithValue(context.Background(), KeyUUID, 1)

		dft := "default"
		value := GetStringOrDefault(ctx, KeyUUID, dft)

		assert.Equal(t, dft, value)
	})
}

func TestGetString(t *testing.T) {
	t.Run("normal", func(t *testing.T) {
		ctx := context.WithValue(context.Background(), KeyRequestMethod, http.MethodGet)

		value := GetString(ctx, KeyRequestMethod)

		assert.Equal(t, http.MethodGet, value)
	})

	t.Run("not exist", func(t *testing.T) {
		value := GetString(context.Background(), KeyRequestMethod)

		assert.Equal(t, "", value)
	})

	t.Run("different type", func(t *testing.T) {
		ctx := context.WithValue(context.Background(), string(KeyRequestMethod), http.MethodGet)

		value := GetString(ctx, KeyRequestMethod)

		assert.Equal(t, "", value)
	})

	t.Run("not string value", func(t *testing.T) {
		ctx := context.WithValue(context.Background(), KeyUUID, 1)

		value := GetString(ctx, KeyUUID)

		assert.Equal(t, "", value)
	})
}
