package main

import (
	"context"
	"flag"
	"fmt"
	"log"
	"net"
	"strconv"
	"time"

	"github.com/go-redis/redis/v8"
	"github.com/nats-io/nats.go"

	"vss/semester/ob-23ws/blatt-2/blatt2-grp23.git/api"

	"google.golang.org/grpc"
	"google.golang.org/grpc/credentials/insecure"
)

var RedisClient *redis.Client
var lastOrderNr int32 = 0
var OrderStatus map[int32]orderInfo

type orderInfo struct {
	Complete  bool
	Payed     bool
	CID       int32
	OrderList map[int32]int32
}

type orders struct {
	nats *nats.Conn
	api.UnimplementedOrderServiceServer
}

func (orders *orders) NewOrder(ctx context.Context, request *api.NewOrderRequest) (*api.Empty, error) {
	customerId := getCID(request.CustomerID)

	// add order to orders
	newOrderNr := lastOrderNr + 1
	newOrderInfo := orderInfo{
		Complete:  false,
		Payed:     false,
		CID:       customerId,
		OrderList: request.ArticlesOrders,
	}
	if OrderStatus == nil {
		newOrderStatusMap := make(map[int32]orderInfo)
		OrderStatus = newOrderStatusMap
	}
	OrderStatus[newOrderNr] = newOrderInfo
	fmt.Print("[CURRENT ORDERS]\n")
	for orderNr, orderInfo := range OrderStatus {
		for article, amount := range orderInfo.OrderList {
			if orderInfo.Complete && orderInfo.Payed {
				fmt.Printf("Customer %d has Order %d, which is payed and complete with article %d and amount %d\n", orderInfo.CID, orderNr, article, amount)
			} else if !orderInfo.Complete && orderInfo.Payed {
				fmt.Printf("Customer %d has Order %d, which is payed and not complete with article %d and amount %d\n", orderInfo.CID, orderNr, article, amount)
			} else if orderInfo.Complete && !orderInfo.Payed {
				fmt.Printf("Customer %d has Order %d, which is not payed and complete with article %d and amount %d\n", orderInfo.CID, orderNr, article, amount)
			} else {
				fmt.Printf("Customer %d has Order %d, which is not payed and not complete with article %d and amount %d\n", orderInfo.CID, orderNr, article, amount)
			}
		}
	}

	// NewInvoice to paymentService
	_, errNewInvoice := newInvoice(newOrderNr, request.ArticlesOrders)
	if errNewInvoice != nil {
		log.Fatalf("could not reach PaymentService.NewInvoice: %v", errNewInvoice)
	}

	// NewInvoice to paymentService
	_, errNewOrder := newOrder(newOrderNr, request.ArticlesOrders)
	if errNewOrder != nil {
		log.Fatalf("could not reach StockService.NewShoppingCart: %v", errNewOrder)
	}

	lastOrderNr = newOrderNr
	return &api.Empty{}, nil
}

func (orders *orders) CancelOrder(ctx context.Context, request *api.CancelOrderRequest) (*api.Empty, error) {
	_, errCancelOrderStock := cancelOrderStock(request.OrderNr)
	if errCancelOrderStock != nil {
		log.Fatalf("could not reach StockService.CancleReservation: %v", errCancelOrderStock)
	}
	print("[CANCEL ORDER]:\nAn Stock weitergeleitet\n")
	_, errCancelOrderPay := cancelOrderInvoice(request.OrderNr)
	if errCancelOrderPay != nil {
		log.Fatalf("could not reach StockService.CancleReservation: %v", errCancelOrderPay)
	}
	print("An Payment weitergeleitet\n ")

	return &api.Empty{}, nil
}

func cancelOrderInvoice(oderNr int32) (*api.Empty, error) {
	address, err := RedisClient.Get(context.TODO(), "service:payment").Result()
	if err != nil {
		log.Fatalf("error while trying to get the result %v", err)
	}

	paymentConn, err := grpc.Dial(address, grpc.WithTransportCredentials(insecure.NewCredentials()), grpc.WithBlock())
	if err != nil {
		log.Fatalf("did not connect: %v", err)
	}
	defer paymentConn.Close()

	paymentServiceClient := api.NewPaymentServiceClient(paymentConn)

	ctx, cancel := context.WithTimeout(context.Background(), 13*time.Second)
	defer cancel()

	if OrderStatus[oderNr].Payed {
		_, err = paymentServiceClient.PayCanceled(ctx, &api.PayCanceldRequest{OrderId: oderNr})

	} else {
		_, err = paymentServiceClient.CancelInvoice(ctx, &api.CancelInvoiceRequest{OrderId: oderNr})
	}

	if err != nil {
		log.Fatalf("could not reach PaymentService.NewInvoice: %v", err)
	}

	return &api.Empty{}, nil
}

func cancelOrderStock(oderNr int32) (*api.Empty, error) {
	address, err := RedisClient.Get(context.TODO(), "service:stock").Result()
	if err != nil {
		log.Fatalf("error while trying to get the result %v", err)
	}

	paymentConn, err := grpc.Dial(address, grpc.WithTransportCredentials(insecure.NewCredentials()), grpc.WithBlock())
	if err != nil {
		log.Fatalf("did not connect: %v", err)
	}
	defer paymentConn.Close()

	stockServiceClient := api.NewStockServiceClient(paymentConn)

	ctx, cancel := context.WithTimeout(context.Background(), 13*time.Second)
	defer cancel()
	_, err1 := stockServiceClient.CancelReservation(ctx, &api.CancelAReservation{
		OrderNr: 1,
	})
	if err1 != nil {
		log.Fatalf("could not reach PaymentService.NewInvoice: %v", err)
	}
	return &api.Empty{}, nil
}

func newInvoice(oderNr int32, orderList map[int32]int32) (*api.Empty, error) {
	address, err := RedisClient.Get(context.TODO(), "service:payment").Result()
	if err != nil {
		log.Fatalf("error while trying to get the result %v", err)
	}

	paymentConn, err := grpc.Dial(address, grpc.WithTransportCredentials(insecure.NewCredentials()), grpc.WithBlock())
	if err != nil {
		log.Fatalf("did not connect: %v", err)
	}
	defer paymentConn.Close()

	paymentServiceClient := api.NewPaymentServiceClient(paymentConn)

	ctx, cancel := context.WithTimeout(context.Background(), 13*time.Second)
	defer cancel()
	_, err = paymentServiceClient.NewInvoice(ctx, &api.NewInvoiceRequest{
		OrderNr:  oderNr,
		Articles: orderList,
	})
	if err != nil {
		log.Fatalf("could not reach PaymentService.NewInvoice: %v", err)
	}

	return &api.Empty{}, nil
}

func newOrder(oderNr int32, orderList map[int32]int32) (*api.Empty, error) {
	address, err := RedisClient.Get(context.TODO(), "service:stock").Result()
	if err != nil {
		log.Fatalf("error while trying to get the result %v", err)
	}

	paymentConn, err := grpc.Dial(address, grpc.WithTransportCredentials(insecure.NewCredentials()), grpc.WithBlock())
	if err != nil {
		log.Fatalf("did not connect: %v", err)
	}
	defer paymentConn.Close()

	stockServiceClient := api.NewStockServiceClient(paymentConn)

	ctx, cancel := context.WithTimeout(context.Background(), 13*time.Second)
	defer cancel()
	_, err = stockServiceClient.NewOrder(ctx, &api.NewShoppingCart{
		OrderNr:  oderNr,
		Articles: orderList,
	})
	if err != nil {
		log.Fatalf("could not reach StockService.NewShoppingCart: %v", err)
	}
	print("-----------------------------------------\n")

	return &api.Empty{}, nil
}

func getCID(customerId int32) int32 {
	address, err := RedisClient.Get(context.TODO(), "service:customer").Result()
	if err != nil {
		log.Fatalf("error while trying to get the result of CustomerService %v", err)
	}

	customerConn, err := grpc.Dial(address, grpc.WithTransportCredentials(insecure.NewCredentials()), grpc.WithBlock())
	if err != nil {
		log.Fatalf("did not connect: %v", err)
	}
	defer customerConn.Close()

	customerServiceClient := api.NewCustomerServiceClient(customerConn)

	ctx, cancel := context.WithTimeout(context.Background(), 13*time.Second)
	defer cancel()
	response, err := customerServiceClient.CustomerExists(ctx, &api.CustomerExistsRequest{
		CustomerID: customerId,
	})
	if err != nil {
		log.Fatalf("could not reach CustomerService.CustomerExists: %v", err)
	}

	log.Printf("CustomerID: %d", response.CustomerID)

	return response.CustomerID
}

func main() {
	time.Sleep(5 * time.Second)
	flagHost := flag.String("host", "127.0.0.1", "address of order service")
	flagPort := flag.String("port", "50057", "port of order service")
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

	go func() {
		for {
			serviceName := "service:order"
			RedisClient.Set(context.TODO(), serviceName, address, 15*time.Second)
			time.Sleep(10 * time.Second)
			//fmt.Printf("neu registriert %s \n", serviceName)
		}
	}()

	natsConnection, err := nats.Connect(*flagNATS)
	if err != nil {
		log.Fatal(err)
	}

	api.RegisterOrderServiceServer(s, &orders{nats: natsConnection})

	subscriptionOrder, errOrder := natsConnection.Subscribe("log.orderComplete", func(msg *nats.Msg) {
		orderNr, _ := strconv.ParseInt(string(msg.Data), 10, 32)
		orderNr32 := int32(orderNr)

		newOrderInfo := &orderInfo{}
		if OrderStatus != nil {
			newOrderInfo = &orderInfo{
				Complete:  true,
				Payed:     OrderStatus[orderNr32].Payed,
				CID:       OrderStatus[orderNr32].CID,
				OrderList: OrderStatus[orderNr32].OrderList,
			}
		}
		OrderStatus[orderNr32] = *newOrderInfo

		if OrderStatus[orderNr32].Payed && OrderStatus[orderNr32].Complete {
			delete(OrderStatus, orderNr32)
			shipOrder(orderNr32)
			fmt.Printf("Order %d an Shippment geschickt\n", orderNr)
		}
	})
	if errOrder != nil {
		log.Fatal("cannot subscribe order")
	}
	defer subscriptionOrder.Unsubscribe() //nolint

	subscriptionPayment, err := natsConnection.Subscribe("log.invoicePayed", func(msg *nats.Msg) {
		orderNr, _ := strconv.ParseInt(string(msg.Data), 10, 32)
		orderNr32 := int32(orderNr)

		newOrderInfo := &orderInfo{}
		if OrderStatus != nil {
			newOrderInfo = &orderInfo{
				Complete:  OrderStatus[orderNr32].Complete,
				Payed:     true,
				CID:       OrderStatus[orderNr32].CID,
				OrderList: OrderStatus[orderNr32].OrderList,
			}
		}
		OrderStatus[orderNr32] = *newOrderInfo

		if OrderStatus[orderNr32].Payed && OrderStatus[orderNr32].Complete {
			delete(OrderStatus, orderNr32)
			shipOrder(orderNr32)
			fmt.Printf("Order %d an Shippment geschickt\n", orderNr)
		}
	})
	if err != nil {
		log.Fatal("cannot subscribe payment")
	}

	defer subscriptionPayment.Unsubscribe() //nolint
	defer natsConnection.Close()

	if err := s.Serve(lis); err != nil { // Serve() blockiert!!!
		log.Fatalf("failed to serve: %v", err)
	}

}
func shipOrder(orderNr int32) {
	address, err := RedisClient.Get(context.TODO(), "service:shipment").Result()
	if err != nil {
		log.Fatalf("error while trying to get the result of CustomerService %v", err)
	}

	shipmentConn, err := grpc.Dial(address, grpc.WithTransportCredentials(insecure.NewCredentials()), grpc.WithBlock())
	if err != nil {
		log.Fatalf("did not connect: %v", err)
	}
	defer shipmentConn.Close()

	shipmentServiceClient := api.NewShipmentServiceClient(shipmentConn)

	ctx, cancel := context.WithTimeout(context.Background(), 13*time.Second)
	defer cancel()
	_, err = shipmentServiceClient.ShipOrder(ctx, &api.ShipOrderRequest{
		OrderNr: orderNr,
	})
	if err != nil {
		log.Fatalf("could not reach CustomerService.CustomerExists: %v", err)
	}

}
