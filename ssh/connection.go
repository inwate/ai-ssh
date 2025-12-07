package ssh

import (
	"encoding/binary"
	"io"
	"log"
	"os"
	"os/exec"
	"sync"
	"syscall"
	"unsafe"

	"github.com/creack/pty"
	"golang.org/x/crypto/ssh"
)

func connection(channel ssh.Channel, requests <-chan *ssh.Request) {

	f_pty, f_tty, err := pty.Open() // Open new pty
	if err != nil {
		log.Printf("could not start pty (%s)", err)
		return
	}

	for req := range requests {
		switch req.Type {

		case "shell":
			cmd, err := shellAssignTTY(env.Shell, f_tty)
			if err != nil {
				log.Println(err)
				req.Reply(false, nil)
				continue
			}

			// Teardown session
			var once sync.Once
			close := func() {
				cmd.Wait()
				channel.Close()
				log.Printf("session closed")
			}

			//link session and shell streams
			go func() {
				io.Copy(channel, f_pty)
				once.Do(close)
			}()

			go func() {
				io.Copy(f_pty, channel)
				once.Do(close)
			}()

			if len(req.Payload) == 0 { // no command in the Payload
				req.Reply(true, nil)
			}

		case "pty-req":
			split := req.Payload[3] + 4
			// termStr := string(req.Payload[4 : split])
			reSize(f_pty.Fd(), getSize(req.Payload[split:split+8]))
			req.Reply(true, nil)

		case "window-change":
			reSize(f_pty.Fd(), getSize(req.Payload[:8]))

		case "env":
			req.Reply(false, nil)
			continue

		default:
			log.Printf("declining %s request...", req.Type)
		}
	}
}

func shellAssignTTY(shell string, f_tty *os.File) (cmd *exec.Cmd, err error) {
	defer f_tty.Close()
	cmd = exec.Command(shell)
	cmd.Env = []string{"TERM=xterm"}
	cmd.Stdin = f_tty
	cmd.Stdout = f_tty
	cmd.Stderr = f_tty
	cmd.SysProcAttr = &syscall.SysProcAttr{
		Setsid:  true,
		Setctty: true,
	}
	return cmd, cmd.Start()
}

//

type size struct {
	Width  uint16
	Height uint16
	x      uint16 // unused
	y      uint16 // unused
}

func getSize(buf []byte) *size {
	return &size{
		Width:  uint16(binary.BigEndian.Uint32(buf)),
		Height: uint16(binary.BigEndian.Uint32(buf[4:])),
	}
}

func reSize(fileDescriptor uintptr, a3 *size) {
	// log.Printf("resize %dx%d", a3.Width, a3.Height)

	syscall.Syscall(
		syscall.SYS_IOCTL,
		fileDescriptor,
		uintptr(syscall.TIOCSWINSZ),
		uintptr(unsafe.Pointer(a3)),
	)
}
