package main

import (
	"github.com/AYn0nyme/go-gd/config"
	"github.com/AYn0nyme/go-gd/router"
	"github.com/AYn0nyme/go-gd/utils"
)

func main() {
	config.ReadConfig()
	utils.GJP2Encode("password")
	Router := router.Router{}

	Router.Start(config.Config)
}
