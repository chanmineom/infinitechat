// Code scaffolded by goctl. Safe to edit.
// goctl 1.10.2

package main

import (
	"flag"
	"fmt"
	"net/http"
	"time"

	"github.com/chanmineom/infinitechat/service/gateway/internal/config"
	"github.com/chanmineom/infinitechat/service/gateway/internal/handler"
	"github.com/chanmineom/infinitechat/service/gateway/internal/middleware"
	clientv3 "go.etcd.io/etcd/client/v3"

	"github.com/zeromicro/go-zero/core/conf"
	"github.com/zeromicro/go-zero/core/logx"
	"github.com/zeromicro/go-zero/core/stores/redis"
)

var configFile = flag.String("f", "etc/gateway.yaml", "the config file")

func main() {
	flag.Parse()

	var c config.Config
	conf.MustLoad(*configFile, &c)

	rdb := redis.MustNewRedis(c.Redis)

	var etcdCli *clientv3.Client
	if len(c.Etcd.Endpoints) > 0 {
		cli, err := clientv3.New(clientv3.Config{
			Endpoints:   c.Etcd.Endpoints,
			DialTimeout: 5 * time.Second,
		})
		if err != nil {
			logx.Errorf("gateway: connect etcd: %v", err)
		} else {
			etcdCli = cli
			defer func() {
				_ = etcdCli.Close()
			}()
		}
	}
	if etcdCli == nil {
		logx.Info("gateway: etcd disabled, only static http upstreams work")
	}

	cors := middleware.NewCors(c.Cors)
	auth := middleware.NewAuth(rdb, c.Auth)
	router := handler.NewRouter(c.Routes, c.Timeout, etcdCli)
	defer router.Close()

	server := &http.Server{
		Addr:    fmt.Sprintf("%s:%d", c.Host, c.Port),
		Handler: http.HandlerFunc(cors.Handle(auth.Handle(router.ServeHTTP))),
	}

	// fmt.Printf("Starting server at %s:%d...\n", c.Host, c.Port)
	logx.Infof("gateway listening on %s:%d", c.Host, c.Port)
	if err := server.ListenAndServe(); err != nil && err != http.ErrServerClosed {
		logx.Errorf("gateway stopped: %v", err)
	}
}
