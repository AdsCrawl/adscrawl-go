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
	routing := adscrawl.BrowserSettings{CountryCode: "GLOBAL"}
	if server := os.Getenv("ADSCRAWL_PROXY_SERVER"); server != "" {
		username, password := os.Getenv("ADSCRAWL_PROXY_USERNAME"), os.Getenv("ADSCRAWL_PROXY_PASSWORD")
		if (username == "") != (password == "") {
			log.Fatal("set both proxy username and password")
		}
		routing = adscrawl.BrowserSettings{Proxy: &adscrawl.Proxy{Server: server, Username: username, Password: password}}
	} else if os.Getenv("ADSCRAWL_PROXY_USERNAME") != "" || os.Getenv("ADSCRAWL_PROXY_PASSWORD") != "" {
		log.Fatal("set ADSCRAWL_PROXY_SERVER with proxy credentials")
	}
	routing.Viewport = &adscrawl.Viewport{Width: 1440, Height: 900}
	routing.UserAgentMode = "random"
	routing.UserAgentOS = "windows"
	routing.Fingerprint = &adscrawl.Fingerprint{
		WebRTC: "forward", WebGL: "random", WebGPU: "random", WebGLImage: "random",
		Canvas: "random", AudioContext: "random", ClientRects: "random",
		SpeechVoices: "random", Fonts: "random", Hardware: "random", DoNotTrack: "random",
	}
	png, err := client.Screenshot(context.Background(), adscrawl.ScreenshotOptions{
		PageOptions: adscrawl.PageOptions{BrowserSettings: routing, URL: "https://www.browserscan.net/", WaitUntil: "networkidle", TimeoutMS: 60000},
		FullPage:    boolPtr(true),
	})
	if err != nil {
		log.Fatal(err)
	}
	if err := os.WriteFile("browserscan.png", png, 0600); err != nil {
		log.Fatal(err)
	}
}

func boolPtr(value bool) *bool { return &value }
