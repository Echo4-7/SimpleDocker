package container

import (
	"errors"
	"io"
	"os"
	"os/exec"
	"strings"
	"syscall"

	log "github.com/sirupsen/logrus"
)

// RunContainerInitProcess 启动容器的init进程
/*
这里的init函数是在容器内部执行的，也就是说，代码执行到这里后，容器所在的进程其实就已经创建出来了，
这是本容器执行的第一个进程。
使用mount先去挂载proc文件系统，以便后面通过ps等系统命令去查看当前进程资源的情况。
*/
func RunContainerInitProcess() error {
	// log.Infof("command:%s", command)
	// /*
	// 	MS_NOEXEC: 此文件系统上的文件不能被执行。安全意义：防止在 /proc 里塞恶意可执行文件然后跑
	// 	MS_NOSUID: 忽略 setuid/setgid 位。 安全意义：防止 /proc 里的文件提权
	// 	MS_NODEV: 不解释设备文件。安全意义：防止通过 /proc 访问设备
	// */
	// defaultMountFlags := syscall.MS_NOEXEC | syscall.MS_NOSUID | syscall.MS_NODEV
	// /*
	// 	为什么 /proc 要这样挂?
	// 	/proc 是内核暴露的虚拟文件系统,里面的"文件"不是真文件,是内核数据结构。如果不加限制,理论上可能通过它做危险操作。
	// 	Docker、runc 挂 /proc 也都带这些 flag。这是安全基线,不是可选项。
	// */
	// _ = syscall.Mount("proc", "/proc", "proc", uintptr(defaultMountFlags), "")

	// mount /proc 文将系统
	mountProc()

	// 从批评额中读取命令
	cmdArray := readUserCommand()
	if len(cmdArray) == 0 {
		return errors.New("run container get user command error, cmdArray is nil")
	}
	// 模拟 shell 的 PATH 搜索
	path, err := exec.LookPath(cmdArray[0])
	if err != nil {
		log.Errorf("Exec loop path error %v", err)
		return err
	}
	log.Infof("Find path %s", path)

	// 这是整个容器启动的最后一击。syscall.Exec 对应 Linux 的 execve(2),它做的事是:
	// 用新程序替换当前进程的整个内存镜像,但保留 PID、文件描述符、namespace 等进程属性。
	if err := syscall.Exec(path, cmdArray[0:], os.Environ()); err != nil {
		log.Errorf("RunContainerInitProcess exec :" + err.Error())
	}
	return nil
}

const fdIndex = 3

func readUserCommand() []string {
	// uintptr(3 ）就是指 index 为3的文件描述符，也就是传递进来的管道的另一端，至于为什么是3，具体解释如下：
	/*	因为每个进程默认都会有3个文件描述符，分别是标准输入、标准输出、标准错误。这3个是子进程一创建的时候就会默认带着的，
		前面通过ExtraFiles方式带过来的 readPipe 理所当然地就成为了第4个。
		在进程中可以通过index方式读取对应的文件，比如
		index0：标准输入
		index1：标准输出
		index2：标准错误
		index3：带过来的第一个FD，也就是readPipe
		由于可以带多个FD过来，所以这里的3就不是固定的了。
		比如像这样：cmd.ExtraFiles = []*os.File{a,b,c,readPipe} 这里带了4个文件过来，分别的index就是3,4,5,6
		那么我们的 readPipe 就是 index6,读取时就要像这样：pipe := os.NewFile(uintptr(6), "pipe")
	*/
	pipe := os.NewFile(uintptr(fdIndex), "pipe")
	msg, err := io.ReadAll(pipe)
	if err != nil {
		log.Errorf("init read pipe error %v", err)
		return nil
	}
	msgStr := string(msg)
	return strings.Split(msgStr, " ")
}

func mountProc() {
	defaultMountFlags := syscall.MS_NOEXEC | syscall.MS_NOSUID | syscall.MS_NODEV
	_ = syscall.Mount("proc", "/proc", "proc", uintptr(defaultMountFlags), "")
}
