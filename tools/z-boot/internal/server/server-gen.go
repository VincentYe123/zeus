package server

import (
	"bytes"
	"fmt"
	"io/ioutil"
	"os"
	"path/filepath"
	"runtime"
	"strings"
	"text/template"

	"github.com/gobuffalo/packr/v2"
	"github.com/pkg/errors"
	"github.com/urfave/cli/v2"
)

// Server 服务信息
type Server struct {
	Name       string // 项目名称
	ServerName string // 服务名称
	ServerDir  string // 服务目录
	Dir        string // 服务父目录
	Type       string // 服务类型
	TmplPath   string // 模板路径
	GoVersion  string // Go语言版本
}

// 引导信息
const guideInfo = `Server: {{.Name}}
Type: {{.Type}}
Directory: {{.Dir}}

Init the Server:
	* go into {{.Dir}}
	* configure "GOPROXY" "GOSUMDB" environment variables
	* run "make init" to init env
	* run "make all" to generate code and doc

Learn more information in the examples of the z-boot.
`

// flag名称
const (
	flagServerType string = "type"
	flagServerDir  string = "dir"
)

// 新服务元数据
var newServer Server

// supporting server type
var supportType = []string{"web", "job", "kafka"}

var serverFileMap = map[string]string{
	"cmd.go":         filepath.Join("cmd", "{{.ServerName}}", "{{.ServerName}}.go"),
	"server.go":      filepath.Join("server", "{{.ServerName}}", "server.go"),
	"service.go":     filepath.Join("service", "{{.ServerName}}_service.go"),
	"protobuf.proto": filepath.Join("api", "{{.ServerName}}", "{{.ServerName}}.proto"),
	"handler.go":     filepath.Join("server", "{{.ServerName}}", "handler", "{{.ServerName}}_handler.go"),
}

// GenServerCmd 生成服务
var GenServerCmd = &cli.Command{
	Name:    "new-server",
	Aliases: []string{"ns"},
	Usage:   "generate a base server",
	Flags: []cli.Flag{
		&cli.StringFlag{ // 选择服务类型
			Name:    flagServerType,
			Aliases: []string{"t"},
			Usage: `specify the type of the new server, including: 
					* web、job、kafka`,
			Value: "web",
		},
		&cli.StringFlag{ // 选择服务父文件夹
			Name:    flagServerDir,
			Aliases: []string{"d"},
			Usage:   `specify the parent directory of the new project`,
			Value:   "./",
		},
	},
	Action: func(c *cli.Context) error {
		fmt.Fprintf(os.Stdout, "Server being generating\n")

		// 参数检测
		serverDir, err := filepath.Abs(c.String(flagServerDir))
		if err != nil {
			return err
		}

		newServer.Name = c.Args().Get(0)
		newServer.ServerName = c.Args().Get(1)
		newServer.ServerDir = serverDir
		newServer.Type = c.String(flagServerType)
		newServer.Dir = filepath.Join(serverDir, newServer.Name+"-"+newServer.ServerName)

		version := runtime.Version()
		idx := strings.LastIndex(version, ".")
		newServer.GoVersion = strings.TrimPrefix(version[:idx], "go")

		err = CheckServerProperties()
		if err != nil {
			return err
		}

		// 渲染模板
		_, _ = fmt.Fprintf(os.Stdout, "\t* templates being rendered\n")
		if err = RenderServer(); err != nil {
			return err
		}

		// 移动文件
		_, _ = fmt.Fprintf(os.Stdout, "\t* file being move\n")
		if err = MoveServerFile(); err != nil {
			return err
		}
		_, _ = fmt.Fprintf(os.Stdout, "\t* server created successfully!\n")

		// 输出指示信息
		_ = RenderToStdout(guideInfo, newServer)

		return nil
	},
}

// RenderServer 渲染填充模板
//
//go:generate packr2
func RenderServer() error {
	var box *packr.Box
	switch newServer.Type {
	case "web":
		box = packr.New("webServerBox", "./templates/web")
	case "job":
		box = packr.New("jobServerBox", "./templates/job")
	case "kafka":
		box = packr.New("kafkaServerBox", "./templates/kafka")
	}

	if box == nil {
		return errors.New("no available templates")
	}

	// 构建项目目录
	if err := os.MkdirAll(newServer.Dir, 0o755); err != nil {
		return err
	}

	for _, fname := range box.List() {
		// 读取模板文件
		fileStr, err := box.FindString(fname)
		if err != nil {
			return err
		}

		// 解析填充模板文件
		var byteBuffer []byte
		if strings.HasSuffix(fname, ".tmpl") {
			byteBuffer, err = ParseTmpl(fileStr)
			fname = strings.TrimSuffix(fname, ".tmpl")
			if err != nil {
				return err
			}
		} else {
			byteBuffer = []byte(fileStr)
		}

		// 生成项目文件
		_, err = WriteBaseFile(fname, byteBuffer)
		if err != nil {
			return err
		}
	}

	return nil
}

// ParseTmpl 解析填充tmpl模板文件
func ParseTmpl(tmplStr string) ([]byte, error) {
	tmpl, err := template.New("projectTmpl").Parse(tmplStr)
	if err != nil {
		return nil, err
	}
	var buffer bytes.Buffer
	if err := tmpl.Execute(&buffer, newServer); err != nil {
		return nil, err
	}

	return buffer.Bytes(), nil
}

// WriteBaseFile 已填充模板写入文件
func WriteBaseFile(fname string, buffer []byte) (string, error) {
	if idx := strings.LastIndex(fname, string(os.PathSeparator)); idx > 0 {
		dir := fname[:idx]
		if err := os.MkdirAll(filepath.Join(newServer.Dir, dir), 0o755); err != nil {
			return "", err
		}
	}

	fileName := filepath.Join(newServer.Dir, fname)
	return fileName, ioutil.WriteFile(fileName, buffer, 0o600)
}

// RenderToStdout 渲染到标准输出
func RenderToStdout(text string, data interface{}) error {
	tmpl, err := template.New("tmpl").Parse(text)
	if err != nil {
		return err
	}
	err = tmpl.Execute(os.Stdout, data)
	if err != nil {
		return err
	}
	return nil
}

// CheckServerProperties 检测服务属性
func CheckServerProperties() error {
	if newServer.Name == "" {
		return errors.New("invalid parameter: empty app name")
	}

	if newServer.ServerName == "" {
		return errors.New("invalid parameter: empty server name")
	}

	flg := false
	for _, t := range supportType {
		if t == newServer.Type {
			flg = true
			break
		}
	}
	if !flg {
		return errors.New("invalid parameter: unsupported type")
	}

	if _, err := os.Stat(newServer.Dir); err == nil {
		return errors.New("invalid parameter: server dir existed")
	}

	for _, v := range serverFileMap {
		newPath := strings.ReplaceAll(v, "{{.ServerName}}", newServer.ServerName)
		if _, err := os.Stat(filepath.Join(newServer.ServerDir, newPath)); err == nil {
			return errors.New(fmt.Sprintf("invalid parameter: %s already exists", newPath))
		}
	}

	return nil
}

func MoveServerFile() error {
	for o, n := range serverFileMap {
		oldFilePath := filepath.Join(newServer.Dir, o)
		if _, err := os.Stat(oldFilePath); err != nil {
			continue
		}

		newFilePath := filepath.Join(newServer.ServerDir, strings.ReplaceAll(n, "{{.ServerName}}", newServer.ServerName))
		if _, err := os.Stat(newFilePath); err == nil {
			return errors.New(fmt.Sprintf("%s already exists", newFilePath))
		}

		if err := os.MkdirAll(filepath.Dir(newFilePath), 0o755); err != nil {
			return err
		}

		err := os.Rename(oldFilePath, newFilePath)
		if err != nil {
			return err
		}
	}

	err := os.RemoveAll(newServer.Dir)
	if err != nil {
		return err
	}

	return nil
}
