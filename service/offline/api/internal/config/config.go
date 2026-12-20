// Code scaffolded by goctl. Safe to edit.
// goctl 1.10.2

package config

import (
	"github.com/zeromicro/go-zero/core/stores/cache"
	"github.com/zeromicro/go-zero/core/stores/redis"
	"github.com/zeromicro/go-zero/rest"
	"github.com/zeromicro/go-zero/zrpc"
)

type Config struct {
	rest.RestConf

	DataSource string
	Redis      redis.RedisConf
	Cache      cache.CacheConf `json:",optional"`
	UserRpc    zrpc.RpcClientConf

	Etcd  EtcdConf  `json:",optional"`
	Kafka KafkaConf `json:",optional"`
	Canal CanalConf `json:",optional"`
}

// EtcdConf 配置服务注册。
type EtcdConf struct {
	Endpoints   []string `json:",optional"`
	RegisterKey string   `json:",optional"`
	PublicIP    string   `json:",optional"`
}

// KafkaConf 配置存储类消费者。
type KafkaConf struct {
	Brokers                []string `json:",optional"`
	MessageStoreGroup      string   `json:",default=offline-message-store-group"`
	NotificationStoreGroup string   `json:",default=offline-notification-store-group"`
}

// CanalConf 配置 MySQL binlog 订阅者。
type CanalConf struct {
	Host        string `json:",default=127.0.0.1"`
	Port        int    `json:",default=11111"`
	Destination string `json:",default=example"`
	Username    string `json:",default=canal"`
	Password    string `json:",default=canal"`
	Filter      string `json:",default=.*\\..*"`
	// Schema 是消息表所属的数据库名。
	Schema string `json:",default=infinitechat"`
}
