package main

import (
	"context"
	"log"
	"os"

	adscrawl "github.com/AdsCrawl/adscrawl-go"
)

func main() {
	client, err := adscrawl.NewClient(adscrawl.Config{})
	if err != nil {
		log.Fatal(err)
	}
	png, err := client.Screenshot(context.Background(), adscrawl.ScreenshotOptions{
		PageOptions: adscrawl.PageOptions{
			BrowserSettings: adscrawl.BrowserSettings{Viewport: &adscrawl.Viewport{Width: 1440, Height: 900}},
			URL:             "https://www.adscrawl.net", WaitUntil: "load",
		},
		FullPage: boolPtr(true),
	})
	if err != nil {
		log.Fatal(err)
	}
	if err := os.WriteFile("page.png", png, 0600); err != nil {
		log.Fatal(err)
	}
}

func boolPtr(value bool) *bool { return &value }
