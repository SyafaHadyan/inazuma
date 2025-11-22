// Package bootstrap calls and load modules
package bootstrap

import (
	"log"

	dns "github.com/SyafaHadyan/inazuma/internal/app/dns/handler"
	"github.com/SyafaHadyan/inazuma/internal/app/dns/interface/udp"
	"github.com/SyafaHadyan/inazuma/internal/infra/env"
)

func Start() {
	env := env.New()

	dns := dns.New()

	log.Println("app started")

	dns.Register("google.com", "8.8.8.8")
	dns.Register("router", "10.0.0.1")
	dns.Register("peer1", "10.0.0.2")
	dns.Register("peer2", "10.0.0.3")
	dns.Register("peer3", "10.0.0.4")

	udp.New(env, dns)
}
