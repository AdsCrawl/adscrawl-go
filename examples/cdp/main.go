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
	ctx := context.Background()
	session, err := client.CDP.Create(ctx, adscrawl.CreateSessionOptions{IdleTimeoutMS: 600000, MaxSessionMS: 3600000})
	if err != nil {
		log.Fatal(err)
	}
	defer func() {
		if _, err := client.CDP.Close(ctx, session.SessionID); err != nil {
			log.Printf("close session: %v", err)
		}
	}()
	version, err := client.CDP.GetVersion(ctx, session)
	if err != nil {
		log.Fatal(err)
	}
	fmt.Println(version.Browser)
	// Pass session.CDPBaseURL to a CDP-compatible browser automation library.
	// It contains a secret and must not be logged.
}
