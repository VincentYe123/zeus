package trafficshaping

import (
	"sync"
	"testing"
	"time"

	"github.com/stretchr/testify/assert"
)

func TestNewPipeline(t *testing.T) {
	t.Run("invalid rule", func(t *testing.T) {
		_, err := NewPipeline([]*Rule{{
			Type:            QPS,
			ControlBehavior: Reject,
			MaxWaitingTime:  time.Second,
		}})
		assert.Error(t, err)
		assert.Equal(t, "MaxWaitingTime should empty", err.Error())
	})

	t.Run("qps&reject", func(t *testing.T) {
		p, err := NewPipeline([]*Rule{{
			Type:            QPS,
			ControlBehavior: Reject,
			Limit:           10,
		}})
		assert.NoError(t, err)

		wg := new(sync.WaitGroup)
		for i := 0; i < 10; i++ {
			wg.Add(1)
			go func() {
				e := p.Do(func() {
					wg.Done()
				})
				assert.NoError(t, e)
			}()
		}
		wg.Wait()

		err = p.Do(func() {})
		assert.Error(t, err)
		assert.Equal(t, ErrReject, err)

		time.Sleep(time.Second)
		err = p.Do(func() {})
		assert.NoError(t, err)
	})

	t.Run("concurrency&reject", func(t *testing.T) {
		p, err := NewPipeline([]*Rule{{
			Type:            Concurrency,
			ControlBehavior: Reject,
			Limit:           10,
		}})
		assert.NoError(t, err)

		wg := new(sync.WaitGroup)
		for i := 0; i < 10; i++ {
			wg.Add(1)
			go func() {
				e := p.Do(func() {
					wg.Done()
					time.Sleep(time.Second * 5)
				})
				assert.NoError(t, e)
			}()
		}
		wg.Wait()

		err = p.Do(func() {})
		assert.Error(t, err)
		assert.Equal(t, ErrReject, err)

		time.Sleep(time.Second)
		err = p.Do(func() {})
		assert.Error(t, err)
		assert.Equal(t, ErrReject, err)

		time.Sleep(time.Second * 5)
		err = p.Do(func() {})
		assert.NoError(t, err)
	})

	t.Run("wait", func(t *testing.T) {
		p, err := NewPipeline([]*Rule{{
			ControlBehavior: Waiting,
			Limit:           1,
		}})
		assert.NoError(t, err)

		wg := new(sync.WaitGroup)
		wg.Add(1)
		var accessTime time.Time
		go func() {
			defer wg.Done()
			e := p.Do(func() {
				accessTime = time.Now()
			})
			assert.NoError(t, e)

			e = p.Do(func() {})
			assert.NoError(t, e)
		}()
		wg.Wait()
		assert.GreaterOrEqual(t, time.Since(accessTime).Nanoseconds(), time.Second.Nanoseconds())
	})

	t.Run("max wait", func(t *testing.T) {
		p, err := NewPipeline([]*Rule{{
			ControlBehavior: Waiting,
			MaxWaitingTime:  time.Millisecond * 100,
			Limit:           1,
		}})
		assert.NoError(t, err)

		// 初始化通过时间
		err = p.Do(func() {})
		assert.NoError(t, err)

		wg := new(sync.WaitGroup)
		wg.Add(1)
		var accessTime time.Time
		go func() {
			defer wg.Done()
			e := p.Do(func() {
				accessTime = time.Now()
			})
			assert.Error(t, e)
			assert.Equal(t, ErrReject, e)
		}()
		wg.Wait()
		assert.Empty(t, accessTime)
	})
}
