// Code scaffolded by goctl. Safe to edit.
// goctl 1.10.2

package main

import (
	"flag"
	"fmt"

	"github.com/chanmineom/infinitechat/common/middleware"
	"github.com/chanmineom/infinitechat/common/response"
	"github.com/chanmineom/infinitechat/service/offline/api/internal/config"
	"github.com/chanmineom/infinitechat/service/offline/api/internal/handler"
	"github.com/chanmineom/infinitechat/service/offline/api/internal/svc"

	"github.com/zeromicro/go-zero/core/conf"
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

	fmt.Printf("Starting server at %s:%d...\n", c.Host, c.Port)
	server.Start()
}
