package internal

import (
	"context"
	"fmt"
	"log"
	"net/http"
	"os"
	"path/filepath"
	"regexp"
	"time"

	"github.com/chromedp/cdproto/page"
	"github.com/chromedp/chromedp"
)

var mo_regex string = `Android|webOS|iPhone|iPad|iPod|BlackBerry|IEMobile|Opera Mini|Mobile`
var content_regex *regexp.Regexp = regexp.MustCompile(`<div id="promotion-page">(?:.|\s)*?<\/div>\s+<style>(?:.|\s)*?<\/style>`)

func localHandler(path string) func(w http.ResponseWriter, r *http.Request) {
	return func(w http.ResponseWriter, r *http.Request) {
		// get content from path
		var pcInfo os.FileInfo
		pcHtml, err := os.Open(filepath.Join(path, "pc/index.html"))
		if err != nil {
			http.Error(w, err.Error(), 404)
			return
		}
		defer pcHtml.Close()
		pcInfo, err = pcHtml.Stat()
		if err != nil {
			http.Error(w, err.Error(), 500)
			return
		}

		var moInfo os.FileInfo
		moHtml, err := os.Open(filepath.Join(path, "mo/index.html"))
		if err == nil {
			defer moHtml.Close()
			moInfo, err = moHtml.Stat()
			if err != nil {
				http.Error(w, err.Error(), 500)
				return
			}
		}

		// check if request is from pc/mo
		match, _ := regexp.MatchString(mo_regex, r.UserAgent())
		fmt.Printf("mo: %v\n", match)
		if match && moInfo != nil {
			fmt.Printf("serve mobile content\n")
			// serve mo content
			http.ServeContent(w, r, moInfo.Name(), time.Now(), moHtml)
		} else {
			// serve pc content
			http.ServeContent(w, r, pcInfo.Name(), time.Now(), pcHtml)
		}
	}
}

func RunLocal(port int16, path string) {
	http.HandleFunc("/", localHandler(path))
	log.Fatal(http.ListenAndServe(fmt.Sprintf(":%v", port), nil))
}

func RunRemote(url string, tag string, path string) error {
	// get pc, mo content from path
	var pcHtml string
	pcByte, err := os.ReadFile(filepath.Join(path, "pc/index.html"))
	if err != nil {
		return err
	}
	pcByte = content_regex.Find(pcByte)
	pcByte = regexp.MustCompile(`\s`).ReplaceAll(pcByte, []byte("")) // remove all space letters
	pcHtml = string(pcByte)

	var moHtml string
	moByte, err := os.ReadFile(filepath.Join(path, "mo/index.html"))
	if err == nil {
		moByte = content_regex.Find(moByte)
		moByte = regexp.MustCompile(`\s`).ReplaceAll(moByte, []byte("")) // remove all space letters
		moHtml = string(moByte)
	}
	fmt.Println(moHtml)

	// open url page chromedp
	ctx, cancel := chromedp.NewContext(context.Background(), chromedp.WithVisibleWindow())
	defer cancel()

	if err := chromedp.Do(ctx, chromedp.Navigate(url), chromedp.WaitVisible(tag)); err != nil {
		return err
	}

	if _, err := chromedp.Call(ctx, page.SetLifecycleEventsEnabled, page.SetLifecycleEventsEnabledParams{Enabled: true}); err != nil {
		return err
	}
	res, err := chromedp.Run(ctx, chromedp.WaitEvent(page.DomContentEventFired, nil,
		chromedp.Evaluate[chromedp.Void](fmt.Sprintf(`console.log(document.querySelector('%[1]s')); document.querySelector('%[1]s').innerHTML = '%[2]s';`, tag, pcHtml)),
	))
	fmt.Println(res)
	if err != nil {
		return err
	}

	// replace innerHtml of seleected element with content
	// TODO: replace content every time on reload
	// TODO: replace innerHtml of selected element with moHtml if page is in mobile view
	// listenCtx, stop := context.WithCancel(ctx)
	// defer stop()
	// var wg sync.WaitGroup
	// wg.Go(func() {
	// 	chromedp.Run(ctx, chromedp.Evaluate[chromedp.Void](fmt.Sprintf(`
	// 		document.querySelector('%[1]s').innerHTML = '%[2]s';
	// 	`, tag, pcHtml)))
	// })

	// load := func(ev page.EventLifecycleEvent) bool {
	// 	fmt.Printf("event: %s\n", ev.Name)
	// 	return ev.Name == "load"
	// }
	// loadAction := func(ctx context.Context, t *chromedp.Target) chromedp.Void {
	// 	chromedp.Do(ctx,
	// 		chromedp.WaitVisible(tag),
	// 		chromedp.Evaluate[chromedp.Void](fmt.Sprintf(`
	// 			document.querySelector('%[1]s').innerHTML = '%[2]s';
	// 		`, tag, pcHtml)),
	// 	)
	// 	return chromedp.Void{}
	// }
	// _, err = chromedp.Run(ctx, chromedp.WaitEvent(page.LoadEventFired, nil, chromedp.Steps(
	// 	chromedp.WaitVisible(tag),
	// 	chromedp.Evaluate[chromedp.Void](fmt.Sprintf(`document.querySelector('%[1]s').innerHTML = '%[2]s';`, tag, pcHtml)),
	// )))

	chromedp.WaitClosed(ctx)

	return nil
}
