package main

import (
	"context"
	"flag"
	"fmt"
	"github.com/go-redis/redis/v8"
	"log"
	"time"

	"google.golang.org/grpc"
	"google.golang.org/grpc/credentials/insecure"
	"vss/semester/ob-23ws/blatt-2/blatt2-grp23.git/api"
)

func main() {
	flagRedis := flag.String("redis", "127.0.0.1:6379", "address and port of Redis server")
	flag.Parse()

	redisDb := redis.NewClient(&redis.Options{
		Addr:     *flagRedis,
		Password: "",
	})
	loops := 2
	for i := 0; i < loops; i++ {
		address, err := redisDb.Get(context.TODO(), "service:order").Result()
		if err != nil {
			log.Fatalf("error while trying to get the result %v", err)
		}

		clientConn, err := grpc.Dial(address, grpc.WithTransportCredentials(insecure.NewCredentials()), grpc.WithBlock())
		if err != nil {
			log.Fatalf("did not connect: %v", err)
		}
		defer clientConn.Close()

		client := api.NewOrderServiceClient(clientConn)

		ctx, cancel := context.WithTimeout(context.Background(), time.Second)
		defer cancel()

		einkaufszettel := make(map[int32]int32)
		einkaufszettel[1] = 1

		_, err = client.NewOrder(ctx, &api.NewOrderRequest{
			CustomerID:     1,
			ArticlesOrders: einkaufszettel,
		})
		if err != nil {
			log.Fatalf("could not greet: %v", err)
		}
		log.Printf("Order aufgegeben")

		fmt.Print("sleeping...")
		time.Sleep(3 * time.Second)
		fmt.Println("awake")
	}
}
