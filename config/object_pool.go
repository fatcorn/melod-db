package config

import (
	"errors"
	"sync"
)

type ObjectPool struct {
	mu          sync.Mutex
	pool        chan interface{}
	newFunc     func() interface{}
	maxCapacity int
}

func NewObjectPool(maxCapacity int, newFunc func() interface{}) *ObjectPool {
	return &ObjectPool{
		pool:        make(chan interface{}, maxCapacity),
		newFunc:     newFunc,
		maxCapacity: maxCapacity,
	}
}

func (p *ObjectPool) Get() interface{} {
	select {
	case obj := <-p.pool:
		return obj
	default:
		p.mu.Lock()
		defer p.mu.Unlock()
		if p.newFunc != nil {
			return p.newFunc()
		}
		return nil
	}
}

func (p *ObjectPool) Put(obj interface{}) error {
	select {
	case p.pool <- obj:
		return nil
	default:
		return errors.New("object pool is full")
	}
}

func (p *ObjectPool) Size() int {
	return len(p.pool)
}
