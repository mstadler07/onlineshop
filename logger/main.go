package main

import (
	"flag"
	"fmt"
	"github.com/nats-io/nats.go"
	"log"
	"sync"
)

func main() {
	flagNATS := flag.String("nats", "127.0.0.1:4222", "address and port of NATS server")
	flag.Parse()

	natsConnection, err := nats.Connect(*flagNATS)
	if err != nil {
		log.Fatal("cannot connect to nats")
	}
	defer natsConnection.Close()

	subscription, err := natsConnection.Subscribe("log.*", func(msg *nats.Msg) {
		fmt.Printf("got message subject: %s\ndata: %s\n", msg.Subject, string(msg.Data))
	})
	if err != nil {
		log.Fatal("cannot subscribe")
	}
	defer subscription.Unsubscribe() //nolint

	var wc sync.WaitGroup
	wc.Add(1)
	wc.Wait()
}
