package circuitbreaker

import (
	"sync"
)

// BreakerGroup 断路器组
type BreakerGroup struct {
	// BreakerMap 断路器字典
	BreakerMap map[string]*Breaker
	// groupRWMutex 组锁
	groupRWMutex sync.RWMutex
}

// NewBreakerGroup 新建断路器组
func NewBreakerGroup() *BreakerGroup {
	return &BreakerGroup{
		BreakerMap: make(map[string]*Breaker),
	}
}

// Add 添加断路器
func (p *BreakerGroup) Add(name string, cb *Breaker) {
	p.groupRWMutex.Lock()
	p.BreakerMap[name] = cb
	p.groupRWMutex.Unlock()
}

// Get 获取断路器
func (p *BreakerGroup) Get(name string) *Breaker {
	p.groupRWMutex.RLock()
	cb, ok := p.BreakerMap[name]
	p.groupRWMutex.RUnlock()

	if !ok {
		return nil
	}

	return cb
}

// Clone 可控断路器
func (p *BreakerGroup) Clone() *BreakerGroup {
	p.groupRWMutex.RLock()
	defer p.groupRWMutex.RUnlock()
	cp := &BreakerGroup{
		BreakerMap: make(map[string]*Breaker),
	}
	for k, v := range p.BreakerMap {
		cp.BreakerMap[k] = v
	}
	return cp
}
