package ssh

import (
	"log"
	"os"

	"golang.org/x/crypto/ssh"
)

func hostKey(path string) ssh.Signer {
	hostPrivateKey, err := os.ReadFile(path)
	if err != nil {
		log.Print(err)
		if GeneratePrivateCertFile(path, 4096) == nil {
			return nil
		}

		hostPrivateKey, err = os.ReadFile(path)
		if err != nil {
			log.Print(err)
			return nil
		}
		log.Printf("Generate new key, path: %s", path)
	}

	signer, err := ssh.ParsePrivateKey(hostPrivateKey)
	if err != nil {
		log.Print(err)
		return nil
	}
	return signer
}
