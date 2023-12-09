package main

import (
	"context"
	"flag"
	"log"
	"time"

	"github.com/go-redis/redis/v8"

	"vss/semester/ob-23ws/blatt-2/blatt2-grp23.git/api"

	"google.golang.org/grpc"
	"google.golang.org/grpc/credentials/insecure"
)

func main() {
	flagRedis := flag.String("redis", "127.0.0.1:6379", "address and port of Redis server")
	flag.Parse()

	redisDb := redis.NewClient(&redis.Options{
		Addr:     *flagRedis,
		Password: "",
	})

	loops := 3
	for i := 0; i < loops; i++ {

		//Adresse des gRPC-Dienstes
		serviceAddress, err := redisDb.Get(context.TODO(), "service:order").Result()
		if err != nil {
			log.Fatalf("error while trying to get the result %v", err)
		}
		//Baut Verbindung zu einem gRPC-Dienst her
		clientConn, err := grpc.Dial(serviceAddress, grpc.WithTransportCredentials(insecure.NewCredentials()), grpc.WithBlock())
		if err != nil {
			log.Fatalf("did not connect: %v", err)
		}
		defer clientConn.Close()

		newOrderService := api.NewOrderServiceClient(clientConn)

		ctx, cancel := context.WithTimeout(context.Background(), time.Second)
		defer cancel()

		einkaufszettel := make(map[int32]int32)
		einkaufszettel[int32(1*i)] = int32(i + 1)

		_, err = newOrderService.NewOrder(ctx, &api.NewOrderRequest{
			CustomerID:     int32(i + 1),
			ArticlesOrders: einkaufszettel,
		})
		if err != nil {
			log.Fatalf("could not place NewOrder with OrderService: %v", err)
		}
		log.Printf("Order aufgegeben")

		time.Sleep(500 * time.Millisecond)
	}

	newPaymentService, ctx, cancel, paymentConn := connectionPayment(redisDb)

	// Pay Invoice that exists
	_, err := newPaymentService.PayInvoice(ctx, &api.PayInvoiceRequest{InvNr: 1})
	if err != nil {
		log.Fatalf("could not reach PaymentService.PayInvoice: %v", err)
	}
	log.Printf("Order 1 canceled")
	time.Sleep(500 * time.Millisecond)

	// Pay Invoice that does not exist
	_, err = newPaymentService.PayInvoice(ctx, &api.PayInvoiceRequest{InvNr: 8})
	if err != nil {
		log.Fatalf("could reach PaymentService.PayInvoice %v", err)
	}
	log.Printf("Order 8 canceled")

	defer cancel()
	defer paymentConn.Close()
}

func connectionPayment(redisDb *redis.Client) (api.PaymentServiceClient, context.Context, context.CancelFunc, *grpc.ClientConn) {
	paymentAddress, err := redisDb.Get(context.TODO(), "service:payment").Result()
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
