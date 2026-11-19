package internal

import (
	"fmt"
	"os"
	"path/filepath"
	"strings"

	"github.com/spf13/viper"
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

func CreateTemplate(folderPath string, mode string) error {
	// get project name from config
	project_name := viper.Get("project_name")
	if project_name == nil {
		return fmt.Errorf("Error: project_name not defined in config.")
	}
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
