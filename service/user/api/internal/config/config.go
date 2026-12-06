// Code scaffolded by goctl. Safe to edit.
// goctl 1.10.2

package config

import (
	"github.com/zeromicro/go-zero/core/stores/cache"
	"github.com/zeromicro/go-zero/core/stores/redis"
	"github.com/zeromicro/go-zero/rest"
)

// Config 是 user-api 服务的配置。
type Config struct {
	rest.RestConf

	DataSource string
	Redis      redis.RedisConf
	Cache      cache.CacheConf `json:",optional"`

	Etcd     EtcdConf  `json:",optional"`
	Minio    MinioConf `json:",optional"`
	Kafka    KafkaConf `json:",optional"`
	Auth     AuthConf
	Mail     MailConf     `json:",optional"`
	Register RegisterConf `json:",optional"`
}

// EtcdConf 配置服务发现与注册。
type EtcdConf struct {
	Endpoints   []string `json:",optional"`
	Prefix      string   `json:",optional"` // realtime nodes prefix
	RegisterKey string   `json:",optional"` // key prefix for this instance
	PublicIP    string   `json:",optional"`
}

// MinioConf 配置对象存储。
type MinioConf struct {
	URL       string `json:",optional"`
	AccessKey string `json:",optional"`
	SecretKey string `json:",optional"`
	Bucket    string `json:",default=infinitechat"`
}

// KafkaConf 配置 broker 列表。
type KafkaConf struct {
	Brokers []string `json:",optional"`
}

// AuthConf 配置令牌签名和有效期（秒）。
type AuthConf struct {
	AccessSecret  string
	AccessExpire  int64 `json:",default=1800"`
	RefreshExpire int64 `json:",default=604800"`
}

// MailConf 配置用于邮箱验证码的 SMTP 账户。
type MailConf struct {
	Host     string `json:",optional"`
	Port     int    `json:",default=465"`
	Username string `json:",optional"`
	Password string `json:",optional"`
	FromName string `json:",optional"`
	Subject  string `json:",optional"`
}

// RegisterConf 存放注册相关的默认配置。
type RegisterConf struct {
	InitialBalance int64  `json:",default=100000"`
	RobotID        int64  `json:",default=123"`
	DefaultAvatar  string `json:",optional"`
	DevPhoneCode   string `json:",optional"` // only set in development
}
