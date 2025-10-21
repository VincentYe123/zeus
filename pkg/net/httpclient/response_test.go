package httpclient

import (
	"net/http"
	"testing"

	"gitlab.qomolo.com/changqing.ye/zeus/internal/test"
	"gitlab.qomolo.com/changqing.ye/zeus/pkg/net/errcode"

	"github.com/pkg/errors"
	"github.com/stretchr/testify/assert"
)

func TestResponse_IsDegraded(t *testing.T) {
	t.Run("degraded", func(t *testing.T) {
		r := NewResponse(new(http.Response), errcode.BreakerDegradedError)
		assert.Equal(t, true, r.IsDegraded())
	})

	t.Run("normal", func(t *testing.T) {
		r := NewResponse(new(http.Response), nil)
		assert.Equal(t, false, r.IsDegraded())
	})
}

func TestResponse_Body(t *testing.T) {
	t.Run("error", func(t *testing.T) {
		r := NewResponse(new(http.Response), errors.New("this is a error"))
		b, err := r.Body()
		assert.Error(t, err)
		assert.Empty(t, b)
	})
}

func TestResponse_DecodeJSON(t *testing.T) {
	t.Run("nil", func(t *testing.T) {
		r := NewResponse(new(http.Response), nil)
		err := r.DecodeJSON(nil)
		assert.Error(t, err)
		assert.Equal(t, "value is nil", err.Error())
	})

	t.Run("not ptr", func(t *testing.T) {
		r := NewResponse(new(http.Response), nil)
		err := r.DecodeJSON(test.JSONResponse{})
		assert.Error(t, err)
		assert.Equal(t, "value is not ptr", err.Error())
	})
}
