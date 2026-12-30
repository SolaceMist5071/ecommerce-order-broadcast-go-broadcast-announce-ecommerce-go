package main

import (
	"context"
	"fmt"
	"log"
)

func main() {
	client, err := clientFromEnvironment()
	if err != nil {
		log.Fatal(err)
	}
	order := Order{ID: "order-1042", CustomerID: "member-77", Status: "fulfilled"}
	if err := BroadcastOrder(context.Background(), client, order, "shop-account"); err != nil {
		log.Fatal(err)
	}
	fmt.Println("published order.updated for shop-account members")
}
