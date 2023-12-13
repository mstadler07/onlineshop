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

type articles map[int32]int32

type stock struct {
	available map[int32]int32
	reserved  map[int32]articles
	missing   map[int32]articles
	retoure   map[int32]int32
	nats      *nats.Conn
	api.UnimplementedStockServiceServer
}

func (stock *stock) NewOrder(ctx context.Context, request *api.NewShoppingCart) (*api.Empty, error) {
	print("[NEW ORDER]\n")
	orderCompleteBool := true
	newArticles := request.Articles
	for articleNrFromOrder, amountFromOrder := range newArticles {
		availableAmount := stock.available[articleNrFromOrder]
		//wenn mehr/gleich verfügbare Produkte als bestellte da sind
		if availableAmount > 0 && availableAmount >= amountFromOrder {
			//ziehe von verfügbaren prdoukten die anzahl an gebrauchten ab
			availableAmount -= amountFromOrder
			//verfügbare map aktualiesieren
			stock.available[articleNrFromOrder] = availableAmount
			addToReserved(stock, request.OrderNr, articleNrFromOrder, amountFromOrder)
		} else if availableAmount > 0 {
			//wenn weniger da is als gebraucht ziehe verfügbare von gebrauchter ab
			amountFromOrder -= availableAmount
			addToReservedMissingAvailable(stock, request.OrderNr, availableAmount, articleNrFromOrder, amountFromOrder)
			orderCompleteBool = false
		} else if availableAmount == 0 && availableAmount < amountFromOrder {
			addToReservedMissingAvailable(stock, request.OrderNr, availableAmount, articleNrFromOrder, amountFromOrder)
			orderCompleteBool = false
		}

	}
	printInventory(stock)
	if orderCompleteBool {
		delete(stock.missing, request.OrderNr)
		delete(stock.reserved, request.OrderNr)

		orderComplete(request.OrderNr, stock)
		fmt.Printf("Keine Artikel von Order %d fehlen.\n", request.OrderNr)
		fmt.Printf("Order %d wurde verschickt\n", request.OrderNr)
	} else {
		fmt.Printf("Order mit NR %d muss noch auf Produkte warten\n", request.OrderNr)
	}
	return &api.Empty{}, nil
}

func addToReservedMissingAvailable(stock *stock, orderNr int32, availableAmount int32, articleNrFromOrder int32, amountFromOrder int32) {
	//speicher reservierte Artikel
	if availableAmount > 0 {
		reservedArticleMap := make(map[int32]int32)
		reservedArticleMap[articleNrFromOrder] = amountFromOrder
		if stock.reserved == nil {
			newReservedMap := make(map[int32]articles)
			newReservedMap[orderNr] = reservedArticleMap
			stock.reserved = newReservedMap
		} else {
			stock.reserved[orderNr] = reservedArticleMap
		}
	}
	//setze verfügbare auf 0
	availableAmount = 0
	if stock.available == nil {
		stock.available = make(map[int32]int32)
	}
	stock.available[articleNrFromOrder] = int32(availableAmount)
	//speicher fehlende in missing
	missingArticleMap := make(map[int32]int32)
	if stock.missing[orderNr] == nil {
		missingArticleMap[articleNrFromOrder] = amountFromOrder
	} else {
		missingArticleMap = stock.missing[orderNr]
		missingArticleMap[articleNrFromOrder] = amountFromOrder
	}
	if stock.missing == nil {
		newMissingMap := make(map[int32]articles)
		newMissingMap[orderNr] = missingArticleMap
		stock.missing = newMissingMap
	} else {
		stock.missing[orderNr] = missingArticleMap
	}
}

func addToReserved(stock *stock, orderNr int32, articleNr int32, amount int32) {
	//Reservierte Ware in Map speichern
	if stock.reserved == nil {
		reservedArticleMap := make(map[int32]int32)
		reservedArticleMap[articleNr] = amount
		newReservedMap := make(map[int32]articles)
		newReservedMap[orderNr] = reservedArticleMap
		stock.reserved = newReservedMap
	}
	if stock.reserved[orderNr][articleNr] == 0 {
		articleMap := stock.reserved[orderNr]
		if articleMap == nil {
			reservedArticleMap := make(map[int32]int32)
			reservedArticleMap[articleNr] = amount
			stock.reserved[orderNr] = reservedArticleMap
		} else {
			articleMap[articleNr] = amount
			stock.reserved[orderNr] = articleMap
		}
	} else {
		stock.reserved[orderNr][articleNr] = amount
	}
}

func printInventory(stock *stock) {
	print("-----------------------------------------\n")
	print("[VERFÜGBARE PRODUKTE]:\n")
	for availableArticleNr, articleAmount := range stock.available {
		fmt.Printf("ArtNR: %d, Menge: %d\n", availableArticleNr, articleAmount)
	}
	print("[RESERVIERTE PRODUKTE]:\n")
	for orderNr, reservedMap := range stock.reserved {
		for reservedArticleNr, reservedAmount := range reservedMap {
			fmt.Printf("OrderNR: %d, ArtNR: %d, Menge: %d\n", orderNr, reservedArticleNr, reservedAmount)
		}
	}
	print("[FEHLENDE PRODUKTE]:\n")
	for orderNr, missingMap := range stock.missing {
		for missingArticleNr, missingAmount := range missingMap {
			fmt.Printf("OrderNR: %d, ArtNR: %d, Menge: %d\n", orderNr, missingArticleNr, missingAmount)
		}
	}
	print("-----------------------------------------\n")
}

func (stock *stock) NewItems(ctx context.Context, request *api.NewItemsToStock) (*api.Empty, error) {
	newArticles := request.NewItems
	print("[ARTIKEL VERTEILUNG]:\n")
	for artNr, amount := range newArticles {
		//retoure
		if stock.retoure != nil {
			for retoureArtNr := range stock.retoure {
				if retoureArtNr == artNr {
					amount -= 1
					delete(stock.retoure, artNr)
					//retoure schicken
				}
			}
		}
		//Missing durchgehen und in reserved packen oder rausschicken
		if stock.missing != nil {
			for orderNr, articlesMap := range stock.missing {
				for missingArticleNr, missingAmount := range articlesMap {
					if artNr == missingArticleNr && missingAmount <= amount {
						amount -= missingAmount
						delete(stock.missing[orderNr], missingArticleNr)
						//add to reserved
						addToReserved(stock, orderNr, artNr, amount)
						fmt.Printf("In der Order %d wurde der Artikel %d mit vollständiger Menge %d reserviert\n", orderNr, artNr, missingAmount)
					} else if artNr == missingArticleNr && missingAmount > amount {
						fromMissingToReserved(stock, orderNr, missingArticleNr, amount, missingAmount)
						fmt.Printf("In der Order %d wurde der Artikel %d mit der Menge %d reserviert\n", orderNr, artNr, missingAmount)
					}
					if articles, ok := stock.missing[orderNr]; ok {
						if len(articles) == 0 {
							delete(stock.missing, orderNr)
							delete(stock.reserved, orderNr)

							orderComplete(orderNr, stock)
						}
					} else {
						orderComplete(orderNr, stock)
					}
				}
			}
		}

		//Available auffüllen
		print("[ARTIKEL AUFFÜLLUNG]:\n")
		currentAvailableAmountArt := stock.available[artNr]
		newAvailableAmountArt := currentAvailableAmountArt + amount
		if stock.available == nil {
			newAvailable := make(map[int32]int32)
			stock.available = newAvailable
		}
		stock.available[artNr] = newAvailableAmountArt
		fmt.Printf("Artikel %d, wurde mit %d Stück aufgefüllt\n", artNr, amount)

	}

	printInventory(stock)
	return &api.Empty{}, nil
}

func fromMissingToReserved(stock *stock, orderNr int32, missingArticleNr int32, amount int32, missingAmount int32) {
	stock.missing[orderNr][missingArticleNr] -= amount
	if stock.reserved[orderNr][missingArticleNr] == 0 {
		newReservedArticle := make(map[int32]int32)
		newReservedArticle[missingArticleNr] = missingAmount
		stock.reserved[orderNr] = newReservedArticle
	}
	stock.reserved[orderNr][missingArticleNr] += missingAmount
	amount = 0
}

func orderComplete(orderNr int32, stock *stock) {
	err := stock.nats.Publish("log.orderComplete", []byte(fmt.Sprintf("%d", orderNr)))
	if err != nil {
		log.Print("cannot publish orderComplete\n")
	} else {
		fmt.Printf("Order %d vollständig an Order verschickt\n", orderNr)
	}
}

func (stock *stock) CancelReservation(ctx context.Context, request *api.CancelAReservation) (*api.Empty, error) {

	//reserved in available hinzufügen
	orderNr := request.OrderNr
	reservedArticles := stock.reserved[orderNr]
	for artNr, amount := range reservedArticles {
		availableAmount := stock.available[artNr]
		stock.available[artNr] = amount + availableAmount
	}
	delete(stock.missing, request.OrderNr)
	delete(stock.reserved, request.OrderNr)
	fmt.Printf("[CANCEL ORDER]\n")
	fmt.Printf("Order %d wurde aus stock gelöscht\n", request.OrderNr)
	printInventory(stock)
	return &api.Empty{}, nil
}

func main() {
	flagHost := flag.String("host", "127.0.0.1", "address of stock service")
	flagPort := flag.String("port", "50059", "port of stock service")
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
