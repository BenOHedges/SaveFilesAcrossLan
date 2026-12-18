package main

import (
	"flag"
	"fmt"
	"local-file-transfer/server/internal/api"
	"local-file-transfer/server/internal/config"
	"log"
	"net/http"
	"strconv"
)

func main() {
	configPath := flag.String("config", "", "path to config.json")
	flag.Parse()

	path, err := config.ResolvePath(*configPath)
	if err != nil {
		log.Fatal(err)
	}

	cfg, err := config.Load(path)
	if err != nil {
		log.Fatalf("load config %s: %v", path, err)
	}
	fmt.Printf("Using config: %v\n", path)

	handler := api.NewRouter(cfg)

	log.Println("Starting server on " + strconv.Itoa(cfg.Port))

	err = http.ListenAndServe(":"+strconv.Itoa(cfg.Port), handler)
	if err != nil {
		log.Fatal(err)
	}
}
