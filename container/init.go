package container

import (
	"os"
	"syscall"

	log "github.com/sirupsen/logrus"
)

// RunContainerInitProcess 启动容器的init进程
/*
这里的init函数是在容器内部执行的，也就是说，代码执行到这里后，容器所在的进程其实就已经创建出来了，
这是本容器执行的第一个进程。
使用mount先去挂载proc文件系统，以便后面通过ps等系统命令去查看当前进程资源的情况。
*/
func RunContainerInitProcess(command string, args []string) error {
	log.Infof("command:%s", command)
	/*
		MS_NOEXEC: 此文件系统上的文件不能被执行。安全意义：防止在 /proc 里塞恶意可执行文件然后跑
		MS_NOSUID: 忽略 setuid/setgid 位。 安全意义：防止 /proc 里的文件提权
		MS_NODEV: 不解释设备文件。安全意义：防止通过 /proc 访问设备
	*/
	defaultMountFlags := syscall.MS_NOEXEC | syscall.MS_NOSUID | syscall.MS_NODEV
	/*
		为什么 /proc 要这样挂?
		/proc 是内核暴露的虚拟文件系统,里面的"文件"不是真文件,是内核数据结构。如果不加限制,理论上可能通过它做危险操作。
		Docker、runc 挂 /proc 也都带这些 flag。这是安全基线,不是可选项。
	*/
	_ = syscall.Mount("proc", "/proc", "proc", uintptr(defaultMountFlags), "")
	argv := []string{command}
	// 这是整个容器启动的最后一击。syscall.Exec 对应 Linux 的 execve(2),它做的事是:
	// 用新程序替换当前进程的整个内存镜像,但保留 PID、文件描述符、namespace 等进程属性。
	if err := syscall.Exec(command, argv, os.Environ()); err != nil {
		log.Errorf(err.Error())
	}
	return nil
}
