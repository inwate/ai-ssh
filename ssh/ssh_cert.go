package ssh

import (
	"crypto/rand"
	"crypto/rsa"
	"crypto/x509"
	"encoding/pem"
	"fmt"
	"log"
	"os"

	"golang.org/x/crypto/ssh"
)

// bitSize:  2048 || 3072 || 4096
func GeneratePrivateCertFile(fileName string, bitSize int) *rsa.PrivateKey {

	privateKey, err := rsa.GenerateKey(rand.Reader, bitSize)
	if err != nil {
		log.Println(err)
		return nil
	}
	if err = privateKey.Validate(); err != nil {
		log.Println(err)
		return nil
	}

	privatePEM := pem.Block{
		Type:    "RSA PRIVATE KEY",
		Headers: nil,
		Bytes:   x509.MarshalPKCS1PrivateKey(privateKey), // Get ASN.1 DER format,
	}

	err = os.WriteFile(fileName, pem.EncodeToMemory(&privatePEM), 0600)
	if err != nil {
		log.Println(err)
		return nil
	}

	return privateKey
}

// GeneratePublicCertFile("./host_key.pub", GeneratePrivateCert("./host_key", 4096))
func GeneratePublicCertFile(fileName string, privateKey *rsa.PrivateKey) error {
	if privateKey == nil {
		return fmt.Errorf("privateKey is nil")
	}

	publicRsaKey, err := ssh.NewPublicKey(&privateKey.PublicKey)
	if err != nil {
		return err
	}

	err = os.WriteFile(fileName, ssh.MarshalAuthorizedKey(publicRsaKey), 0600)
	if err != nil {
		return err
	}

	return nil
}
