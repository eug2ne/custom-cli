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

	"github.com/chromedp/cdproto/cdp"
	"github.com/chromedp/cdproto/network"
	"github.com/chromedp/chromedp"
	"github.com/chromedp/chromedp/device"
)

var mo_regex string = `Android|webOS|iPhone|iPad|iPod|BlackBerry|IEMobile|Opera Mini|Mobile`
var domain_regex *regexp.Regexp = regexp.MustCompile(`https://[^/]+`)
var content_regex *regexp.Regexp = regexp.MustCompile(`<div id="promotion-page">(?:.|\s)*<\/div>\s+`)

func localHandler(path string) func(w http.ResponseWriter, r *http.Request) {
	return func(w http.ResponseWriter, r *http.Request) {
		// get content from path
		var pcInfo os.FileInfo
		pcHtml, err := os.Open(filepath.Join(path, "contents/pc/index.html"))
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
		moHtml, err := os.Open(filepath.Join(path, "contents/mo/index.html"))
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
		if match && moInfo != nil {
			// serve mo content
			http.ServeContent(w, r, moInfo.Name(), time.Now(), moHtml)
		} else {
			// serve pc content
			http.ServeContent(w, r, pcInfo.Name(), time.Now(), pcHtml)
		}
	}
}

func setCookies(pageCtx context.Context, url string, cookie string) error {
	domain := domain_regex.Find([]byte(url))
	cookieList := regexp.MustCompile(`[;=]`).Split(regexp.MustCompile(`\s`).ReplaceAllString(cookie, ""), -1)
	if err := chromedp.Do(pageCtx,
		chromedp.Func(func(pageCtx context.Context, t *chromedp.Target) error {
			for i := 0; i < len(cookieList)-2; i += 2 {
				_, err := cdp.Call(pageCtx, t, network.SetCookie, network.SetCookieParams{
					Name:   cookieList[i],
					Value:  cookieList[i+1],
					Domain: string(domain),
				})
				if err != nil {
					return fmt.Errorf("[ERR] Cookie Error: failed to set %s with value %s.\n%s", cookieList[i], cookieList[i+1], err)
				}
			}
			return nil
		}),
	); err != nil {
		return err
	}

	return nil
}

func remoteRenderer(pageCtx context.Context, url string, tag string, html string, css string, mo bool) error {
	// create renderCtx with timeout
	renderCtx, cancel := context.WithTimeout(pageCtx, 10*time.Second)
	defer cancel()

	if mo && len(html) != 0 {
		// open url page using pageCtx
		if err := chromedp.Do(pageCtx, chromedp.Emulate(device.GalaxyS9), chromedp.Navigate(url), chromedp.WaitReady(tag)); err != nil {
			return fmt.Errorf("[ERR] Browser Error: Error occured while rendering browser page from %s.\n%s", url, err.Error())
		}
		// render page using renderCtx
		if err := chromedp.Do(renderCtx,
			chromedp.Evaluate[chromedp.Void](fmt.Sprintf("document.querySelector('%[1]s').innerHTML = `%[2]s\n<style>\n%[3]s\n</style>`;", tag, html, css)),
		); err != nil {
			return fmt.Errorf("[ERR] Browser Error: Error occured while rendering browser page from %s.\n%s", url, err.Error())
		}
	} else {
		// open url page using pageCtx
		if err := chromedp.Do(pageCtx, chromedp.Navigate(url), chromedp.WaitReady(tag)); err != nil {
			return fmt.Errorf("[ERR] Browser Error: Error occured while rendering browser page from %s.\n%s", url, err.Error())
		}
		// render page using renderCtx
		if err := chromedp.Do(renderCtx,
			chromedp.Evaluate[chromedp.Void](fmt.Sprintf("document.querySelector('%[1]s').innerHTML = `%[2]s\n<style>\n%[3]s\n</style>`;", tag, html, css)),
		); err != nil {
			return fmt.Errorf("[ERR] Browser Error: Error occured while rendering browser page from %s.\n%s", url, err.Error())
		}
	}
	renderCtx.Done()
	fmt.Println("remote rendering complete!")

	return nil
}

func RunLocal(port int16, path string) {
	// serve style
	http.HandleFunc("/style", func(w http.ResponseWriter, r *http.Request) {
		// check if request is from pc/mo
		match, _ := regexp.MatchString(mo_regex, r.UserAgent())
		if _, err := os.Open(filepath.Join(path, "contents/mo/style.css")); err == nil && match {
			// serve mo/style.css
			http.ServeFile(w, r, filepath.Join(path, "contents/mo/style.css"))
		} else {
			// serve pc/style.css
			http.ServeFile(w, r, filepath.Join(path, "contents/pc/style.css"))
		}
	})
	// serve assets
	fs := http.FileServer(http.Dir(filepath.Join(path, "assets")))
	http.Handle("/assets/", http.StripPrefix("/assets/", fs))
	// serve html
	http.HandleFunc("/", localHandler(path))
	log.Fatal(http.ListenAndServe(fmt.Sprintf(":%v", port), nil))
}

func RunRemote(url string, tag string, path string, cookie string, mo bool) error {
	// get pc, mo content from path
	var pcHtml string
	pcByte, err := os.ReadFile(filepath.Join(path, "pc/index.html"))
	if err != nil {
		return fmt.Errorf("[ERR] File Error: Can not find /pc/index.html from %s.\n%s", path, err.Error())
	}
	pcByte = content_regex.Find(pcByte)
	pcHtml = string(pcByte)
	var pcCSS string
	pcByte, err = os.ReadFile(filepath.Join(path, "pc/style.css"))
	if err != nil {
		return fmt.Errorf("[ERR] File Error: Can not find /pc/style.css from %s.\n%s", path, err.Error())
	}
	pcCSS = string(pcByte)

	var moHtml string
	moByte, err := os.ReadFile(filepath.Join(path, "mo/index.html"))
	if err == nil {
		moByte = content_regex.Find(moByte)
		moHtml = string(moByte)
	}
	var moCSS string
	moByte, err = os.ReadFile(filepath.Join(path, "mo/style.css"))
	if err == nil {
		moCSS = string(moByte)
	}

	// create pageCtx using chromedp
	pageCtx, cancel := chromedp.NewContext(context.Background(), chromedp.WithVisibleWindow())
	defer cancel()

	// add cookie to pageCtx
	if len(cookie) != 0 {
		if err := setCookies(pageCtx, url, cookie); err != nil {
			return err
		}
	}

	// apply timeout to page render
	renderCtx, cancel := context.WithTimeout(pageCtx, 10*time.Second)
	defer cancel()

	fmt.Println("remote rendering start...\n")
	// TODO: add ascii art loading bar
	if mo && len(moHtml) != 0 {
		// open url page using pageCtx
		if err := chromedp.Do(pageCtx, chromedp.Emulate(device.GalaxyS9), chromedp.Navigate(url), chromedp.WaitReady(tag)); err != nil {
			return fmt.Errorf("[ERR] Browser Error: Error occured while rendering browser page from %s.\n%s", url, err.Error())
		}
		// render page using renderCtx
		if err := chromedp.Do(renderCtx,
			chromedp.Evaluate[chromedp.Void](fmt.Sprintf("document.querySelector('%[1]s').innerHTML = `%[2]s\n<style>\n%[3]s\n</style>`;", tag, moHtml, moCSS)),
		); err != nil {
			return fmt.Errorf("[ERR] Browser Error: Error occured while rendering browser page from %s.\n%s", url, err.Error())
		}
	} else {
		// open url page using pageCtx
		if err := chromedp.Do(pageCtx, chromedp.Navigate(url), chromedp.WaitReady(tag)); err != nil {
			return fmt.Errorf("[ERR] Browser Error: Error occured while rendering browser page from %s.\n%s", url, err.Error())
		}
		// render page using renderCtx
		if err := chromedp.Do(renderCtx,
			chromedp.Evaluate[chromedp.Void](fmt.Sprintf("document.querySelector('%[1]s').innerHTML = `%[2]s\n<style>\n%[3]s\n</style>`;", tag, pcHtml, pcCSS)),
		); err != nil {
			return fmt.Errorf("[ERR] Browser Error: Error occured while rendering browser page from %s.\n%s", url, err.Error())
		}
	}
	renderCtx.Done()
	fmt.Println("remote rendering complete!")

	chromedp.WaitClosed(pageCtx)

	return nil
}
