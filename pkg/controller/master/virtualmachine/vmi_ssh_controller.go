package virtualmachine

import (
	kubevirtv1 "kubevirt.io/api/core/v1"
	vmv1 "github.com/harvester/harvester/pkg/generated/controllers/kubevirt.io/v1"
	sshpiper "github.com/tg123/sshpiper/plugin/kubernetes/generated/clientset/versioned"
)

type VMSSHController struct {
	vmCache   vmv1.VirtualMachineCache
	vmClient  vmv1.VirtualMachineClient
	vmiClient vmv1.VirtualMachineInstanceClient
	sshpipClient *sshpiper.Clientset
}

func (c *VMSSHController) SetPassworSSH(id string, vmi *kubevirtv1.VirtualMachineInstance) (*kubevirtv1.VirtualMachineInstance, error) {
	return nil, nil
}

func (c *VMSSHController) DeletePassworSSH(id string, vmi *kubevirtv1.VirtualMachineInstance) (*kubevirtv1.VirtualMachineInstance, error) {
	return nil, nil
}

func (c *VMSSHController) SetKeySSH(id string, vmi *kubevirtv1.VirtualMachineInstance) (*kubevirtv1.VirtualMachineInstance, error) {
	return nil, nil
}

func (c *VMSSHController) DeleteKeySSH(id string, vmi *kubevirtv1.VirtualMachineInstance) (*kubevirtv1.VirtualMachineInstance, error) {
	return nil, nil
}
