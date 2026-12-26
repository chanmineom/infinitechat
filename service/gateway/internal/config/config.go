// Code scaffolded by goctl. Safe to edit.
// goctl 1.10.2

package config

import "github.com/zeromicro/go-zero/core/stores/redis"

type Config struct {
	Host string
	Port int

	Redis redis.RedisConf

	Etcd    EtcdConf `json:",optional"`
	Auth    AuthConf
	Cors    CorsConf
	Routes  []RouteConf
	Timeout TimeoutConf
}

// EtcdConf 指向 etcd 集群。
type EtcdConf struct {
	Endpoints []string `json:",optional"`
}

// AuthConf 列出不需要Token的路径。
type AuthConf struct {
	WhiteList []string
}

// CorsConf 配置 CORS 响应头。
type CorsConf struct {
	AllowedOrigins   []string
	AllowedMethods   []string
	AllowedHeaders   string
	AllowCredentials bool
	MaxAge           int
}

// RouteConf 将路径前缀映射到上游服务。
//   - etcd:///services/user.api  dynamic discovery
//   - http://host:port           static upstream
type RouteConf struct {
	Id       string
	Upstream string
	Prefixes []string
}

// TimeoutConf 以毫秒为单位。
type TimeoutConf struct {
	Connect  int
	Response int
}
