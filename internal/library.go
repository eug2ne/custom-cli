package internal

import (
	"archive/zip"
	"custom-cli/checks"
	"fmt"
	"html/template"
	"io/fs"
	"os"
	"path/filepath"
	"regexp"
	"slices"
	"strconv"
	"strings"

	"github.com/spf13/viper"
	"github.com/yosssi/gohtml"
	"golang.org/x/net/html"
)

type templData struct {
	ProjectName string
	Mode        string
}

type expData struct {
	ProjectName string
	Mode        string
	HTML        template.HTML
	CSS         template.CSS
}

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

func getContents(path string) ([]string, error) {
	contents := []string{}
	// get html, css contents
	var (
		f      []byte
		pcHtml string
		pcCSS  string
		moHtml string
		moCSS  string
	)
	f, err := os.ReadFile(filepath.Join(path, "pc/index.html"))
	if err != nil {
		return nil, err
	}
	pcHtml = string(content_regex.Find(f))
	f, err = os.ReadFile(filepath.Join(path, "pc/style.css"))
	if err != nil {
		return nil, err
	}
	pcCSS = string(f)
	f, err = os.ReadFile(filepath.Join(path, "mo/index.html"))
	if err == nil {
		moHtml = string(content_regex.Find(f))
	}
	f, err = os.ReadFile(filepath.Join(path, "mo/style.css"))
	if err == nil {
		moCSS = string(f)
	}

	contents = append(contents, pcHtml, pcCSS, moHtml, moCSS)

	return contents, nil
}

func CreateTemplate(projectName string, folderPath string, mode string) error {
	// get index.html template
	tmpl, err := template.New("indexLayout.go.tmpl").ParseFiles(`.\templates\indexLayout.go.tmpl`)
	if err != nil {
		return err
	}

	// create index.html, style.css in received folderPath
	if strings.HasSuffix(folderPath, "contents") {
		// create folder
		os.MkdirAll(filepath.Join(folderPath, mode), os.ModePerm)

		// create index.html using template
		f, err := os.Create(filepath.Join(folderPath, mode, "index.html"))
		if err != nil {
			return err
		}
		if err := tmpl.Execute(f, templData{projectName, strings.ToUpper(mode)}); err != nil {
			return err
		}
		// create style.css
		if err := os.WriteFile(filepath.Join(folderPath, mode, "style.css"), []byte(""), os.ModePerm); err != nil {
			return fmt.Errorf("[ERR] File Error: Can not create file %s.\n%s", filepath.Join(folderPath, mode, "style.css"), err.Error())
		}
	} else if strings.HasSuffix(folderPath, mode) {
		// create index.html using template
		f, err := os.Create(filepath.Join(folderPath, mode, "index.html"))
		if err != nil {
			return err
		}
		if err := tmpl.Execute(f, templData{projectName, strings.ToUpper(mode)}); err != nil {
			return err
		}
		// create style.css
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
	contents, err := getContents(contentsPath)
	if err != nil {
		return "", err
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

	// get export layout template
	tmpl, err := template.New("exportLayout.go.tmpl").ParseFiles(`C:\Users\GFuser\Documents\dev\greatingCLI\templates\exportLayout.go.tmpl`)
	if err != nil {
		return "", err
	}
	// write contents to export zip
	w := zip.NewWriter(dst)
	defer w.Close()
	// copy pc contents to export zip
	pcExport, err := w.Create(fmt.Sprintf("%s_PC.html", projectName))
	if err != nil {
		return "", err
	}
	if err := tmpl.Execute(gohtml.NewWriter(pcExport), expData{projectName, "PC", template.HTML(contents[0]), template.CSS(contents[1])}); err != nil {
		return "", err
	}
	// copy mo contents to export zip
	if len(contents[2]) != 0 {
		moExport, err := w.Create(fmt.Sprintf("%s_MO.html", projectName))
		if err != nil {
			return "", err
		}
		if err := tmpl.Execute(gohtml.NewWriter(moExport), expData{projectName, "MO", template.HTML(contents[2]), template.CSS(contents[3])}); err != nil {
			return "", err
		}
	}
	w.Close()

	return version, nil
}
