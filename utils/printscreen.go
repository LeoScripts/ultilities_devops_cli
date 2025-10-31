package utils

import (
	"context"
	"fmt"
	"log"
	"os"
	"strings"
	"time"

	"github.com/chromedp/chromedp"
)

func GetChromeScreenShot(site string, quality int) {
	url := fmt.Sprintf("https://%s/", site)

	var buf []byte

	var ext string = "png"
	if quality < 100 {
		ext = "jpeg"
	}

	log.Printf("Capture your screen of site %s", url)

	var options []chromedp.ExecAllocatorOption
	options = append(options, chromedp.WindowSize(900, 1600))             //size screen
	options = append(options, chromedp.DefaultExecAllocatorOptions[:]...) //cofigure exection to default

	actx, acancel := chromedp.NewExecAllocator(context.Background(), options...) //execute in background
	defer acancel()

	ctx, cancel := chromedp.NewContext(actx)
	defer cancel()

	tasks := chromedp.Tasks{
		chromedp.Navigate(url),
		chromedp.Sleep(3 * time.Second),
		chromedp.CaptureScreenshot(&buf),
	}

	// run
	if err := chromedp.Run(ctx, tasks); err != nil {
		log.Fatal(err)
	}

	siteName := strings.Split(site, ".")
	epoch := time.Now().UTC().Unix()
	filename := fmt.Sprintf("%s_%d.%s", siteName[1], epoch, ext)
	if err := os.WriteFile(filename, buf, 0664); err != nil {
		log.Fatal(err)
	}

	log.Printf("Screenshot success! saved in %s", filename)
}
