package main

import (
	"core-manager-api/internal/app"
	"core-manager-api/util"
	"log"
)

func main() {
	cfg, err := util.LoadConfig("./")
	if err != nil {
		log.Fatal(err)
	}
	app.Run(cfg)
}
