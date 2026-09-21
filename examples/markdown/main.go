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
	markdown, err := client.Markdown(context.Background(), adscrawl.ContentOptions{
		PageOptions: adscrawl.PageOptions{URL: "https://www.adscrawl.net", WaitUntil: "domcontentloaded"},
	})
	if err != nil {
		log.Fatal(err)
	}
	fmt.Println(markdown)
}
