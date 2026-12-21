// Code scaffolded by goctl. Safe to edit.
// goctl 1.10.2

package config

import (
	"github.com/zeromicro/go-zero/core/service"
	"github.com/zeromicro/go-zero/core/stores/cache"
	"github.com/zeromicro/go-zero/core/stores/redis"
	"github.com/zeromicro/go-zero/rest"
	"github.com/zeromicro/go-zero/zrpc"
)

type Config struct {
	rest.RestConf

	DataSource  string
	Cache       cache.CacheConf
	Redis       redis.RedisConf
	Kafka       KafkaConf
	UserRpc     zrpc.RpcClientConf
	ServiceConf service.ServiceConf `json:",optional"`

	ExpirationDispatcher ExpirationDispatcherConf `json:",optional"`
	Etcd                 EtcdConf                 `json:",optional"`
}

// KafkaConf 配置 broker 列表。
type KafkaConf struct {
	Brokers []string `json:",optional"`
}

// ExpirationDispatcherConf 用于调整过期红包扫描器的参数。
type ExpirationDispatcherConf struct {
	BatchSize         int   `json:",default=500"`
	MaxBatchesPerTick int   `json:",default=5"`
	TimeBudgetMs      int64 `json:",default=400"`
}

// EtcdConf 配置服务注册。
type EtcdConf struct {
	Endpoints   []string `json:",optional"`
	RegisterKey string   `json:",optional"`
	PublicIP    string   `json:",optional"`
}
