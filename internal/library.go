package internal

import (
	"archive/zip"
	"fmt"
	"greating-cli/checks"
	"io"
	"io/fs"
	"os"
	"path/filepath"
	"regexp"
	"slices"
	"strconv"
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

var versionRegex *regexp.Regexp = regexp.MustCompile(`[0-9]{1}.[0-9]{1}.[0-9]{1}`)

func updateVersion(v string) string {
	n, _ := strconv.Atoi(strings.Split(v, ".")[2])
	v = v[:len(v)-1] + strconv.Itoa(n+1)

	return v
}

func getVersion(path string) (string, error) {
	var v string = viper.GetString("default_config.version") // default value

	// view all files in root
	root := os.DirFS(path)
	files, err := fs.Glob(root, "*.zip")
	if err != nil {
		return "", err
	}

	var versions []string
	for _, f := range files {
		split := strings.Split(f, "_")
		version := versionRegex.Find([]byte(split[len(split)-1]))
		versions = append(versions, string(version))
	}
	slices.Sort(versions)
	if len(versions) != 0 {
		v = updateVersion(versions[len(versions)-1])
	}

	return v, nil
}

func CreateTemplate(projectName string, folderPath string, mode string) error {
	// create index.html, style.css in received folderPath
	var template string = strings.Replace(default_template, "<title></title>", fmt.Sprintf("<title>%s (%s)</title>", projectName, strings.ToUpper(mode)), 1)
	var template_byte []byte = []byte(template)
	if strings.HasSuffix(folderPath, "contents") {
		// create folder
		os.MkdirAll(filepath.Join(folderPath, mode), os.ModePerm)

		// create files
		if err := os.WriteFile(filepath.Join(folderPath, mode, "index.html"), template_byte, os.ModePerm); err != nil {
			return fmt.Errorf("[ERR] File Error: Can not create file %s.\n%s", filepath.Join(folderPath, mode, "index.html"), err.Error())
		}
		if err := os.WriteFile(filepath.Join(folderPath, mode, "style.css"), []byte(""), os.ModePerm); err != nil {
			return fmt.Errorf("[ERR] File Error: Can not create file %s.\n%s", filepath.Join(folderPath, mode, "style.css"), err.Error())
		}
	} else if strings.HasSuffix(folderPath, mode) {
		if err := os.WriteFile(filepath.Join(folderPath, "index.html"), template_byte, os.ModePerm); err != nil {
			return fmt.Errorf("[ERR] File Error: Can not create file %s.\n%s", filepath.Join(folderPath, "index.html"), err.Error())
		}
		if err := os.WriteFile(filepath.Join(folderPath, "style.css"), []byte(""), os.ModePerm); err != nil {
			return fmt.Errorf("[ERR] File Error: Can not create file %s.\n%s", filepath.Join(folderPath, "style.css"), err.Error())
		}
	} else {
		return fmt.Errorf("[ERR] File Error: %s %s are not correct folderPath and mode.", folderPath, mode)
	}

	return nil
}

func ExportContents(wd string, projectName string, ver string, force bool) (string, error) {
	// run content checks
	if !force {
		pass, err := checks.CheckImgUrl(wd)
		if !pass || err != nil {
			return "", err
		}
	} // if force, bypass content checks

	var contentsPath string = filepath.Join(wd, "contents")
	var pcSource *os.File
	var moSource *os.File
	pcSource, err := os.OpenFile(filepath.Join(contentsPath, "pc/index.html"), os.O_RDONLY, os.ModePerm)
	if err != nil {
		return "", err
	}
	defer pcSource.Close()
	moSource, err = os.OpenFile(filepath.Join(contentsPath, "mo/index.html"), os.O_RDONLY, os.ModePerm)
	if err == nil {
		defer moSource.Close()
	}

	// get new version number
	var version string
	if len(ver) != 0 {
		version = ver
	} else {
		version, err = getVersion(filepath.Join(wd, "versions"))
		if err != nil {
			return "", err
		}
	}
	// create export zip
	var dstPath string = filepath.Join(wd, "versions", fmt.Sprintf("%s_v%s.zip", projectName, version))
	dst, err := os.Create(dstPath)
	if err != nil {
		return "", err
	}
	defer dst.Close()

	w := zip.NewWriter(dst)
	defer w.Close()
	// copy pcSource to export zip
	pcExport, err := w.Create(fmt.Sprintf("%s_PC.html", projectName))
	if err != nil {
		return "", err
	}
	if _, err := io.Copy(pcExport, pcSource); err != nil {
		return "", err
	}
	// copy moSource to export zip
	if moSource != nil {
		moExport, err := w.Create(fmt.Sprintf("%s_MO.html", projectName))
		if err != nil {
			return "", err
		}
		if _, err := io.Copy(moExport, moSource); err != nil {
			return "", err
		}
	}
	w.Close()

	return version, nil
}
