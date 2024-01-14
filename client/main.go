package main

import (
	"context"
	"flag"
	"log"
	"os"
	"time"

	"github.com/go-redis/redis/v8"
	"github.com/nats-io/nats.go"

	"vss/semester/ob-23ws/blatt-2/blatt2-grp23.git/api"

	"google.golang.org/grpc"
	"google.golang.org/grpc/credentials/insecure"
)

var (
	ErrorLogger *log.Logger
	InfoLogger  *log.Logger
)

func main() {
	InfoLogger = log.New(os.Stdout, "[INFO]", log.Ltime)
	ErrorLogger = log.New(os.Stdout, "[ERROR]", log.Ltime|log.Lshortfile)
	flagRedis := flag.String("redis", "127.0.0.1:6379", "address and port of Redis server")
	flagUseCase := flag.Int("useCase", 1, "use case that should be run")
	flagNats := flag.String("nats", "127.0.0.1:4222", "address and port of NATS server")
	flag.Parse()

	switch *flagUseCase {
	case 1:
		{

			nc, err := nats.Connect(*flagNats)
			if err != nil {
				ErrorLogger.Fatal(err)
			}
			defer nc.Close()
			redisDb := redis.NewClient(&redis.Options{
				Addr:     *flagRedis,
				Password: "",
			})

			time.Sleep(5 * time.Second)
			//NEUE ARTIKEL
			//ARTIKEL 1 MENGE 4
			//Adresse des gRPC-Dienstes
			serviceAddressSupplier, err := redisDb.Get(context.TODO(), "service:supplier").Result()
			if err != nil {
				ErrorLogger.Fatalf("error while trying to get the result %v", err)
			}
			//Baut Verbindung zu einem gRPC-Dienst her
			clientConnSupplier, err := grpc.Dial(serviceAddressSupplier, grpc.WithTransportCredentials(insecure.NewCredentials()), grpc.WithBlock())
			if err != nil {
				ErrorLogger.Fatalf("did not connect: %v", err)
			}
			defer clientConnSupplier.Close()

			newSupplierService := api.NewSupplierServiceClient(clientConnSupplier)

			ctxSup, cancel := context.WithTimeout(context.Background(), 20*time.Second)
			defer cancel()
			newItems := make(map[int32]int32)
			newItems[1] = 4
			_, err = newSupplierService.NewItems(ctxSup, &api.NewItemsToSupplier{
				NewItems: newItems,
			})
			if err != nil {
				ErrorLogger.Fatalf("could not place NewItems with SupplierService: %v", err)
			}
			InfoLogger.Printf("Neuer Artikel 1 mit Menge 4 an Supplier")

			time.Sleep(2 * time.Second)
			delete(newItems, 1)

			//Adresse des gRPC-Dienstes
			serviceAddress, err := redisDb.Get(context.TODO(), "service:order").Result()
			if err != nil {
				ErrorLogger.Fatalf("error while trying to get the result %v", err)
			}
			//Baut Verbindung zu einem gRPC-Dienst her
			clientConn, err := grpc.Dial(serviceAddress, grpc.WithTransportCredentials(insecure.NewCredentials()), grpc.WithBlock())
			if err != nil {
				ErrorLogger.Fatalf("did not connect: %v", err)
			}
			defer clientConn.Close()

			newOrderService := api.NewOrderServiceClient(clientConn)

			ctx, cancel := context.WithTimeout(context.Background(), 13*time.Second)
			defer cancel()

			einkaufszettel := make(map[int32]int32)
			einkaufszettel[int32(1)] = int32(2)

			_, err = newOrderService.NewOrder(ctx, &api.NewOrderRequest{
				CustomerID:     int32(2),
				ArticlesOrders: einkaufszettel,
			})
			if err != nil {
				ErrorLogger.Fatalf("could not place NewOrder with OrderService: %v", err)
			}
			InfoLogger.Printf("Bestellung von Customer 1 aufgegeben")

			time.Sleep(2 * time.Second)

			newPaymentService, ctx, cancel, paymentConn := ConnectionPayment(redisDb)

			// Pay Invoice that exists
			_, errPay := newPaymentService.PayInvoice(ctx, &api.PayInvoiceRequest{InvNr: 1})
			if errPay != nil {
				ErrorLogger.Fatalf("could not reach PaymentService.PayInvoice: %v", err)
			}
			InfoLogger.Printf("Order wird bezahlt")
			time.Sleep(2 * time.Second)

			defer cancel()
			defer paymentConn.Close()
		}
	case 2:
		{
			nc, err := nats.Connect(*flagNats)
			if err != nil {
				ErrorLogger.Fatal(err)
			}
			defer nc.Close()
			redisDb := redis.NewClient(&redis.Options{
				Addr:     *flagRedis,
				Password: "",
			})

			time.Sleep(5 * time.Second)

				serviceAddressSupplier, err := redisDb.Get(context.TODO(), "service:supplier").Result()
			if err != nil {
				ErrorLogger.Fatalf("error while trying to get the result %v", err)
			}
			//Baut Verbindung zu einem gRPC-Dienst her
			clientConnSupplier, err := grpc.Dial(serviceAddressSupplier, grpc.WithTransportCredentials(insecure.NewCredentials()), grpc.WithBlock())
			if err != nil {
				ErrorLogger.Fatalf("did not connect: %v", err)
			}
			defer clientConnSupplier.Close()

			newSupplierService := api.NewSupplierServiceClient(clientConnSupplier)

			ctxSup, cancel := context.WithTimeout(context.Background(), 13*time.Second)
			defer cancel()
			newItems := make(map[int32]int32)
			newItems[0] = 1
			_, err = newSupplierService.NewItems(ctxSup, &api.NewItemsToSupplier{
				NewItems: newItems,
			})
			if err != nil {
				ErrorLogger.Fatalf("could not place NewItems with SupplierService: %v", err)
			}

			
			//Adresse des gRPC-Dienstes
			serviceAddress, err := redisDb.Get(context.TODO(), "service:order").Result()
			if err != nil {
				ErrorLogger.Fatalf("error while trying to get the result %v", err)
			}
			//Baut Verbindung zu einem gRPC-Dienst her
			clientConn, err := grpc.Dial(serviceAddress, grpc.WithTransportCredentials(insecure.NewCredentials()), grpc.WithBlock())
			if err != nil {
				ErrorLogger.Fatalf("did not connect: %v", err)
			}
			defer clientConn.Close()

			newOrderService := api.NewOrderServiceClient(clientConn)

			ctx, cancel := context.WithTimeout(context.Background(), 13*time.Second)
			defer cancel()

			einkaufszettel := make(map[int32]int32)
			einkaufszettel[0] = 1
			einkaufszettel[1] = 2
			einkaufszettel[2] = 3
			_, err = newOrderService.NewOrder(ctx, &api.NewOrderRequest{
				CustomerID:     int32(3),
				ArticlesOrders: einkaufszettel,
			})
			if err != nil {
				ErrorLogger.Fatalf("could not place NewOrder with OrderService: %v", err)
			}
			InfoLogger.Printf("Bestellung mit 3 Produkten aufgegeben")

			time.Sleep(2 * time.Second)

			//ARTIKEL 0 WIRD MIT MENGE 1 AUFGEFÜLLT
			//ARTIKEL 2 WIRD MIT MENGE 3 AUFGEFÜLLT
			//DAMIT ORDER 3 GESCHICKT WERDEN KANN
			serviceAddressSupplier, err = redisDb.Get(context.TODO(), "service:supplier").Result()
			if err != nil {
				ErrorLogger.Fatalf("error while trying to get the result %v", err)
			}
			//Baut Verbindung zu einem gRPC-Dienst her
			clientConnSupplier, err = grpc.Dial(serviceAddressSupplier, grpc.WithTransportCredentials(insecure.NewCredentials()), grpc.WithBlock())
			if err != nil {
				ErrorLogger.Fatalf("did not connect: %v", err)
			}
			defer clientConnSupplier.Close()

			newSupplierService = api.NewSupplierServiceClient(clientConnSupplier)

			ctxSup, cancel = context.WithTimeout(context.Background(), 13*time.Second)
			defer cancel()
			newItems = make(map[int32]int32)
			newItems[1] = 2
			_, err = newSupplierService.NewItems(ctxSup, &api.NewItemsToSupplier{
				NewItems: newItems,
			})
			if err != nil {
				ErrorLogger.Fatalf("could not place NewItems with SupplierService: %v", err)
			}
			InfoLogger.Printf("Artikel 0 wird mit Menge 1 aufgefüllt")
			newItems[2] = 3
			_, err = newSupplierService.NewItems(ctxSup, &api.NewItemsToSupplier{
				NewItems: newItems,
			})
			if err != nil {
				ErrorLogger.Fatalf("could not place NewItems with SupplierService: %v", err)
			}
			InfoLogger.Printf("Artikel 2 wird mit Menge 3 aufgefüllt")

			newPaymentService, ctx, cancel, paymentConn := ConnectionPayment(redisDb)

			// Pay Invoice that exists
			_, errPay := newPaymentService.PayInvoice(ctx, &api.PayInvoiceRequest{InvNr: 1})
			if errPay != nil {
				ErrorLogger.Fatalf("could not reach PaymentService.PayInvoice: %v", err)
			}
			InfoLogger.Printf("Order wird bezahlt")
			time.Sleep(2 * time.Second)

			defer cancel()
			defer paymentConn.Close()
		}
	case 3:
		{
			nc, err := nats.Connect(*flagNats)
			if err != nil {
				ErrorLogger.Fatal(err)
			}
			defer nc.Close()
			redisDb := redis.NewClient(&redis.Options{
				Addr:     *flagRedis,
				Password: "",
			})

			time.Sleep(5 * time.Second)

			//Adresse des gRPC-Dienstes
			serviceAddress, err := redisDb.Get(context.TODO(), "service:order").Result()
			if err != nil {
				ErrorLogger.Fatalf("error while trying to get the result %v", err)
			}
			//Baut Verbindung zu einem gRPC-Dienst her
			clientConn, err := grpc.Dial(serviceAddress, grpc.WithTransportCredentials(insecure.NewCredentials()), grpc.WithBlock())
			if err != nil {
				ErrorLogger.Fatalf("did not connect: %v", err)
			}
			defer clientConn.Close()

			newOrderService := api.NewOrderServiceClient(clientConn)

			ctx, cancel := context.WithTimeout(context.Background(), 13*time.Second)
			defer cancel()

			einkaufszettel := make(map[int32]int32)
			einkaufszettel[int32(3)] = int32(1)

			_, err = newOrderService.NewOrder(ctx, &api.NewOrderRequest{
				CustomerID:     int32(1),
				ArticlesOrders: einkaufszettel,
			})
			if err != nil {
				ErrorLogger.Fatalf("could not place NewOrder with OrderService: %v", err)
			}
			InfoLogger.Printf("Order zum Stonieren aufgegeben")

			time.Sleep(2 * time.Second)

			//CANCEL ORDER 1
			//Adresse des gRPC-Dienstes
			serviceAddress, err = redisDb.Get(context.TODO(), "service:order").Result()
			if err != nil {
				ErrorLogger.Fatalf("error while trying to get the result %v", err)
			}
			//Baut Verbindung zu einem gRPC-Dienst her
			clientConn, err = grpc.Dial(serviceAddress, grpc.WithTransportCredentials(insecure.NewCredentials()), grpc.WithBlock())
			if err != nil {
				ErrorLogger.Fatalf("did not connect: %v", err)
			}
			defer clientConn.Close()

			newOrderService = api.NewOrderServiceClient(clientConn)

			ctxOr, cancel := context.WithTimeout(context.Background(), 13*time.Second)
			defer cancel()
			orderNr := 1
			_, err = newOrderService.CancelOrder(ctxOr, &api.CancelOrderRequest{
				OrderNr: int32(orderNr),
			})
			if err != nil {
				ErrorLogger.Fatalf("could not place CancelOrder with OrderService: %v", err)
			}
			InfoLogger.Printf("Order %d gecancelt", orderNr)

			time.Sleep(2 * time.Second)

			defer clientConn.Close()
		}
	case 4:
		{
			nc, err := nats.Connect(*flagNats)
			if err != nil {
				ErrorLogger.Fatal(err)
			}
			defer nc.Close()
			redisDb := redis.NewClient(&redis.Options{
				Addr:     *flagRedis,
				Password: "",
			})
			serviceAddressSupplier, err := redisDb.Get(context.TODO(), "service:supplier").Result()
			if err != nil {
				ErrorLogger.Fatalf("error while trying to get the result %v", err)
			}

			time.Sleep(5 * time.Second)
			//Baut Verbindung zu einem gRPC-Dienst her
			clientConnSupplier, err := grpc.Dial(serviceAddressSupplier, grpc.WithTransportCredentials(insecure.NewCredentials()), grpc.WithBlock())
			if err != nil {
				ErrorLogger.Fatalf("did not connect: %v", err)
			}
			defer clientConnSupplier.Close()

			newSupplierService := api.NewSupplierServiceClient(clientConnSupplier)

			ctxSup, cancel := context.WithTimeout(context.Background(), 20*time.Second)
			defer cancel()
			newItems := make(map[int32]int32)
			newItems[1] = 4
			_, err = newSupplierService.NewItems(ctxSup, &api.NewItemsToSupplier{
				NewItems: newItems,
			})
			if err != nil {
				ErrorLogger.Fatalf("could not place NewItems with SupplierService: %v", err)
			}
			InfoLogger.Printf("Neuer Artikel 1 mit Menge 4 an Supplier")

			time.Sleep(2 * time.Second)
			delete(newItems, 1)

			//Adresse des gRPC-Dienstes
			serviceAddress, err := redisDb.Get(context.TODO(), "service:order").Result()
			if err != nil {
				ErrorLogger.Fatalf("error while trying to get the result %v", err)
			}
			//Baut Verbindung zu einem gRPC-Dienst her
			clientConn, err := grpc.Dial(serviceAddress, grpc.WithTransportCredentials(insecure.NewCredentials()), grpc.WithBlock())
			if err != nil {
				ErrorLogger.Fatalf("did not connect: %v", err)
			}
			defer clientConn.Close()

			newOrderService := api.NewOrderServiceClient(clientConn)

			ctx, cancel := context.WithTimeout(context.Background(), 13*time.Second)
			defer cancel()

			einkaufszettel := make(map[int32]int32)
			einkaufszettel[0] = 1
			einkaufszettel[1] = 2
			einkaufszettel[2] = 3
			_, err = newOrderService.NewOrder(ctx, &api.NewOrderRequest{
				CustomerID:     int32(3),
				ArticlesOrders: einkaufszettel,
			})
			if err != nil {
				ErrorLogger.Fatalf("could not place NewOrder with OrderService: %v", err)
			}
			InfoLogger.Printf("Customer 3 gibt Bestellung auf")

			time.Sleep(2 * time.Second)

			//ARTIKEL 0 WIRD MIT MENGE 1 AUFGEFÜLLT
			//ARTIKEL 2 WIRD MIT MENGE 3 AUFGEFÜLLT
			//DAMIT ORDER 3 GESCHICKT WERDEN KANN
			serviceAddressSupplier, err = redisDb.Get(context.TODO(), "service:supplier").Result()
			if err != nil {
				ErrorLogger.Fatalf("error while trying to get the result %v", err)
			}
			//Baut Verbindung zu einem gRPC-Dienst her
			clientConnSupplier, err = grpc.Dial(serviceAddressSupplier, grpc.WithTransportCredentials(insecure.NewCredentials()), grpc.WithBlock())
			if err != nil {
				ErrorLogger.Fatalf("did not connect: %v", err)
			}
			defer clientConnSupplier.Close()

			newSupplierService = api.NewSupplierServiceClient(clientConnSupplier)

			ctxSup, cancel = context.WithTimeout(context.Background(), 13*time.Second)
			defer cancel()
			newItems = make(map[int32]int32)
			newItems[0] = 1
			_, err = newSupplierService.NewItems(ctxSup, &api.NewItemsToSupplier{
				NewItems: newItems,
			})
			if err != nil {
				ErrorLogger.Fatalf("could not place NewItems with SupplierService: %v", err)
			}
			InfoLogger.Printf("Artikel 0 wird mit Menge 1 aufgefüllt")
			newItems[2] = 4
			_, err = newSupplierService.NewItems(ctxSup, &api.NewItemsToSupplier{
				NewItems: newItems,
			})
			if err != nil {
				ErrorLogger.Fatalf("could not place NewItems with SupplierService: %v", err)
			}
			InfoLogger.Printf("Artikel 2 wird mit Menge 3 aufgefüllt")

			newPaymentService, ctx, cancel, paymentConn := ConnectionPayment(redisDb)

			// Pay Invoice that exists
			_, errPay := newPaymentService.PayInvoice(ctx, &api.PayInvoiceRequest{InvNr: 1})
			if errPay != nil {
				ErrorLogger.Fatalf("could not reach PaymentService.PayInvoice: %v", err)
			}
			InfoLogger.Printf("Order 1 wird bezahlt")
			time.Sleep(2 * time.Second)

			defer cancel()
			defer paymentConn.Close()

			//GET REFUND
			shipmentAddr, err := redisDb.Get(context.TODO(), "service:shipment").Result()
			if err != nil {
				ErrorLogger.Fatalf("error while trying to get the result %v", err)
			}

			shipmentConn, err := grpc.Dial(shipmentAddr, grpc.WithTransportCredentials(insecure.NewCredentials()), grpc.WithBlock())
			if err != nil {
				ErrorLogger.Fatalf("did not connect: %v", err)
			}

			newShipmentService := api.NewShipmentServiceClient(shipmentConn)

			ctxSh, cancel := context.WithTimeout(context.Background(), 13*time.Second)
			defer cancel()
			artNr := 2
			customerId := 3

			_, err = newShipmentService.RetoureReplacement(ctxSh, &api.RetoureReplacementRequest{
				ArtNr:      int32(artNr),
				CustomerID: int32(customerId),
			})
			if err != nil {
				ErrorLogger.Fatalf("could not place PayRefund with Shipment: %v", err)
			}
			InfoLogger.Printf("Customer 3 will Ersatz für Artikel 2")
			time.Sleep(2 * time.Second)
		}
	case 5:
		{

			nc, err := nats.Connect(*flagNats)
			if err != nil {
				ErrorLogger.Fatal(err)
			}
			defer nc.Close()
			redisDb := redis.NewClient(&redis.Options{
				Addr:     *flagRedis,
				Password: "",
			})

			time.Sleep(5 * time.Second)
			//Adresse des gRPC-Dienstes
			serviceAddress, err := redisDb.Get(context.TODO(), "service:order").Result()
			if err != nil {
				ErrorLogger.Fatalf("error while trying to get the result %v", err)
			}
			//Baut Verbindung zu einem gRPC-Dienst her
			clientConn, err := grpc.Dial(serviceAddress, grpc.WithTransportCredentials(insecure.NewCredentials()), grpc.WithBlock())
			if err != nil {
				ErrorLogger.Fatalf("did not connect: %v", err)
			}
			defer clientConn.Close()

			newOrderService := api.NewOrderServiceClient(clientConn)

			ctx, cancel := context.WithTimeout(context.Background(), 13*time.Second)
			defer cancel()

			einkaufszettel := make(map[int32]int32)
			einkaufszettel[0] = 1
			einkaufszettel[1] = 2
			einkaufszettel[2] = 3

			_, err = newOrderService.NewOrder(ctx, &api.NewOrderRequest{
				CustomerID:     int32(3),
				ArticlesOrders: einkaufszettel,
			})
			if err != nil {
				ErrorLogger.Fatalf("could not place NewOrder with OrderService: %v", err)
			}
			InfoLogger.Printf("Order aufgegeben")

			time.Sleep(2 * time.Second)

			//ARTIKEL 0 WIRD MIT MENGE 1 AUFGEFÜLLT
			//ARTIKEL 2 WIRD MIT MENGE 3 AUFGEFÜLLT
			//DAMIT ORDER 3 GESCHICKT WERDEN KANN
			serviceAddressSupplier, err := redisDb.Get(context.TODO(), "service:supplier").Result()
			if err != nil {
				ErrorLogger.Fatalf("error while trying to get the result %v", err)
			}
			//Baut Verbindung zu einem gRPC-Dienst her
			clientConnSupplier, err := grpc.Dial(serviceAddressSupplier, grpc.WithTransportCredentials(insecure.NewCredentials()), grpc.WithBlock())
			if err != nil {
				ErrorLogger.Fatalf("did not connect: %v", err)
			}
			defer clientConnSupplier.Close()

			newSupplierService := api.NewSupplierServiceClient(clientConnSupplier)

			ctxSup, cancel := context.WithTimeout(context.Background(), 13*time.Second)
			defer cancel()
			newItems := make(map[int32]int32)
			newItems[0] = 1
			_, err = newSupplierService.NewItems(ctxSup, &api.NewItemsToSupplier{
				NewItems: newItems,
			})
			if err != nil {
				ErrorLogger.Fatalf("could not place NewItems with SupplierService: %v", err)
			}
			InfoLogger.Printf("Artikel 0 mit 1 aufgefüllt")
			newItems[2] = 3
			_, err = newSupplierService.NewItems(ctxSup, &api.NewItemsToSupplier{
				NewItems: newItems,
			})
			if err != nil {
				ErrorLogger.Fatalf("could not place NewItems with SupplierService: %v", err)
			}
			InfoLogger.Printf("Artikel 2 mit 3 aufgefüllt")

			//PAY REFUND
			shipmentAddr, err := redisDb.Get(context.TODO(), "service:shipment").Result()
			if err != nil {
				ErrorLogger.Fatalf("error while trying to get the result %v", err)
			}
			//Baut Verbindung zu einem gRPC-Dienst her
			shipmentConn, err := grpc.Dial(shipmentAddr, grpc.WithTransportCredentials(insecure.NewCredentials()), grpc.WithBlock())
			if err != nil {
				ErrorLogger.Fatalf("did not connect: %v", err)
			}

			newShipmentService := api.NewShipmentServiceClient(shipmentConn)

			ctxSh, cancel := context.WithTimeout(context.Background(), 13*time.Second)
			defer cancel()
			artNr := 2
			customerId := 3
			_, err = newShipmentService.PayRefund(ctxSh, &api.RetoureRefundRequest{
				ArtNr:      int32(artNr),
				CustomerID: int32(customerId),
			})
			if err != nil {
				ErrorLogger.Fatalf("could not place PayRefund with Shipment: %v", err)
			}
			InfoLogger.Printf("Order %d pay refund", 3)
			time.Sleep(2 * time.Second)
		}
	}
}

func ConnectionPayment(redisDb *redis.Client) (api.PaymentServiceClient, context.Context, context.CancelFunc, *grpc.ClientConn) {
	paymentAddress, err := redisDb.Get(context.TODO(), "service:payment").Result()
	if err != nil {
		ErrorLogger.Fatalf("error while trying to get the result %v", err)
	}

	paymentConn, err := grpc.Dial(paymentAddress, grpc.WithTransportCredentials(insecure.NewCredentials()), grpc.WithBlock())
	if err != nil {
		ErrorLogger.Fatalf("did not connect: %v", err)
	}

	newPaymentService := api.NewPaymentServiceClient(paymentConn)

	ctx, cancel := context.WithTimeout(context.Background(), 13*time.Second)

	return newPaymentService, ctx, cancel, paymentConn
}

func ConnectionShipment(redisDb *redis.Client) (api.ShipmentServiceClient, context.Context, context.CancelFunc, *grpc.ClientConn) {
	shipmentAddr, err := redisDb.Get(context.TODO(), "service:shipment").Result()
	if err != nil {
		ErrorLogger.Fatalf("error while trying to get the result %v", err)
	}

	shipmentConnection, err := grpc.Dial(
		shipmentAddr,
		grpc.WithTransportCredentials(insecure.NewCredentials()),
		grpc.WithBlock())
	if err != nil {
		ErrorLogger.Fatalf("did not connect: %v", err)
	}

	newShipmentService := api.NewShipmentServiceClient(shipmentConnection)

	ctx, cancel := context.WithTimeout(context.Background(), 10*time.Second)

	return newShipmentService, ctx, cancel, shipmentConnection
}
