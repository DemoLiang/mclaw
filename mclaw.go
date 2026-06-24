package main

import (
	"flag"
	"fmt"

	"github.com/DemoLiang/mclaw/internal/config"
	"github.com/zeromicro/go-zero/core/conf"
	"github.com/zeromicro/go-zero/rest"
)

var configFile = flag.String("f", "etc/mclaw-api.yaml", "the config file")

func main() {
	flag.Parse()

	var c config.Config
	conf.MustLoad(*configFile, &c)

	server := rest.MustNewServer(c.RestConf)
	defer server.Stop()

	ctx := config.NewServiceContext(c)
	// routes registered in handlers
	_ = ctx
	fmt.Printf("Starting server at %s:%d...\n", c.Host, c.Port)
	server.Start()
}
