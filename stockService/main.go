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

	"vss/semester/ob-23ws/blatt-2/blatt2-grp23.git/api"

	"google.golang.org/grpc"
)

var prices = []int32{10, 20, 30}

type articles map[int32]int32

type stock struct {
	available map[int32]int32
	reserved  []map[int32]articles
	missing   []map[int32]articles
	retoure   map[int32]int32
	nats      *nats.Conn
	api.UnimplementedStockServiceServer
}

func (stock *stock) NewShoppingCart(ctx context.Context, request *api.NewShoppingCart) (*api.Empty, error) {
	orderComplete := true
	newArticles := request.Articles
	for articleNrFromOrder, amountFromOrder := range newArticles {
		availableAmount := stock.available[articleNrFromOrder]
		//wenn mehr/gleich verfügbare Produkte als bestellte da sind
			if availableAmount > 0 && availableAmount >= amountFromOrder {
				//ziehe von verfügbaren prdoukten die anzahl an gebrauchten ab
				availableAmount -= amountFromOrder
				//verfügbare map aktualiesieren
				stock.available[articleNrFromOrder] = availableAmount
				//Reservierte Ware in Map speichern
				reservedArticleMap := make(map[int32]int32)
				reservedArticleMap[articleNrFromOrder] = amountFromOrder
				newReservedMap := make(map[int32]articles)
				newReservedMap[request.OrderNr] = reservedArticleMap
				stock.reserved = append(stock.reserved, newReservedMap)
			} else {
				//wenn weniger da is als gebraucht ziehe verfügbare von gebrauchter ab
				amountFromOrder -= availableAmount
				//speicher reservierte Artikel
				reservedArticleMap := make(map[int32]int32)
				reservedArticleMap[articleNrFromOrder] = availableAmount
				newReservedMap := make(map[int32]articles)
				newReservedMap[request.OrderNr] = reservedArticleMap
				stock.reserved = append(stock.reserved, newReservedMap)
				//setze verfügbare auf 0
				availableAmount := 0
				stock.available[articleNrFromOrder] = int32(availableAmount)
				//speicher fehlende in missing
				missingArticleMap := make(map[int32]int32)
				missingArticleMap[articleNrFromOrder] = amountFromOrder
				newMissingMap := make(map[int32]articles)
				newMissingMap[request.OrderNr] = reservedArticleMap
				stock.missing = append(stock.missing, newMissingMap)
				orderComplete = false
			}
	}
	if orderComplete {
		//verschicke
	}
	return &api.Empty{}, nil
}

func (inv *stock) NewInvoice(ctx context.Context, request *api.NewInvoiceRequest) (*api.Empty, error) {

	return &api.Empty{}, nil
}

func main() {
	flagHost := flag.String("host", "127.0.0.1", "address of payment service")
	flagPort := flag.String("port", "50059", "port of payment service")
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

	rdb := redis.NewClient(&redis.Options{
		Addr:     *flagRedis,
		Password: "",
	})

	go func() {
		for {
			serviceName := "service:stock"
			rdb.Set(context.TODO(), serviceName, address, 15*time.Second)
			time.Sleep(10 * time.Second)
			//fmt.Printf("neu registriert %s \n", serviceName)
		}
	}()

	natsConnection, err := nats.Connect(*flagNATS)
	if err != nil {
		log.Fatal(err)
	}
	defer natsConnection.Close()

	api.RegisterStockServiceServer(s, &stock{nats: natsConnection})

	if err := s.Serve(lis); err != nil { // Serve() blockiert!!!
		log.Fatalf("failed to serve: %v", err)
	}

}
