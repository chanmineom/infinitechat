// Code scaffolded by goctl. Safe to edit.
// goctl 1.10.2

package config

import (
	"github.com/zeromicro/go-zero/core/stores/redis"
	"github.com/zeromicro/go-zero/rest"
	"github.com/zeromicro/go-zero/zrpc"
)

type Config struct {
	rest.RestConf

	Redis redis.RedisConf

	WebSocket struct {
		Port int
		Path string `json:",default=/ws/chat"`
	}

	Kafka struct {
		Brokers                   []string `json:",optional"`
		MessageConsumerGroup      string   `json:",default=infinite-chat-push-group"`
		NotificationConsumerGroup string   `json:",default=system-notification-consumer-group"`
	}

	Etcd struct {
		Endpoints []string `json:",optional"`
		Prefix    string   `json:",default=/services/realtimeservice"`
		PublicIP  string   `json:",default=127.0.0.1"`
	}

	UserRpc zrpc.RpcClientConf
}
