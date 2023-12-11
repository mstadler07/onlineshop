package main

//
//import (
//	"flag"
//	"log"
//	"time"
//
//	"github.com/go-redis/redis/v8"
//
//	"vss/semester/ob-23ws/blatt-2/blatt2-grp23.git/api"
//)
//
//func main() {
//	flagRedis := flag.String("redis", "127.0.0.1:6379", "address and port of Redis server")
//	flag.Parse()
//
//	redisDb := redis.NewClient(&redis.Options{
//		Addr:     *flagRedis,
//		Password: "",
//	})
//
//	//newShipmentService, ctx, cancel, shipmentConn := connectionShipment(redisDb)
//	newPaymentService, ctx, cancel, paymentConn := ConnectionPayment(redisDb)
//
//	_, err := newPaymentService.NewInvoice(ctx, &api.NewInvoiceRequest{OrderNr: 1, Articles: map[int32]int32{1: 3, 2: 4}})
//	if err != nil {
//		log.Fatalf("could not reach PaymenttService.NewInvoice: %v", err)
//	}
//	time.Sleep(500 * time.Millisecond)
//
//	_, err = newPaymentService.PayCanceled(ctx, &api.PayCanceldRequest{OrderId: 1})
//	if err != nil {
//		log.Fatalf("could not reach PaymenttService.NewInvoice: %v", err)
//	}
//	time.Sleep(2500 * time.Millisecond)
//
//	//_, err = newPaymentService.NewInvoice(ctx, &api.NewInvoiceRequest{OrderNr: 2, Articles: map[int32]int32{2: 1}})
//	//if err != nil {
//	//	log.Fatalf("could not reach PaymenttService.NewInvoice: %v", err)
//	//}
//	//time.Sleep(500 * time.Millisecond)
//	//
//	//_, err = newPaymentService.CancelInvoice(ctx, &api.CancleInvoiceRequest{OrderId: 2})
//	//if err != nil {
//	//	log.Fatalf("could not reach PaymenttService.NewInvoice: %v", err)
//	//}
//	//time.Sleep(2500 * time.Millisecond)
//
//	//_, err = newPaymentService.NewInvoice(ctx, &api.NewInvoiceRequest{OrderNr: 2, Articles: map[int32]int32{1: 1, 2: 3}})
//	//if err != nil {
//	//	log.Fatalf("could not reach PaymenttService.NewInvoice: %v", err)
//	//}
//	//time.Sleep(500 * time.Millisecond)
//	//
//	//_, err = newShipmentService.ShipOrder(ctx, &api.ShipOrderRequest{OrderNr: 2, CustomerId: 1})
//	//if err != nil {
//	//	log.Fatalf("could not reach PaymenttService.NewInvoice: %v", err)
//	//}
//	//time.Sleep(2500 * time.Millisecond)
//
//	_, err = newPaymentService.NewInvoice(ctx, &api.NewInvoiceRequest{OrderNr: 3, Articles: map[int32]int32{1: 2}})
//	if err != nil {
//		log.Fatalf("could not reach PaymenttService.NewInvoice: %v", err)
//	}
//	time.Sleep(500 * time.Millisecond)
//
//	_, err = newPaymentService.CancelInvoice(ctx, &api.CancelInvoiceRequest{OrderId: 3})
//	if err != nil {
//		log.Fatalf("could not reach PaymenttService.NewInvoice: %v", err)
//	}
//	time.Sleep(2500 * time.Millisecond)
//
//	//_, err = newShipmentService.RetoureReplacement(ctx, &api.RetoureReplacementRequest{ArtNr: 5, CustomerID: 3})
//	//if err != nil {
//	//	log.Fatalf("could not reach ShipmentService.RetoureReplacement: %v", err)
//	//}
//	//time.Sleep(1500 * time.Millisecond)
//	//
//	//_, err = newShipmentService.ShipReplacement(ctx, &api.ReplacementReady{RetId: 1})
//	//if err != nil {
//	//	log.Fatalf("could not reach ShipmentService.ShipReplacement: %v", err)
//	//}
//	//time.Sleep(1500 * time.Millisecond)
//	//
//	//_, err = newShipmentService.PayRefund(ctx, &api.RetoureRefundRequest{ArtNr: 1, CustomerID: 1})
//	//if err != nil {
//	//	log.Fatalf("could not reach ShipmentService.PayRefund: %v", err)
//	//}
//	//time.Sleep(1500 * time.Millisecond)
//
//	defer cancel()
//	//defer shipmentConn.Close()
//	defer paymentConn.Close()
//
//}
//
//
//}
