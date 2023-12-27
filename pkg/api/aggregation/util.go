package aggregation

import (
	"crypto/rand"
	"crypto/rsa"
	"crypto/x509"

	"encoding/pem"
	"golang.org/x/crypto/ssh"
	"k8s.io/klog"
)

const (
	// SSHPrivateKey private key
	SSHPrivateKey = "id_rsa"

	// SSHPublicKey public key
	SSHPublicKey = "id_rsa.pub"
)

func GenerateSSHData() (map[string][]byte, error) {
	bitSize := 1024
	privateKeyX, err := rsa.GenerateKey(rand.Reader, bitSize)
	if err != nil {
		klog.Errorf("rsa generateKey err: %v", err)
		return nil, err
	}

	// id_rsa
	privBlockX := pem.Block{
		Type:  "RSA PRIVATE KEY",
		Bytes: x509.MarshalPKCS1PrivateKey(privateKeyX),
	}
	privateKeyXBytes := pem.EncodeToMemory(&privBlockX)
	// id_rsa.pub
	publicRsaKeyX, err := ssh.NewPublicKey(&privateKeyX.PublicKey)
	if err != nil {
		klog.Errorf("ssh newPublicKey err: %v", err)
		return nil, err
	}
	publicKeyXBytes := ssh.MarshalAuthorizedKey(publicRsaKeyX)
	var data = make(map[string][]byte)
	data[SSHPublicKey] = publicKeyXBytes
	data[SSHPrivateKey] = privateKeyXBytes

	return data, nil
}
