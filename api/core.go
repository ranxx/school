package main

import (
	"flag"
	"log"

	"school/api/internal/config"
	"school/api/internal/handler"
	"school/api/internal/svc"

	"github.com/zeromicro/go-zero/core/conf"
	"github.com/zeromicro/go-zero/rest"
)

var configFile = flag.String("f", "etc/core.yaml", "the config file")

func main() {
	flag.Parse()

	var c config.Config
	conf.MustLoad(*configFile, &c)

	server := rest.MustNewServer(c.RestConf)
	defer server.Stop()

	ctx := svc.NewServiceContext(c)

	handler.RegisterHandlers(server, ctx)

	log.Printf("Starting server at %s:%d...\n", c.Host, c.Port)
	server.Start()
}
