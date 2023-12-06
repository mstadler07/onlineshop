package main

import (
	"context"
	"flag"
	"fmt"
	"github.com/go-redis/redis/v8"
	"github.com/nats-io/nats.go"
	"log"
	"net"
	"time"

	"google.golang.org/grpc"
	"google.golang.org/grpc/credentials/insecure"
	"vss/semester/ob-23ws/blatt-2/blatt2-grp23.git/api"
)

type orderInfo struct {
	Complete  bool
	Payed     bool
	CID       int32
	OrderList map[int32]int32
}

type orders struct {
	OrderStatus  []map[int32]orderInfo
	CancelStatus []int32
	nats         *nats.Conn
	rdb          flag.Flag
	api.UnimplementedOrderServiceServer
}

func (orders *orders) NewOrder(ctx context.Context, request *api.NewOrderRequest) (*api.Empty, error) {
	customerId := getCID(request.CustomerID)

	existingOrders := orders.OrderStatus
	lastOrderNr := int32(1)
	if len(existingOrders) >= 1 {
		last := existingOrders[len(existingOrders)-1]
		for orderNr := range last {
			lastOrderNr = orderNr
		}
	}

	// add order to orders
	newOrderNr := lastOrderNr + 1
	newOrderInfo := orderInfo{
		Complete:  false,
		Payed:     false,
		CID:       customerId,
		OrderList: request.ArticlesOrders,
	}
	newOrderMap := make(map[int32]orderInfo)
	newOrderMap[newOrderNr] = newOrderInfo
	orders.OrderStatus = append(orders.OrderStatus, newOrderMap)
	return &api.Empty{}, nil
}

func getCID(customerId int32) int32 {
	//flagRedis := flag.String("redis", "127.0.0.1:6379", "address and port of Redis server")
	flag.Parse()

	redisDb := redis.NewClient(&redis.Options{
		Addr:     *flagRedis,
		Password: "",
	})
	address, err := redisDb.Get(context.TODO(), "service:order").Result()
	if err != nil {
		log.Fatalf("error while trying to get the result %v", err)
	}

	clientConn, err := grpc.Dial(address, grpc.WithTransportCredentials(insecure.NewCredentials()), grpc.WithBlock())
	if err != nil {
		log.Fatalf("did not connect: %v", err)
	}
	defer clientConn.Close()

	client := api.NewCustomerServiceClient(clientConn)

	ctx, cancel := context.WithTimeout(context.Background(), time.Second)
	defer cancel()
	response, err := client.CustomerExists(ctx, &api.CustomerExistsRequest{
		CustomerID: customerId,
	})
	if err != nil {
		log.Fatalf("could not greet: %v", err)
	}

	log.Printf("CustomerID: %d", response.CustomerID)

	//fmt.Print("sleeping...")
	//time.Sleep(3 * time.Second)
	//fmt.Println("awake")

	return response.CustomerID
}

func main() {
	flagHost := flag.String("host", "127.0.0.1", "address of order service")
	flagPort := flag.String("port", "50057", "port of order service")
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
			serviceName := "service:order"
			rdb.Set(context.TODO(), serviceName, address, 13*time.Second)
			time.Sleep(10 * time.Second)
			fmt.Printf("neu registriert %s \n", serviceName)
		}
	}()

	natsConnection, err := nats.Connect(*flagNATS)
	if err != nil {
		log.Fatal(err)
	}
	defer natsConnection.Close()

	api.RegisterOrderServiceServer(s, &orders{nats: natsConnection})

	if err := s.Serve(lis); err != nil { // Serve() blockiert!!!
		log.Fatalf("failed to serve: %v", err)
	}
}
