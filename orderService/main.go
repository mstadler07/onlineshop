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

type OrderInfo struct {
	Complete  bool
	Payed     bool
	OrderList map[int32]int32
}

type Orders struct {
	OrderStatus  []map[int32]OrderInfo
	CancelStatus []int32
}

func main() {
	flagRedis := flag.String("redis", "127.0.0.1:6379", "address and port of Redis server")
	flag.Parse()

	redisDb := redis.NewClient(&redis.Options{
		Addr:     *flagRedis,
		Password: "",
	})
	loops := 4
	for i := 0; i < loops; i++ {
		address, err := redisDb.Get(context.TODO(), "service:customer").Result()
		if err != nil {
			log.Fatalf("error while trying to get the result %v", err)
		}

		clientConn, err := grpc.Dial(address, grpc.WithTransportCredentials(insecure.NewCredentials()), grpc.WithBlock())
		if err != nil {
			log.Fatalf("did not connect: %v", err)
		}
		defer clientConn.Close()

		client := api.NewCustomerServiceClient(clientConn)

		ctx, cancel := context.WithTimeout(context.Background(), 120*time.Second)
		defer cancel()
		response, err := client.CustomerExists(ctx, &api.CustomerExistsRequest{
			CustomerID: 3,
		})
		if err != nil {
			log.Fatalf("could not greet: %v", err)
		}
		log.Printf("CustomerID: %d", response.CustomerID)

		fmt.Print("sleeping...")
		time.Sleep(3 * time.Second)
		fmt.Println("awake")
	}
}

func (orders *Orders) NewOrder(ctx context.Context, request *api.NewOrder) {
	existingOrders := orders.OrderStatus
	lastOrderNr := int32(1)
	if len(existingOrders) >= 1 {
		last := existingOrders[len(existingOrders)-1]
		for orderNr := range last {
			lastOrderNr = orderNr
		}

	}

}
