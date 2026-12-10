package checks

import (
	"fmt"
	"net/http"
	"os"
	"path/filepath"
	"regexp"
	"strings"
	"time"
)

var tagUrlRegex *regexp.Regexp = regexp.MustCompile(`<img.*\bsrc="(.+?)"\B.*>|<a.*\bhref="(.+?)"\B.*>`)

func checkUrl(tag string, url []byte) error {
	// check if url is local/remote
	if m, err := regexp.Match(`https://`, url); !m || err != nil {
		if !m {
			return fmt.Errorf("[ERR] Error: local url used in %s.\n", url)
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

	if res.StatusCode != 200 {
		return fmt.Errorf("[ERR] Error: %s is not available.\n", string(url))
	} // check if url is available
	m, err := regexp.Match(`image/.*`, []byte(res.Header.Get("Content-Type")))
	if strings.Contains(tag, "img") && (!m || err != nil) {
		if !m {
			return fmt.Errorf("[ERR] Error: %s does not return image.\n", string(url))
		}
	} // check if img tag url returns image

	return nil
}

func CheckTagUrl(path string) (bool, error) {
	// check all img tag url is remote url + available
	var pass bool = true

	// get pc, mo contents
	var pcContent []byte
	var moContent []byte
	pcContent, err := os.ReadFile(filepath.Join(path, "pc/index.html"))
	if err != nil {
		return false, err
	}
	moContent, _ = os.ReadFile(filepath.Join(path, "mo/index.html"))

	// check all url in img tag
	tagUrlList := tagUrlRegex.FindAllSubmatch(pcContent, -1)
	for _, tag := range tagUrlList {
		// check if url is remote url
		url := tag[1]
		if err := checkUrl(string(tag[0]), url); err != nil && len(url) != 0 {
			return false, err
		}
	}
	if len(moContent) > 0 {
		tagUrlList = tagUrlRegex.FindAllSubmatch(moContent, -1)
		for _, tag := range tagUrlList {
			// check if url is local url
			url := tag[1]
			if err := checkUrl(string(tag[0]), url); err != nil && len(url) != 0 {
				return false, err
			}
		}
	}

	return pass, nil
}
