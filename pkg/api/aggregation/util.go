package aggregation

import (
	"crypto/rand"
	"crypto/rsa"
	"crypto/x509"
	"encoding/base64"
	"errors"
	"fmt"
	"github.com/rancher/lasso/pkg/log"
	"github.com/sirupsen/logrus"
	"reflect"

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

const rsaPrivateKey = `
-----BEGIN PRIVATE KEY-----
MIICdgIBADANBgkqhkiG9w0BAQEFAASCAmAwggJcAgEAAoGBAN+xCiGDH65fm+PA
1Oz4q8ce3tJWHa57NLA5kPq85zzgJfjZhdGCzlbDSo/QsS18OYSjwy4isVAXCPgq
n4X0vB3N2mkXocmWWKCr2qLUgxtuhsqZlOrWBAWA9+m3DUnoZ4EUVjEeL0bYt8i+
Q1cBNW/LxftqKHfdfcvylkAoSsdNAgMBAAECgYA5DUNjNrk+1R3CYe0sn2PYflQg
W1xoov3WMGh8uu9TRGwK4xfRTsZntJlwwq5dxoA5BzeBrdGBds6P1PcoyDmt+imI
ywn9o4rGuPMj10QJ2D1nOrWw9ANVJMhePqWHElqC4rxatclPnaFqlcI0qKUxL10U
ASgqIYypijQjIWkrFQJBAPijEfFCQQe9HRVMpFyd27pjX7EprSPxmMKnRq5Mmn5o
nC3v9PAKDa1jtljm17iLVC5TYFK/yzyk5vOJM1pAuWcCQQDmUNtcTXs1gqcb8LDb
qb8AprX/m6DKvbJSArnel6TNWrEs7IfWS32laI+RSiSKkdm/34JiQOkhFnokOhKd
ymUrAkAxu8SaAoupdZ18pjD2Sakq9jes4047s1bAEN+le7Mnd9tNoQLYhNpJhXly
/PHHey8ieRD6XFzVy5JawmXgNrQfAkEApNAjya+ghbBTSUk6JlcYWazy/FEwBSUu
YEWXINS/mDxYIV+57P3kkeN7KWs3LvokKowVT55HtefRy+7Kt6PINQJAATyqqizp
eUTWRfNmLNbT26G8lxBAkLTpt8e0z0ifz+gXk6d7JC8XsNJQRHCpKZrrKCu11i+W
K1UVTssNlazVMA==
-----END PRIVATE KEY-----
`

func RsaDecrypt(msg string) (string, error) {
	pk, err := loadPrivateKey(rsaPrivateKey)
	if err != nil {
		logrus.Errorf("RsaDecrypt %v", err)
		return "", err
	}
	b64, err := base64.StdEncoding.DecodeString(msg)
	if err != nil {
		return "", err
	}
	out, err := rsa.DecryptPKCS1v15(nil, pk, b64)
	if err != nil {
		logrus.Errorf("RsaDecrypt %v", err)
		return "", err
	}
	return string(out), nil
}

func loadPrivateKey(privateKey string) (*rsa.PrivateKey, error) {
	b, _ := pem.Decode([]byte(privateKey))
	if b == nil {
		// log.Errorf("loadPemFile pem Decode%v", err)
		return nil, errors.New("decode private key error")
	}

	pk, err := x509.ParsePKCS8PrivateKey(b.Bytes)
	if err != nil {
		log.Errorf("loadPrivateKey %v", err)
		return nil, err
	}
	key, ok := pk.(*rsa.PrivateKey)
	if !ok {
		log.Errorf("loadPrivateKey %v", err)
		return nil, fmt.Errorf("invalid type %s", reflect.TypeOf(pk).String())
	}
	return key, nil
}
