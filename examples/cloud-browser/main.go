package main

import (
	"context"
	"fmt"
	adscrawl "github.com/AdsCrawl/adscrawl-go"
	"log"
	"time"
)

func run() (err error) {
	client, err := adscrawl.NewClient(adscrawl.Config{})
	if err != nil {
		return err
	}
	ctx := context.Background()
	profile, err := client.CloudBrowsers.Create(ctx, adscrawl.CreateCloudBrowserOptions{
		Remark: "Agent workflow", BrowserSettings: &adscrawl.BrowserSettings{CountryCode: "GLOBAL"},
	})
	if err != nil {
		return err
	}
	defer func() {
		cleanup, cancel := context.WithTimeout(context.Background(), 120*time.Second)
		defer cancel()
		result, stopErr := client.CloudBrowsers.Stop(cleanup, profile.ID)
		for stopErr == nil && result.Runtime.Status != "stopped" {
			select {
			case <-cleanup.Done():
				stopErr = cleanup.Err()
			case <-time.After(time.Second):
			}
			if stopErr != nil {
				break
			}
			state, pollErr := client.CloudBrowsers.Get(cleanup, profile.ID)
			stopErr, result.Runtime = pollErr, state.Runtime
		}
		if stopErr != nil {
			err = fmt.Errorf("stop unconfirmed for %s; inspect and retry stop: %w", profile.ID, stopErr)
		}
	}()
	result, err := client.CloudBrowsers.Start(ctx, profile.ID, adscrawl.StartCloudBrowserOptions{})
	if err != nil {
		return err
	}
	fmt.Println(profile.ID, result.Runtime.Status, result.Runtime.CDPBaseURL != nil)
	// Connect over CDP when CDPBaseURL is non-nil; keep connection URLs private.
	// Open ConnectURL as the profile owner for manual intervention.
	return nil
}
func main() {
	if err := run(); err != nil {
		log.Fatal(err)
	}
}
