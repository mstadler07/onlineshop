package main

import (
	"context"
	"flag"
	"fmt"
	"log"
	"net"
	"time"

	"github.com/go-redis/redis/v8"
	"github.com/nats-io/nats.go"

	"vss/semester/ob-23ws/blatt-2/blatt2-grp23.git/api"

	"google.golang.org/grpc"
	"google.golang.org/grpc/credentials/insecure"
)

type inventory struct {
	newItems 		map[int32]int32
	nats *nats.Conn
	api.UnimplementedSupplierServiceServer
}

func (inventory *inventory) NewItems(ctx context.Context, request *api.NewItemsToSupplier) (*api.Empty, error) {
	if inventory.newItems == nil {
		newItemsMap := make(map[int32]int)
		fmt.Print("[Neue Ware angekommen]:\n")
		for artNr, amount := range request.NewItems  {
			newItemsMap[artNr] = int(amount)	
			fmt.Printf("Art: %d, Menge: %d", artNr, amount)
		}
	}
	return &api.Empty{

	}, nil
}

func NewItemsToStock (inventory *inventory) {
	flagRedis := flag.String("redis", "127.0.0.1:6379", "address and port of Redis server")
	flag.Parse()

	redisDb := redis.NewClient(&redis.Options{
		Addr:     *flagRedis,
		Password: "",
	})
	//Adresse des gRPC-Dienstes
	serviceAddress, err := redisDb.Get(context.TODO(), "service:stock").Result()
	if err != nil {
		log.Fatalf("error while trying to get the serviceAddress from stockservice %v", err)
	}
	//Baut Verbindung zu einem gRPC-Dienst her
	clientConn, err := grpc.Dial(serviceAddress, grpc.WithTransportCredentials(insecure.NewCredentials()), grpc.WithBlock())
	if err != nil {
		log.Fatalf("did not connect: %v", err)
	}
	defer clientConn.Close()

	NewStockServiceClient := api.NewStockServiceClient(clientConn)

	ctx, cancel := context.WithTimeout(context.Background(), time.Second)
	defer cancel()

	_, err = NewStockServiceClient.NewItems(ctx, &api.NewItemsToStock{
		NewItems: inventory.newItems,
	})
	if err != nil {
		log.Fatalf("could not place NewOrder with StockService: %v", err)
	}
	log.Printf("New Items weitergeschickt an Stock Service\n")

	time.Sleep(500 * time.Millisecond)
}

func main() {
	flagHost := flag.String("host", "127.0.0.1", "address of supplier service")
	flagPort := flag.String("port", "50051", "port of supplier service")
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
			rdb.Set(context.TODO(), "service:supplier", address, 13*time.Second)
			time.Sleep(10 * time.Second)
		}
	}()

	nc, err := nats.Connect(*flagNATS)
	if err != nil {
		log.Fatal(err)
	}
	defer nc.Close()

	api.RegisterSupplierServiceServer(s, &inventory{nats: nc})

	if err := s.Serve(lis); err != nil { // Serve() blockiert!!!
		log.Fatalf("failed to serve: %v", err)
	}

}
