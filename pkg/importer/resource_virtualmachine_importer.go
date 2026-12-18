package importer

import (
	"encoding/json"
	"fmt"
	"slices"

	corev1 "k8s.io/api/core/v1"
	kubevirtv1 "kubevirt.io/api/core/v1"

	"github.com/harvester/harvester/pkg/builder"
	harvesterutil "github.com/harvester/harvester/pkg/util"

	"github.com/harvester/terraform-provider-harvester/pkg/constants"
	"github.com/harvester/terraform-provider-harvester/pkg/helper"
)

type VMImporter struct {
	VirtualMachine         *kubevirtv1.VirtualMachine
	VirtualMachineInstance *kubevirtv1.VirtualMachineInstance
}

func (v *VMImporter) Name() string {
	return v.VirtualMachine.Name
}

func (v *VMImporter) Namespace() string {
	return v.VirtualMachine.Namespace
}

func (v *VMImporter) MachineType() string {
	return v.VirtualMachine.Spec.Template.Spec.Domain.Machine.Type
}

func (v *VMImporter) HostName() string {
	return v.VirtualMachine.Spec.Template.Spec.Hostname
}

func (v *VMImporter) ReservedMemory() string {
	return v.VirtualMachine.Annotations[harvesterutil.AnnotationReservedMemory]
}

func (v *VMImporter) Description() string {
	return v.VirtualMachine.Annotations[builder.AnnotationKeyDescription]
}

func (v *VMImporter) Memory() string {
	return v.VirtualMachine.Spec.Template.Spec.Domain.Resources.Limits.Memory().String()
}

func (v *VMImporter) CPU() int {
	return int(v.VirtualMachine.Spec.Template.Spec.Domain.CPU.Cores)
}

func (v *VMImporter) CPUModel() string {
	return v.VirtualMachine.Spec.Template.Spec.Domain.CPU.Model
}

func (v *VMImporter) Requests() []map[string]interface{} {
	req := v.VirtualMachine.Spec.Template.Spec.Domain.Resources.Requests
	result := map[string]interface{}{
		constants.FieldRequestsCPU:    "",
		constants.FieldRequestsMemory: "",
	}
	if req != nil {
		if cpu, ok := req[corev1.ResourceCPU]; ok {
			result[constants.FieldRequestsCPU] = cpu.String()
		}
		if mem, ok := req[corev1.ResourceMemory]; ok {
			result[constants.FieldRequestsMemory] = mem.String()
		}
	}
	return []map[string]interface{}{result}
}

func (v *VMImporter) DedicatedCPUPlacement() bool {
	return bool(v.VirtualMachine.Spec.Template.Spec.Domain.CPU.DedicatedCPUPlacement)
}

func (v *VMImporter) IsolateEmulatorThread() bool {
	return bool(v.VirtualMachine.Spec.Template.Spec.Domain.CPU.IsolateEmulatorThread)
}

func (v *VMImporter) NetworkInterfaceMultiQueue() bool {
	multiQueue := v.VirtualMachine.Spec.Template.Spec.Domain.Devices.NetworkInterfaceMultiQueue
	return multiQueue != nil && *multiQueue
}

func (v *VMImporter) BlockMultiQueue() bool {
	multiQueue := v.VirtualMachine.Spec.Template.Spec.Domain.Devices.BlockMultiQueue
	return multiQueue != nil && *multiQueue
}

func (v *VMImporter) IOThreadsPolicy() string {
	ioThreadsPolicy := v.VirtualMachine.Spec.Template.Spec.Domain.IOThreadsPolicy
	if ioThreadsPolicy == nil {
		return ""
	}
	return string(*ioThreadsPolicy)
}

func (v *VMImporter) IOThreadsCount() int {
	ioThreads := v.VirtualMachine.Spec.Template.Spec.Domain.IOThreads
	if ioThreads == nil || ioThreads.SupplementalPoolThreadCount == nil {
		return 0
	}
	return int(*ioThreads.SupplementalPoolThreadCount)
}

func (v *VMImporter) EFI() bool {
	firmware := v.VirtualMachine.Spec.Template.Spec.Domain.Firmware
	return firmware != nil && firmware.Bootloader != nil && firmware.Bootloader.EFI != nil
}

func (v *VMImporter) SecureBoot() bool {
	return v.EFI() && *v.VirtualMachine.Spec.Template.Spec.Domain.Firmware.Bootloader.EFI.SecureBoot
}

func (v *VMImporter) EvictionStrategy() bool {
	return *v.VirtualMachine.Spec.Template.Spec.EvictionStrategy == kubevirtv1.EvictionStrategyLiveMigrate
}

func (v *VMImporter) SSHKeys() ([]string, error) {
	var sshKeys []string
	sshNames := v.VirtualMachine.Spec.Template.ObjectMeta.Annotations[builder.AnnotationKeyVirtualMachineSSHNames]
	if err := json.Unmarshal([]byte(sshNames), &sshKeys); err != nil {
		return nil, err
	}
	for i, sshKey := range sshKeys {
		sshKeyNamespacedName, err := helper.RebuildNamespacedName(sshKey, v.Namespace())
		if err != nil {
			return nil, err
		}
		sshKeys[i] = sshKeyNamespacedName
	}
	return sshKeys, nil
}

func (v *VMImporter) Input() ([]map[string]interface{}, error) {
	inputs := v.VirtualMachine.Spec.Template.Spec.Domain.Devices.Inputs
	var inputStates = make([]map[string]interface{}, 0, len(inputs))
	for _, input := range inputs {
		inputState := map[string]interface{}{
			constants.FieldInputName: input.Name,
			constants.FieldInputType: input.Type,
			constants.FieldInputBus:  input.Bus,
		}
		inputStates = append(inputStates, inputState)
	}
	return inputStates, nil
}

func (v *VMImporter) TPM() []map[string]interface{} {
	tpm := v.VirtualMachine.Spec.Template.Spec.Domain.Devices.TPM
	tpmStates := make([]map[string]interface{}, 0, 1)
	if tpm != nil {
		tpmState := map[string]interface{}{}
		tpmStates = append(tpmStates, tpmState)
	}
	return tpmStates
}

func (v *VMImporter) HostDevice() []map[string]interface{} {
	hostDevices := v.VirtualMachine.Spec.Template.Spec.Domain.Devices.HostDevices
	hostDeviceStates := make([]map[string]interface{}, 0, len(hostDevices))
	for _, hostDevice := range hostDevices {
		hostDeviceStates = append(hostDeviceStates, map[string]interface{}{
			constants.FieldHostDeviceName:       hostDevice.Name,
			constants.FieldHostDeviceDeviceName: hostDevice.DeviceName,
		})
	}
	return hostDeviceStates
}

// networkInterfaceType returns the interface type the provider wrote for a VM
// interface.
func networkInterfaceType(networkInterface kubevirtv1.Interface) (string, error) {
	switch {
	case networkInterface.Bridge != nil:
		return builder.NetworkInterfaceTypeBridge, nil
	case networkInterface.Masquerade != nil:
		return builder.NetworkInterfaceTypeMasquerade, nil
	case networkInterface.Binding != nil && networkInterface.Binding.Name == constants.NetworkInterfaceBindingManagedTap:
		// The Harvester VM webhook replaces the bridge binding the provider
		// writes with managedtap on KubeOVN subnets with DHCP. Report the type
		// that was requested: reporting managedtap would show a change on every
		// plan, and the webhook would replace bridge again.
		return builder.NetworkInterfaceTypeBridge, nil
	default:
		return "", fmt.Errorf("unsupported type found on network %s. ", networkInterface.Name)
	}
}

func (v *VMImporter) NetworkInterface() ([]map[string]interface{}, error) {
	var (
		waitForLeaseInterfaces   []string
		waitForLeaseInterfaceMap = map[string]struct{}{}
	)

	waitForLeaseInterfaceNames := v.VirtualMachine.Spec.Template.ObjectMeta.Annotations[builder.AnnotationKeyVirtualMachineWaitForLeaseInterfaceNames]
	if waitForLeaseInterfaceNames != "" {
		if err := json.Unmarshal([]byte(waitForLeaseInterfaceNames), &waitForLeaseInterfaces); err != nil {
			return nil, err
		}
		for _, waitForLeaseInterface := range waitForLeaseInterfaces {
			waitForLeaseInterfaceMap[waitForLeaseInterface] = struct{}{}
		}
	}

	interfaceStatusMap := map[string]kubevirtv1.VirtualMachineInstanceNetworkInterface{}
	if v.VirtualMachineInstance != nil {
		interfaceStatuses := v.VirtualMachineInstance.Status.Interfaces
		for _, interfaceStatus := range interfaceStatuses {
			interfaceStatusMap[interfaceStatus.Name] = interfaceStatus
		}
	}

	interfaces := v.VirtualMachine.Spec.Template.Spec.Domain.Devices.Interfaces
	var networkInterfaceStates = make([]map[string]interface{}, 0, len(interfaces))
	for _, networkInterface := range interfaces {
		interfaceType, err := networkInterfaceType(networkInterface)
		if err != nil {
			return nil, err
		}
		var networkName string
		for _, network := range v.VirtualMachine.Spec.Template.Spec.Networks {
			if network.Name == networkInterface.Name {
				if network.Multus != nil {
					networkName = network.Multus.NetworkName
				}
				break
			}
		}

		networkInterfaceState := map[string]interface{}{
			constants.FieldNetworkInterfaceName:        networkInterface.Name,
			constants.FieldNetworkInterfaceType:        interfaceType,
			constants.FieldNetworkInterfaceModel:       networkInterface.Model,
			constants.FieldNetworkInterfaceMACAddress:  networkInterface.MacAddress,
			constants.FieldNetworkInterfaceNetworkName: networkName,
			constants.FieldNetworkInterfaceBootOrder:   networkInterface.BootOrder,
		}
		if interfaceStatus, ok := interfaceStatusMap[networkInterface.Name]; ok {
			// disregard any link-local addresses
			ips := slices.DeleteFunc(
				slices.DeleteFunc(interfaceStatus.IPs, helper.IsIPv6LinkLocal),
				helper.IsIPv4LinkLocal)
			slices.Sort(ips)
			if len(ips) > 0 {
				networkInterfaceState[constants.FieldNetworkInterfaceIPAddress] = slices.Min(ips)
				networkInterfaceState[constants.FieldNetworkInterfaceInterfaceName] = interfaceStatus.InterfaceName
			}
		}
		_, ok := waitForLeaseInterfaceMap[networkInterface.Name]
		networkInterfaceState[constants.FieldNetworkInterfaceWaitForLease] = ok
		networkInterfaceStates = append(networkInterfaceStates, networkInterfaceState)
	}
	return networkInterfaceStates, nil
}

func (v *VMImporter) pvcVolume(volume kubevirtv1.Volume, state map[string]interface{}) error {
	pvc := volume.PersistentVolumeClaim
	pvcName := pvc.ClaimName
	state[constants.FieldDiskVolumeName] = pvcName
	state[constants.FieldDiskHotPlug] = pvc.Hotpluggable
	var (
		isInPVCTemplates bool
		pvcTemplates     []*corev1.PersistentVolumeClaim
	)
	volumeClaimTemplates := v.VirtualMachine.Annotations[harvesterutil.AnnotationVolumeClaimTemplates]
	if volumeClaimTemplates != "" {
		if err := json.Unmarshal([]byte(volumeClaimTemplates), &pvcTemplates); err != nil {
			return err
		}
		for _, pvcTemplate := range pvcTemplates {
			if pvcTemplate.Name == pvcName {
				state[constants.FieldDiskSize] = pvcTemplate.Spec.Resources.Requests.Storage().String()
				if imageID := pvcTemplate.Annotations[builder.AnnotationKeyImageID]; imageID != "" {
					imageNamespacedName, err := helper.RebuildNamespacedName(imageID, v.Namespace())
					if err != nil {
						return err
					}
					state[constants.FieldVolumeImage] = imageNamespacedName
				}
				if pvcTemplate.Spec.VolumeMode != nil {
					state[constants.FieldVolumeMode] = string(*pvcTemplate.Spec.VolumeMode)
				}
				if accessModes := pvcTemplate.Spec.AccessModes; len(accessModes) > 0 {
					state[constants.FieldVolumeAccessMode] = string(pvcTemplate.Spec.AccessModes[0])
				}
				if pvcTemplate.Spec.StorageClassName != nil {
					state[constants.FieldVolumeStorageClassName] = *pvcTemplate.Spec.StorageClassName
				}
				state[constants.FieldDiskAutoDelete] = pvcTemplate.Annotations[constants.AnnotationDiskAutoDelete] == "true"
				isInPVCTemplates = true
				break
			}
		}
	}
	if !isInPVCTemplates {
		state[constants.FieldDiskExistingVolumeName] = pvcName
	}
	return nil
}

func (v *VMImporter) cloudInit(volume kubevirtv1.Volume) []map[string]interface{} {
	var cloudInitState = make([]map[string]interface{}, 0, 1)
	if volume.CloudInitNoCloud != nil {
		cloudInitState = append(cloudInitState, map[string]interface{}{
			constants.FieldCloudInitType:              builder.CloudInitTypeNoCloud,
			constants.FieldCloudInitUserData:          volume.CloudInitNoCloud.UserData,
			constants.FieldCloudInitUserDataBase64:    volume.CloudInitNoCloud.UserDataBase64,
			constants.FieldCloudInitNetworkData:       volume.CloudInitNoCloud.NetworkData,
			constants.FieldCloudInitNetworkDataBase64: volume.CloudInitNoCloud.NetworkDataBase64,
		})
		if volume.CloudInitNoCloud.UserDataSecretRef != nil {
			cloudInitState[0][constants.FieldCloudInitUserDataSecretName] = volume.CloudInitNoCloud.UserDataSecretRef.Name
		}
		if volume.CloudInitNoCloud.NetworkDataSecretRef != nil {
			cloudInitState[0][constants.FieldCloudInitNetworkDataSecretName] = volume.CloudInitNoCloud.NetworkDataSecretRef.Name
		}
	} else if volume.CloudInitConfigDrive != nil {
		cloudInitState = append(cloudInitState, map[string]interface{}{
			constants.FieldCloudInitType:              builder.CloudInitTypeConfigDrive,
			constants.FieldCloudInitUserData:          volume.CloudInitConfigDrive.UserData,
			constants.FieldCloudInitUserDataBase64:    volume.CloudInitConfigDrive.UserDataBase64,
			constants.FieldCloudInitNetworkData:       volume.CloudInitConfigDrive.NetworkData,
			constants.FieldCloudInitNetworkDataBase64: volume.CloudInitConfigDrive.NetworkDataBase64,
		})
		if volume.CloudInitConfigDrive.UserDataSecretRef != nil {
			cloudInitState[0][constants.FieldCloudInitUserDataSecretName] = volume.CloudInitConfigDrive.UserDataSecretRef.Name
		}
		if volume.CloudInitConfigDrive.NetworkDataSecretRef != nil {
			cloudInitState[0][constants.FieldCloudInitNetworkDataSecretName] = volume.CloudInitConfigDrive.NetworkDataSecretRef.Name
		}
	}
	return cloudInitState
}

func (v *VMImporter) Volume() ([]map[string]interface{}, []map[string]interface{}, error) {
	var (
		disks          = v.VirtualMachine.Spec.Template.Spec.Domain.Devices.Disks
		volumes        = v.VirtualMachine.Spec.Template.Spec.Volumes
		volumesMap     = make(map[string]kubevirtv1.Volume, len(volumes))
		cloudInitState = make([]map[string]interface{}, 0, 1)
		diskStates     = make([]map[string]interface{}, 0, len(disks))
	)

	for _, volume := range volumes {
		volumesMap[volume.Name] = volume
	}

	for _, disk := range disks {
		volume, hasVolume := volumesMap[disk.Name]

		// The cloud-init disk is represented by the cloudinit block, not by an
		// explicit disk block, so handle it separately and do not report it as a
		// disk (otherwise it would drift on every plan).
		if hasVolume && (volume.CloudInitNoCloud != nil || volume.CloudInitConfigDrive != nil) {
			cloudInitState = v.cloudInit(volume)
			continue
		}

		diskState := make(map[string]interface{})
		switch {
		case disk.CDRom != nil:
			diskState[constants.FieldDiskType] = builder.DiskTypeCDRom
			diskState[constants.FieldDiskBus] = string(disk.CDRom.Bus)
		case disk.Disk != nil:
			diskState[constants.FieldDiskType] = builder.DiskTypeDisk
			diskState[constants.FieldDiskBus] = string(disk.Disk.Bus)
		default:
			return nil, nil, fmt.Errorf("unsupported disk type found on disk %s. ", disk.Name)
		}
		diskState[constants.FieldDiskName] = disk.Name
		diskState[constants.FieldDiskBootOrder] = disk.BootOrder
		diskState[constants.FieldDiskCacheMode] = disk.Cache
		diskState[constants.FieldDiskDedicatedIOThread] = disk.DedicatedIOThread != nil && *disk.DedicatedIOThread

		if hasVolume {
			switch {
			case volume.PersistentVolumeClaim != nil:
				if err := v.pvcVolume(volume, diskState); err != nil {
					return nil, nil, err
				}
			case volume.ContainerDisk != nil:
				diskState[constants.FieldDiskContainerImageName] = volume.ContainerDisk.Image
			default:
				return nil, nil, fmt.Errorf("unsupported volume type found on volume %s. ", volume.Name)
			}
		}
		diskStates = append(diskStates, diskState)
	}
	return diskStates, cloudInitState, nil
}

func (v *VMImporter) NodeName() string {
	if v.VirtualMachineInstance == nil {
		return ""
	}
	return v.VirtualMachineInstance.Status.NodeName
}

func (v *VMImporter) Features() (map[string]any, error) {
	f := map[string]any{}
	if v.VirtualMachine.Spec.Template.Spec.Domain.Features == nil {
		return f, nil
	}

	features := v.VirtualMachine.Spec.Template.Spec.Domain.Features

	if features.ACPI.Enabled != nil {
		f[constants.FieldFeatureACPI] = *(features.ACPI.Enabled)
	}

	if features.APIC != nil {
		a := map[string]any{}

		if features.APIC.Enabled != nil {
			a[constants.FieldFeatureAPICEnabled] = *(features.APIC.Enabled)
		}

		a[constants.FieldFeatureAPICEndOfInterrupt] = features.APIC.EndOfInterrupt

		f[constants.FieldFeatureAPIC] = a
	}

	if features.Hyperv != nil {
		h := map[string]any{}

		if features.Hyperv.EVMCS != nil {
			h[constants.FieldFeatureHyperVEVMCS] = *(features.Hyperv.EVMCS.Enabled)
		}

		if features.Hyperv.Frequencies != nil {
			h[constants.FieldFeatureHyperVFrequencies] = *(features.Hyperv.Frequencies.Enabled)
		}

		if features.Hyperv.IPI != nil {
			h[constants.FieldFeatureHyperVIPI] = *(features.Hyperv.IPI.Enabled)
		}

		if features.Hyperv.Reenlightenment != nil {
			h[constants.FieldFeatureHyperVReenlightenment] = *(features.Hyperv.Reenlightenment.Enabled)
		}

		if features.Hyperv.Relaxed != nil {
			h[constants.FieldFeatureHyperVRelaxed] = *(features.Hyperv.Relaxed.Enabled)
		}

		if features.Hyperv.Runtime != nil {
			h[constants.FieldFeatureHyperVRuntime] = *(features.Hyperv.Runtime.Enabled)
		}

		if features.Hyperv.Spinlocks != nil {
			s := map[string]any{}

			if features.Hyperv.Spinlocks.Enabled != nil {
				s[constants.FieldFeatureHyperVSpinlocksEnabled] = *(features.Hyperv.Spinlocks.Enabled)
			}

			if features.Hyperv.Spinlocks.Retries != nil {
				s[constants.FieldFeatureHyperVSpinlocksRetries] = *(features.Hyperv.Spinlocks.Retries)
			}

			h[constants.FieldFeatureHyperVSpinlocks] = s
		}

		if features.Hyperv.SyNIC != nil {
			h[constants.FieldFeatureHyperVSyNIC] = *(features.Hyperv.SyNIC.Enabled)
		}

		if features.Hyperv.SyNICTimer != nil {
			st := map[string]any{}

			if features.Hyperv.SyNICTimer.Enabled != nil {
				st[constants.FieldFeatureHyperVSyNICTimerEnabled] = *(features.Hyperv.SyNICTimer.Enabled)
			}

			if features.Hyperv.SyNICTimer.Direct != nil {
				st[constants.FieldFeatureHyperVSyNICTimerDirect] = *(features.Hyperv.SyNICTimer.Direct.Enabled)
			}

			h[constants.FieldFeatureHyperVSyNICTimer] = st
		}

		if features.Hyperv.TLBFlush != nil {
			tf := map[string]any{}

			if features.Hyperv.TLBFlush.Enabled != nil {
				tf[constants.FieldFeatureHyperVTLBFlushEnabled] = *(features.Hyperv.TLBFlush.Enabled)
			}

			if features.Hyperv.TLBFlush.Direct != nil {
				tf[constants.FieldFeatureHyperVTLBFlushDirect] = *(features.Hyperv.TLBFlush.Direct.Enabled)
			}

			if features.Hyperv.TLBFlush.Extended != nil {
				tf[constants.FieldFeatureHyperVTLBFlushExtended] = *(features.Hyperv.TLBFlush.Extended.Enabled)
			}
			h[constants.FieldFeatureHyperVTLBFlush] = tf
		}

		if features.Hyperv.VAPIC != nil {
			h[constants.FieldFeatureHyperVVAPIC] = *(features.Hyperv.VAPIC.Enabled)
		}

		if features.Hyperv.VPIndex != nil {
			h[constants.FieldFeatureHyperVVPIndex] = *(features.Hyperv.VPIndex.Enabled)
		}

		f[constants.FieldFeatureHyperV] = h
	}

	if features.HypervPassthrough != nil {
		f[constants.FieldFeatureHyperVPassthrough] = *(features.HypervPassthrough.Enabled)
	}

	if features.KVM != nil {
		k := map[string]any{}
		k[constants.FieldFeatureKVMHidden] = features.KVM.Hidden
		f[constants.FieldFeatureKVM] = k
	}

	if features.Pvspinlock != nil && features.Pvspinlock.Enabled != nil {
		f[constants.FieldFeaturePVSpinLock] = *(features.Pvspinlock.Enabled)
	}

	if features.SMM != nil && features.SMM.Enabled != nil {
		f[constants.FieldFeatureSMM] = *(features.SMM.Enabled)
	}

	return f, nil
}

func (v *VMImporter) State(networkInterfaces []map[string]interface{}, oldInstanceUID string) string {
	if v.VirtualMachineInstance == nil {
		return constants.StateVirtualMachineStopped
	}
	switch v.VirtualMachineInstance.Status.Phase {
	case "Pending", "Scheduling", "Scheduled":
		return constants.StateVirtualMachineStarting
	case "Running":
		if string(v.VirtualMachineInstance.UID) == oldInstanceUID {
			return constants.StateVirtualMachineRunning
		}

		for _, networkInterface := range networkInterfaces {
			wait_for_lease := networkInterface[constants.FieldNetworkInterfaceWaitForLease].(bool)
			ip_string, has_ip_string := networkInterface[constants.FieldNetworkInterfaceIPAddress].(string)
			if wait_for_lease && (!has_ip_string || ip_string == "") {
				return constants.StateVirtualMachineRunning
			}
		}
		return constants.StateCommonReady
	case "Succeeded":
		return constants.StateVirtualMachineStopping
	case "Failed":
		return constants.StateCommonFailed
	default:
		return constants.StateCommonUnknown
	}
}

func NewVMImporter(vm *kubevirtv1.VirtualMachine, vmi *kubevirtv1.VirtualMachineInstance) *VMImporter {
	return &VMImporter{
		VirtualMachine:         vm,
		VirtualMachineInstance: vmi,
	}
}

func ResourceVirtualMachineStateGetter(vm *kubevirtv1.VirtualMachine, vmi *kubevirtv1.VirtualMachineInstance, oldInstanceUID string) (*StateGetter, error) {
	vmImporter := NewVMImporter(vm, vmi)
	networkInterface, err := vmImporter.NetworkInterface()
	if err != nil {
		return nil, err
	}
	disk, cloudInit, err := vmImporter.Volume()
	if err != nil {
		return nil, err
	}
	input, err := vmImporter.Input()
	if err != nil {
		return nil, err
	}
	sshKeys, err := vmImporter.SSHKeys()
	if err != nil {
		return nil, err
	}
	runStrategy, err := vm.RunStrategy()
	if err != nil {
		return nil, err
	}
	return &StateGetter{
		ID:           helper.BuildID(vm.Namespace, vm.Name),
		Name:         vm.Name,
		ResourceType: constants.ResourceTypeVirtualMachine,
		States: map[string]interface{}{
			constants.FieldCommonNamespace:                          vm.Namespace,
			constants.FieldCommonName:                               vm.Name,
			constants.FieldCommonDescription:                        GetDescriptions(vm.Annotations),
			constants.FieldCommonTags:                               GetTags(vm.Labels),
			constants.FieldCommonLabels:                             GetLabels(vm.Labels),
			constants.FieldCommonState:                              vmImporter.State(networkInterface, oldInstanceUID),
			constants.FieldVirtualMachineCPU:                        vmImporter.CPU(),
			constants.FieldVirtualMachineCPUModel:                   vmImporter.CPUModel(),
			constants.FieldVirtualMachineMemory:                     vmImporter.Memory(),
			constants.FieldVirtualMachineRequests:                   vmImporter.Requests(),
			constants.FieldVirtualMachineHostname:                   vmImporter.HostName(),
			constants.FieldVirtualMachineReservedMemory:             vmImporter.ReservedMemory(),
			constants.FieldVirtualMachineMachineType:                vmImporter.MachineType(),
			constants.FieldVirtualMachineRunStrategy:                string(runStrategy),
			constants.FieldVirtualMachineNetworkInterface:           networkInterface,
			constants.FieldVirtualMachineDisk:                       disk,
			constants.FieldVirtualMachineInput:                      input,
			constants.FieldVirtualMachineTPM:                        vmImporter.TPM(),
			constants.FieldVirtualMachineCloudInit:                  cloudInit,
			constants.FieldVirtualMachineSSHKeys:                    sshKeys,
			constants.FieldVirtualMachineInstanceNodeName:           vmImporter.NodeName(),
			constants.FieldVirtualMachineEFI:                        vmImporter.EFI(),
			constants.FieldVirtualMachineSecureBoot:                 vmImporter.SecureBoot(),
			constants.FieldVirtualMachineCPUPinning:                 vmImporter.DedicatedCPUPlacement(),
			constants.FieldVirtualMachineIsolateEmulatorThread:      vmImporter.IsolateEmulatorThread(),
			constants.FieldVirtualMachineNetworkInterfaceMultiqueue: vmImporter.NetworkInterfaceMultiQueue(),
			constants.FieldVirtualMachineBlockMultiQueue:            vmImporter.BlockMultiQueue(),
			constants.FieldVirtualMachineIOThreadsPolicy:            vmImporter.IOThreadsPolicy(),
			constants.FieldVirtualMachineIOThreadsCount:             vmImporter.IOThreadsCount(),
			constants.FieldVirtualMachineNodeSelector:               vm.Spec.Template.Spec.NodeSelector,
			constants.FieldVirtualMachineHostDevice:                 vmImporter.HostDevice(),
		},
	}, nil
}
