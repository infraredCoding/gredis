package middleware

import (
	"fmt"
	"gredis/store"
	"time"
)

type MetricsMiddleware struct {
	inner store.Storer

	getCalls    int
	getMisses   int
	setCalls    int
	lenCalls    int
	deleteCalls int

	totalGetLatency time.Duration
	totalSetLatency time.Duration
}

func NewMetricsMiddleware(inner store.Storer) *MetricsMiddleware {
	return &MetricsMiddleware{inner: inner}
}

func (l *MetricsMiddleware) Get(key string) (string, error) {
	start := time.Now()
	val, err := l.inner.Get(key)

	l.getCalls++
	if err != nil {
		l.getMisses++
	}
	l.totalGetLatency += time.Since(start)
	return val, err
}

func (l *MetricsMiddleware) Set(key string, value string) error {
	start := time.Now()
	l.setCalls++
	err := l.inner.Set(key, value)
	l.totalSetLatency += time.Since(start)
	return err
}

func (l *MetricsMiddleware) Delete(key string) {
	l.deleteCalls++
	l.inner.Delete(key)
}

func (l *MetricsMiddleware) Len() int {
	got := l.inner.Len()
	l.lenCalls++
	return got
}

func (l *MetricsMiddleware) Keys() []string {
	return l.inner.Keys()
}

func (l *MetricsMiddleware) Report() {
	fmt.Printf("GET calls: %d. Missed: %d\n", l.getCalls, l.getMisses)
	fmt.Printf("SET calls: %d\n", l.setCalls)
	fmt.Printf("DELETE calls: %d\n", l.deleteCalls)
	fmt.Printf("LEN calls: %d\n", l.lenCalls)

	if l.getCalls > 0 {
		avg := l.totalGetLatency / time.Duration(l.getCalls)
		fmt.Printf("Avg GET Latency: %v\n", avg)
	}
	if l.setCalls > 0 {
		avg := l.totalSetLatency / time.Duration(l.setCalls)
		fmt.Printf("Avg SET Latency: %v\n", avg)
	}
}
