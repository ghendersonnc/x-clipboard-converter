package main

import (
	"context"
	"log"
	"strings"
	"time"

	"golang.design/x/clipboard"
)

func main() {
	if err := clipboard.Init(); err != nil {
		log.Fatalf("Failed to init clipboard: %v", err)
	}

	ctx := context.Background()
	ticker := time.NewTicker(1 * time.Second)

	for range ticker.C {
		data, err := clipboard.Read(ctx, clipboard.FmtText)
		if err != nil {
			log.Fatalf("Failed to read: %v", err)
		}
		copiedText := string(data)

		if (strings.HasPrefix(copiedText, "https://x.com")) {

			copiedText = strings.ReplaceAll(copiedText, "https://x.com", "https://vxtwitter.com")
			_, err = clipboard.Write(ctx, clipboard.FmtText, []byte(copiedText))
			if err != nil {
				log.Fatalf("Failed to write: %v", err)
			}
		}
	}
}