package main

import (
	"context"
	"flag"
	"fmt"
	"github.com/go-redis/redis/v8"
	"github.com/nats-io/nats.go"
	"log"
	"net"
	"time"

	"google.golang.org/grpc"
	"google.golang.org/grpc/credentials/insecure"
	"vss/semester/ob-23ws/blatt-2/blatt2-grp23.git/api"
)

var RedisClient *redis.Client

type orderInfo struct {
	Complete  bool
	Payed     bool
	CID       int32
	OrderList map[int32]int32
}

type orders struct {
	OrderStatus  []map[int32]orderInfo
	CancelStatus []int32
	nats         *nats.Conn
	redisClient  *redis.Client
	api.UnimplementedOrderServiceServer
}

func (orders *orders) NewOrder(ctx context.Context, request *api.NewOrderRequest) (*api.Empty, error) {
	customerId := getCID(request.CustomerID)

	existingOrders := orders.OrderStatus
	lastOrderNr := int32(0)
	if len(existingOrders) >= 1 {
		last := existingOrders[len(existingOrders)-1]
		for orderNr := range last {
			lastOrderNr = orderNr
		}
	}

	// add order to orders
	newOrderNr := lastOrderNr + 1
	newOrderInfo := orderInfo{
		Complete:  false,
		Payed:     false,
		CID:       customerId,
		OrderList: request.ArticlesOrders,
	}
	newOrderMap := make(map[int32]orderInfo)
	newOrderMap[newOrderNr] = newOrderInfo
	orders.OrderStatus = append(orders.OrderStatus, newOrderMap)
	fmt.Printf("Current orders %v\n", orders)

	// NewInvoice to paymentService
	_, err := newInvoice(newOrderNr, request.ArticlesOrders)
	if err != nil {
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

	ctx, cancel := context.WithTimeout(context.Background(), time.Second)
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

	ctx, cancel := context.WithTimeout(context.Background(), time.Second)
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
	defer natsConnection.Close()

	api.RegisterOrderServiceServer(s, &orders{nats: natsConnection})

	if err := s.Serve(lis); err != nil { // Serve() blockiert!!!
		log.Fatalf("failed to serve: %v", err)
	}
}
