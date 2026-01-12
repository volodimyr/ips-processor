package main

import (
	"flag"
	"log"
)

type Conf struct {
	mode    string
	path    string
	outPath string
	// aerospike client
	port int
	host string
}

func NewConf() (Conf, error) {
	path := flag.String("file", "random_ips_with_duplicates.txt", "Path to input file")
	mode := flag.String("mode", "sync", "sync or async")
	port := flag.Int("port", 3000, "Aerospike port")
	flag.Parse()

	c := Conf{}
	c.mode = *mode
	c.port = *port
	c.path = *path
	c.outPath = "summary.txt"
	c.host = "localhost"

	log.Printf("config mode (sync/async) = %s \n", c.Mode())
	log.Printf("config path (ips file path) = %s \n", c.Path())
	log.Printf("config port (aerospike port) = %d", c.Port())
	log.Printf("config host (aerospike host) = %s", c.Host())
	return c, nil
}

func (c Conf) Port() int {
	return c.port
}

func (c Conf) Host() string {
	return c.host
}

func (c Conf) Mode() string {
	return c.mode
}

func (c Conf) Sync() bool {
	return c.mode == "sync"
}

func (c Conf) Async() bool {
	return c.mode == "async"
}

func (c Conf) Path() string {
	return c.path
}

func (c Conf) OutPath() string {
	return c.outPath
}
