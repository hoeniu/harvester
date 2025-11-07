package virtualmachine

import (
	"context"
	"encoding/base64"
	"encoding/json"
	"errors"
	"fmt"
	"github.com/harvester/harvester/pkg/apis/harvesterhci.io/v1beta1"
	ctlharvesterv1 "github.com/harvester/harvester/pkg/generated/controllers/harvesterhci.io/v1beta1"
	ctlcorev1 "github.com/rancher/wrangler/pkg/generated/controllers/core/v1"
	"github.com/sirupsen/logrus"
	corev1 "k8s.io/api/core/v1"
	"k8s.io/client-go/util/retry"
	"os"
	"strings"

	vmv1 "github.com/harvester/harvester/pkg/generated/controllers/kubevirt.io/v1"
	piperv1beta1 "github.com/tg123/sshpiper/plugin/kubernetes/apis/sshpiper/v1beta1"
	sshpiper "github.com/tg123/sshpiper/plugin/kubernetes/generated/clientset/versioned"
	metav1 "k8s.io/apimachinery/pkg/apis/meta/v1"

	apierrors "k8s.io/apimachinery/pkg/api/errors"
	kubevirtv1 "kubevirt.io/api/core/v1"
)

const (
	PASSWORDSSH = "harvesterhci.io/passwordssh"
)

type VMISSHController struct {
	vmiClient     vmv1.VirtualMachineInstanceClient
	sshpipClient  *sshpiper.Clientset
	keypairClient ctlharvesterv1.KeyPairClient
	secretClient  ctlcorev1.SecretClient
}

func (c *VMISSHController) CreateSSHPipe(id string, vmi *kubevirtv1.VirtualMachineInstance) (*kubevirtv1.VirtualMachineInstance, error) {
	if vmi == nil {
		return vmi, nil
	}
	if len(vmi.Status.Interfaces) == 0 || vmi.Status.Interfaces[0].IP == "" {
		return vmi, nil
	}

	if len(vmi.OwnerReferences) == 0 {
		return vmi, nil
	}

	uid := vmi.OwnerReferences[0].UID
	ctx := context.Background()

	if _, err := c.sshpipClient.SshpiperV1beta1().Pipes(vmi.Namespace).Get(ctx, string(uid), metav1.GetOptions{}); err != nil {
		if !apierrors.IsNotFound(err) {
			return vmi, err
		}

		authorizedKeysData, privateKeySecret, err := c.getPublicKeyXAndPrivateKeyYSecret(vmi)
		if err != nil {
			logrus.Errorf("get publickeyX and privatekeyY error")
		}
		username := string(uid)[:8]
		pipe := &piperv1beta1.Pipe{
			ObjectMeta: metav1.ObjectMeta{
				Namespace: vmi.Namespace,
				Name:      string(uid),
				OwnerReferences: []metav1.OwnerReference{
					*metav1.NewControllerRef(vmi, vmi.GroupVersionKind()),
				},
			},
			Spec: piperv1beta1.PipeSpec{
				From: []piperv1beta1.FromSpec{
					{
						Username:           username,
						AuthorizedKeysData: authorizedKeysData,
					},
				},
				To: piperv1beta1.ToSpec{
					Host:          fmt.Sprintf("%s:22", vmi.Status.Interfaces[0].IP),
					IgnoreHostkey: true,
					Username:      username,
					PrivateKeySecret: func() corev1.LocalObjectReference {
						if privateKeySecret != nil {
							return *privateKeySecret
						}
						return corev1.LocalObjectReference{}
					}(),
				},
			},
		}
		if _, e := c.sshpipClient.SshpiperV1beta1().Pipes(vmi.Namespace).Create(ctx, pipe, metav1.CreateOptions{}); e != nil {
			logrus.Errorf("create pipe failed:%v", e)
			return vmi, e
		}

		updateErr := retry.RetryOnConflict(retry.DefaultBackoff, func() (err error) {
			v, err := c.vmiClient.Get(vmi.Namespace, vmi.Name, metav1.GetOptions{})
			if err != nil {
				logrus.Errorf("get vmi error:%v", err)
				return err
			}

			if v.Annotations == nil {
				v.Annotations = make(map[string]string)
			}
			v.Annotations[PASSWORDSSH] = fmt.Sprintf("ssh %s@%s -p %s", username, os.Getenv("PIPE_HOST"), os.Getenv("PIPE_PORT"))
			_, err = c.vmiClient.Update(v)
			return err
		})
		if updateErr != nil {
			logrus.Errorf("update vmi error:%v", updateErr)
			return vmi, updateErr
		}

	}
	return vmi, nil
}

func (c *VMISSHController) DeleteSSHPipe(id string, vmi *kubevirtv1.VirtualMachineInstance) (*kubevirtv1.VirtualMachineInstance, error) {
	if vmi == nil {
		return vmi, nil
	}
	if len(vmi.Status.Interfaces) == 0 || vmi.Status.Interfaces[0].IP == "" {
		return vmi, nil
	}

	if len(vmi.OwnerReferences) == 0 {
		return vmi, nil
	}

	uid := vmi.OwnerReferences[0].UID
	ctx := context.Background()
	if e := c.sshpipClient.SshpiperV1beta1().Pipes(vmi.Namespace).Delete(ctx, string(uid), metav1.DeleteOptions{}); e != nil {
		if !apierrors.IsNotFound(e) {
			return vmi, e
		}
	}
	return nil, nil
}

func (c *VMISSHController) getPublicKeyXAndPrivateKeyYSecret(vmi *kubevirtv1.VirtualMachineInstance) (authorizedKeysData string, privateKeySecret *corev1.LocalObjectReference, err error) {
	var keypairName string
	keypairName, err = getKeypairName(vmi)
	if err != nil {
		logrus.Errorf("get keypair name failed: %v", err)
		return
	}
	if keypairName != "" {
		var keypair *v1beta1.KeyPair
		keypair, err = c.keypairClient.Get(vmi.Namespace, keypairName, metav1.GetOptions{})
		if err != nil {
			logrus.Errorf("get keypair error:%v", err)
			return
		}
		authorizedKeysData = base64.StdEncoding.EncodeToString([]byte(keypair.Spec.PublicKey))

	}
	if authorizedKeysData != "" {
		privateKeySecret = &corev1.LocalObjectReference{
			Name: fmt.Sprintf("%s-sshkey-y", vmi.OwnerReferences[0].Name),
		}
	}
	return
}

func getKeypairName(vmi *kubevirtv1.VirtualMachineInstance) (string, error) {
	var keypair string
	if vmi.Annotations != nil {
		if v, ok := vmi.Annotations["harvesterhci.io/sshNames"]; ok {
			var sshNames []string
			if err := json.Unmarshal([]byte(v), &sshNames); err != nil {
				logrus.Errorf("failed to unmarshal ssh names: %v", err)
				return "", err
			} else {
				if len(sshNames) != 0 {
					names := strings.Split(sshNames[0], "/")
					if len(names) != 2 {
						logrus.Errorf("invalid ssh names")
						return keypair, errors.New("invalid ssh names")
					}
					keypair = names[1]
				}
			}
		}
	}
	return keypair, nil
}
