package wslocator

import (
	"context"
	"fmt"
	"hash/fnv"
	"sort"
	"sync"
	"time"

	"github.com/chanmineom/infinitechat/common/constants"
	clientv3 "go.etcd.io/etcd/client/v3"
)

const virtualNodes = 160

type ringNode struct {
	hash uint32
	addr string
}

// Locator 监听实时服务前缀并重建其哈希环。
type Locator struct {
	mu    sync.RWMutex
	ring  []ringNode
	path  string
	close func()
}

// New 返回一个定位器。当 endpoints 为空时，它返回一个空的定位器，
// 这样调用方永远不需要做 nil 检查。
func New(endpoints []string, prefix, path string) (*Locator, error) {
	if path == "" {
		path = constants.WsServiceUri
	}
	l := &Locator{path: path, close: func() {}}
	if len(endpoints) == 0 {
		return l, nil
	}

	cli, err := clientv3.New(clientv3.Config{
		Endpoints:   endpoints,
		DialTimeout: 5 * time.Second,
	})
	if err != nil {
		return nil, fmt.Errorf("wslocator: connect etcd: %w", err)
	}

	refresh := func() {
		ctx, cancel := context.WithTimeout(context.Background(), 3*time.Second)
		defer cancel()
		resp, err := cli.Get(ctx, prefix, clientv3.WithPrefix())
		if err != nil {
			return
		}
		addrs := make([]string, 0, len(resp.Kvs))
		for _, kv := range resp.Kvs {
			addrs = append(addrs, string(kv.Value))
		}
		l.buildRing(addrs)
	}
	refresh()

	go func() {
		watch := cli.Watch(context.Background(), prefix, clientv3.WithPrefix())
		for range watch {
			refresh()
		}
	}()

	l.close = func() {
		_ = cli.Close()
	}
	return l, nil
}

// Get 返回该用户的 ws://addr/path，当没有可用节点时返回 ""。
func (l *Locator) Get(userID string) string {
	if l == nil {
		return ""
	}
	l.mu.RLock()
	defer l.mu.RUnlock()
	if len(l.ring) == 0 {
		return ""
	}

	h := hashStr(userID)
	idx := sort.Search(len(l.ring), func(i int) bool {
		return l.ring[i].hash >= h
	})
	if idx == len(l.ring) {
		idx = 0
	}
	return fmt.Sprintf("ws://%s%s", l.ring[idx].addr, l.path)
}

func (l *Locator) buildRing(addrs []string) {
	nodes := make([]ringNode, 0, len(addrs)*virtualNodes)
	for _, addr := range addrs {
		for i := 0; i < virtualNodes; i++ {
			nodes = append(nodes, ringNode{hash: hashStr(fmt.Sprintf("%s#%d", addr, i)), addr: addr})
		}
	}
	sort.Slice(nodes, func(i, j int) bool {
		return nodes[i].hash < nodes[j].hash
	})

	l.mu.Lock()
	l.ring = nodes
	l.mu.Unlock()
}

func hashStr(s string) uint32 {
	h := fnv.New32a()
	_, _ = h.Write([]byte(s))
	return h.Sum32()
}
