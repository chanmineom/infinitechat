// Code scaffolded by goctl. Safe to edit.
// goctl 1.10.2

package main

import (
	"context"
	"flag"
	"fmt"

	"github.com/chanmineom/infinitechat/common/etcd"
	"github.com/chanmineom/infinitechat/common/middleware"
	"github.com/chanmineom/infinitechat/common/response"
	"github.com/chanmineom/infinitechat/service/offline/api/internal/canal"
	"github.com/chanmineom/infinitechat/service/offline/api/internal/config"
	"github.com/chanmineom/infinitechat/service/offline/api/internal/consumer"
	"github.com/chanmineom/infinitechat/service/offline/api/internal/handler"
	"github.com/chanmineom/infinitechat/service/offline/api/internal/svc"

	"github.com/zeromicro/go-zero/core/conf"
	"github.com/zeromicro/go-zero/core/logx"
	"github.com/zeromicro/go-zero/rest"
)

var configFile = flag.String("f", "etc/offline-api.yaml", "the config file")

func main() {
	flag.Parse()

	var c config.Config
	conf.MustLoad(*configFile, &c)

	response.Init()

	server := rest.MustNewServer(c.RestConf)
	defer server.Stop()
	server.Use(middleware.Recover)

	svcCtx := svc.NewServiceContext(c)
	handler.RegisterHandlers(server, svcCtx)

	storeGroup := consumer.NewGroup(svcCtx, c)
	go storeGroup.Start()
	defer storeGroup.Stop()

	// Canal 监听 message 的插入操作，并据此推导出 Redis 离线缓存。
	canalCtx, cancelCanal := context.WithCancel(context.Background())
	defer cancelCanal()
	go canal.New(c.Canal, svcCtx).Start(canalCtx)

	if c.Etcd.RegisterKey != "" {
		host := c.Etcd.PublicIP
		if host == "" {
			host = c.Host
			if host == "0.0.0.0" || host == "" {
				host = "127.0.0.1"
			}
		}
		reg, err := etcd.RegisterHTTPService(etcd.RegisterOptions{
			Endpoints: c.Etcd.Endpoints,
			Key:       c.Etcd.RegisterKey,
			Addr:      fmt.Sprintf("%s:%d", host, c.Port),
		})
		if err != nil {
			logx.Errorf("register to etcd: %v", err)
		} else {
			defer reg.Close()
		}
	}

	// fmt.Printf("Starting server at %s:%d...\n", c.Host, c.Port)
	logx.Infof("offline-api listening on %s:%d", c.Host, c.Port)
	server.Start()
}
