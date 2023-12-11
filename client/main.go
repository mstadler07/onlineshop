package main
/*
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

		ctx, cancel := context.WithTimeout(context.Background(), 13*time.Second)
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

		time.Sleep(2 * time.Second)
	}

	newPaymentService, ctx, cancel, paymentConn := ConnectionPayment(redisDb)

	// Pay Invoice that exists
	_, err := newPaymentService.PayInvoice(ctx, &api.PayInvoiceRequest{InvNr: 1})
	if err != nil {
		log.Fatalf("could not reach PaymentService.PayInvoice: %v", err)
	}
	log.Printf("Order 1 asking for paying")
	time.Sleep(2 * time.Second)

	// Pay Invoice that does not exist
	_, err = newPaymentService.PayInvoice(ctx, &api.PayInvoiceRequest{InvNr: 8})
	if err != nil {
		log.Fatalf("could reach PaymentService.PayInvoice %v", err)
	}
	log.Printf("Order 1 asking for paying")

	defer cancel()
	defer paymentConn.Close()

	time.Sleep(2 * time.Second)

	//CANCEL ORDER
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

	ctxOr, cancel := context.WithTimeout(context.Background(), 13*time.Second)
	defer cancel()
	orderNr := 1
	_, err = newOrderService.CancelOrder(ctxOr, &api.CancelOrderRequest{
		OrderNr: int32(orderNr),
	})
	if err != nil {
		log.Fatalf("could not place CancelOrder with OrderService: %v", err)
	}
	log.Printf("Order %d gecancelt", orderNr)

	time.Sleep(2 * time.Second)

	//NEW ITEMS
	//Adresse des gRPC-Dienstes
	serviceAddressSupplier, err := redisDb.Get(context.TODO(), "service:supplier").Result()
	if err != nil {
		log.Fatalf("error while trying to get the result %v", err)
	}
	//Baut Verbindung zu einem gRPC-Dienst her
	clientConnSupplier, err := grpc.Dial(serviceAddressSupplier, grpc.WithTransportCredentials(insecure.NewCredentials()), grpc.WithBlock())
	if err != nil {
		log.Fatalf("did not connect: %v", err)
	}
	defer clientConn.Close()

	newSupplierService := api.NewSupplierServiceClient(clientConnSupplier)

	ctxSup, cancel := context.WithTimeout(context.Background(), 13*time.Second)
	defer cancel()
	newItems := make(map[int32]int32)
	newItems[1] = 2
	_, err = newSupplierService.NewItems(ctxSup, &api.NewItemsToSupplier{
		NewItems: newItems,
	})
	if err != nil {
		log.Fatalf("could not place NewItems with SupplierService: %v", err)
	}
	log.Printf("New Items ArtNr: %d amount %d", 1, 2)
	time.Sleep(2 * time.Second)
	delete(newItems, 1)
	newItems[2] = 3
	_, err = newSupplierService.NewItems(ctxSup, &api.NewItemsToSupplier{
		NewItems: newItems,
	})
	if err != nil {
		log.Fatalf("could not place NewItems with SupplierService: %v", err)
	}
	log.Printf("New Items ArtNr: %d amount %d", 2, 3)
	time.Sleep(2 * time.Second)
}

func ConnectionPayment(redisDb *redis.Client) (api.PaymentServiceClient, context.Context, context.CancelFunc, *grpc.ClientConn) {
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

func ConnectionShipment(redisDb *redis.Client) (api.ShipmentServiceClient, context.Context, context.CancelFunc, *grpc.ClientConn) {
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
*/