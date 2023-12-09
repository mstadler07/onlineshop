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

	newShipmentService, ctx, cancel, shipmentConn := connectionShipment(redisDb)

	_, err := newShipmentService.RetoureReplacement(ctx, &api.RetoureReplacementRequest{ArtNr: 3, CustomerID: 1})
	if err != nil {
		log.Fatalf("could not reach ShipmentService.RetoureReplacement: %v", err)
	}
	time.Sleep(500 * time.Millisecond)

	_, err = newShipmentService.RetoureReplacement(ctx, &api.RetoureReplacementRequest{ArtNr: 5, CustomerID: 3})
	if err != nil {
		log.Fatalf("could not reach ShipmentService.RetoureReplacement: %v", err)
	}
	time.Sleep(500 * time.Millisecond)

	_, err = newShipmentService.ShipReplacement(ctx, &api.ReplacementReady{RetId: 1})
	if err != nil {
		log.Fatalf("could not reach ShipmentService.RetoureReplacement: %v", err)
	}

	_, err = newShipmentService.PayRefund(ctx, &api.RetoureRefundRequest{ArtNr: 1, CustomerID: 1})
	if err != nil {
		log.Fatalf("could not reach ShipmentService.RetoureReplacement: %v", err)
	}

	defer cancel()
	defer shipmentConn.Close()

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
