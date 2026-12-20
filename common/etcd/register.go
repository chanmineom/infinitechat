package etcd

import (
	"context"
	"fmt"
	"time"

	"github.com/zeromicro/go-zero/core/logx"
	clientv3 "go.etcd.io/etcd/client/v3"
)

// RegisterOptions 配置 HTTP 服务注册。
type RegisterOptions struct {
	Endpoints []string
	Key       string
	Addr      string
	TTL       int64
}

// Registrar 能够在关闭时撤销自己的租约。
type Registrar struct {
	client  *clientv3.Client
	leaseID clientv3.LeaseID
	key     string
	cancel  context.CancelFunc
}

// RegisterHTTPService 注册服务实例并保持租约续期。
// 当 Endpoints 为空时不做任何操作，直接返回 (nil, nil)。
func RegisterHTTPService(opts RegisterOptions) (*Registrar, error) {
	if len(opts.Endpoints) == 0 {
		logx.Info("etcd: endpoints empty, skip service registration")
		return nil, nil
	}
	if opts.Addr == "" || opts.Key == "" {
		return nil, fmt.Errorf("etcd: addr and key are required")
	}
	if opts.TTL <= 0 {
		opts.TTL = 10
	}

	cli, err := clientv3.New(clientv3.Config{
		Endpoints:   opts.Endpoints,
		DialTimeout: 5 * time.Second,
	})
	if err != nil {
		return nil, fmt.Errorf("etcd: connect: %w", err)
	}

	ctx, cancel := context.WithCancel(context.Background())
	lease, err := cli.Grant(ctx, opts.TTL)
	if err != nil {
		cancel()
		_ = cli.Close()
		return nil, fmt.Errorf("etcd: grant lease: %w", err)
	}

	key := fmt.Sprintf("%s/%s", opts.Key, opts.Addr)
	if _, err := cli.Put(ctx, key, opts.Addr, clientv3.WithLease(lease.ID)); err != nil {
		cancel()
		_ = cli.Close()
		return nil, fmt.Errorf("etcd: put key: %w", err)
	}

	ch, err := cli.KeepAlive(ctx, lease.ID)
	if err != nil {
		cancel()
		_ = cli.Close()
		return nil, fmt.Errorf("etcd: keepalive: %w", err)
	}
	go func() {
		for range ch {
		}
		logx.Errorf("etcd: keepalive closed, registration may be stale, key=%s", key)
	}()

	logx.Infof("etcd: registered key=%s addr=%s ttl=%ds", key, opts.Addr, opts.TTL)
	return &Registrar{
		client:  cli,
		leaseID: lease.ID,
		key:     key,
		cancel:  cancel,
	}, nil
}

// Close 撤销租约并关闭客户端。
func (r *Registrar) Close() {
	if r == nil || r.client == nil {
		return
	}
	if r.cancel != nil {
		r.cancel()
	}
	ctx, cancel := context.WithTimeout(context.Background(), 3*time.Second)
	defer cancel()
	_, _ = r.client.Revoke(ctx, r.leaseID)
	_ = r.client.Close()
	logx.Infof("etcd: unregistered key=%s", r.key)
}
