package main

import (
	"context"
	"flag"
	"fmt"
	"log"
	"time"

	"vss/semester/ob-23ws/blatt-2/blatt2-grp23.git/api"

	"github.com/go-redis/redis/v8"

	"google.golang.org/grpc"
	"google.golang.org/grpc/credentials/insecure"
)

func main() {
	flagRedis := flag.String("redis", "127.0.0.1:6379", "address and port of Redis server")
	flag.Parse()

	rdb := redis.NewClient(&redis.Options{
		Addr:     *flagRedis,
		Password: "",
	})

	for {
		address, err := rdb.Get(context.TODO(), "service:greeter").Result()
		if err != nil {
			log.Fatalf("error while trying to get the result %v", err)
		}

		conn, err := grpc.Dial(address, grpc.WithTransportCredentials(insecure.NewCredentials()), grpc.WithBlock())
		if err != nil {
			log.Fatalf("did not connect: %v", err)
		}
		defer conn.Close()

		c := api.NewCustomerServiceClient(conn)

		ctx, cancel := context.WithTimeout(context.Background(), time.Second)
		defer cancel()
		r, err := c.SayHello(ctx, &api.HelloRequest{
			Name: "Olli",
		})
		if err != nil {
			log.Fatalf("could not greet: %v", err)
		}
		log.Printf("Greeting: %s", r.GetMessage())

		fmt.Print("sleeping...")
		time.Sleep(5 * time.Second)
		fmt.Println("awake")
	}
}
