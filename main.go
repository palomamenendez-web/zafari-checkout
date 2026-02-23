package main

import (
	"github.com/yuno/zafari-checkout/cmd/httpServer"
	"github.com/yuno/zafari-checkout/config"
)

func main() {
	cfg := config.Load()
	httpServer.Start(cfg)
}
