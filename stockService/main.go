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
			//Reservierte Ware in Map speichern
			if stock.reserved == nil {
				reservedArticleMap := make(map[int32]int32)
				reservedArticleMap[articleNrFromOrder] = amountFromOrder
				newReservedMap := make(map[int32]articles)
				newReservedMap[request.OrderNr] = reservedArticleMap
				stock.reserved = newReservedMap
			}
			if stock.reserved[request.OrderNr][articleNrFromOrder] == 0 {
				reservedArticleMap := make(map[int32]int32)
				reservedArticleMap[articleNrFromOrder] = amountFromOrder
				newReservedMap := make(map[int32]articles)
				newReservedMap[request.OrderNr] = reservedArticleMap
			} else {
				stock.reserved[request.OrderNr][articleNrFromOrder] = amountFromOrder
			}
		} else {
			//wenn weniger da is als gebraucht ziehe verfügbare von gebrauchter ab
			amountFromOrder -= availableAmount
			//speicher reservierte Artikel
			if availableAmount > 0 {
				reservedArticleMap := make(map[int32]int32)
				reservedArticleMap[articleNrFromOrder] = amountFromOrder
				if stock.reserved == nil {
					newReservedMap := make(map[int32]articles)
					newReservedMap[request.OrderNr] = reservedArticleMap
					stock.reserved = newReservedMap
				} else {
					stock.reserved[request.OrderNr] = reservedArticleMap
				}
			}
			//setze verfügbare auf 0
			availableAmount := 0
			if stock.available == nil {
				stock.available = make(map[int32]int32)
			}
			stock.available[articleNrFromOrder] = int32(availableAmount)
			//speicher fehlende in missing
			missingArticleMap := make(map[int32]int32)
			missingArticleMap[articleNrFromOrder] = amountFromOrder
			if stock.missing == nil {
				newMissingMap := make(map[int32]articles)
				newMissingMap[request.OrderNr] = missingArticleMap
				stock.missing = newMissingMap
			} else {
				stock.missing[request.OrderNr] = missingArticleMap
			}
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
						if stock.reserved == nil {
							newArticles := make(map[int32]int32)
							newArticles[artNr] = missingAmount
							newReserved := make(map[int32]articles)
							newReserved[orderNr] = newArticles
							stock.reserved = newReserved
						} else {
							if stock.reserved[orderNr][missingArticleNr] == 0 {
								articleMap := stock.reserved[orderNr]
								if articleMap == nil {
									newArticles := make(map[int32]int32)
									newArticles[missingArticleNr] = missingAmount
									stock.reserved[orderNr] = newArticles

								} else {
									articleMap[missingArticleNr] = missingAmount
									stock.reserved[orderNr] = articleMap
								}
							} else {
								stock.reserved[orderNr][missingArticleNr] += missingAmount
							}
						}
						fmt.Printf("In der Order %d wurde der Artikel %d mit vollständiger Menge %d reserviert\n", orderNr, artNr, missingAmount)
					} else if artNr == missingArticleNr && missingAmount > amount {
						stock.missing[orderNr][missingArticleNr] -= amount
						if stock.reserved[orderNr][missingArticleNr] == 0 {
							newReservedArticle := make(map[int32]int32)
							newReservedArticle[missingArticleNr] = missingAmount
							stock.reserved[orderNr] = newReservedArticle
						}
						stock.reserved[orderNr][missingArticleNr] += missingAmount
						amount = 0
						fmt.Printf("In der Order %d wurde der Artikel %d mit der Menge %d reserviert\n", orderNr, artNr, missingAmount)
					}
					if articles, ok := stock.missing[orderNr]; ok {
						if len(articles) == 0 {
							delete(stock.missing, orderNr)
							delete(stock.reserved, orderNr)

							orderComplete(orderNr, stock)
							fmt.Printf("Keine Artikel von Order %d fehlen.\n", orderNr)
							fmt.Printf("Order %d wurde verschickt\n", orderNr)
						}
					} else {
						orderComplete(orderNr, stock)
						fmt.Printf("Keine Artikel von Order %d fehlen.\n", orderNr)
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

func orderComplete(orderNr int32, stock *stock) {
	err := stock.nats.Publish("log.orderComplete", []byte(fmt.Sprintf("%d", orderNr)))
	if err != nil {
		log.Print("cannot publish orderComplete\n")
	} else {

		fmt.Printf("Order with OrderNr: %d was completed\n", orderNr)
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
