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
)

var prices = []int32{10, 20, 30}

type invoices struct {
	pendingInvoices map[int32]int32
	nats            *nats.Conn
	api.UnimplementedPaymentServiceServer
}

func (inv *invoices) PayInvoice(ctx context.Context, request *api.PayInvoiceRequest) (*api.Empty, error) {
	toDelete := request.GetInvNr()

	if _, exists := inv.pendingInvoices[toDelete]; exists {
		delete(inv.pendingInvoices, toDelete)
		fmt.Printf("Invoice %d was cancled in Payment Service\n", toDelete)
	} else {
		fmt.Printf("Payment Service could not find invoice no. %d", toDelete)
	}
	return &api.Empty{}, nil
}

func (inv *invoices) NewInvoice(ctx context.Context, request *api.NewInvoiceRequest) (*api.Empty, error) {
	sum := int32(0)
	for article, quantity := range request.Articles {
		sum += quantity * prices[article]
	}

	if inv.pendingInvoices == nil {
		pendingInvoices := make(map[int32]int32)
		inv.pendingInvoices = pendingInvoices
	}

	inv.pendingInvoices[request.OrderNr] = sum

	fmt.Print("[Invoices]:\n")

	for cid, amount := range inv.pendingInvoices {
		fmt.Printf("Customer %d has to pay %d\n", cid, amount)
	}

	return &api.Empty{}, nil
}

func (inv *invoices) PayRefund(ctx context.Context, request *api.PayRefundRequest) (*api.Empty, error) {
	fmt.Printf("%d payed to customer %d\n", prices[request.ArtNr], request.CustomerID)
	return &api.Empty{}, nil
}

func main() {
	flagHost := flag.String("host", "127.0.0.1", "address of payment service")
	flagPort := flag.String("port", "50058", "port of payment service")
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
			serviceName := "service:payment"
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

	api.RegisterPaymentServiceServer(s, &invoices{nats: natsConnection})

	if err := s.Serve(lis); err != nil { // Serve() blockiert!!!
		log.Fatalf("failed to serve: %v", err)
	}

}
