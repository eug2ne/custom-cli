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

	"github.com/chromedp/chromedp"
	"github.com/chromedp/chromedp/device"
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

func RunRemote(url string, tag string, path string, mo bool) error {
	// get pc, mo content from path
	var pcHtml string
	pcByte, err := os.ReadFile(filepath.Join(path, "pc/index.html"))
	if err != nil {
		return fmt.Errorf("Error: Can not find /pc/index.html from %s.\n%s", path, err.Error())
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

	// open url page chromedp
	ctx, cancel := chromedp.NewContext(context.Background(), chromedp.WithVisibleWindow())
	defer cancel()

	if mo && len(moHtml) != 0 {
		if err := chromedp.Do(ctx, chromedp.Emulate(device.GalaxyS9), chromedp.Navigate(url),
			chromedp.WaitVisible(tag),
			chromedp.Evaluate[chromedp.Void](fmt.Sprintf(`console.log(document.querySelector('%[1]s')); document.querySelector('%[1]s').innerHTML = '%[2]s';`,
				tag, moHtml)),
		); err != nil {
			return fmt.Errorf("Error: Error occured while rendering browser page from %s.\n%s", url, err.Error())
		}
	} else {
		if err := chromedp.Do(ctx, chromedp.Navigate(url),
			chromedp.WaitVisible(tag),
			chromedp.Evaluate[chromedp.Void](fmt.Sprintf(`console.log(document.querySelector('%[1]s')); document.querySelector('%[1]s').innerHTML = '%[2]s';`,
				tag, pcHtml)),
		); err != nil {
			return fmt.Errorf("Error: Error occured while rendering browser page from %s.\n%s", url, err.Error())
		}
	}

	chromedp.WaitClosed(ctx)

	return nil
}
