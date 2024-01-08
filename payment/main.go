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

var prices = []int32{10, 20, 30, 40}

type invoices struct {
	pendingInvoices map[int32]int32
	nats            *nats.Conn
	api.UnimplementedPaymentServiceServer
}

func (inv *invoices) PayInvoice(ctx context.Context, request *api.PayInvoiceRequest) (*api.Empty, error) {
	invNr := request.GetInvNr()
	if _, exists := inv.pendingInvoices[invNr]; exists {
		err := inv.nats.Publish("log.invoicePayed", []byte(fmt.Sprintf("%d", request.GetInvNr())))
		if err != nil {
			log.Print("cannot publish invoicePayed\n")
		} else {
			fmt.Printf("Ivoice %d was payed\n", request.GetInvNr())
		}
		//fmt.Printf("Invoice %d was payed for in Payment Service. Amount: %d\n", invNr, inv.pendingInvoices[invNr])
	} else {
		fmt.Printf("Payment Service could not find invoice no. %d\n", invNr)
	}
	return &api.Empty{}, nil
}

func (inv *invoices) NewInvoice(ctx context.Context, request *api.NewInvoiceRequest) (*api.Empty, error) {
	sum := int32(0)
	invNr := request.OrderNr
	for article, quantity := range request.Articles {
		sum += quantity * prices[article]
	}

	if inv.pendingInvoices == nil {
		pendingInvoices := make(map[int32]int32)
		inv.pendingInvoices = pendingInvoices
	}

	inv.pendingInvoices[invNr] = sum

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

func (inv *invoices) CancelInvoice(ctx context.Context, request *api.CancelInvoiceRequest) (*api.Empty, error) {
	_, exists := inv.pendingInvoices[request.OrderId]
	if exists {
		delete(inv.pendingInvoices, request.OrderId)
		fmt.Printf("Invoice no. %d canceled.\n", request.OrderId)
	} else {
		fmt.Printf("Invoice no. %d does not exist.\n", request.OrderId)
	}
	return &api.Empty{}, nil
}

func (inv *invoices) PayCanceled(ctx context.Context, request *api.PayCanceldRequest) (*api.Empty, error) {
	_, exists := inv.pendingInvoices[request.OrderId]
	if exists {

		fmt.Printf(
			"Invoice no. %d canceled. Refund of %d was payed.\n",
			request.OrderId,
			inv.pendingInvoices[request.OrderId])
		delete(inv.pendingInvoices, request.OrderId)
	} else {
		fmt.Printf("Invoice no. %d does not exist.\n", request.OrderId)
	}
	return &api.Empty{}, nil
}

func (inv *invoices) OrderShipped(ctx context.Context, request *api.OrderShippedRequest) (*api.Empty, error) {
	invNr := request.OrderNr
	if _, exists := inv.pendingInvoices[invNr]; exists {
		delete(inv.pendingInvoices, invNr)
		fmt.Printf("Invoice %d was deleted in Payment Service.\n", invNr)
	} else {
		fmt.Printf("Payment Service could not find invoice no. %d", invNr)
	}
	return &api.Empty{}, nil
}

func main() {
	time.Sleep(5 * time.Second)
	flagHost := flag.String("host", "127.0.0.1", "address of payment service")
	flagPort := flag.String("port", "50054", "port of payment service")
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
