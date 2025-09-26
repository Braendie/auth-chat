package app

import (
	"log"
	"net"
	"strconv"

	"github.com/Braendie/auth-chat/internal/api"
	"github.com/Braendie/auth-chat/internal/config"
)

func Start() {
	cfg := config.MustLoad()

	lis, err := net.Listen("tcp", net.JoinHostPort(cfg.Server.Host, strconv.Itoa(cfg.Server.Port)))
	if err != nil {
		log.Fatal(err)
	}

	s := api.New()

	log.Printf("Starting gRPC server on %s:%d...", cfg.Server.Host, cfg.Server.Port)

	if err := s.Serve(lis); err != nil {
		log.Fatal(err)
	}

}
