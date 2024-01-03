package virtualmachine

import (
	"context"
	"fmt"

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
	vmiClient    vmv1.VirtualMachineInstanceClient
	sshpipClient *sshpiper.Clientset
}

func (c *VMISSHController) SetPasswordSSH(id string, vmi *kubevirtv1.VirtualMachineInstance) (*kubevirtv1.VirtualMachineInstance, error) {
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
						Username: string(uid)[:8],
					},
				},
				To: piperv1beta1.ToSpec{
					Host:          fmt.Sprintf("%s:22", vmi.Status.Interfaces[0].IP),
					IgnoreHostkey: true,
					Username:      string(uid)[:8],
				},
			},
		}
		if _, e := c.sshpipClient.SshpiperV1beta1().Pipes(vmi.Namespace).Create(ctx, pipe, metav1.CreateOptions{}); e != nil {
			return vmi, e
		}
		toUpdate := vmi.DeepCopy()
		toUpdate.ObjectMeta.Annotations[PASSWORDSSH] =
			fmt.Sprintf("ssh %s@%s", string(uid)[:8], toUpdate.Status.Interfaces[0].IP)
		if _, err := c.vmiClient.Update(toUpdate); err != nil {
			return vmi, err
		}
	}
	return vmi, nil
}

func (c *VMISSHController) DeletePasswordSSH(id string, vmi *kubevirtv1.VirtualMachineInstance) (*kubevirtv1.VirtualMachineInstance, error) {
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

func (c *VMISSHController) SetKeySSH(id string, vmi *kubevirtv1.VirtualMachineInstance) (*kubevirtv1.VirtualMachineInstance, error) {
	return nil, nil
}

func (c *VMISSHController) DeleteKeySSH(id string, vmi *kubevirtv1.VirtualMachineInstance) (*kubevirtv1.VirtualMachineInstance, error) {
	return nil, nil
}
