# greating-cli
> Version: 1.0.0
> 
> Created by: Jiwon Kang

custom CLI tool for auto-generating and managing simple HTML, CSS, JS based webpage publish files and rendering content in local server and remote url

## Install
> [!BUG]
> After go install github.com/eug2ne/custom-cli > custom-cli create test --mo --git results 'open .\templates\indexLayout.go.tmpl: The system cannot find the path specified.'

Make sure Go is installed in system. Then install the CLI tool with the command below.
```zsh
go install github.com/eug2ne/custom-cli
```

Check if the CLI tool was installed successfully.
```zsh
custom-cli --version
> 1.0.0
```
---
## Commands
### create /project_name/
```zsh
custom-cli create /project_name/ --mo --git
```
create project directory with /project_name/ under current directory. project directory has following default structure.

```text
example_project
│ config.json
├─assets/
│       // this is where all the local assets (img, fonts, etc) are stored
├─contents/
│  ├─mo/
│  │    index.html
│  │    style.css
│  └─pc/
│       index.html
│       style.css
└─versions/
│       // this is where all the exported .zip files are stored
```

- ```--mo``` (opt.): create mo/index.html, mo/style.css under contents/
- ```--git``` (opt.): create project directory as Git repository

### serve
#### local rendering
```zsh
custom-cli serve -p /port/ -s
```
runs local server that renders index.html in contents/.
if user turns on remote view on browser tool and mo/index.html is provided, **local server automatically renders mobile version.**

- ```-p /port/```: when provided, runs server at given /port/. searches project config.json by default
- ```-s``` (opt.): save given flag values to project config.json

#### remote rendering
```zsh
custom-cli serve -r --mo -u "/url/" -t /tag/ -c /cookie/ -s
```
opens remote url in headless browser and replaces content under HTML tag with index.html.

- ```-mo```: renders mobile version of content. if mo/index.html is not provided, **renders pc/index.html in mobile view.** (*remote rendering does not automatically switch pc, mobile version rendering.*)
- ```-u "/url/"```: remote url to open in headless browser. searches project config.json by default
- ```-t /tag/```: HTML tag to replace child elements with pc/index.html or mo/index.html. searches project config.json by default
    - **/tag/ follows CSS selector syntax**
    - (ex.) div.class-name#id-name >> <div class="class-name" id="id-name" >(...replace with index.html from contents/...)</div>
- ```-c /cookie/``` (opt.): pass /cookie/ as cookie when opening remote url in headless browser
- ```-s``` (opt.): save given flag values to project config.json

### export
```zsh
custom-cli export --force -v /version/
```
