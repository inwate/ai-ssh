package main

import (
	"flag"

	"ai-ssh/ssh"
)

func main() {

	var args ssh.Settings

	flag.StringVar(&args.Port, "p", "2022", "ssh `port`")
	flag.StringVar(&args.Shell, "s", "bash", "shell on login")
	flag.StringVar(&args.PrivateKeyPath, "k", "./host_key", "`path` to RSA key")

	flag.Parse()


	ssh.Listen(authCallback, args)
}


func authCallback(uname, passwd string) bool {
	if uname == passwd {
		return true
	}
	return false
}
