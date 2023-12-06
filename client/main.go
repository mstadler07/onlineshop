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

	loops := 3
	for i := 0; i < loops; i++ {
		serviceAddress, err := redisDb.Get(context.TODO(), "service:order").Result()
		if err != nil {
			log.Fatalf("error while trying to get the result %v", err)
		}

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

		fmt.Print("sleeping...")
		time.Sleep(500 * time.Millisecond)
		fmt.Println("awake")
	}

	//// Connection to Payment Service
	//paymentAddress, err := redisDb.Get(context.TODO(), "service:order").Result()
	//if err != nil {
	//	log.Fatalf("error while trying to get the result %v", err)
	//}
	//
	//paymentConn, err := grpc.Dial(paymentAddress, grpc.WithTransportCredentials(insecure.NewCredentials()), grpc.WithBlock())
	//if err != nil {
	//	log.Fatalf("did not connect: %v", err)
	//}
	//
	//newPaymentService := api.NewPaymentServiceClient(paymentConn)
	//
	//defer paymentConn.Close()
	//
	//// Pay Invoice that exists
	//_, err = newPaymentService.PayInvoice(ctx, &api.PayInvoiceRequest{InvNr: 1})
	//if err != nil {
	//	log.Fatalf("could reach PaymentService.PayInvoice %v", err)
	//}
	//
	//time.Sleep(3 * time.Second)
	//
	//// Pay Invoice that does not exist
	//_, err = newPaymentService.PayInvoice(ctx, &api.PayInvoiceRequest{InvNr: 8})
	//if err != nil {
	//	log.Fatalf("could reach PaymentService.PayInvoice %v", err)
	//}
}
