// Code scaffolded by goctl. Safe to edit.
// goctl 1.10.2

package main

import (
	"flag"
	"fmt"

	"github.com/chanmineom/infinitechat/common/etcd"
	"github.com/chanmineom/infinitechat/common/response"
	"github.com/chanmineom/infinitechat/service/user/api/internal/config"
	"github.com/chanmineom/infinitechat/service/user/api/internal/handler"
	"github.com/chanmineom/infinitechat/service/user/api/internal/svc"

	"github.com/zeromicro/go-zero/core/conf"
	"github.com/zeromicro/go-zero/core/logx"
	"github.com/zeromicro/go-zero/rest"
)

var configFile = flag.String("f", "etc/user-api.yaml", "the config file")

func main() {
	flag.Parse()

	var c config.Config
	conf.MustLoad(*configFile, &c)

	response.Init()

	server := rest.MustNewServer(c.RestConf)
	defer server.Stop()

	ctx := svc.NewServiceContext(c)
	handler.RegisterHandlers(server, ctx)

	// 注册到 etcd，供 gateway 做服务发现（配置为 /services/user.api）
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

	fmt.Printf("Starting server at %s:%d...\n", c.Host, c.Port)
	server.Start()
}
