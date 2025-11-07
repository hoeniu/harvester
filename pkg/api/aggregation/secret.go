package aggregation

import (
	"bytes"
	"encoding/json"
	"fmt"
	"github.com/gorilla/mux"
	"github.com/harvester/harvester/pkg/config"
	ctlharvesterv1 "github.com/harvester/harvester/pkg/generated/controllers/harvesterhci.io/v1beta1"
	ctlkubevirtv1 "github.com/harvester/harvester/pkg/generated/controllers/kubevirt.io/v1"
	"github.com/harvester/harvester/pkg/util"
	"github.com/rancher/lasso/pkg/log"
	ctlcorev1 "github.com/rancher/wrangler/pkg/generated/controllers/core/v1"
	"github.com/sirupsen/logrus"
	v1 "k8s.io/api/core/v1"
	apierrors "k8s.io/apimachinery/pkg/api/errors"
	metav1 "k8s.io/apimachinery/pkg/apis/meta/v1"
	"net/http"
	"text/template"
)

type VmSecretAggregationHandler struct {
	vmCache ctlkubevirtv1.VirtualMachineCache
	secret  ctlcorev1.SecretClient
	keypair ctlharvesterv1.KeyPairClient
}

func NewVmSecretAggregationHandler(scaled *config.Scaled, option config.Options) *VmSecretAggregationHandler {
	return &VmSecretAggregationHandler{
		vmCache: scaled.VirtFactory.Kubevirt().V1().VirtualMachine().Cache(),
		secret:  scaled.CoreFactory.Core().V1().Secret(),
		keypair: scaled.HarvesterFactory.Harvesterhci().V1beta1().KeyPair(),
	}
}

func (v *VmSecretAggregationHandler) ServeHTTP(rw http.ResponseWriter, r *http.Request) {
	if r.Method != http.MethodPost {
		rw.WriteHeader(http.StatusMethodNotAllowed)
		return
	}
	vars := util.EncodeVars(mux.Vars(r))
	namespace := vars["namespace"]
	var input VmSecret
	var errMsg string
	if err := json.NewDecoder(r.Body).Decode(&input); err != nil {
		errMsg = err.Error()
	} else {
		if namespace != input.Metadata.Namespace {
			errMsg = "invalid namespace"
		}
	}
	if errMsg != "" {
		errResp := NewErrorResponse(errMsg, http.StatusBadRequest)
		util.ResponseErrorWithBody(rw, errResp, errResp.Status)
		return
	}
	data, err := v.CreateVMSecret(&input)
	if err != nil {
		var status int
		logrus.Errorf("server http error:%v", err)
		status = http.StatusInternalServerError
		if apierrors.IsNotFound(err) {
			status = http.StatusNotFound
		}

		errResp := NewErrorResponse(err.Error(), status)
		util.ResponseErrorWithBody(rw, errResp, status)
		return
	}
	if data != nil {
		util.ResponseOKWithBody(rw, data)
		return
	}

	rw.WriteHeader(http.StatusOK)
}

func (v *VmSecretAggregationHandler) CreateVMSecret(input *VmSecret) (*v1.Secret, error) {
	if input.Metadata.Name == "" {
		return nil, fmt.Errorf("missing metadata name")
	}

	if input.Ssh == "" && input.Password == "" {
		return nil, fmt.Errorf("one of ssh and password must be set")
	}
	if len(input.Metadata.OwnerReferences) == 0 || input.Metadata.OwnerReferences[0].Name == "" {
		return nil, fmt.Errorf("missing OwnerReferences")
	}
	vm, err := v.vmCache.Get(input.Metadata.Namespace, input.Metadata.OwnerReferences[0].Name)
	if err != nil {
		if !apierrors.IsNotFound(err) {
			logrus.Errorf("get vm error:%v", err)
		}
		return nil, err
	}
	var password string
	var publicKeyY string
	if input.Ssh != "" {
		_, err := v.keypair.Get(input.Metadata.Namespace, input.Ssh, metav1.GetOptions{})
		if err != nil {
			logrus.Errorf("get ssh keypair error:%v", err)
			return nil, err
		}

		sshData, err := GenerateSSHData()
		if err != nil {
			logrus.Errorf("generating SSH error:%v", err)
			return nil, err
		}
		sshPrivateKeyY := sshData[SSHPrivateKey]
		sshPublicKeyY := sshData[SSHPublicKey]
		// for pipe
		sshSecret := &v1.Secret{
			ObjectMeta: metav1.ObjectMeta{
				Namespace:       input.Metadata.Namespace,
				Name:            fmt.Sprintf("%s-sshkey-y", vm.Name),
				OwnerReferences: input.Metadata.OwnerReferences,
			},
			Data: map[string][]byte{
				"ssh-privatekey": sshPrivateKeyY,
				// "ssh-publickey":  sshPublicKeyY,
			},
			Type: "secret",
		}

		_, err = v.secret.Create(sshSecret)
		if err != nil {
			logrus.Errorf("create ssh pipe secret error:%v", err)
			return nil, err
		}
		// publicKeyX = keypair.Spec.PublicKey
		publicKeyY = string(sshPublicKeyY)
	} else {
		password, err = RsaDecrypt(input.Password)
		if err != nil {
			logrus.Errorf("rsa decrypt password error:%v", err)
			return nil, err
		}
	}

	cloudConfig := &CloudConfig{
		User:      string(vm.UID)[:8],
		Password:  password,
		PublicKey: publicKeyY,
	}

	userData, err := parseCloudConfigTemplate(cloudConfig)
	if err != nil {
		logrus.Errorf("parse cloud config template error:%v", err)
		return nil, err
	}

	// for vm
	vmSecret := &v1.Secret{
		ObjectMeta: metav1.ObjectMeta{
			Name:            input.Metadata.Name,
			Namespace:       input.Metadata.Namespace,
			Labels:          input.Metadata.Labels,
			Annotations:     input.Metadata.Annotations,
			OwnerReferences: input.Metadata.OwnerReferences,
		},

		Data: map[string][]byte{
			"userdata": []byte(userData),
		},
		Type: "secret",
	}
	vmSecret, err = v.secret.Create(vmSecret)
	if err != nil {
		logrus.Errorf("create vm secret error:%v", err)
		return nil, err
	}

	return vmSecret, nil
}

func parseCloudConfigTemplate(c *CloudConfig) (string, error) {
	t, err := template.New("cloudConfig").Parse(cloudConfigTemplate)
	if err != nil {
		log.Errorf("parse template error: %v", err)
		return "", err
	}
	var tpl bytes.Buffer
	err = t.Execute(&tpl, c)
	if err != nil {
		return "", err
	}

	return tpl.String(), nil
}

const cloudConfigTemplate = `
#cloud-config
users:
  - default
  - name: {{.User}}
    gecos: {{.User}}
    sudo: ALL=(ALL) NOPASSWD:ALL
    shell: /bin/bash
    groups: users, admin
    lock_passwd: false
    plain_text_passwd: {{.Password}}
    ssh_authorized_keys:
    - {{.PublicKey}}

password: cubeml@123456
chpasswd: { expire: False }
ssh_pwauth: True

package_update: true
packages:
  - qemu-guest-agent
runcmd:
  - - systemctl
    - enable
    - --now
    - qemu-guest-agent.service
`

type CloudConfig struct {
	User      string `json:"user"`
	Password  string `json:"password"`
	PublicKey string `json:"public_key"`
}
