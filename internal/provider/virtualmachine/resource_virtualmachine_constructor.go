package virtualmachine

import (
	"context"
	"errors"
	"fmt"

	corev1 "k8s.io/api/core/v1"
	"k8s.io/apimachinery/pkg/api/resource"
	metav1 "k8s.io/apimachinery/pkg/apis/meta/v1"
	kubevirtv1 "kubevirt.io/api/core/v1"

	"github.com/harvester/harvester/pkg/builder"
	harvesterutil "github.com/harvester/harvester/pkg/util"

	"github.com/harvester/terraform-provider-harvester/internal/util"
	"github.com/harvester/terraform-provider-harvester/pkg/client"
	"github.com/harvester/terraform-provider-harvester/pkg/constants"
	"github.com/harvester/terraform-provider-harvester/pkg/conversion"
	"github.com/harvester/terraform-provider-harvester/pkg/helper"
)

const (
	vmCreator = "terraform-provider-harvester"
)

var (
	_ util.Constructor = &Constructor{}
)

type Constructor struct {
	Client  *client.Client
	Context context.Context

	Builder *builder.VMBuilder
}

func (c *Constructor) Setup() util.Processors {
	vmBuilder := c.Builder
	if vmBuilder == nil {
		return nil
	}
	processors := util.NewProcessors().
		Tags(&c.Builder.VirtualMachine.Labels).
		Labels(&c.Builder.VirtualMachine.Labels).
		Description(&c.Builder.VirtualMachine.Annotations)

	customProcessors := []util.Processor{
		{
			Field: constants.FieldVirtualMachineCPU,
			Parser: func(i interface{}) error {
				vmBuilder.CPU(i.(int))
				return nil
			},
		},
		{
			Field: constants.FieldVirtualMachineCPUModel,
			Parser: func(i interface{}) error {
				cpuModel := i.(string)
				if cpuModel != "" {
					vmBuilder.VirtualMachine.Spec.Template.Spec.Domain.CPU.Model = cpuModel
				}
				return nil
			},
		},
		{
			Field: constants.FieldVirtualMachineMemory,
			Parser: func(i interface{}) error {
				vmBuilder.Memory(i.(string))
				return nil
			},
		},
		{
			Field: constants.FieldVirtualMachineRequests,
			Parser: func(i interface{}) error {
				r := i.(map[string]interface{})
				requests := corev1.ResourceList{}
				if cpuStr, ok := r[constants.FieldRequestsCPU].(string); ok && cpuStr != "" {
					quantity, err := resource.ParseQuantity(cpuStr)
					if err != nil {
						return fmt.Errorf("invalid requests cpu %q: %w", cpuStr, err)
					}
					requests[corev1.ResourceCPU] = quantity
				}
				if memStr, ok := r[constants.FieldRequestsMemory].(string); ok && memStr != "" {
					quantity, err := resource.ParseQuantity(memStr)
					if err != nil {
						return fmt.Errorf("invalid requests memory %q: %w", memStr, err)
					}
					requests[corev1.ResourceMemory] = quantity
				}
				if len(requests) > 0 {
					vmBuilder.VirtualMachine.Spec.Template.Spec.Domain.Resources.Requests = requests
				}
				return nil
			},
		},
		{
			Field: constants.FieldVirtualMachineEFI,
			Parser: func(i interface{}) error {
				var firmware *kubevirtv1.Firmware
				if i.(bool) {
					firmware = &kubevirtv1.Firmware{
						Bootloader: &kubevirtv1.Bootloader{
							EFI: &kubevirtv1.EFI{
								SecureBoot: new(false),
							},
						},
					}
				}
				if oldFirmware := vmBuilder.VirtualMachine.Spec.Template.Spec.Domain.Firmware; oldFirmware != nil {
					if firmware == nil {
						firmware = &kubevirtv1.Firmware{}
					}
					firmware.UUID = oldFirmware.UUID
					firmware.Serial = oldFirmware.Serial
				}
				vmBuilder.VirtualMachine.Spec.Template.Spec.Domain.Firmware = firmware
				return nil
			},
			Required: true,
		},
		{
			Field: constants.FieldVirtualMachineSecureBoot,
			Parser: func(i interface{}) error {
				firmware := vmBuilder.VirtualMachine.Spec.Template.Spec.Domain.Firmware
				if firmware == nil || firmware.Bootloader == nil || firmware.Bootloader.EFI == nil {
					return errors.New("EFI must be enabled to use Secure Boot. ")
				}
				firmware.Bootloader.EFI.SecureBoot = new(true)
				vmBuilder.VirtualMachine.Spec.Template.Spec.Domain.Firmware = firmware

				features := vmBuilder.VirtualMachine.Spec.Template.Spec.Domain.Features
				if features == nil {
					features = &kubevirtv1.Features{}
				}
				features.SMM = &kubevirtv1.FeatureState{
					Enabled: new(true),
				}
				vmBuilder.VirtualMachine.Spec.Template.Spec.Domain.Features = features
				return nil
			},
		},
		{
			Field: constants.FieldVirtualMachineRunStrategy,
			Parser: func(i interface{}) error {
				runStrategy := kubevirtv1.VirtualMachineRunStrategy(i.(string))
				vmBuilder.RunStrategy(runStrategy)
				return nil
			},
		},
		{
			Field: constants.FieldVirtualMachineStart,
			Parser: func(i interface{}) error {
				vmBuilder.Run(i.(bool))
				return nil
			},
		},
		{
			Field: constants.FieldVirtualMachineMachineType,
			Parser: func(i interface{}) error {
				vmBuilder.MachineType(i.(string))
				return nil
			},
		},
		{
			Field: constants.FieldVirtualMachineHostname,
			Parser: func(i interface{}) error {
				vmBuilder.HostName(i.(string))
				return nil
			},
		},
		{
			Field: constants.FieldVirtualMachineReservedMemory,
			Parser: func(i interface{}) error {
				reservedMemory := i.(string)
				if reservedMemory != "" {
					vmBuilder.Annotations(map[string]string{
						harvesterutil.AnnotationReservedMemory: reservedMemory,
					})
				} else {
					delete(vmBuilder.VirtualMachine.Annotations, harvesterutil.AnnotationReservedMemory)
				}
				return nil
			},
			Required: true,
		},
		{
			Field: constants.FieldVirtualMachineSSHKeys,
			Parser: func(i interface{}) error {
				sshKey := i.(string)
				sshKeyNamespacedName, err := helper.RebuildNamespacedName(sshKey, c.Builder.VirtualMachine.Namespace)
				if err != nil {
					return err
				}
				vmBuilder.SSHKey(sshKeyNamespacedName)
				return nil
			},
		},
		{
			Field: constants.FieldVirtualMachineNetworkInterface,
			Parser: func(i interface{}) error {
				r := i.(map[string]interface{})
				interfaceName := r[constants.FieldNetworkInterfaceName].(string)
				interfaceType := r[constants.FieldNetworkInterfaceType].(string)
				interfaceModel := r[constants.FieldNetworkInterfaceModel].(string)
				interfaceMACAddress := r[constants.FieldNetworkInterfaceMACAddress].(string)
				interfaceWaitForLease := r[constants.FieldNetworkInterfaceWaitForLease].(bool)
				networkName := r[constants.FieldNetworkInterfaceNetworkName].(string)
				bootOrder := r[constants.FieldNetworkInterfaceBootOrder].(int)

				if interfaceType == "" {
					if networkName == "" {
						interfaceType = builder.NetworkInterfaceTypeMasquerade
					} else {
						interfaceType = builder.NetworkInterfaceTypeBridge
					}
				}
				if interfaceWaitForLease {
					vmBuilder.WaitForLease(interfaceName)
				}
				vmBuilder.NetworkInterface(interfaceName, interfaceModel, interfaceMACAddress, interfaceType, networkName)
				if bootOrder != 0 {
					vmBuilder.SetNetworkInterfaceBootOrder(interfaceName, uint(bootOrder)) // nolint: gosec
				}
				return nil
			},
			Required: true,
		},
		{
			Field: constants.FieldVirtualMachineDisk,
			Parser: func(i interface{}) error {
				r := i.(map[string]interface{})
				diskName := r[constants.FieldDiskName].(string)
				diskSize := r[constants.FieldDiskSize].(string)
				diskBus := r[constants.FieldDiskBus].(string)
				diskCacheMode := r[constants.FieldDiskCacheMode].(string)
				diskType := r[constants.FieldDiskType].(string)
				bootOrder := r[constants.FieldDiskBootOrder].(int)
				imageNamespacedName := r[constants.FieldVolumeImage].(string)
				volumeName := r[constants.FieldDiskVolumeName].(string)
				existingVolumeName := r[constants.FieldDiskExistingVolumeName].(string)
				containerImageName := r[constants.FieldDiskContainerImageName].(string)
				hotPlug := r[constants.FieldDiskHotPlug].(bool)
				isCDRom := diskType == builder.DiskTypeCDRom
				if diskBus == "" {
					if isCDRom {
						diskBus = builder.DiskBusSata
					} else if hotPlug {
						diskBus = builder.DiskBusScsi
					} else {
						diskBus = builder.DiskBusVirtio
					}
				}

				vmBuilder.Disk(diskName, diskBus, isCDRom, uint(bootOrder)) // nolint: gosec
				if diskCacheMode != "" {
					mode := kubevirtv1.DriverCache(diskCacheMode)
					vmBuilder.DiskCacheMode(diskName, mode)
					if vmBuilder.Error != nil {
						return vmBuilder.Error
					}
				}

				if r[constants.FieldDiskDedicatedIOThread].(bool) {
					disks := vmBuilder.VirtualMachine.Spec.Template.Spec.Domain.Devices.Disks
					for i := range disks {
						if disks[i].Name == diskName {
							disks[i].DedicatedIOThread = new(true)
							break
						}
					}
				}
				if existingVolumeName != "" {
					vmBuilder.ExistingPVCVolume(diskName, existingVolumeName, hotPlug)
				} else if containerImageName != "" {
					vmBuilder.ContainerDiskVolume(diskName, containerImageName, builder.DefaultImagePullPolicy)
				} else if isCDRom && imageNamespacedName == "" {
					// Empty CDRom: don't prepare volume
				} else {
					pvcOption := &builder.PersistentVolumeClaimOption{
						VolumeMode: corev1.PersistentVolumeBlock,
						AccessMode: corev1.ReadWriteMany,
					}
					// storageClass
					storageClassName := r[constants.FieldVolumeStorageClassName].(string)
					if imageNamespacedName != "" {
						imageNamespace, imageName, err := helper.NamespacedNamePartsByDefault(imageNamespacedName, c.Builder.VirtualMachine.Namespace)
						if err != nil {
							return err
						}
						vmimage, err := c.Client.HarvesterClient.HarvesterhciV1beta1().VirtualMachineImages(imageNamespace).Get(c.Context, imageName, metav1.GetOptions{})
						if err != nil {
							return err
						}
						pvcOption.ImageID = helper.BuildNamespacedName(imageNamespace, imageName)
						scName := vmimage.Status.StorageClassName
						if storageClassName == "" {
							storageClassName = scName
						} else if storageClassName != scName {
							return fmt.Errorf("the %s of an image can only be defined during image creation", constants.FieldVolumeStorageClassName)
						}
					} else {
						if storageClassName == "" {
							storageClasses, err := c.Client.StorageClassClient.StorageClasses().List(c.Context, metav1.ListOptions{})
							if err != nil {
								return err
							}
							for _, storageClass := range storageClasses.Items {
								if storageClass.Annotations[harvesterutil.AnnotationIsDefaultStorageClassName] == "true" {
									storageClassName = storageClass.Name
									break
								}
							}
						}
					}
					pvcOption.StorageClassName = new(storageClassName)

					if volumeMode := r[constants.FieldVolumeMode].(string); volumeMode != "" {
						pvcOption.VolumeMode = corev1.PersistentVolumeMode(volumeMode)
					}
					if accessMode := r[constants.FieldVolumeAccessMode].(string); accessMode != "" {
						pvcOption.AccessMode = corev1.PersistentVolumeAccessMode(accessMode)
					}
					if autoDelete := r[constants.FieldDiskAutoDelete].(bool); autoDelete {
						pvcOption.Annotations = map[string]string{
							constants.AnnotationDiskAutoDelete: "true",
						}
					}

					_, err := resource.ParseQuantity(diskSize)
					if diskSize == "" {
						diskSize = builder.DefaultDiskSize
					} else if err != nil {
						return fmt.Errorf("\"%v\" is not a parsable quantity: %v", diskSize, err)
					}

					vmBuilder.PVCVolume(diskName, diskSize, volumeName, hotPlug, pvcOption)
				}
				return nil
			},
			Required: true,
		},
		{
			Field: constants.FieldVirtualMachineCloudInit,
			Parser: func(i interface{}) error {
				r := i.(map[string]interface{})
				cloudInitSource := builder.CloudInitSource{
					CloudInitType:         r[constants.FieldCloudInitType].(string),
					NetworkData:           r[constants.FieldCloudInitNetworkData].(string),
					NetworkDataBase64:     r[constants.FieldCloudInitNetworkDataBase64].(string),
					NetworkDataSecretName: r[constants.FieldCloudInitNetworkDataSecretName].(string),
					UserData:              r[constants.FieldCloudInitUserData].(string),
					UserDataBase64:        r[constants.FieldCloudInitUserDataBase64].(string),
					UserDataSecretName:    r[constants.FieldCloudInitUserDataSecretName].(string),
				}
				var diskBus string
				isCDRom := cloudInitSource.CloudInitType == builder.CloudInitTypeConfigDrive
				if isCDRom {
					diskBus = builder.DiskBusSata
				} else {
					diskBus = builder.DiskBusVirtio
				}
				// only apply ssh username and ssh keys to cloud-init if UserDataBase64 and UserDataSecretName are not set
				if cloudInitSource.UserDataBase64 == "" && cloudInitSource.UserDataSecretName == "" {
					publicKeys, err := keyPairPublicKeys(c.Context, c.Client, c.Builder.VirtualMachine.Namespace, vmBuilder.SSHNames)
					if err != nil {
						return err
					}
					sshUser := vmBuilder.VirtualMachine.Labels[builder.LabelPrefixHarvesterTag+constants.LabelSSHUsername]
					cloudInitSource.UserData = injectSSHUserAndKeys(cloudInitSource.UserData, sshUser, publicKeys)
				}
				diskName := builder.CloudInitDiskName
				vmBuilder.Disk(diskName, diskBus, isCDRom, 0)
				vmBuilder.CloudInit(diskName, cloudInitSource)
				return nil
			},
		},
		{
			Field: constants.FieldVirtualMachineInput,
			Parser: func(i interface{}) error {
				r := i.(map[string]interface{})
				inputName := r[constants.FieldInputName].(string)
				inputType := kubevirtv1.InputType(r[constants.FieldInputType].(string))
				inputBus := kubevirtv1.InputBus(r[constants.FieldInputBus].(string))
				vmBuilder.Input(inputName, inputType, inputBus)
				return nil
			},
		},
		{
			Field: constants.FieldVirtualMachineTPM,
			Parser: func(i interface{}) error {
				vmBuilder.TPM()
				return nil
			},
		},
		{
			Field: constants.FieldVirtualMachineCPUPinning,
			Parser: func(i interface{}) error {
				vmBuilder.VirtualMachine.Spec.Template.Spec.Domain.CPU.DedicatedCPUPlacement = i.(bool)
				return nil
			},
		},
		{
			Field: constants.FieldVirtualMachineIsolateEmulatorThread,
			Parser: func(i interface{}) error {
				vmBuilder.VirtualMachine.Spec.Template.Spec.Domain.CPU.IsolateEmulatorThread = i.(bool)
				return nil
			},
		},
		{
			Field: constants.FieldVirtualMachineNetworkInterfaceMultiqueue,
			Parser: func(i any) error {
				var multiqueue *bool
				if i.(bool) {
					multiqueue = new(true)
				}
				vmBuilder.VirtualMachine.Spec.Template.Spec.Domain.Devices.NetworkInterfaceMultiQueue = multiqueue
				return nil
			},
			Required: true,
		},
		{
			Field: constants.FieldVirtualMachineBlockMultiQueue,
			Parser: func(i any) error {
				var multiqueue *bool
				if i.(bool) {
					multiqueue = new(true)
				}
				vmBuilder.VirtualMachine.Spec.Template.Spec.Domain.Devices.BlockMultiQueue = multiqueue
				return nil
			},
			Required: true,
		},
		{
			Field: constants.FieldVirtualMachineIOThreadsPolicy,
			Parser: func(i any) error {
				var ioThreadsPolicy *kubevirtv1.IOThreadsPolicy
				if policy := i.(string); policy != "" {
					ioThreadsPolicy = new(kubevirtv1.IOThreadsPolicy(policy))
				}
				vmBuilder.VirtualMachine.Spec.Template.Spec.Domain.IOThreadsPolicy = ioThreadsPolicy
				return nil
			},
			Required: true,
		},
		{
			Field: constants.FieldVirtualMachineIOThreadsCount,
			Parser: func(i any) error {
				var ioThreads *kubevirtv1.DiskIOThreads
				if count := i.(int); count > 0 {
					threads, err := conversion.IntToUint32(count)
					if err != nil {
						return fmt.Errorf("error converting %s: %w", constants.FieldVirtualMachineIOThreadsCount, err)
					}
					ioThreads = &kubevirtv1.DiskIOThreads{
						SupplementalPoolThreadCount: new(uint32(threads)), // nolint: gosec
					}
				}
				vmBuilder.VirtualMachine.Spec.Template.Spec.Domain.IOThreads = ioThreads
				return nil
			},
			Required: true,
		},
		{
			Field: constants.FieldVirtualMachineNodeSelector,
			Parser: func(i interface{}) error {
				v := i.(map[string]interface{})
				vmBuilder.VirtualMachine.Spec.Template.Spec.NodeSelector = make(map[string]string)
				for k, val := range v {
					vmBuilder.VirtualMachine.Spec.Template.Spec.NodeSelector[k] = val.(string)
				}
				return nil
			},
		},
		{
			Field: constants.FieldVirtualMachineHostDevice,
			Parser: func(i interface{}) error {
				v := i.(map[string]interface{})
				name := v[constants.FieldHostDeviceName].(string)
				deviceName := v[constants.FieldHostDeviceDeviceName].(string)
				vmBuilder.AddHostDevice(name, deviceName, "")
				return nil
			},
		},
		{
			Field:  constants.FieldVirtualMachineFeatures,
			Parser: c.parseFeatures,
		},
	}
	return append(processors, customProcessors...)
}

func (c *Constructor) parseFeatures(f any) error {
	features := f.(map[string]any)

	c.Builder.FeatureACPI(features[constants.FieldFeatureACPI].(bool))

	APIC, ok := features[constants.FieldFeatureAPIC].([]any)
	if ok {
		for _, a := range APIC {
			err := c.parseFeatureAPIC(a)
			if err != nil {
				return err
			}
		}
	}

	hyperV, ok := features[constants.FieldFeatureHyperV].([]any)
	if ok {
		for _, h := range hyperV {
			err := c.parseFeatureHyperV(h)
			if err != nil {
				return err
			}
		}
	}

	c.Builder.FeatureHyperVPassthrough(features[constants.FieldFeatureHyperVPassthrough].(bool))

	kvm, ok := features[constants.FieldFeatureKVM].([]any)
	if ok {
		for _, k := range kvm {
			err := c.parseFeatureKVM(k)
			if err != nil {
				return err
			}
		}
	}

	c.Builder.FeaturePVSpinlock(features[constants.FieldFeaturePVSpinLock].(bool))
	c.Builder.FeatureSMM(features[constants.FieldFeatureSMM].(bool))

	return nil
}

func (c *Constructor) parseFeatureAPIC(f any) error {
	features := f.(map[string]any)

	enabled := features[constants.FieldFeatureAPICEnabled].(bool)
	endOfInterrupt := features[constants.FieldFeatureAPICEndOfInterrupt].(bool)
	c.Builder.FeatureAPIC(enabled, endOfInterrupt)
	return nil
}

func (c *Constructor) parseFeatureHyperV(f any) error {
	features := f.(map[string]any)

	c.Builder.FeatureHyperVEVMCS(features[constants.FieldFeatureHyperVEVMCS].(bool))
	c.Builder.FeatureHyperVFrequencies(features[constants.FieldFeatureHyperVFrequencies].(bool))
	c.Builder.FeatureHyperVIPI(features[constants.FieldFeatureHyperVIPI].(bool))
	c.Builder.FeatureHyperVReenlightenment(features[constants.FieldFeatureHyperVReenlightenment].(bool))
	c.Builder.FeatureHyperVRelaxed(features[constants.FieldFeatureHyperVRelaxed].(bool))
	c.Builder.FeatureHyperVReset(features[constants.FieldFeatureHyperVReset].(bool))
	c.Builder.FeatureHyperVRuntime(features[constants.FieldFeatureHyperVRuntime].(bool))

	spinlocks, ok := features[constants.FieldFeatureHyperVSpinlocks].([]any)
	if ok {
		for _, s := range spinlocks {
			err := c.parseFeatureHyperVSpinlocks(s)
			if err != nil {
				return err
			}
		}
	}

	c.Builder.FeatureHyperVSyNIC(features[constants.FieldFeatureHyperVSyNIC].(bool))

	synictimer, ok := features[constants.FieldFeatureHyperVSyNICTimer].([]any)
	if ok {
		for _, s := range synictimer {
			err := c.parseFeatureHyperVSyNICTimer(s)
			if err != nil {
				return err
			}
		}
	}

	tlbflush, ok := features[constants.FieldFeatureHyperVTLBFlush].([]any)
	if ok {
		for _, t := range tlbflush {
			err := c.parseFeatureHyperVTLBFlush(t)
			if err != nil {
				return err
			}
		}
	}

	c.Builder.FeatureHyperVVAPIC(features[constants.FieldFeatureHyperVVAPIC].(bool))
	vendorid, ok := features[constants.FieldFeatureHyperVVendorId]
	c.Builder.FeatureHyperVVendorID(ok, vendorid.(string))
	c.Builder.FeatureHyperVVPIndex(features[constants.FieldFeatureHyperVVPIndex].(bool))
	return nil
}

func (c *Constructor) parseFeatureHyperVSpinlocks(f any) error {
	features := f.(map[string]any)
	enabled := features[constants.FieldFeatureHyperVSpinlocksEnabled].(bool)
	retries := features[constants.FieldFeatureHyperVSpinlocksRetries].(int)
	r, err := conversion.IntToUint32(retries)
	if err != nil {
		return err
	}
	c.Builder.FeatureHyperVSpinlocks(enabled, r)
	return nil
}

func (c *Constructor) parseFeatureHyperVSyNICTimer(f any) error {
	features := f.(map[string]any)
	enabled := features[constants.FieldFeatureHyperVSyNICTimerEnabled].(bool)
	direct := features[constants.FieldFeatureHyperVSyNICTimerDirect].(bool)
	c.Builder.FeatureHyperVSyNICTimer(enabled, direct)
	return nil
}

func (c *Constructor) parseFeatureHyperVTLBFlush(f any) error {
	features := f.(map[string]any)
	c.Builder.FeatureHyperVTLBFlush(
		features[constants.FieldFeatureHyperVTLBFlushEnabled].(bool),
		features[constants.FieldFeatureHyperVTLBFlushDirect].(bool),
		features[constants.FieldFeatureHyperVTLBFlushExtended].(bool),
	)
	return nil
}

func (c *Constructor) parseFeatureKVM(f any) error {
	features := f.(map[string]any)

	hidden, ok := features[constants.FieldFeatureKVMHidden].(bool)
	if ok {
		c.Builder.FeatureKVM(hidden)
	}
	return nil
}

func (c *Constructor) Validate() error {
	err := c.checkIOThreadsPolicy()
	if err != nil {
		return err
	}

	// check SSh keys only if necessary
	if len(c.Builder.SSHNames) != 0 {
		keyPairs, err := c.getKeyPairs(c.Builder.SSHNames, c.Builder.VirtualMachine.Namespace)
		if err != nil {
			return err
		}

		err = c.checkKeyPairsInCloudInit(keyPairs)
		if err != nil {
			return err
		}
	}

	return nil
}

func (c *Constructor) Result() (interface{}, error) {
	return c.Builder.VM()
}

func newVMConstructor(c *client.Client, ctx context.Context, vmBuilder *builder.VMBuilder) util.Constructor {
	return &Constructor{
		Client:  c,
		Context: ctx,
		Builder: vmBuilder,
	}
}

func Creator(c *client.Client, ctx context.Context, namespace, name string) util.Constructor {
	vmBuilder := builder.NewVMBuilder(vmCreator).
		Namespace(namespace).Name(name).
		EvictionStrategy(true).
		DefaultPodAntiAffinity()
	return newVMConstructor(c, ctx, vmBuilder)
}

func Updater(c *client.Client, ctx context.Context, vm *kubevirtv1.VirtualMachine) util.Constructor {
	vm.Spec.Template.Spec.Networks = []kubevirtv1.Network{}
	vm.Spec.Template.Spec.Domain.Devices.TPM = nil
	vm.Spec.Template.Spec.Domain.Devices.Interfaces = []kubevirtv1.Interface{}
	vm.Spec.Template.Spec.Domain.Devices.Disks = []kubevirtv1.Disk{}
	vm.Spec.Template.Spec.Domain.Devices.Inputs = []kubevirtv1.Input{}
	vm.Spec.Template.Spec.Domain.Devices.HostDevices = []kubevirtv1.HostDevice{}
	vm.Spec.Template.Spec.Domain.Features = &kubevirtv1.Features{}
	vm.Spec.Template.Spec.Volumes = []kubevirtv1.Volume{}
	vm.Annotations[harvesterutil.AnnotationVolumeClaimTemplates] = "[]"
	return newVMConstructor(c, ctx, &builder.VMBuilder{
		VirtualMachine: vm,
	})
}
