package internal

import (
	"fmt"
	"os"
	"path/filepath"
	"regexp"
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

func CreateTagRegex(tag string) string {
	var tag_regex string = `<.*?>((?:.|\s)*?)<\/>`
	var class_regex *regexp.Regexp = regexp.MustCompile(`\.([^.#]+)`)
	var id_regex *regexp.Regexp = regexp.MustCompile(`#([^.#]+)`)

	// get tag_name, class, id
	var tag_name string = string(regexp.MustCompile(`\b[^.#]+`).Find([]byte(tag)))
	var id string = string(id_regex.FindSubmatch([]byte(tag))[1])
	var classes [][][]byte = class_regex.FindAllSubmatch([]byte(tag), -1)
	var class string
	for i, b := range classes {
		if i == 0 {
			class += string(b[1])
		} else {
			class += " " + string(b[1])
		}
	}
	fmt.Printf("tag name: %s\n", tag_name)
	fmt.Printf("id: %s\n", id)
	fmt.Printf("class: %s\n", class)

	// insert tag_name, class, id into tag_regex
	tag_regex = tag_regex[:1] + tag_name + tag_regex[1:20] + tag_name + tag_regex[20:]

	return tag_regex
}
