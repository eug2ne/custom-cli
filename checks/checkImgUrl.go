package checks

import (
	"fmt"
	"net/http"
	"os"
	"path/filepath"
	"regexp"
	"time"
)

// TODO: extend check to hyperlink url

var imgTagRegex *regexp.Regexp = regexp.MustCompile(`<img.*\bsrc="(.+?)"\B.*>`)

func checkUrl(url []byte) error {
	// check if url is local/remote
	if m, err := regexp.Match(`https://`, url); !m || err != nil {
		if !m {
			return fmt.Errorf("[ERR] Error: local url used in index.html.\n")
		}
		if err != nil {
			return fmt.Errorf("[ERR] Error: can not check if %s is local url.\n%s", string(url), err)
		}
	}

	// check remote url availability
	client := &http.Client{
		Timeout: time.Second * 10,
	}
	req, err := http.NewRequest("GET", string(url), nil)
	if err != nil {
		return err
	}
	res, err := client.Do(req)
	if err != nil {
		return err
	}

	if res.StatusCode == 404 {
		return fmt.Errorf("[ERR] Error: %s is not available.\n", string(url))
	}
	if m, err := regexp.Match(`image/.*`, []byte(res.Header.Get("Content-Type"))); !m || err != nil {
		if !m {
			return fmt.Errorf("[ERR] Error: %s does not return image.\n", string(url))
		}
	}

	return nil
}

func CheckImgUrl(wd string) (bool, error) {
	// check all img tag url is remote url + available
	var pass bool = true

	// get pc, mo contents
	var contentsPath string = filepath.Join(wd, "contents")
	var pcContent []byte
	var moContent []byte
	pcContent, err := os.ReadFile(filepath.Join(contentsPath, "pc/index.html"))
	if err != nil {
		return false, err
	}
	moContent, _ = os.ReadFile(filepath.Join(contentsPath, "mo/index.html"))

	// check all url in img tag
	imgTagList := imgTagRegex.FindAllSubmatch(pcContent, -1)
	for _, tag := range imgTagList {
		// check if url is remote url
		url := tag[1]
		if err := checkUrl(url); err != nil {
			return false, err
		}
	}
	if len(moContent) > 0 {
		imgTagList = imgTagRegex.FindAllSubmatch(moContent, -1)
		for _, tag := range imgTagList {
			// check if url is local url
			url := tag[1]
			if err := checkUrl(url); err != nil {
				return false, err
			}
		}
	}

	return pass, nil
}
