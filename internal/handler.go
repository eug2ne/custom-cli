package internal

import (
	"fmt"
	"io"
	"log"
	"net/http"
	"os"
	"path/filepath"
	"regexp"
	"time"
)

var mo_regex string = `Android|webOS|iPhone|iPad|iPod|BlackBerry|IEMobile|Opera Mini|Mobile`
var content_regex *regexp.Regexp = regexp.MustCompile(`<div id="promotion-page">(?:.|\s)*?<\/div>\s+<style>(?:.|\s)*?<\/style>`)
var cookie string = "WMONID=-RZGhPTxTDu; grb_ck@5dd9ac23=a95a932b-52c5-4cdb-5ec8-29d83435f99b; _gcl_au=1.1.1239678985.1794818403; _ga=GA1.1.2076593432.1794818403; G_ENABLED_IDPS=google; grb_recent_member_id@5dd9ac23=2434277; grb_ui@5dd9ac23=9da4193c-add0-4913-b8b6-62b05736320e; grb_ck@7075a265=fbc45d6f-9a98-519e-2bef-288d68025393; disuseSpDc=Y; grb_recent_member_id@7075a265=1090473; grb_ui@7075a265=4baf16aa-05a0-49fa-a339-250e1493e7bb; _ga_3RFSNCSRV8=GS2.1.s1795508948$o3$g1$t1795509057$j60$l0$h0; grb_recent_goods@5dd9ac23=180738%2C124129%2C180115%2C171681%2C162982%2C155734%2C176616%2C158466%2C132805%2C180707%2C180604%2C179212; toggleType=market; grb_recent_purchase_goods@5dd9ac23=102184%2C108734%2C177990%2C154788%2C174854%2C102774%2C180697%2C150827%2C141475%2C164528%2C179212%2C150475; _clck=1adylhn%5E2%5Egbg%5E0%5E2511; grb_id_permission@5dd9ac23=success; grb_ip_permission@5dd9ac23=success; gUserId=3%3A0SB5VNFZ205RX; SESSION=74e5a765-2038-4aba-b8af-ba6a360e3cfe; ab.storage.sessionId.7733d22e-db3b-44a4-aefb-ab3af50339d7=%7B%22g%22%3A%225c778a39-85a0-996b-1403-a9b35809aa55%22%2C%22e%22%3A1795588952808%2C%22c%22%3A1795587152808%2C%22l%22%3A1795587152808%7D; ab.storage.deviceId.7733d22e-db3b-44a4-aefb-ab3af50339d7=%7B%22g%22%3A%22e035c5d4-02b9-39d6-3bae-981d6542b8bc%22%2C%22c%22%3A1795509184108%2C%22l%22%3A1795587152809%7D; ab.storage.userId.7733d22e-db3b-44a4-aefb-ab3af50339d7=%7B%22g%22%3A%222434277%22%2C%22c%22%3A1795509196373%2C%22l%22%3A1795587152809%7D; grb_dynamic_list@=checked%2C%5B%5D; _ga_TKNHDB4GHY=GS2.1.s1795587154$o22$g0$t1795587154$j60$l0$h0; _ga_LKMKQ8HZLE=GS2.1.s1795587153$o24$g1$t1795587155$j58$l0$h1053797830; _clsk=18hyd1a%5E1795587157629%5E1%5E1%5Et.clarity.ms%2Fcollect"

func staticFileHandler(path string) func(w http.ResponseWriter, r *http.Request) {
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
	http.HandleFunc("/", staticFileHandler(path))
	log.Fatal(http.ListenAndServe(fmt.Sprintf(":%v", port), nil))
}

func RunRemote(url string, tag string, path string) error {
	// get content from path
	var pcHtml string
	pcByte, err := os.ReadFile(filepath.Join(path, "pc/index.html"))
	if err != nil {
		return err
	}
	pcByte = content_regex.Find(pcByte)
	pcHtml = string(pcByte)
	fmt.Println(pcHtml)

	var moHtml string
	moByte, err := os.ReadFile(filepath.Join(path, "mo/index.html"))
	if err == nil {
		moByte = content_regex.Find(moByte)
		moHtml = string(moByte)
	}
	fmt.Println(moHtml)

	// parse content from url
	req, err := http.NewRequest("GET", url, nil)
	if err != nil {
		return err
	}
	req.Header.Set("cookie", cookie)
	resp, err := http.DefaultClient.Do(req)
	if err != nil {
		return err
	}
	defer resp.Body.Close()
	data, err := io.ReadAll(resp.Body)
	if err != nil {
		return err
	}
	tag_regex := CreateTagRegex(tag)
	regexp.MustCompile(tag_regex).Find(data)
	// TODO: replace submatch with pcHtml or moHtml

	// TODO: open url in browser
	// if err := browser.OpenURL(url); err != nil {
	// 	return err
	// }

	return nil
}
