package virtualmachine

import (
	"context"
	"github.com/harvester/harvester/pkg/config"
	"github.com/harvester/harvester/pkg/util/resourcequota"
	sshpiper "github.com/tg123/sshpiper/plugin/kubernetes/generated/clientset/versioned"
)

const (
	vmControllerCreatePVCsFromAnnotationControllerName           = "VMController.CreatePVCsFromAnnotation"
	vmiControllerUnsetOwnerOfPVCsControllerName                  = "VMIController.UnsetOwnerOfPVCs"
	vmiControllerReconcileFromHostLabelsControllerName           = "VMIController.ReconcileFromHostLabels"
	vmControllerSetDefaultManagementNetworkMac                   = "VMController.SetDefaultManagementNetworkMacAddress"
	vmControllerStoreRunStrategyControllerName                   = "VMController.StoreRunStrategyToAnnotation"
	vmControllerSyncLabelsToVmi                                  = "VMController.SyncLabelsToVmi"
	vmControllerManagePVCOwnerControllerName                     = "VMController.ManageOwnerOfPVCs"
	vmControllerSetHaltIfInsufficientResourceQuotaControllerName = "VMController.SetHaltIfInsufficientResourceQuota"
	vmiControllerSetHaltIfOccurExceededQuotaControllerName       = "VMIController.StopVMIfExceededQuota"
	vmiControllerSetPasswordSSHName                              = "VMIController.SetPasswordSSH"
	vmiControllerunSetPasswordSSHName                            = "VMIController.unSetPasswordSSH"
	harvesterUnsetOwnerOfPVCsFinalizer                           = "harvesterhci.io/VMController.UnsetOwnerOfPVCs"
	oldWranglerFinalizer                                         = "wrangler.cattle.io/VMController.UnsetOwnerOfPVCs"
)

func Register(ctx context.Context, management *config.Management, options config.Options) error {
	var (
		nsCache        = management.CoreFactory.Core().V1().Namespace().Cache()
		podCache       = management.CoreFactory.Core().V1().Pod().Cache()
		rqCache        = management.HarvesterCoreFactory.Core().V1().ResourceQuota().Cache()
		pvcClient      = management.CoreFactory.Core().V1().PersistentVolumeClaim()
		pvcCache       = pvcClient.Cache()
		vmClient       = management.VirtFactory.Kubevirt().V1().VirtualMachine()
		vmCache        = vmClient.Cache()
		nodeClient     = management.CoreFactory.Core().V1().Node()
		nodeCache      = nodeClient.Cache()
		vmiClient      = management.VirtFactory.Kubevirt().V1().VirtualMachineInstance()
		vmiCache       = vmiClient.Cache()
		vmBackupClient = management.HarvesterFactory.Harvesterhci().V1beta1().VirtualMachineBackup()
		vmBackupCache  = vmBackupClient.Cache()
		snapshotClient = management.SnapshotFactory.Snapshot().V1().VolumeSnapshot()
		vmimCache      = management.VirtFactory.Kubevirt().V1().VirtualMachineInstanceMigration().Cache()
		snapshotCache  = snapshotClient.Cache()
		recorder       = management.NewRecorder(vmControllerSetHaltIfInsufficientResourceQuotaControllerName, "", "")
	)

	// registers the vm controller
	var vmCtrl = &VMController{
		pvcClient:      pvcClient,
		pvcCache:       pvcCache,
		vmClient:       vmClient,
		vmController:   vmClient,
		vmiClient:      vmiClient,
		vmiCache:       vmiCache,
		vmBackupClient: vmBackupClient,
		vmBackupCache:  vmBackupCache,
		snapshotClient: snapshotClient,
		snapshotCache:  snapshotCache,
		recorder:       recorder,

		vmrCalculator: resourcequota.NewCalculator(nsCache, podCache, rqCache, vmimCache),
	}
	var virtualMachineClient = management.VirtFactory.Kubevirt().V1().VirtualMachine()
	virtualMachineClient.OnChange(ctx, vmControllerCreatePVCsFromAnnotationControllerName, vmCtrl.createPVCsFromAnnotation)
	virtualMachineClient.OnChange(ctx, vmControllerManagePVCOwnerControllerName, vmCtrl.ManageOwnerOfPVCs)
	virtualMachineClient.OnChange(ctx, vmControllerStoreRunStrategyControllerName, vmCtrl.StoreRunStrategy)
	virtualMachineClient.OnChange(ctx, vmControllerSyncLabelsToVmi, vmCtrl.SyncLabelsToVmi)
	virtualMachineClient.OnChange(ctx, vmControllerSetHaltIfInsufficientResourceQuotaControllerName, vmCtrl.SetHaltIfInsufficientResourceQuota)

	// registers the vmi controller
	var virtualMachineCache = virtualMachineClient.Cache()
	var virtualMachineInstanceClient = management.VirtFactory.Kubevirt().V1().VirtualMachineInstance()
	var vmiCtrl = &VMIController{
		vmClient:            vmClient,
		virtualMachineCache: virtualMachineCache,
		vmiClient:           virtualMachineInstanceClient,
		nodeCache:           nodeCache,
		pvcClient:           pvcClient,
		pvcCache:            pvcCache,
		recorder:            recorder,
	}
	var vmiSSH = &VMISSHController{
		vmiClient:     virtualMachineInstanceClient,
		sshpipClient:  sshpiper.NewForConfigOrDie(management.RestConfig),
		keypairClient: management.HarvesterFactory.Harvesterhci().V1beta1().KeyPair(),
		secretClient:  management.CoreFactory.Core().V1().Secret(),
	}
	virtualMachineInstanceClient.OnRemove(ctx, vmiControllerUnsetOwnerOfPVCsControllerName, vmiCtrl.UnsetOwnerOfPVCs)
	virtualMachineInstanceClient.OnRemove(ctx, vmiControllerunSetPasswordSSHName, vmiSSH.DeleteSSHPipe)
	virtualMachineInstanceClient.OnChange(ctx, vmiControllerReconcileFromHostLabelsControllerName, vmiCtrl.ReconcileFromHostLabels)
	virtualMachineInstanceClient.OnChange(ctx, vmiControllerSetHaltIfOccurExceededQuotaControllerName, vmiCtrl.StopVMIfExceededQuota)
	virtualMachineInstanceClient.OnChange(ctx, vmiControllerSetPasswordSSHName, vmiSSH.CreateSSHPipe)
	// register the vm network controller upon the VMI changes
	var vmNetworkCtl = &VMNetworkController{
		vmClient:  vmClient,
		vmCache:   vmCache,
		vmiClient: virtualMachineInstanceClient,
	}
	virtualMachineInstanceClient.OnChange(ctx, vmControllerSetDefaultManagementNetworkMac, vmNetworkCtl.SetDefaultNetworkMacAddress)

	return nil
}
