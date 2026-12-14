package main

import (
	"SimpleDocker/container"
	"fmt"

	log "github.com/sirupsen/logrus"
	"github.com/urfave/cli"
)

var runCommand = cli.Command{
	Name: "run",
	Usage: `Create a container with namespace and cgroups limit
			mydocker run -it [command]`,

	/*
		Go语法：
		cli.flag里面是这样：

		type Flag interface {
		fmt.Stringer
		// Apply Flag settings to the given flag set
		Apply(*flag.FlagSet)
		GetName() string
		}
		为什么实现时候是
		cli.BoolFlag{
				Name:  "it", // 简单起见，这里把 -i 和 -t 参数合并成一个
				Usage: "enable tty",
			},
		这是因为：切片字面量 []cli.Flag{ X } 里,X 的位置期望是 cli.Flag 接口类型。
		你放一个 cli.BoolFlag 值进去,编译器会自动做隐式接口转换(把具体值包装成接口值),前提是 BoolFlag 实现了 Flag 的全部方法。
		实现了就编译通过,没实现就报错
	*/

	Flags: []cli.Flag{
		cli.BoolFlag{
			Name:  "it", // 简单起见，这里把 -i 和 -t 参数合并成一个
			Usage: "enable tty",
		},
	},
	/*
		这里是run命令执行的真正函数。
		1.判断参数是否包含command
		2.获取用户指定的command
		3.调用Run function去准备启动容器:
	*/
	Action: func(context *cli.Context) error {
		if len(context.Args()) < 1 {
			return fmt.Errorf("missing container command")
		}
		//cmd := context.Args().Get(0)
		tty := context.Bool("it")
		Run(tty, context.Args())
		return nil
	},
}

var initCommand = cli.Command{
	Name:  "init",
	Usage: "Init container process run user's process in container. Do not call it outside",
	/*
		1.获取传递过来的 command 参数
		2.执行容器初始化操作
	*/
	Action: func(context *cli.Context) error {
		log.Infof("init come on")
		cmd := context.Args().Get(0)
		log.Infof("command: %s", cmd)
		err := container.RunContainerInitProcess()
		return err
	},
}
