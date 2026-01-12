package main

import (
	"log"
)

// docker run -it --rm --network host aerospike/aerospike-tools aql -h 127.0.0.1 -p 3000
func main() {
	ctx := NewContext()
	conf, err := NewConf()
	if err != nil {
		panic(err)
	}
	client, err := NewAerospikeClient(conf)
	if err != nil {
		log.Fatal(err)
	}

	
	if conf.Async() {
		svc := NewServiceAsync(conf, client)
		if err := svc.Start(ctx); err != nil {
			log.Fatal(err)
		}
	}
	if conf.Sync(){
		svc := NewServiceSync(conf, client)
		if err := svc.Start(ctx); err != nil {
			log.Fatal(err)
		}
	}

}
