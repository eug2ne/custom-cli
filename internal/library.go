package internal

import (
	"fmt"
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

func CreateTemplate(project_name string, folderPath string, mode string) error {
	// create index.html, style.css in received folderPath
	var template string = strings.Replace(default_template, "<title></title>", fmt.Sprintf("<title>%s (%s)</title>", project_name, strings.ToUpper(mode)), 1)
	var template_byte []byte = []byte(template)
	if strings.HasSuffix(folderPath, "contents") {
		// create folder
		os.MkdirAll(filepath.Join(folderPath, mode), os.ModePerm)

		// create files
		if err := os.WriteFile(filepath.Join(folderPath, mode, "index.html"), template_byte, os.ModePerm); err != nil {
			return fmt.Errorf("Error: Can not create file %s.\n%s", filepath.Join(folderPath, mode, "index.html"), err.Error())
		}
		if err := os.WriteFile(filepath.Join(folderPath, mode, "style.css"), []byte(""), os.ModePerm); err != nil {
			return fmt.Errorf("Error: Can not create file %s.\n%s", filepath.Join(folderPath, mode, "style.css"), err.Error())
		}
	} else if strings.HasSuffix(folderPath, mode) {
		if err := os.WriteFile(filepath.Join(folderPath, "index.html"), template_byte, os.ModePerm); err != nil {
			return fmt.Errorf("Error: Can not create file %s.\n%s", filepath.Join(folderPath, "index.html"), err.Error())
		}
		if err := os.WriteFile(filepath.Join(folderPath, "style.css"), []byte(""), os.ModePerm); err != nil {
			return fmt.Errorf("Error: Can not create file %s.\n%s", filepath.Join(folderPath, "style.css"), err.Error())
		}
	} else {
		return fmt.Errorf("Error: %s %s are not correct folderPath and mode.", folderPath, mode)
	}

	return nil
}
