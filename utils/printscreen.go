package utils

import (
	"context"
	"fmt"
	"image"
	"image/png"
	"log"
	"os"
	"strings"
	"time"

	"github.com/chromedp/chromedp"
	"github.com/kbinani/screenshot"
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

	splitedSite := strings.Split(site, ".")
	epoch := time.Now().UTC().Unix()
	filename := fmt.Sprintf("%s_%d.%s", splitedSite[1], epoch, ext)
	if err := os.WriteFile(filename, buf, 0664); err != nil {
		log.Fatal(err)
	}

	log.Printf("Screenshot success! saved in %s", filename)
}

// save *image.RGBA to filePath with PNG format.
func save(img *image.RGBA, filePath string) {
	file, err := os.Create(filePath)
	if err != nil {
		panic(err)
	}
	defer file.Close()
	err = png.Encode(file, img)
	if err != nil {
		panic(err)
	}
}

func CaptureDisplays() {
	// Capture each displays.
	n := screenshot.NumActiveDisplays()
	if n <= 0 {
		panic("Active display not found")
	}

	var all image.Rectangle = image.Rect(0, 0, 0, 0)

	for i := 0; i < n; i++ {
		bounds := screenshot.GetDisplayBounds(i)
		all = bounds.Union(all)

		img, err := screenshot.CaptureRect(bounds)
		if err != nil {
			panic(err)
		}
		fileName := fmt.Sprintf("%d_%dx%d.png", i, bounds.Dx(), bounds.Dy())
		save(img, fileName)

		fmt.Printf("#%d : %v \"%s\"\n", i, bounds, fileName)
	}

	// Capture all desktop region into an image.
	fmt.Printf("%v\n", all)
	img, err := screenshot.Capture(all.Min.X, all.Min.Y, all.Dx(), all.Dy())
	if err != nil {
		panic(err)
	}
	save(img, "all.png")
}
