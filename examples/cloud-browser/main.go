package main

import (
	"context"
	"fmt"
	"log"
	"os"

	adscrawl "github.com/AdsCrawl/adscrawl-go"
)

func main() {
	server := os.Getenv("ADSCRAWL_PROXY_SERVER")
	if server == "" {
		log.Fatal("set ADSCRAWL_PROXY_SERVER before launching a cloud browser")
	}
	client, err := adscrawl.NewClient(adscrawl.Config{})
	if err != nil {
		log.Fatal(err)
	}
	ctx := context.Background()
	launched, err := client.CloudBrowsers.Launch(ctx, adscrawl.LaunchCloudBrowserOptions{
		StartCloudBrowserOptions: adscrawl.StartCloudBrowserOptions{Proxy: &adscrawl.Proxy{Server: server, Username: os.Getenv("ADSCRAWL_PROXY_USERNAME"), Password: os.Getenv("ADSCRAWL_PROXY_PASSWORD")}},
		Tabs:                     []any{"https://www.adscrawl.net"},
	})
	if err != nil {
		log.Fatal(err)
	}
	defer func() {
		if _, err := client.CloudBrowsers.Stop(ctx, launched.ID); err != nil {
			log.Printf("stop browser: %v", err)
		}
	}()
	profile, err := client.CloudBrowsers.Get(ctx, launched.ID)
	if err != nil {
		log.Fatal(err)
	}
	fmt.Println(profile.ID, profile.Runtime.Status)
}
