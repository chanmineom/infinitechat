// Code scaffolded by goctl. Safe to edit.
// goctl 1.10.2

package config

import (
	"github.com/zeromicro/go-zero/core/stores/cache"
	"github.com/zeromicro/go-zero/core/stores/redis"
	"github.com/zeromicro/go-zero/rest"
)

type Config struct {
	rest.RestConf
	Redis      redis.RedisConf
	DataSource string
	Cache      cache.CacheConf `json:",optional"`

	Etcd struct {
		Endpoints []string
		Prefix    string
	}

	Minio struct {
		Url       string
		AccessKey string
		SecretKey string
	}

	Kafka struct {
		Brokers []string `json:",optional"`
	}
}
