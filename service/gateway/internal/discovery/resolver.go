package discovery

import (
	"context"
	"fmt"
	"net/url"
	"strings"
	"sync"
	"sync/atomic"
	"time"

	"github.com/zeromicro/go-zero/core/logx"
	clientv3 "go.etcd.io/etcd/client/v3"
)

// Resolver 监听 etcd 前缀，并以轮询方式对请求做负载均衡。
type Resolver struct {
	prefix string
	client *clientv3.Client

	mu        sync.RWMutex
	instances []*url.URL

	counter uint64
	cancel  context.CancelFunc
}

// NewResolver 加载当前实例并开始监听。
func NewResolver(cli *clientv3.Client, prefix string) (*Resolver, error) {
	if cli == nil {
		return nil, fmt.Errorf("etcd client is nil")
	}
	if prefix == "" {
		return nil, fmt.Errorf("etcd prefix is empty")
	}

	r := &Resolver{prefix: prefix, client: cli}
	if err := r.loadAll(); err != nil {
		return nil, err
	}

	ctx, cancel := context.WithCancel(context.Background())
	r.cancel = cancel
	go r.watch(ctx)

	logx.Infof("gateway: subscribed prefix=%s instances=%d", prefix, r.Size())
	return r, nil
}

func (r *Resolver) loadAll() error {
	ctx, cancel := context.WithTimeout(context.Background(), 5*time.Second)
	defer cancel()

	resp, err := r.client.Get(ctx, r.prefix, clientv3.WithPrefix())
	if err != nil {
		return fmt.Errorf("etcd get prefix %s: %w", r.prefix, err)
	}

	list := make([]*url.URL, 0, len(resp.Kvs))
	for _, kv := range resp.Kvs {
		if u := parseAddr(string(kv.Value)); u != nil {
			list = append(list, u)
		}
	}

	r.mu.Lock()
	r.instances = list
	r.mu.Unlock()
	return nil
}

func (r *Resolver) watch(ctx context.Context) {
	for resp := range r.client.Watch(ctx, r.prefix, clientv3.WithPrefix()) {
		if err := resp.Err(); err != nil {
			logx.Errorf("gateway: watch %s: %v", r.prefix, err)
			continue
		}
		if err := r.loadAll(); err != nil {
			logx.Errorf("gateway: reload %s: %v", r.prefix, err)
			continue
		}
		logx.Infof("gateway: refreshed prefix=%s instances=%d", r.prefix, r.Size())
	}
}

// Next 返回下一个实例；没有可用实例时返回 nil。
func (r *Resolver) Next() *url.URL {
	r.mu.RLock()
	defer r.mu.RUnlock()

	n := len(r.instances)
	if n == 0 {
		return nil
	}
	idx := atomic.AddUint64(&r.counter, 1) - 1
	return r.instances[int(idx%uint64(n))]
}

// HasInstances 报告是否有已注册的实例。
func (r *Resolver) HasInstances() bool {
	r.mu.RLock()
	defer r.mu.RUnlock()
	return len(r.instances) > 0
}

// Size 返回实例的数量。
func (r *Resolver) Size() int {
	r.mu.RLock()
	defer r.mu.RUnlock()
	return len(r.instances)
}

// Close 停止监听。
func (r *Resolver) Close() {
	if r != nil && r.cancel != nil {
		r.cancel()
	}
}

func parseAddr(addr string) *url.URL {
	addr = strings.TrimSpace(addr)
	if addr == "" {
		return nil
	}
	if !strings.HasPrefix(addr, "http://") && !strings.HasPrefix(addr, "https://") {
		addr = "http://" + addr
	}
	u, err := url.Parse(addr)
	if err != nil {
		logx.Errorf("gateway: parse upstream %s: %v", addr, err)
		return nil
	}
	return u
}
