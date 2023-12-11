package main
/*
import (
	"context"
	"flag"
	"github.com/go-redis/redis/v8"
	"google.golang.org/grpc"
	"google.golang.org/grpc/credentials/insecure"
	"log"
	"time"
	"vss/semester/ob-23ws/blatt-2/blatt2-grp23.git/api"
)

func main() {
	flagRedis := flag.String("redis", "127.0.0.1:6379", "address and port of Redis server")
	flag.Parse()

	redisDb := redis.NewClient(&redis.Options{
		Addr:     *flagRedis,
		Password: "",
	})

	newPaymentService, ctx, cancel, paymentConn := ConnectionPayment_2(redisDb)

	// Pay Invoice that exists
	_, err := newPaymentService.NewInvoice(ctx, &api.NewInvoiceRequest{OrderNr: 1})
	if err != nil {
		log.Fatalf("could not reach PaymentService.PayInvoice: %v", err)
	}
	log.Printf("Order 1 asking for paying")
	time.Sleep(2 * time.Second)

	// Pay Invoice that exists
	_, err = newPaymentService.PayInvoice(ctx, &api.PayInvoiceRequest{InvNr: 1})
	if err != nil {
		log.Fatalf("could not reach PaymentService.PayInvoice: %v", err)
	}
	log.Printf("Order 1 asking for paying")
	time.Sleep(2 * time.Second)

	defer cancel()
	defer paymentConn.Close()
}

func ConnectionPayment_2(redisDb *redis.Client) (api.PaymentServiceClient, context.Context, context.CancelFunc, *grpc.ClientConn) {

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
*/