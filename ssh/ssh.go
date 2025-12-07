package ssh

//go:generate ssh-keygen -t rsa -f "./host_key" -P ""

import (
	"fmt"
	"log"
	"net"

	"golang.org/x/crypto/ssh"
)

type Settings struct {
	Port           string
	Shell          string
	PrivateKeyPath string
}

var env Settings

func Listen(authCallback func(uname, passwd string) bool, args Settings) error {

	privateKey := hostKey(args.PrivateKeyPath)
	if privateKey == nil {
		log.Fatal("openssh private key (host key) required")
	}

	config := ssh.ServerConfig{
		// passwd auth
		PasswordCallback: func(c ssh.ConnMetadata, pass []byte) (*ssh.Permissions, error) {
			if authCallback(c.User(), string(pass)) {
				return nil, nil
			}
			return nil, fmt.Errorf("password rejected for %q", c.User())
		},
	}
	config.AddHostKey(privateKey)

	env = args // init environment

	socket, err := net.Listen("tcp", ":"+args.Port)
	if err != nil {
		log.Println(err)
		return err
	}

	for {
		conn, err := socket.Accept()
		if err != nil {
			log.Println(err)
			continue
		}

		sshConn, newCh, reqs, err := ssh.NewServerConn(conn, &config)
		if err != nil {
			log.Println(err)
			continue
		}

		log.Println("Connection from: ", sshConn.RemoteAddr())
		// sshConn.Close()

		go handleOutOfBandRequests(reqs)
		go handleNewChannels(newCh)
	}
}

func handleOutOfBandRequests(reqs <-chan *ssh.Request) {
	for req := range reqs {
		log.Printf("recieved out-of-band request: %+v", req)
	}
	ssh.DiscardRequests(reqs)
}

func handleNewChannels(newChannels <-chan ssh.NewChannel) {
	for newChan := range newChannels {
		// channel type: "session", "x11", "direct-tcpip", "forwarded-tcpip"
		if t := newChan.ChannelType(); t != "session" {
			log.Printf("unknown channel type: %s", t)
			newChan.Reject(ssh.UnknownChannelType, "unknown channel type: "+t)
			continue
		}

		channel, requestsCh, err := newChan.Accept()
		if err != nil {
			log.Printf("could not accept channel (%s)", err)
			continue
		}

		go connection(channel, requestsCh)
	}
}
