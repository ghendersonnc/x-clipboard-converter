package main

import (
	"context"
	_ "embed"
	"log"
	"regexp"
	"strings"
	"time"

	"fyne.io/systray"
	"golang.design/x/clipboard"
)

//go:embed icon.ico
var iconData []byte

func main() {
	systray.Run(onReady, onExit)
}

func clipboardConverter() {
	if err := clipboard.Init(); err != nil {
		log.Fatalf("Failed to init clipboard: %v", err)
	}

	ctx := context.Background()
	ticker := time.NewTicker(1 * time.Second)

	for range ticker.C {
		data, err := clipboard.Read(ctx, clipboard.FmtText)
		if err != nil {
			continue
		}
		copiedText := string(data)

		if regexp.MustCompile(`https:\/\/x\.com\/[^\/]+\/status\/`).MatchString(copiedText) {

			copiedText = strings.ReplaceAll(copiedText, "https://x.com", "https://vxtwitter.com")
			_, err = clipboard.Write(ctx, clipboard.FmtText, []byte(copiedText))
			if err != nil {
				log.Fatalf("Failed to write: %v", err)
			}
		}
	}

}

func onReady() {
	systray.SetIcon(iconData)
	mQuit := systray.AddMenuItem("Quit", "Quits")
	go func() {
		<-mQuit.ClickedCh
		systray.Quit()
	}()

	go clipboardConverter()

}

func onExit() {
}
