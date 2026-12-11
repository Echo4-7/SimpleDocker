// 使用 urfave/cli 提供 的命令行工具定义了 mydocker 的几个基本命令，包括 runCommand和 initCommand
// 然后在 app.Before 内初始化 logrus 的日志配置。
package main

import (
	"os"

	log "github.com/sirupsen/logrus"

	"github.com/urfave/cli"
)

const usage = `mydocker is a simple container runtime implementation.
			   The purpose of this project is to learn how docker works and how to write a docker by ourselves
			   Enjoy it, just for fun.`

func main() {
	app := cli.NewApp()
	app.Name = "mydocker"
	app.Usage = usage

	// 注册子命令， 类似：mydocker run ...或者mydocker init ...
	app.Commands = []cli.Command{
		initCommand,
		runCommand,
	}

	// Before 会在任何子命令执行之前先跑一次,相当于全局的"init"钩子
	app.Before = func(context *cli.Context) error {
		// Log as JSON instead of the default ASCII formatter.
		log.SetFormatter(&log.JSONFormatter{})

		log.SetOutput(os.Stdout)
		return nil
	}

	if err := app.Run(os.Args); err != nil {
		log.Fatal(err)
	}
}
