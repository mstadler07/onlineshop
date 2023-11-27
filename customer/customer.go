package main

import (
	"context"
	"flag"
	"fmt"
	"log"
	"net"
	"time"

	"vss/semester/ob-23ws/blatt-2/blatt2-grp23.git/api"

	"github.com/go-redis/redis/v8"
	"github.com/nats-io/nats.go"
	"google.golang.org/grpc"
)

type server struct {
	nats *nats.Conn
	api.UnimplementedCustomerServiceServer
}

func (s *server) SayHello(ctx context.Context, req *api.HelloRequest) (*api.HelloReply, error) {
	err := s.nats.Publish("log.greeter", []byte(fmt.Sprintf("got message from %s", req.GetName())))
	if err != nil {
		log.Print("cannot publish event")
	}

	return &api.HelloReply{
		Message: fmt.Sprintf("Hello %s!", req.GetName()),
	}, nil
}

func main() {
	flagHost := flag.String("host", "127.0.0.1", "address of greeter service")
	flagPort := flag.String("port", "50051", "port of greeter service")
	flagRedis := flag.String("redis", "127.0.0.1:6379", "address and port of Redis server")
	flagNATS := flag.String("nats", "127.0.0.1:4222", "address and port of NATS server")
	flag.Parse()

	address := fmt.Sprintf("%s:%s", *flagHost, *flagPort)

	fmt.Printf("address = %s\n", address)

	lis, err := net.Listen("tcp", address)
	if err != nil {
		log.Fatalf("failed to listen: %v", err)
	}

	s := grpc.NewServer()

	rdb := redis.NewClient(&redis.Options{
		Addr:     *flagRedis,
		Password: "",
	})

	go func() {
		for {
			rdb.Set(context.TODO(), "service:greeter", address, 13*time.Second)
			time.Sleep(10 * time.Second)
		}
	}()

	nc, err := nats.Connect(*flagNATS)
	if err != nil {
		log.Fatal(err)
	}
	defer nc.Close()

	api.RegisterCustomerServiceServer(s, &server{nats: nc})

	if err := s.Serve(lis); err != nil { // Serve() blockiert!!!
		log.Fatalf("failed to serve: %v", err)
	}

}
