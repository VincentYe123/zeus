package main

import (
	"fmt"
	"os"

	"github.com/urfave/cli/v2"
	"gitlab.qomolo.com/changqing.ye/zeus/tools/z-boot/internal/project"
	"gitlab.qomolo.com/changqing.ye/zeus/tools/z-boot/internal/server"
)

func main() {
	app := &cli.App{
		// 注册子命令
		Commands: []*cli.Command{
			project.GenProjectCmd,
			server.GenServerCmd,
		},
		Usage: `z-boot a toolbox for zeus`,
	}

	err := app.Run(os.Args)
	if err != nil {
		_, _ = fmt.Fprintf(os.Stderr, "%s\n", err.Error())
	}
}
