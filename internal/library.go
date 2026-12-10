package internal

import (
	"archive/zip"
	"bytes"
	"custom-cli/checks"
	"fmt"
	"io"
	"io/fs"
	"os"
	"path/filepath"
	"regexp"
	"slices"
	"strconv"
	"strings"

	"github.com/spf13/viper"
	"golang.org/x/net/html"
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

func prettifyContent(raw string, indent string) (pretty string, err error) {
	r := strings.NewReader(raw)
	z := html.NewTokenizer(r)
	pretty = ""
	depth := 0
	prevToken := html.CommentToken
	for {
		tt := z.Next()
		tokenString := string(z.Raw())

		// strip away newlines
		if tt == html.TextToken {
			stripped := strings.Trim(tokenString, "\n")
			if len(stripped) == 0 {
				continue
			}
		}

		if tt == html.EndTagToken {
			depth -= 1
		}

		if tt != html.TextToken {
			if prevToken != html.TextToken {
				pretty += "\n"
				for i := 0; i < depth; i++ {
					pretty += indent
				}
			}
		}

		pretty += tokenString

		// last token
		if tt == html.ErrorToken {
			break
		} else if tt == html.StartTagToken {
			depth += 1
		}
		prevToken = tt
	}
	return strings.Trim(pretty, "\n"), nil
}

func compileHtmlCss(path string) ([][]byte, error) {
	contents := [][]byte{}
	// get html, css
	var (
		pcHtml []byte
		pcCSS  []byte
		moHtml []byte
		moCSS  []byte
	)
	pcHtml, err := os.ReadFile(filepath.Join(path, "pc/index.html"))
	if err != nil {
		return nil, err
	}
	pcCSS, err = os.ReadFile(filepath.Join(path, "pc/style.css"))
	if err != nil {
		return nil, err
	}
	moHtml, err = os.ReadFile(filepath.Join(path, "mo/index.html"))
	if err != nil {
		return nil, err
	}
	moCSS, err = os.ReadFile(filepath.Join(path, "mo/style.css"))
	if err != nil {
		return nil, err
	}

	// compile html, css into content string
	var (
		pcContent []byte
		moContent []byte
		m         []int
	)
	m = regexp.MustCompile(`</body>`).FindIndex(pcHtml)
	if m == nil {
		return nil, fmt.Errorf("[ERR] Error: can not compile pc/index.html and pc/style.css.\n%s", "can not find </body> in pc/index.html")
	}
	pcContent = bytes.Join([][]byte{pcHtml[:m[0]], []byte("<style>"), pcCSS, []byte("</style>"), pcHtml[m[0]:]}, []byte(""))
	pcContent = regexp.MustCompile(`>(\s+?)\b`).ReplaceAll(pcContent, []byte(">"))
	if pretty, err := prettifyContent(string(pcContent), "	"); err == nil {
		pcContent = []byte(pretty)
	}
	if len(moHtml) != 0 {
		m = regexp.MustCompile(`</body>`).FindIndex(moHtml)
		if m == nil {
			return nil, fmt.Errorf("[ERR] Error: can not compile pc/index.html and mo/style.css.\n%s", "can not find </body> in mo/index.html")
		}
		moContent = bytes.Join([][]byte{moHtml[:m[0]], []byte("<style>"), moCSS, []byte("</style>"), moHtml[m[0]:]}, []byte(""))
		moContent = regexp.MustCompile(`>\s+?<`).ReplaceAll(moContent, []byte("><"))
		if pretty, err := prettifyContent(string(moContent), "	"); err == nil {
			moContent = []byte(pretty)
		}
	}

	contents = append(contents, pcContent, moContent)

	return contents, nil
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
	var contentsPath string = filepath.Join(wd, "contents")
	// run content checks
	if !force {
		pass, err := checks.CheckTagUrl(contentsPath)
		if !pass || err != nil {
			return "", err
		}
	} // if force, bypass content checks

	// get contents
	contents, err := compileHtmlCss(contentsPath)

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

	// write contents to export zip
	w := zip.NewWriter(dst)
	defer w.Close()
	// copy pcHtml to export zip
	pcExport, err := w.Create(fmt.Sprintf("%s_PC.html", projectName))
	if err != nil {
		return "", err
	}
	if _, err := io.Writer.Write(pcExport, contents[0]); err != nil {
		return "", err
	}
	// copy moHtml to export zip
	if contents[1] != nil {
		moExport, err := w.Create(fmt.Sprintf("%s_MO.html", projectName))
		if err != nil {
			return "", err
		}
		if _, err := io.Writer.Write(moExport, contents[1]); err != nil {
			return "", err
		}
	}
	w.Close()

	return version, nil
}
