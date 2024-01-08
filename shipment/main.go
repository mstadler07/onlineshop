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
	"google.golang.org/grpc/credentials/insecure"

	"vss/semester/ob-23ws/blatt-2/blatt2-grp23.git/api"

	"google.golang.org/grpc"
)

var RedisClient *redis.Client

type shipmentServer struct {
	nats *nats.Conn
	api.UnimplementedShipmentServiceServer
}

var waiting map[int32]int32
var lastId int32

func (s *shipmentServer) ShipOrder(ctx context.Context, request *api.ShipOrderRequest) (*api.Empty, error) {

	newPaymentService, ctxPay, cancel, paymentConn := connectionPayment()
	_, err := newPaymentService.OrderShipped(ctxPay, &api.OrderShippedRequest{OrderNr: request.OrderNr})
	if err != nil {
		log.Fatalf("could not reach ShipmentService.RetoureReplacement: %v", err)
	}
	defer cancel()
	defer paymentConn.Close()

	fmt.Printf("Order No. %d shipped successfully\n", request.OrderNr)
	return &api.Empty{}, nil
}

func (s *shipmentServer) PayRefund(ctx context.Context, request *api.RetoureRefundRequest) (*api.Empty, error) {
	fmt.Printf("Customer %d wants refund for article no. %d.\n", request.CustomerID, request.ArtNr)
	newPaymentService, ctxPay, cancel, paymentConn := connectionPayment()
	_, err := newPaymentService.PayRefund(ctxPay, &api.PayRefundRequest{CustomerID: request.CustomerID, ArtNr: request.ArtNr})
	if err != nil {
		log.Fatalf("could not reach ShipmentService.RetoureReplacement: %v", err)
	}

	defer cancel()
	defer paymentConn.Close()

	return &api.Empty{}, nil
}

func (s *shipmentServer) RetoureReplacement(ctx context.Context, request *api.RetoureReplacementRequest) (*api.Empty, error) {
	waiting[lastId] = request.ArtNr
	fmt.Printf("Waiting for replacement of article no. %d. replacement id: %d\n", request.ArtNr, lastId)
	err := s.nats.Publish("log.replacements", []byte(fmt.Sprintf("%d,%d",
		lastId,
		request.ArtNr)))
	lastId += 1
	if err != nil {
		log.Print("cannot publish replacement event")
	}

	return &api.Empty{}, nil
}

func (s *shipmentServer) ShipReplacement(ctx context.Context, request *api.ReplacementReady) (*api.Empty, error) {
	_, exists := waiting[request.RetId]
	if exists {
		fmt.Printf("Replacement for item %d shipped, replacement id: %d .\n", waiting[request.RetId], request.RetId)
		delete(waiting, request.RetId)
	} else {
		fmt.Printf("Replacement ID %d not found!\n", request.RetId)
	}
	return &api.Empty{}, nil
}

func connectionPayment() (api.PaymentServiceClient, context.Context, context.CancelFunc, *grpc.ClientConn) {
	paymentAddress, err := RedisClient.Get(context.TODO(), "service:payment").Result()
	if err != nil {
		log.Fatalf("error while trying to get the result %v", err)
	}

	paymentConn, err := grpc.Dial(paymentAddress, grpc.WithTransportCredentials(insecure.NewCredentials()), grpc.WithBlock())
	if err != nil {
		log.Fatalf("did not connect: %v", err)
	}

	newPaymentService := api.NewPaymentServiceClient(paymentConn)

	ctx, cancel := context.WithTimeout(context.Background(), 13*time.Second)

	return newPaymentService, ctx, cancel, paymentConn
}

func main() {
	time.Sleep(5 * time.Second)
	flagHost := flag.String("host", "127.0.0.1", "address of shipment service")
	flagPort := flag.String("port", "50053", "port of shipment service")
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

	RedisClient = redis.NewClient(&redis.Options{
		Addr:     *flagRedis,
		Password: "",
	})

	lastId = 1
	waiting = make(map[int32]int32)

	go func() {
		for {
			serviceName := "service:shipment"
			RedisClient.Set(context.TODO(), serviceName, address, 15*time.Second)
			time.Sleep(10 * time.Second)
			//fmt.Printf("neu registriert %s \n", serviceName)
		}
	}()

	natsConnection, err := nats.Connect(*flagNATS)
	if err != nil {
		log.Fatal(err)
	}
	defer natsConnection.Close()

	api.RegisterShipmentServiceServer(s, &shipmentServer{nats: natsConnection})

	if err := s.Serve(lis); err != nil { // Serve() blockiert!!!
		log.Fatalf("failed to serve: %v", err)
	}

}
