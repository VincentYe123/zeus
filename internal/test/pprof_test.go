package test

import (
	"net"
	"testing"
	"time"

	"github.com/stretchr/testify/assert"
)

func TestRunPProfInBackground(t *testing.T) {
	t.Run("normal", func(t *testing.T) {
		RunPProfInBackground("")
		time.Sleep(time.Second)
		_, err := net.DialTimeout("tcp", DefaultUnitPProfAddr, time.Second*3)
		assert.NoError(t, err)
	})
}
