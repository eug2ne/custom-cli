package internal

import (
	"fmt"
	"log"
	"net/http"
	"os"
	"path/filepath"
	"regexp"

	"github.com/spf13/viper"
)

var mo_regex string = `Android|webOS|iPhone|iPad|iPod|BlackBerry|IEMobile|Opera Mini|Mobile`

func handler(w http.ResponseWriter, r *http.Request) {
	// get project_name as string
	var project_name string = viper.GetString("project_name")
	fmt.Fprintf(w, "Project Name: %s\n", project_name)
	// check if request is from pc/mo
	match, _ := regexp.MatchString(mo_regex, r.UserAgent())
	if match {
		// TODO: retrieve mo content from project
		file, err := os.Open(filepath.Join(project_name, "contents", "mo/index.html"))
		if err != nil {
			http.Error(w, err.Error(), 500)
			return
		}
		defer file.Close()
		fileInfo, err := file.Stat()
		if err != nil {
			http.Error(w, err.Error(), 500)
			return
		}
		http.ServeContent(w, r, fileInfo.Name(), fileInfo.ModTime(), file)
		return
	} else {
		// TODO: retrieve pc content from project
		fmt.Fprintf(w, "this request is from a pc: %v", r.UserAgent())
	}
	// TODO: retrieve content from project
}

func RunLocal(port int16) {
	http.HandleFunc("/", handler)
	log.Fatal(http.ListenAndServe(fmt.Sprintf(":%v", port), nil))
}
