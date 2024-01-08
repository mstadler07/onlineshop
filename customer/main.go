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
	"vss/semester/ob-23ws/blatt-2/blatt2-grp23.git/api"
)

type server struct {
	CIDs []int32
	nats *nats.Conn
	api.UnimplementedCustomerServiceServer
}

func (s *server) CustomerExists(ctx context.Context, request *api.CustomerExistsRequest) (*api.CustomerExistsResponse, error) {
	CID := request.GetCustomerID()
	responseId := CID
	customerIds := s.CIDs
	if contains(customerIds, CID) {
		fmt.Printf("Customer %d exists\n", CID)
	} else {
		last := int32(0)
		if len(customerIds) >= 1 {
			last = customerIds[len(customerIds)-1]
		}
		newCustomer := last + 1
		customerIds = append(customerIds, newCustomer)
		fmt.Printf("Customer %d added\n", newCustomer)
		s.CIDs = customerIds
		responseId = newCustomer
	}
	return &api.CustomerExistsResponse{
		CustomerID: responseId,
	}, nil
}

func contains(slice []int32, value int32) bool {
	for _, item := range slice {
		if item == value {
			return true // Der Wert wurde gefunden
		}
	}
	return false // Der Wert wurde nicht gefunden
}

func main() {
	time.Sleep(5 * time.Second)
	flagHost := flag.String("host", "127.0.0.1", "address of customer service")
	flagPort := flag.String("port", "50056", "port of customer service")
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
			serviceName := "service:customer"
			rdb.Set(context.TODO(), serviceName, address, 15*time.Second)
			time.Sleep(10 * time.Second)
			//fmt.Printf("neu registriert %s \n", serviceName)
		}
	}()

	natsConnection, err := nats.Connect(*flagNATS)
	if err != nil {
		log.Fatal(err)
	}
	defer natsConnection.Close()

	api.RegisterCustomerServiceServer(s, &server{nats: natsConnection})

	if err := s.Serve(lis); err != nil { // Serve() blockiert!!!
		log.Fatalf("failed to serve: %v", err)
	}

}
