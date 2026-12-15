package virtualmachine

import (
	"context"
	"fmt"
	"strings"
	"time"

	harvsterv1 "github.com/harvester/harvester/pkg/apis/harvesterhci.io/v1beta1"
	harvesterutil "github.com/harvester/harvester/pkg/util"
	"github.com/hashicorp/go-cty/cty"
	"github.com/hashicorp/terraform-plugin-sdk/v2/diag"
	"github.com/hashicorp/terraform-plugin-sdk/v2/helper/retry"
	"github.com/hashicorp/terraform-plugin-sdk/v2/helper/schema"
	corev1 "k8s.io/api/core/v1"
	apierrors "k8s.io/apimachinery/pkg/api/errors"
	metav1 "k8s.io/apimachinery/pkg/apis/meta/v1"
	corev1client "k8s.io/client-go/kubernetes/typed/core/v1"
	kubevirtv1 "kubevirt.io/api/core/v1"

	"github.com/harvester/terraform-provider-harvester/internal/config"
	"github.com/harvester/terraform-provider-harvester/internal/util"
	"github.com/harvester/terraform-provider-harvester/pkg/client"
	"github.com/harvester/terraform-provider-harvester/pkg/constants"
	"github.com/harvester/terraform-provider-harvester/pkg/helper"
	"github.com/harvester/terraform-provider-harvester/pkg/importer"
)

func WarnIfHotplugDiskAndRestartAfterUpdate() schema.ValidateRawResourceConfigFunc {
	isTrue := func(v cty.Value) bool {
		return !v.IsNull() && v.IsKnown() && v.Type().IsPrimitiveType() && v.True()
	}

	return func(_ context.Context, req schema.ValidateResourceConfigFuncRequest, resp *schema.ValidateResourceConfigFuncResponse) {
		if req.RawConfig.Type().HasAttribute(constants.FieldVirtualMachineRestartAfterUpdate) {
			restart := req.RawConfig.GetAttr(constants.FieldVirtualMachineRestartAfterUpdate)
			if !isTrue(restart) {
				return
			}
		}

		if req.RawConfig.Type().HasAttribute(constants.FieldVirtualMachineDisk) {
			disks := req.RawConfig.GetAttr(constants.FieldVirtualMachineDisk)
			if disks.IsNull() || !disks.IsKnown() {
				return
			}

			for _, disk := range disks.AsValueSlice() {
				if disk.IsNull() || !disk.IsKnown() {
					continue
				}

				if disk.Type().HasAttribute(constants.FieldDiskHotPlug) && isTrue(disk.GetAttr(constants.FieldDiskHotPlug)) {
					resp.Diagnostics = append(resp.Diagnostics, diag.Diagnostic{
						Severity:      diag.Warning,
						Summary:       "restart_after_update is enabled with a hot-pluggable disk",
						Detail:        "Any update restarts the VM, including one that only attaches hot-pluggable disks.",
						AttributePath: cty.GetAttrPath(constants.FieldVirtualMachineRestartAfterUpdate),
					})
					return
				}
			}
		}
	}
}

func ResourceVirtualMachine() *schema.Resource {
	return &schema.Resource{
		CreateContext: resourceVirtualMachineCreate,
		ReadContext:   resourceVirtualMachineRead,
		DeleteContext: resourceVirtualMachineDelete,
		UpdateContext: resourceVirtualMachineUpdate,
		Importer: &schema.ResourceImporter{
			StateContext: schema.ImportStatePassthroughContext,
		},
		Schema: Schema(),
		Timeouts: &schema.ResourceTimeout{
			Create:  schema.DefaultTimeout(2 * time.Minute),
			Read:    schema.DefaultTimeout(2 * time.Minute),
			Update:  schema.DefaultTimeout(2 * time.Minute),
			Delete:  schema.DefaultTimeout(5 * time.Minute),
			Default: schema.DefaultTimeout(2 * time.Minute),
		},
		ValidateRawResourceConfigFuncs: []schema.ValidateRawResourceConfigFunc{
			WarnIfHotplugDiskAndRestartAfterUpdate(),
		},
	}
}

func resourceVirtualMachineCreate(ctx context.Context, d *schema.ResourceData, meta interface{}) diag.Diagnostics {
	c, err := meta.(*config.Config).K8sClient()
	if err != nil {
		return diag.FromErr(err)
	}
	namespace := d.Get(constants.FieldCommonNamespace).(string)
	name := d.Get(constants.FieldCommonName).(string)
	toCreate, err := util.ResourceConstruct(ctx, d, Creator(c, ctx, namespace, name))
	if err != nil {
		return diag.FromErr(err)
	}
	vm, err := c.HarvesterClient.KubevirtV1().VirtualMachines(namespace).Create(ctx, toCreate.(*kubevirtv1.VirtualMachine), metav1.CreateOptions{})
	if err != nil {
		return diag.FromErr(err)
	}
	d.SetId(helper.BuildID(namespace, name))
	if err = updateLocalFields(d, constants.FieldVirtualMachineRestartAfterUpdate, constants.FieldVirtualMachineCreateInitialSnapshot); err != nil {
		return diag.FromErr(err)
	}
	runStrategy, err := vm.RunStrategy()
	if err != nil {
		return diag.FromErr(err)
	}
	err = resourceVirtualMachineWaitForState(ctx, d, meta, runStrategy, namespace, name, schema.TimeoutCreate, "")
	if err != nil {
		return diag.FromErr(err)
	}

	// Create initial snapshot if requested
	if d.Get(constants.FieldVirtualMachineCreateInitialSnapshot).(bool) {
		if err := createInitialSnapshot(ctx, c, namespace, name); err != nil {
			return diag.Diagnostics{
				diag.Diagnostic{
					Severity: diag.Warning,
					Summary:  "Failed to create initial snapshot",
					Detail:   fmt.Sprintf("VM created successfully but initial snapshot failed: %v", err),
				},
			}
		}
	}

	return nil
}

func resourceVirtualMachineUpdate(ctx context.Context, d *schema.ResourceData, meta interface{}) diag.Diagnostics {
	c, err := meta.(*config.Config).K8sClient()
	if err != nil {
		return diag.FromErr(err)
	}
	namespace, name, err := helper.IDParts(d.Id())
	if err != nil {
		return diag.FromErr(err)
	}
	obj, err := c.HarvesterClient.KubevirtV1().VirtualMachines(namespace).Get(ctx, name, metav1.GetOptions{})
	if err != nil {
		if apierrors.IsNotFound(err) {
			d.SetId("")
			return nil
		}
		return diag.FromErr(err)
	}
	toUpdate, err := util.ResourceConstruct(ctx, d, Updater(c, ctx, obj))
	if err != nil {
		return diag.FromErr(err)
	}
	vm, warnings, err := updateVirtualMachine(ctx, c, d, toUpdate.(*kubevirtv1.VirtualMachine))
	if err != nil {
		return diag.FromErr(err)
	}
	if err = updateLocalFields(d, constants.FieldVirtualMachineRestartAfterUpdate); err != nil {
		return diag.FromErr(err)
	}
	runStrategy, err := vm.RunStrategy()
	if err != nil {
		return diag.FromErr(err)
	}
	oldInstanceUID := ""
	if IsNeedRestart(d, runStrategy) {
		vmi, err := c.HarvesterClient.KubevirtV1().VirtualMachineInstances(namespace).Get(ctx, name, metav1.GetOptions{})
		if err != nil && !apierrors.IsNotFound(err) {
			return diag.FromErr(err)
		}
		if vmi != nil {
			oldInstanceUID = string(vmi.UID)
		}
		if err = c.KubeVirtSubresourceClient.Put().Namespace(namespace).Resource(constants.ResourceVirtualMachine).SubResource(constants.SubresourceRestart).Name(name).Do(ctx).Error(); err != nil {
			return diag.FromErr(err)
		}
	}
	return append(warnings, diag.FromErr(resourceVirtualMachineWaitForState(ctx, d, meta, runStrategy, namespace, name, schema.TimeoutUpdate, oldInstanceUID))...)
}

func resourceVirtualMachineRead(ctx context.Context, d *schema.ResourceData, meta interface{}) diag.Diagnostics {
	c, err := meta.(*config.Config).K8sClient()
	if err != nil {
		return diag.FromErr(err)
	}
	namespace, name, err := helper.IDParts(d.Id())
	if err != nil {
		return diag.FromErr(err)
	}
	vm, err := c.HarvesterClient.KubevirtV1().VirtualMachines(namespace).Get(ctx, name, metav1.GetOptions{})
	if err != nil {
		if apierrors.IsNotFound(err) {
			d.SetId("")
			return nil
		}
		return diag.FromErr(err)
	}
	vmi, err := c.HarvesterClient.KubevirtV1().VirtualMachineInstances(namespace).Get(ctx, name, metav1.GetOptions{})
	if err != nil {
		if !apierrors.IsNotFound(err) {
			return diag.FromErr(err)
		}
		vmi = nil
	}
	return diag.FromErr(resourceVirtualMachineSetState(d, vm, vmi, "", func() (map[string]string, error) {
		return listKeyPairPublicKeys(ctx, c, namespace)
	}))
}

func resourceVirtualMachineDelete(ctx context.Context, d *schema.ResourceData, meta interface{}) diag.Diagnostics {
	c, err := meta.(*config.Config).K8sClient()
	if err != nil {
		return diag.FromErr(err)
	}
	namespace, name, err := helper.IDParts(d.Id())
	if err != nil {
		return diag.FromErr(err)
	}
	vm, err := c.HarvesterClient.KubevirtV1().VirtualMachines(namespace).Get(ctx, name, metav1.GetOptions{})
	if err != nil {
		if apierrors.IsNotFound(err) {
			d.SetId("")
			return nil
		}
		return diag.FromErr(err)
	}

	removedPVCs := getRemovedPVCs(d, vm)
	vmCopy := vm.DeepCopy()
	vmCopy.Annotations[harvesterutil.RemovedPVCsAnnotationKey] = strings.Join(removedPVCs, ",")
	_, err = c.HarvesterClient.KubevirtV1().VirtualMachines(namespace).Update(ctx, vmCopy, metav1.UpdateOptions{})
	if err != nil {
		return diag.FromErr(err)
	}
	propagationPolicy := metav1.DeletePropagationForeground
	deleteOptions := metav1.DeleteOptions{PropagationPolicy: &propagationPolicy}
	if err = c.HarvesterClient.KubevirtV1().VirtualMachines(namespace).Delete(ctx, name, deleteOptions); err != nil && !apierrors.IsNotFound(err) {
		return diag.FromErr(err)
	}

	stateConf := &retry.StateChangeConf{
		Pending: []string{
			constants.StateCommonReady,
			constants.StateCommonFailed,
			constants.StateCommonUnknown,
			constants.StateVirtualMachineRunning,
			constants.StateVirtualMachineStarting,
			constants.StateVirtualMachineStopping,
			constants.StateVirtualMachineStopped,
		},
		Target:     []string{constants.StateCommonRemoved},
		Refresh:    resourceVirtualMachineRefresh(ctx, d, meta, namespace, name, ""),
		Timeout:    d.Timeout(schema.TimeoutDelete),
		Delay:      10 * time.Second,
		MinTimeout: 3 * time.Second,
	}
	_, err = stateConf.WaitForStateContext(ctx)
	if err != nil {
		return diag.FromErr(err)
	}

	d.SetId("")
	return nil
}

func resourceVirtualMachineImport(d *schema.ResourceData, vm *kubevirtv1.VirtualMachine, vmi *kubevirtv1.VirtualMachineInstance, oldInstanceUID string) error {
	stateGetter, err := importer.ResourceVirtualMachineStateGetter(vm, vmi, oldInstanceUID)
	if err != nil {
		return err
	}
	return util.ResourceStatesSet(d, stateGetter)
}

// resourceVirtualMachineSetState sets the resource state from the VM, like
// resourceVirtualMachineImport, and keeps the configured cloud-init user data
// when the VM only differs by what the constructor injected. keyPairs is
// passed to keepConfiguredUserData.
func resourceVirtualMachineSetState(d *schema.ResourceData, vm *kubevirtv1.VirtualMachine, vmi *kubevirtv1.VirtualMachineInstance, oldInstanceUID string, keyPairs func() (map[string]string, error)) error {
	stateGetter, err := importer.ResourceVirtualMachineStateGetter(vm, vmi, oldInstanceUID)
	if err != nil {
		return err
	}
	keepConfiguredUserData(d, vm, stateGetter, keyPairs)
	return util.ResourceStatesSet(d, stateGetter)
}

func resourceVirtualMachineWaitForState(ctx context.Context, d *schema.ResourceData, meta interface{}, runStrategy kubevirtv1.VirtualMachineRunStrategy, namespace, name, timeOutKey, oldInstanceUID string) error {
	var (
		pending = []string{constants.StateVirtualMachineStarting, constants.StateVirtualMachineStopping, constants.StateVirtualMachineRunning, constants.StateCommonFailed, constants.StateCommonUnknown}
		target  []string
	)
	switch runStrategy {
	case kubevirtv1.RunStrategyHalted:
		pending = append(pending, constants.StateCommonReady)
		target = []string{constants.StateVirtualMachineStopped}
	case kubevirtv1.RunStrategyAlways, kubevirtv1.RunStrategyRerunOnFailure:
		pending = append(pending, constants.StateVirtualMachineStopped)
		target = []string{constants.StateCommonReady}
	default:
		return nil
	}
	stateConf := &retry.StateChangeConf{
		Pending:    pending,
		Target:     target,
		Refresh:    resourceVirtualMachineRefresh(ctx, d, meta, namespace, name, oldInstanceUID),
		Timeout:    d.Timeout(timeOutKey),
		Delay:      10 * time.Second,
		MinTimeout: 3 * time.Second,
	}
	_, err := stateConf.WaitForStateContext(ctx)
	return err
}

func resourceVirtualMachineRefresh(ctx context.Context, d *schema.ResourceData, meta interface{}, namespace, name, oldInstanceUID string) retry.StateRefreshFunc {
	return func() (interface{}, string, error) {
		c, err := meta.(*config.Config).K8sClient()
		if err != nil {
			return nil, "", err
		}
		vm, err := c.HarvesterClient.KubevirtV1().VirtualMachines(namespace).Get(ctx, name, metav1.GetOptions{})
		if err != nil {
			if apierrors.IsNotFound(err) {
				return vm, constants.StateCommonRemoved, nil
			}
			return vm, constants.StateCommonError, err
		}
		vmi, err := c.HarvesterClient.KubevirtV1().VirtualMachineInstances(namespace).Get(ctx, name, metav1.GetOptions{})
		if err != nil {
			if !apierrors.IsNotFound(err) {
				return vm, constants.StateCommonError, err
			}
			vmi = nil
		}
		if err = resourceVirtualMachineSetState(d, vm, vmi, oldInstanceUID, nil); err != nil {
			return vm, constants.StateCommonError, err
		}
		state := d.Get(constants.FieldCommonState).(string)
		return vm, state, nil
	}
}

func updateLocalFields(d *schema.ResourceData, keys ...string) error {
	for _, key := range keys {
		if err := d.Set(key, d.Get(key)); err != nil {
			return err
		}
	}
	return nil
}

func IsNeedRestart(d *schema.ResourceData, runStrategy kubevirtv1.VirtualMachineRunStrategy) bool {
	switch runStrategy {
	case kubevirtv1.RunStrategyAlways, kubevirtv1.RunStrategyRerunOnFailure:
		return d.Get(constants.FieldVirtualMachineRestartAfterUpdate).(bool)
	}
	return false
}

// updateVirtualMachine updates the VM, then deletes the PVCs created with
// auto_delete for disks the VM no longer uses, as the Harvester eject action
// does. The deletion of the VM only removes the PVCs it still uses, so these
// were never deleted. A PVC that cannot be deleted is reported as a warning:
// the VM is already updated and its state must still be saved.
func updateVirtualMachine(ctx context.Context, c *client.Client, d *schema.ResourceData, vm *kubevirtv1.VirtualMachine) (*kubevirtv1.VirtualMachine, diag.Diagnostics, error) {
	updated, err := c.HarvesterClient.KubevirtV1().VirtualMachines(vm.Namespace).Update(ctx, vm, metav1.UpdateOptions{})
	if err != nil {
		return nil, nil, err
	}
	oldDisks, _ := d.GetChange(constants.FieldVirtualMachineDisk)
	pvcs := c.KubeClient.CoreV1().PersistentVolumeClaims(vm.Namespace)
	return updated, deleteRemovedPVCs(ctx, pvcs, removedAutoDeletePVCs(oldDisks.([]any), updated)), nil
}

func deleteRemovedPVCs(ctx context.Context, pvcs corev1client.PersistentVolumeClaimInterface, names []string) diag.Diagnostics {
	var warnings diag.Diagnostics
	for _, name := range names {
		if err := pvcs.Delete(ctx, name, metav1.DeleteOptions{}); err != nil && !apierrors.IsNotFound(err) {
			warnings = append(warnings, diag.Diagnostic{
				Severity: diag.Warning,
				Summary:  fmt.Sprintf("PVC %s of a removed disk was not deleted", name),
				Detail:   err.Error(),
			})
		}
	}
	return warnings
}

// removedAutoDeletePVCs returns the PVCs of the previous disks that were
// created with auto_delete and that vm no longer uses.
func removedAutoDeletePVCs(oldDisks []any, vm *kubevirtv1.VirtualMachine) []string {
	inUse := make(map[string]bool, len(vm.Spec.Template.Spec.Volumes))
	for _, volume := range vm.Spec.Template.Spec.Volumes {
		if volume.PersistentVolumeClaim != nil {
			inUse[volume.PersistentVolumeClaim.ClaimName] = true
		}
	}
	var removed []string
	for _, oldDisk := range oldDisks {
		disk := oldDisk.(map[string]any)
		pvcName := disk[constants.FieldDiskVolumeName].(string)
		autoDelete := disk[constants.FieldDiskAutoDelete].(bool)
		if pvcName != "" && autoDelete && !inUse[pvcName] {
			removed = append(removed, pvcName)
		}
	}
	return removed
}

func getRemovedPVCs(d *schema.ResourceData, vm *kubevirtv1.VirtualMachine) []string {
	deleteConfigs := make(map[string]bool)
	if diskList, ok := d.GetOk(constants.FieldVirtualMachineDisk); ok {
		for _, disk := range diskList.([]interface{}) {
			r := disk.(map[string]interface{})
			diskName := r[constants.FieldDiskName].(string)
			deleteConfigs[diskName] = r[constants.FieldDiskAutoDelete].(bool)
		}
	}
	removedPVCs := make([]string, 0, len(vm.Spec.Template.Spec.Volumes))
	for _, volume := range vm.Spec.Template.Spec.Volumes {
		if volume.PersistentVolumeClaim == nil {
			continue
		}
		if autoDelete, ok := deleteConfigs[volume.Name]; ok && !autoDelete {
			continue
		}
		removedPVCs = append(removedPVCs, volume.PersistentVolumeClaim.ClaimName)
	}
	return removedPVCs
}

func createInitialSnapshot(ctx context.Context, c *client.Client, namespace, vmName string) error {
	snapshotName := fmt.Sprintf("%s-initial", vmName)

	vmBackup := &harvsterv1.VirtualMachineBackup{
		ObjectMeta: metav1.ObjectMeta{
			Name:      snapshotName,
			Namespace: namespace,
		},
		Spec: harvsterv1.VirtualMachineBackupSpec{
			Source: corev1.TypedLocalObjectReference{
				APIGroup: new(kubevirtv1.SchemeGroupVersion.Group),
				Kind:     kubevirtv1.VirtualMachineGroupVersionKind.Kind,
				Name:     vmName,
			},
			Type: harvsterv1.Snapshot,
		},
	}

	_, err := c.HarvesterClient.HarvesterhciV1beta1().VirtualMachineBackups(namespace).Create(ctx, vmBackup, metav1.CreateOptions{})
	if err != nil {
		return fmt.Errorf("failed to create snapshot: %w", err)
	}

	return nil
}
