package main

import (
	"context"
	"flag"
	"fmt"
	"log"
	"os"
	"os/signal"
	"syscall"
	"time"

	"github.com/gp-system/mta-sa/server"
)

func main() {
	socket := flag.String("socket", ".mta-dev.sock", "private local socket")
	port := flag.Uint("port", 22003, "game port")
	httpPort := flag.Uint("http-port", 22005, "HTTP port")
	flag.Parse()
	if *port > 65535 || *httpPort > 65535 {
		log.Fatal("invalid port")
	}
	s, err := server.New(server.WithBindIP("127.0.0.1"), server.WithGamePort(uint16(*port)), server.WithHTTPBind(fmt.Sprintf("127.0.0.1:%d", *httpPort)), server.WithHTTPPublicPort(uint16(*httpPort)))
	if err != nil {
		log.Fatal(err)
	}
	if err = s.RegisterHandler(&server.Gateway{Socket: *socket}); err != nil {
		log.Fatal(err)
	}
	ctx, stop := signal.NotifyContext(context.Background(), os.Interrupt, syscall.SIGTERM)
	defer stop()
	go func() {
		<-ctx.Done()
		timeout, cancel := context.WithTimeout(context.Background(), 10*time.Second)
		defer cancel()
		if err := s.Shutdown(timeout); err != nil {
			log.Print(err)
		}
	}()
	if err = s.Run(); err != nil {
		log.Fatal(err)
	}
}
