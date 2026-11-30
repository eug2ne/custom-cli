package internal

import (
	"fmt"
	"io"
	"net/http"
	"os"
	"path/filepath"
	"strings"
)

var default_template string = `<!DOCTYPE html>
<html lang="en">
<head>
    <meta charset="UTF-8">
    <meta name="viewport" content="width=device-width, initial-scale=1.0">
    <title></title>
</head>
<body>

    <div id="promotion-page"></div>
    <style></style>

</body>
</html>`
var cookie string = "i18n_redirected=ko; _fwb=102gJlX84SY0K885FfePdgC.1794874694090; vuex={%22member%22:{%22mbrNo%22:%22%22%2C%22customerKey%22:%22%22%2C%22memberInfo%22:{}%2C%22cartCount%22:0%2C%22userPrfle%22:{}%2C%22umemPwd%22:%22%22%2C%22hartData%22:{%22comGbCd%22:%22%22%2C%22stafMgrNo%22:%22%22%2C%22mbrNm%22:%22%22%2C%22positionNm%22:%22%22}}}; _fbp=fb.1.1794874694304.561916633425798215; grb_ck@46faaf13=d0c851e8-e5ec-d2b7-127a-04b25e97821a; grb_ui@46faaf13=5a977ebd-f84d-2674-24bb-e9e425633bf4; _gcl_au=1.1.2025448201.1794874695; _hackle_hid=4825b949-74d2-41b8-bb2a-e6b10eea00cd; _hackle_did_4u1ZxacB5KTh2EhxcAPJibkCgvKcoOgu=4825b949-74d2-41b8-bb2a-e6b10eea00cd; _hackle_mkt_4u1ZxacB=%7B%7D; _hackle_session_id_5KTh2EhxcAPJibkCgvKcoOgu=1794905379779.5b4f4c5a; _hackle_last_event_ts_5KTh2EhxcAPJibkCgvKcoOgu=1794906114878; wcs_bt=s_56892c2154ef:1796015082; _gid=GA1.2.1530861603.1796015083; grb_id_permission@46faaf13=success; grb_ip_permission@46faaf13=success; grb_dynamic_list@=checked%2C%5B%5D; _ga_SDGQ0JP0E7=GS2.1.s1796015083$o9$g0$t1796015083$j60$l0$h0; _ga=GA1.1.1247029439.1794874694; cto_bundle=X6B8I19nZkh5ZHMlMkJMQ2RXRWFEaWFPUEtiMkxrTEZJT00ySzhVcWpiWk1aSDZxMUc4bDE4a1dRb1Zub2clMkJrNVI5TCUyQiUyRkdqWTN0SUlpRVl4cGRsZkFPT1BLS214RDhHaFN6ZHM2WVN1dkpZWGdXJTJCNVJNTTlhU3J3TGpJMG1aWERqeGtnS3VaWEFjNmxJNTJ1eXJtZXhwZ2FQOWZRJTNEJTNE"

func CreateTemplate(project_name string, folderPath string, mode string) error {
	// create index.html, style.css in received folderPath
	var template string = strings.Replace(default_template, "<title></title>", fmt.Sprintf("<title>%s (%s)</title>", project_name, strings.ToUpper(mode)), 1)
	var template_byte []byte = []byte(template)
	if strings.HasSuffix(folderPath, "contents") {
		// create folder
		os.MkdirAll(filepath.Join(folderPath, mode), os.ModePerm)

		// create files
		if err := os.WriteFile(filepath.Join(folderPath, mode, "index.html"), template_byte, os.ModePerm); err != nil {
			return err
		}
		if err := os.WriteFile(filepath.Join(folderPath, mode, "style.css"), []byte(""), os.ModePerm); err != nil {
			return err
		}
	} else if strings.HasSuffix(folderPath, mode) {
		if err := os.WriteFile(filepath.Join(folderPath, "index.html"), template_byte, os.ModePerm); err != nil {
			return err
		}
		if err := os.WriteFile(filepath.Join(folderPath, mode, "style.css"), []byte(""), os.ModePerm); err != nil {
			return err
		}
	} else {
		return fmt.Errorf("Error: folder_path, mode are not correct.")
	}

	return nil
}

func ParseUrlContent(url string) ([]byte, error) {
	req, err := http.NewRequest("GET", url, nil)
	if err != nil {
		return nil, err
	}
	req.Header.Set("cookie", cookie)
	resp, err := http.DefaultClient.Do(req)
	if err != nil {
		return nil, err
	}
	defer resp.Body.Close()
	data, err := io.ReadAll(resp.Body)
	if err != nil {
		return nil, err
	}

	return data, nil
}

// func CreateTagRegex(tag string) string {
// 	var tag_regex string = `<.*?>((?:.|\s)*?)<\/>`
// 	var class_regex *regexp.Regexp = regexp.MustCompile(`\.([^.#]+)`)
// 	var id_regex *regexp.Regexp = regexp.MustCompile(`#([^.#]+)`)

// 	// get tag_name, class, id
// 	var tag_name string = string(regexp.MustCompile(`\b[^.#]+`).Find([]byte(tag)))
// 	// BUG: need to rule out when id, class do not exist in tag
// 	var id string = string(id_regex.FindSubmatch([]byte(tag))[1])
// 	var classes [][][]byte = class_regex.FindAllSubmatch([]byte(tag), -1)
// 	var class string
// 	for i, b := range classes {
// 		fmt.Println(b)
// 		if i == 0 {
// 			class += string(b[1])
// 		} else {
// 			class += " " + string(b[1])
// 		}
// 	}
// 	fmt.Printf("tag name: %s\n", tag_name)
// 	fmt.Printf("id: %s\n", id)
// 	fmt.Printf("class: %s\n", class)

// 	// insert tag_name, class, id into tag_regex
// 	tag_regex = tag_regex[:1] + tag_name + tag_regex[1:20] + tag_name + tag_regex[20:]

// 	return tag_regex
// }
