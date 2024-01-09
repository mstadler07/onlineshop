package main

import (
	"context"
	"flag"
	"fmt"
	"log"
	"net"
	"strconv"
	"strings"
	"time"

	"github.com/go-redis/redis/v8"
	"github.com/nats-io/nats.go"

	"vss/semester/ob-23ws/blatt-2/blatt2-grp23.git/api"

	"google.golang.org/grpc"
	"google.golang.org/grpc/credentials/insecure"
)

var RedisClient *redis.Client

type articles map[int32]int32

var retoure map[int32]int32
var available map[int32]int32

type stock struct {
	reserved map[int32]articles
	missing  map[int32]articles
	nats     *nats.Conn
	api.UnimplementedStockServiceServer
}

func (stock *stock) NewOrder(ctx context.Context, request *api.NewShoppingCart) (*api.Empty, error) {
	print("[NEW ORDER]\n")
	orderCompleteBool := true
	newArticles := request.Articles
	for articleNrFromOrder, amountFromOrder := range newArticles {
		availableAmount := available[articleNrFromOrder]
		//wenn mehr/gleich verfügbare Produkte als bestellte da sind
		if availableAmount > 0 && availableAmount >= amountFromOrder {
			//ziehe von verfügbaren prdoukten die anzahl an gebrauchten ab
			availableAmount -= amountFromOrder
			//verfügbare map aktualiesieren
			available[articleNrFromOrder] = availableAmount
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
	print("-----------------------------------------\n")
	print("[VERFÜGBARE PRODUKTE]:\n")
	for availableArticleNr, articleAmount := range available {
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
	if available == nil {
		available = make(map[int32]int32)
	}
	available[articleNrFromOrder] = int32(availableAmount)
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

/*func printInventory(stock *stock) {
	print("-----------------------------------------\n")
	print("[VERFÜGBARE PRODUKTE]:\n")
	for availableArticleNr, articleAmount := range available {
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
}*/

func (stock *stock) NewItems(ctx context.Context, request *api.NewItemsToStock) (*api.Empty, error) {
	newArticles := request.NewItems
	print("[ARTIKEL VERTEILUNG]:\n")
	for artNr, amount := range newArticles {
		//retoure
		for retId, retoureArtNr := range retoure {
			if retoureArtNr == artNr {
				amount -= 1
				delete(retoure, artNr)
				//retoure schicken
				sendReplacement(retId)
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
						amount = 0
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
		currentAvailableAmountArt := available[artNr]
		newAvailableAmountArt := currentAvailableAmountArt + amount
		if available == nil {
			newAvailable := make(map[int32]int32)
			available = newAvailable
		}
		available[artNr] = newAvailableAmountArt
		fmt.Printf("Artikel %d, wurde mit %d Stück aufgefüllt\n", artNr, amount)

	}

	print("-----------------------------------------\n")
	print("[VERFÜGBARE PRODUKTE]:\n")
	for availableArticleNr, articleAmount := range available {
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
	return &api.Empty{}, nil
}

func sendReplacement(retId int32) {
	shipmentAddress, err := RedisClient.Get(context.TODO(), "service:shipment").Result()
	if err != nil {
		log.Fatalf("error while trying to get the result %v", err)
	}

	shipmentConn, err := grpc.Dial(shipmentAddress, grpc.WithTransportCredentials(insecure.NewCredentials()), grpc.WithBlock())
	if err != nil {
		log.Fatalf("did not connect: %v", err)
	}

	newShipmentService := api.NewShipmentServiceClient(shipmentConn)

	ctx, cancel := context.WithTimeout(context.Background(), 13*time.Second)

	_, err = newShipmentService.ShipReplacement(ctx, &api.ReplacementReady{
		RetId: retId,
	})
	if err != nil {
		log.Fatalf("could not reach ShipmentService.RetoureReplacement: %v", err)
	}

	defer cancel()
	defer shipmentConn.Close()
}

func fromMissingToReserved(stock *stock, orderNr int32, missingArticleNr int32, amount int32, missingAmount int32) {
	stock.missing[orderNr][missingArticleNr] -= amount
	if stock.reserved[orderNr][missingArticleNr] == 0 {
		newReservedArticle := make(map[int32]int32)
		newReservedArticle[missingArticleNr] = missingAmount
		stock.reserved[orderNr] = newReservedArticle
	}
	stock.reserved[orderNr][missingArticleNr] += missingAmount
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
		availableAmount := available[artNr]
		available[artNr] = amount + availableAmount
	}
	delete(stock.missing, request.OrderNr)
	delete(stock.reserved, request.OrderNr)
	fmt.Printf("[CANCEL ORDER]\n")
	fmt.Printf("Order %d wurde aus stock gelöscht\n", request.OrderNr)
	print("-----------------------------------------\n")
	print("[VERFÜGBARE PRODUKTE]:\n")
	for availableArticleNr, articleAmount := range available {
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
	return &api.Empty{}, nil
}

func main() {
	time.Sleep(5 * time.Second)
	flagHost := flag.String("host", "127.0.0.1", "address of stock service")
	flagPort := flag.String("port", "50051", "port of stock service")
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
			serviceName := "service:stock"
			RedisClient.Set(context.TODO(), serviceName, address, 15*time.Second)
			time.Sleep(10 * time.Second)
			//fmt.Printf("neu registriert %s \n", serviceName)
		}
	}()

	natsConnection, err := nats.Connect(*flagNATS)
	if err != nil {
		log.Fatal(err)
	}

	subscriptionShipment, err := natsConnection.Subscribe("log.replacements", func(msg *nats.Msg) {
		messageFromShipment := string(msg.Data)
		teile := strings.SplitN(messageFromShipment, ",", 2)

		var beforeKomma string
		var afterKomma string

		if len(teile) > 0 {
			beforeKomma = teile[0]
			if len(teile) > 1 {
				afterKomma = teile[1]
			}
		}
		retId64, _ := strconv.ParseInt(beforeKomma, 10, 32)
		artNr64, _ := strconv.ParseInt(afterKomma, 10, 32)
		retId := int32(retId64)
		artNr := int32(artNr64)

		if available != nil {
			if available[artNr] > 0 {
				available[artNr] -= 1
				sendReplacement(retId)
				fmt.Printf("Retoure: %d mit Artikel %d wurde an Shipment geschickt\n", retId, artNr)
				print("-----------------------------------------\n")
				print("[VERFÜGBARE PRODUKTE]:\n")
				for availableArticleNr, articleAmount := range available {
					fmt.Printf("ArtNR: %d, Menge: %d\n", availableArticleNr, articleAmount)
				}
				print("-----------------------------------------\n")
			} else {
				if retoure == nil {
					retoure = make(map[int32]int32)
				}
				retoure[retId] = artNr
				fmt.Printf("Retoure %d muss auf Artikel %d", retId, artNr)
			}
		} else {
			retoure[retId] = artNr
			fmt.Printf("Retoure %d muss auf Artikel %d", retId, artNr)
		}
	})
	if err != nil {
		log.Fatal("cannot subscribe shipment")
	}
	defer subscriptionShipment.Unsubscribe() //nolint
	defer natsConnection.Close()

	api.RegisterStockServiceServer(s, &stock{nats: natsConnection})

	if err := s.Serve(lis); err != nil { // Serve() blockiert!!!
		log.Fatalf("failed to serve: %v", err)
	}

}
