package main

import (
	"context"
	"fmt"
	"log"

	adscrawl "github.com/AdsCrawl/adscrawl-go"
)

func main() {
	client, err := adscrawl.NewClient(adscrawl.Config{})
	if err != nil {
		log.Fatal(err)
	}
	result, err := client.SPA.Extract(context.Background(), adscrawl.SPAOptions{
		URL: "https://www.adscrawl.net",
		Fields: map[string]adscrawl.Field{
			"title": {Source: "dom", Selector: "h1", Value: "text", Required: true},
		},
	})
	if err != nil {
		log.Fatal(err)
	}
	fmt.Println(result.Data["title"], result.MissingFields)
}
