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

	//newShipmentService, ctx, cancel, shipmentConn := connectionShipment(redisDb)
	newPaymentService, ctx, cancel, paymentConn := connectionPayment(redisDb)

	_, err := newPaymentService.NewInvoice(ctx, &api.NewInvoiceRequest{OrderNr: 1, Articles: map[int32]int32{1: 3, 2: 4}})
	if err != nil {
		log.Fatalf("could not reach PaymenttService.NewInvoice: %v", err)
	}
	time.Sleep(500 * time.Millisecond)

	_, err = newPaymentService.PayCanceled(ctx, &api.PayCancledRequest{OrderId: 1})
	if err != nil {
		log.Fatalf("could not reach PaymenttService.NewInvoice: %v", err)
	}
	time.Sleep(2500 * time.Millisecond)

	//_, err = newPaymentService.NewInvoice(ctx, &api.NewInvoiceRequest{OrderNr: 2, Articles: map[int32]int32{2: 1}})
	//if err != nil {
	//	log.Fatalf("could not reach PaymenttService.NewInvoice: %v", err)
	//}
	//time.Sleep(500 * time.Millisecond)
	//
	//_, err = newPaymentService.CancelInvoice(ctx, &api.CancleInvoiceRequest{OrderId: 2})
	//if err != nil {
	//	log.Fatalf("could not reach PaymenttService.NewInvoice: %v", err)
	//}
	//time.Sleep(2500 * time.Millisecond)

	//_, err = newPaymentService.NewInvoice(ctx, &api.NewInvoiceRequest{OrderNr: 2, Articles: map[int32]int32{1: 1, 2: 3}})
	//if err != nil {
	//	log.Fatalf("could not reach PaymenttService.NewInvoice: %v", err)
	//}
	//time.Sleep(500 * time.Millisecond)
	//
	//_, err = newShipmentService.ShipOrder(ctx, &api.ShipOrderRequest{OrderNr: 2, CustomerId: 1})
	//if err != nil {
	//	log.Fatalf("could not reach PaymenttService.NewInvoice: %v", err)
	//}
	//time.Sleep(2500 * time.Millisecond)

	_, err = newPaymentService.NewInvoice(ctx, &api.NewInvoiceRequest{OrderNr: 3, Articles: map[int32]int32{1: 2}})
	if err != nil {
		log.Fatalf("could not reach PaymenttService.NewInvoice: %v", err)
	}
	time.Sleep(500 * time.Millisecond)

	_, err = newPaymentService.CancelInvoice(ctx, &api.CancleInvoiceRequest{OrderId: 3})
	if err != nil {
		log.Fatalf("could not reach PaymenttService.NewInvoice: %v", err)
	}
	time.Sleep(2500 * time.Millisecond)

	//_, err = newShipmentService.RetoureReplacement(ctx, &api.RetoureReplacementRequest{ArtNr: 5, CustomerID: 3})
	//if err != nil {
	//	log.Fatalf("could not reach ShipmentService.RetoureReplacement: %v", err)
	//}
	//time.Sleep(1500 * time.Millisecond)
	//
	//_, err = newShipmentService.ShipReplacement(ctx, &api.ReplacementReady{RetId: 1})
	//if err != nil {
	//	log.Fatalf("could not reach ShipmentService.ShipReplacement: %v", err)
	//}
	//time.Sleep(1500 * time.Millisecond)
	//
	//_, err = newShipmentService.PayRefund(ctx, &api.RetoureRefundRequest{ArtNr: 1, CustomerID: 1})
	//if err != nil {
	//	log.Fatalf("could not reach ShipmentService.PayRefund: %v", err)
	//}
	//time.Sleep(1500 * time.Millisecond)

	defer cancel()
	//defer shipmentConn.Close()
	defer paymentConn.Close()

}

func connectionShipment(redisDb *redis.Client) (api.ShipmentServiceClient, context.Context, context.CancelFunc, *grpc.ClientConn) {
	shipmentAddr, err := redisDb.Get(context.TODO(), "service:shipment").Result()
	if err != nil {
		log.Fatalf("error while trying to get the result %v", err)
	}

	shipmentConnection, err := grpc.Dial(
		shipmentAddr,
		grpc.WithTransportCredentials(insecure.NewCredentials()),
		grpc.WithBlock())
	if err != nil {
		log.Fatalf("did not connect: %v", err)
	}

	newShipmentService := api.NewShipmentServiceClient(shipmentConnection)

	ctx, cancel := context.WithTimeout(context.Background(), 10*time.Second)

	return newShipmentService, ctx, cancel, shipmentConnection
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
