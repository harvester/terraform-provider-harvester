package importer

import (
	"fmt"
	"reflect"
	"slices"
	"testing"

	assert "github.com/stretchr/testify/assert"

	corev1 "k8s.io/api/core/v1"
	"k8s.io/apimachinery/pkg/api/resource"
	metav1 "k8s.io/apimachinery/pkg/apis/meta/v1"
	kubevirtv1 "kubevirt.io/api/core/v1"

	"github.com/harvester/harvester/pkg/builder"

	"github.com/harvester/terraform-provider-harvester/pkg/constants"
)

func TestNetworkInterface(t *testing.T) {
	type testcase struct {
		importer    *VMImporter
		expectation []map[string]interface{}
		expectError error
	}

	const (
		networkName0   = "net0"
		networkName1   = "net1"
		networkName2   = "net2"
		interfaceName0 = "eth0"
		linkLocalIPv60 = "fe80::21f:bcff:fe13:405/64"
		ipv4Address0   = "192.168.178.64/24"
		ipv4Address1   = "192.168.180.64/24"
	)

	properties := []string{
		constants.FieldNetworkInterfaceName,
		constants.FieldNetworkInterfaceType,
		constants.FieldNetworkInterfaceModel,
		constants.FieldNetworkInterfaceMACAddress,
		constants.FieldNetworkInterfaceNetworkName,
		constants.FieldNetworkInterfaceBootOrder,
		constants.FieldNetworkInterfaceIPAddress,
		constants.FieldNetworkInterfaceInterfaceName,
		constants.FieldNetworkInterfaceWaitForLease,
	}

	testcases := []testcase{
		{
			// a VM that doesn't have any network interface
			importer: &VMImporter{
				VirtualMachine: &kubevirtv1.VirtualMachine{
					Spec: kubevirtv1.VirtualMachineSpec{
						Template: &kubevirtv1.VirtualMachineInstanceTemplateSpec{
							ObjectMeta: metav1.ObjectMeta{
								Annotations: map[string]string{},
							},
							Spec: kubevirtv1.VirtualMachineInstanceSpec{
								Domain: kubevirtv1.DomainSpec{
									Devices: kubevirtv1.Devices{
										Interfaces: []kubevirtv1.Interface{},
									},
								},
							},
						},
					},
				},
				VirtualMachineInstance: &kubevirtv1.VirtualMachineInstance{},
			},
			expectation: []map[string]interface{}{},
			expectError: nil,
		},
		{
			// a VM that has a single minimal bridge network interface, but no IP
			// address
			importer: &VMImporter{
				VirtualMachine: &kubevirtv1.VirtualMachine{
					Spec: kubevirtv1.VirtualMachineSpec{
						Template: &kubevirtv1.VirtualMachineInstanceTemplateSpec{
							ObjectMeta: metav1.ObjectMeta{
								Annotations: map[string]string{},
							},
							Spec: kubevirtv1.VirtualMachineInstanceSpec{
								Domain: kubevirtv1.DomainSpec{
									Devices: kubevirtv1.Devices{
										Interfaces: []kubevirtv1.Interface{
											{
												InterfaceBindingMethod: kubevirtv1.InterfaceBindingMethod{
													Bridge: &kubevirtv1.InterfaceBridge{},
												},
												BootOrder: &[]uint{1}[0],
											},
										},
									},
								},
							},
						},
					},
				},
				VirtualMachineInstance: &kubevirtv1.VirtualMachineInstance{},
			},
			expectation: []map[string]interface{}{
				{
					constants.FieldNetworkInterfaceName:         "",
					constants.FieldNetworkInterfaceType:         builder.NetworkInterfaceTypeBridge,
					constants.FieldNetworkInterfaceModel:        "",
					constants.FieldNetworkInterfaceMACAddress:   "",
					constants.FieldNetworkInterfaceNetworkName:  "",
					constants.FieldNetworkInterfaceBootOrder:    &[]uint{1}[0],
					constants.FieldNetworkInterfaceWaitForLease: false,
				},
			},
			expectError: nil,
		},
		{
			// a VM that has a single minimal bridge network interface, and only
			// a link-local IP addresses
			importer: &VMImporter{
				VirtualMachine: &kubevirtv1.VirtualMachine{
					Spec: kubevirtv1.VirtualMachineSpec{
						Template: &kubevirtv1.VirtualMachineInstanceTemplateSpec{
							ObjectMeta: metav1.ObjectMeta{
								Annotations: map[string]string{},
							},
							Spec: kubevirtv1.VirtualMachineInstanceSpec{
								Domain: kubevirtv1.DomainSpec{
									Devices: kubevirtv1.Devices{
										Interfaces: []kubevirtv1.Interface{
											{
												Name: networkName0,
												InterfaceBindingMethod: kubevirtv1.InterfaceBindingMethod{
													Bridge: &kubevirtv1.InterfaceBridge{},
												},
												BootOrder: &[]uint{1}[0],
											},
										},
									},
								},
							},
						},
					},
				},
				VirtualMachineInstance: &kubevirtv1.VirtualMachineInstance{
					Status: kubevirtv1.VirtualMachineInstanceStatus{
						Interfaces: []kubevirtv1.VirtualMachineInstanceNetworkInterface{
							{
								Name:          networkName0,
								InterfaceName: interfaceName0,
								IPs:           []string{"169.254.10.140/24", linkLocalIPv60},
							},
						},
					},
				},
			},
			expectation: []map[string]interface{}{
				{
					constants.FieldNetworkInterfaceName:         networkName0,
					constants.FieldNetworkInterfaceType:         builder.NetworkInterfaceTypeBridge,
					constants.FieldNetworkInterfaceModel:        "",
					constants.FieldNetworkInterfaceMACAddress:   "",
					constants.FieldNetworkInterfaceNetworkName:  "",
					constants.FieldNetworkInterfaceBootOrder:    &[]uint{1}[0],
					constants.FieldNetworkInterfaceWaitForLease: false,
				},
			},
			expectError: nil,
		},
		{
			// a VM that has a single minimal bridge network interface with IP
			// addresses
			importer: &VMImporter{
				VirtualMachine: &kubevirtv1.VirtualMachine{
					Spec: kubevirtv1.VirtualMachineSpec{
						Template: &kubevirtv1.VirtualMachineInstanceTemplateSpec{
							ObjectMeta: metav1.ObjectMeta{
								Annotations: map[string]string{},
							},
							Spec: kubevirtv1.VirtualMachineInstanceSpec{
								Domain: kubevirtv1.DomainSpec{
									Devices: kubevirtv1.Devices{
										Interfaces: []kubevirtv1.Interface{
											{
												Name: networkName0,
												InterfaceBindingMethod: kubevirtv1.InterfaceBindingMethod{
													Bridge: &kubevirtv1.InterfaceBridge{},
												},
												BootOrder: &[]uint{1}[0],
											},
										},
									},
								},
							},
						},
					},
				},
				VirtualMachineInstance: &kubevirtv1.VirtualMachineInstance{
					Status: kubevirtv1.VirtualMachineInstanceStatus{
						Interfaces: []kubevirtv1.VirtualMachineInstanceNetworkInterface{
							{
								Name:          networkName0,
								InterfaceName: interfaceName0,
								IPs:           []string{ipv4Address0, linkLocalIPv60},
							},
						},
					},
				},
			},
			expectation: []map[string]interface{}{
				{
					constants.FieldNetworkInterfaceName:          networkName0,
					constants.FieldNetworkInterfaceType:          builder.NetworkInterfaceTypeBridge,
					constants.FieldNetworkInterfaceModel:         "",
					constants.FieldNetworkInterfaceMACAddress:    "",
					constants.FieldNetworkInterfaceNetworkName:   "",
					constants.FieldNetworkInterfaceBootOrder:     &[]uint{1}[0],
					constants.FieldNetworkInterfaceWaitForLease:  false,
					constants.FieldNetworkInterfaceIPAddress:     ipv4Address0,
					constants.FieldNetworkInterfaceInterfaceName: interfaceName0,
				},
			},
			expectError: nil,
		},
		{
			// a VM that has multiple minimal bridge network interfaces with several IP
			// addresses
			importer: &VMImporter{
				VirtualMachine: &kubevirtv1.VirtualMachine{
					Spec: kubevirtv1.VirtualMachineSpec{
						Template: &kubevirtv1.VirtualMachineInstanceTemplateSpec{
							ObjectMeta: metav1.ObjectMeta{
								Annotations: map[string]string{},
							},
							Spec: kubevirtv1.VirtualMachineInstanceSpec{
								Domain: kubevirtv1.DomainSpec{
									Devices: kubevirtv1.Devices{
										Interfaces: []kubevirtv1.Interface{
											{
												Name: networkName0,
												InterfaceBindingMethod: kubevirtv1.InterfaceBindingMethod{
													Bridge: &kubevirtv1.InterfaceBridge{},
												},
												BootOrder: &[]uint{1}[0],
											},
											{
												Name: networkName1,
												InterfaceBindingMethod: kubevirtv1.InterfaceBindingMethod{
													Bridge: &kubevirtv1.InterfaceBridge{},
												},
												BootOrder: &[]uint{2}[0],
											},
											{
												Name: networkName2,
												InterfaceBindingMethod: kubevirtv1.InterfaceBindingMethod{
													Bridge: &kubevirtv1.InterfaceBridge{},
												},
												BootOrder: &[]uint{3}[0],
											},
										},
									},
								},
							},
						},
					},
				},
				VirtualMachineInstance: &kubevirtv1.VirtualMachineInstance{
					Status: kubevirtv1.VirtualMachineInstanceStatus{
						Interfaces: []kubevirtv1.VirtualMachineInstanceNetworkInterface{
							{
								Name:          networkName0,
								InterfaceName: interfaceName0,
								IPs:           []string{ipv4Address0, linkLocalIPv60},
							},
							{
								Name:          networkName1,
								InterfaceName: "eth1",
								IPs:           []string{"fe80::21f:bcff:fe13:406/64"},
							},
							{
								Name:          networkName2,
								InterfaceName: "eth2",
								IPs:           []string{ipv4Address1, "169.254.180.64/24", "201.168.180.64/24"},
							},
						},
					},
				},
			},
			expectation: []map[string]interface{}{
				{
					constants.FieldNetworkInterfaceName:          networkName0,
					constants.FieldNetworkInterfaceType:          builder.NetworkInterfaceTypeBridge,
					constants.FieldNetworkInterfaceModel:         "",
					constants.FieldNetworkInterfaceMACAddress:    "",
					constants.FieldNetworkInterfaceNetworkName:   "",
					constants.FieldNetworkInterfaceBootOrder:     &[]uint{1}[0],
					constants.FieldNetworkInterfaceWaitForLease:  false,
					constants.FieldNetworkInterfaceIPAddress:     ipv4Address0,
					constants.FieldNetworkInterfaceInterfaceName: interfaceName0,
				},
				{
					constants.FieldNetworkInterfaceName:         networkName1,
					constants.FieldNetworkInterfaceType:         builder.NetworkInterfaceTypeBridge,
					constants.FieldNetworkInterfaceModel:        "",
					constants.FieldNetworkInterfaceMACAddress:   "",
					constants.FieldNetworkInterfaceNetworkName:  "",
					constants.FieldNetworkInterfaceBootOrder:    &[]uint{2}[0],
					constants.FieldNetworkInterfaceWaitForLease: false,
				},
				{
					constants.FieldNetworkInterfaceName:          networkName2,
					constants.FieldNetworkInterfaceType:          builder.NetworkInterfaceTypeBridge,
					constants.FieldNetworkInterfaceModel:         "",
					constants.FieldNetworkInterfaceMACAddress:    "",
					constants.FieldNetworkInterfaceNetworkName:   "",
					constants.FieldNetworkInterfaceBootOrder:     &[]uint{3}[0],
					constants.FieldNetworkInterfaceWaitForLease:  false,
					constants.FieldNetworkInterfaceIPAddress:     ipv4Address1,
					constants.FieldNetworkInterfaceInterfaceName: "eth2",
				},
			},
			expectError: nil,
		},
		{
			// a VM that has a minimal bridge network interface with multiple IP
			// addresses in different order
			importer: &VMImporter{
				VirtualMachine: &kubevirtv1.VirtualMachine{
					Spec: kubevirtv1.VirtualMachineSpec{
						Template: &kubevirtv1.VirtualMachineInstanceTemplateSpec{
							ObjectMeta: metav1.ObjectMeta{
								Annotations: map[string]string{},
							},
							Spec: kubevirtv1.VirtualMachineInstanceSpec{
								Domain: kubevirtv1.DomainSpec{
									Devices: kubevirtv1.Devices{
										Interfaces: []kubevirtv1.Interface{
											{
												Name: networkName0,
												InterfaceBindingMethod: kubevirtv1.InterfaceBindingMethod{
													Bridge: &kubevirtv1.InterfaceBridge{},
												},
												BootOrder: &[]uint{1}[0],
											},
										},
									},
								},
							},
						},
					},
				},
				VirtualMachineInstance: &kubevirtv1.VirtualMachineInstance{
					Status: kubevirtv1.VirtualMachineInstanceStatus{
						Interfaces: []kubevirtv1.VirtualMachineInstanceNetworkInterface{
							{
								Name:          networkName0,
								InterfaceName: interfaceName0,
								IPs:           []string{"201.168.180.64/24", "169.254.180.64/24", ipv4Address1},
							},
						},
					},
				},
			},
			expectation: []map[string]interface{}{
				{
					constants.FieldNetworkInterfaceName:          networkName0,
					constants.FieldNetworkInterfaceType:          builder.NetworkInterfaceTypeBridge,
					constants.FieldNetworkInterfaceModel:         "",
					constants.FieldNetworkInterfaceMACAddress:    "",
					constants.FieldNetworkInterfaceNetworkName:   "",
					constants.FieldNetworkInterfaceBootOrder:     &[]uint{1}[0],
					constants.FieldNetworkInterfaceWaitForLease:  false,
					constants.FieldNetworkInterfaceIPAddress:     ipv4Address1,
					constants.FieldNetworkInterfaceInterfaceName: interfaceName0,
				},
			},
			expectError: nil,
		},
	}

	for _, tc := range testcases {
		outcome, err := tc.importer.NetworkInterface()

		if err != nil && tc.expectError == nil {
			t.Errorf("Unexpected error: %v", err)
		}

		if err == nil && tc.expectError != nil {
			t.Errorf("Expected error %v, got nil", tc.expectError)
		}

		if len(outcome) != len(tc.expectation) {
			t.Errorf("Unexpected outcome length: %v, expected %v", len(outcome), len(tc.expectation))
		}

		for idx, out := range outcome {
			expect := tc.expectation[idx]

			for _, property := range properties {
				switch expect[property].(type) {
				case *uint:
					o := (out[property].(*uint))
					e := (expect[property].(*uint))
					if *o != *e {
						t.Errorf("Failed Importing NetworkInterface. Value for %v is %v, expeceted %v",
							property,
							*o,
							*e)
					}
				default:
					if out[property] != expect[property] {
						t.Errorf("Failed Importing NetworkInterface. Value for %v is %v, expeceted %v",
							property,
							out[property],
							expect[property])
					}
				}
			}
		}
	}
}

func TestCPU(t *testing.T) {
	type testcase struct {
		importer      *VMImporter
		expectedCores int
		expectedModel string
	}

	testcases := []testcase{
		{
			// VM with basic CPU configuration (no model specified)
			importer: &VMImporter{
				VirtualMachine: &kubevirtv1.VirtualMachine{
					Spec: kubevirtv1.VirtualMachineSpec{
						Template: &kubevirtv1.VirtualMachineInstanceTemplateSpec{
							Spec: kubevirtv1.VirtualMachineInstanceSpec{
								Domain: kubevirtv1.DomainSpec{
									CPU: &kubevirtv1.CPU{
										Cores: 2,
									},
								},
							},
						},
					},
				},
			},
			expectedCores: 2,
			expectedModel: "",
		},
		{
			// VM with CPU model set to specific Intel model
			importer: &VMImporter{
				VirtualMachine: &kubevirtv1.VirtualMachine{
					Spec: kubevirtv1.VirtualMachineSpec{
						Template: &kubevirtv1.VirtualMachineInstanceTemplateSpec{
							Spec: kubevirtv1.VirtualMachineInstanceSpec{
								Domain: kubevirtv1.DomainSpec{
									CPU: &kubevirtv1.CPU{
										Cores: 8,
										Model: "Skylake-Client-IBRS",
									},
								},
							},
						},
					},
				},
			},
			expectedCores: 8,
			expectedModel: "Skylake-Client-IBRS",
		},
	}

	for idx, tc := range testcases {
		cores := tc.importer.CPU()
		if cores != tc.expectedCores {
			t.Errorf("Test case %d: CPU() returned %d, expected %d", idx, cores, tc.expectedCores)
		}

		model := tc.importer.CPUModel()
		if model != tc.expectedModel {
			t.Errorf("Test case %d: CPUModel() returned %q, expected %q", idx, model, tc.expectedModel)
		}
	}
}

func TestResourceRequestsImport(t *testing.T) {
	// Test with explicit requests
	vm := &kubevirtv1.VirtualMachine{
		Spec: kubevirtv1.VirtualMachineSpec{
			Template: &kubevirtv1.VirtualMachineInstanceTemplateSpec{
				Spec: kubevirtv1.VirtualMachineInstanceSpec{
					Domain: kubevirtv1.DomainSpec{
						Resources: kubevirtv1.ResourceRequirements{
							Requests: corev1.ResourceList{
								corev1.ResourceCPU:    resource.MustParse("500m"),
								corev1.ResourceMemory: resource.MustParse("512Mi"),
							},
							Limits: corev1.ResourceList{
								corev1.ResourceCPU:    resource.MustParse("2"),
								corev1.ResourceMemory: resource.MustParse("4Gi"),
							},
						},
					},
				},
			},
		},
	}
	importer := &VMImporter{VirtualMachine: vm}

	reqs := importer.Requests()
	if len(reqs) != 1 {
		t.Fatalf("Requests() returned %d entries, want 1", len(reqs))
	}
	if got := reqs[0][constants.FieldRequestsCPU]; got != "500m" {
		t.Errorf("Requests() cpu = %q, want %q", got, "500m")
	}
	if got := reqs[0][constants.FieldRequestsMemory]; got != "512Mi" {
		t.Errorf("Requests() memory = %q, want %q", got, "512Mi")
	}

	// Test without requests (empty)
	vmNoReq := &kubevirtv1.VirtualMachine{
		Spec: kubevirtv1.VirtualMachineSpec{
			Template: &kubevirtv1.VirtualMachineInstanceTemplateSpec{
				Spec: kubevirtv1.VirtualMachineInstanceSpec{
					Domain: kubevirtv1.DomainSpec{
						Resources: kubevirtv1.ResourceRequirements{
							Limits: corev1.ResourceList{
								corev1.ResourceCPU:    resource.MustParse("2"),
								corev1.ResourceMemory: resource.MustParse("4Gi"),
							},
						},
					},
				},
			},
		},
	}
	importerNoReq := &VMImporter{VirtualMachine: vmNoReq}

	reqsNoReq := importerNoReq.Requests()
	if len(reqsNoReq) != 1 {
		t.Fatalf("Requests() no requests returned %d entries, want 1", len(reqsNoReq))
	}
	if got := reqsNoReq[0][constants.FieldRequestsCPU]; got != "" {
		t.Errorf("Requests() no requests cpu = %q, want empty", got)
	}
	if got := reqsNoReq[0][constants.FieldRequestsMemory]; got != "" {
		t.Errorf("Requests() no requests memory = %q, want empty", got)
	}

	// Test with nil Requests map
	vmNilReq := &kubevirtv1.VirtualMachine{
		Spec: kubevirtv1.VirtualMachineSpec{
			Template: &kubevirtv1.VirtualMachineInstanceTemplateSpec{
				Spec: kubevirtv1.VirtualMachineInstanceSpec{
					Domain: kubevirtv1.DomainSpec{
						Resources: kubevirtv1.ResourceRequirements{
							Requests: nil,
							Limits: corev1.ResourceList{
								corev1.ResourceCPU:    resource.MustParse("2"),
								corev1.ResourceMemory: resource.MustParse("4Gi"),
							},
						},
					},
				},
			},
		},
	}
	importerNilReq := &VMImporter{VirtualMachine: vmNilReq}

	reqsNil := importerNilReq.Requests()
	if len(reqsNil) != 1 {
		t.Fatalf("Requests() nil returned %d entries, want 1", len(reqsNil))
	}
	if got := reqsNil[0][constants.FieldRequestsCPU]; got != "" {
		t.Errorf("Requests() nil cpu = %q, want empty", got)
	}
	if got := reqsNil[0][constants.FieldRequestsMemory]; got != "" {
		t.Errorf("Requests() nil memory = %q, want empty", got)
	}
}

// TestVolume verifies that Volume() reports explicit disks (PVC, container,
// cd-rom) while representing the auto-created cloud-init disk via the cloudinit
// block only. Reporting the cloud-init disk as a disk block would otherwise
// cause a perpetual diff on every plan.
func TestVolume(t *testing.T) {
	const (
		diskname  = "rootdisk"
		virtio    = "virtio"
		scsi      = "scsi"
		writeback = "writeback"
	)

	bootOrder := func(n uint) *uint { return &n }
	disk := func(name, diskType string, bus kubevirtv1.DiskBus, order uint, cache string) kubevirtv1.Disk {
		d := kubevirtv1.Disk{Name: name, BootOrder: bootOrder(order), Cache: kubevirtv1.DriverCache(cache)}
		if diskType == builder.DiskTypeCDRom {
			d.DiskDevice = kubevirtv1.DiskDevice{CDRom: &kubevirtv1.CDRomTarget{Bus: bus}}
		} else {
			d.DiskDevice = kubevirtv1.DiskDevice{Disk: &kubevirtv1.DiskTarget{Bus: bus}}
		}
		return d
	}
	pvcVol := func(name string) kubevirtv1.Volume {
		return kubevirtv1.Volume{Name: name, VolumeSource: kubevirtv1.VolumeSource{PersistentVolumeClaim: &kubevirtv1.PersistentVolumeClaimVolumeSource{PersistentVolumeClaimVolumeSource: corev1.PersistentVolumeClaimVolumeSource{ClaimName: name}}}}
	}
	containerVol := func(name, image string) kubevirtv1.Volume {
		return kubevirtv1.Volume{Name: name, VolumeSource: kubevirtv1.VolumeSource{ContainerDisk: &kubevirtv1.ContainerDiskSource{Image: image}}}
	}
	noCloudVol := func(name string) kubevirtv1.Volume {
		return kubevirtv1.Volume{Name: name, VolumeSource: kubevirtv1.VolumeSource{CloudInitNoCloud: &kubevirtv1.CloudInitNoCloudSource{UserData: "#cloud-config\n"}}}
	}
	configDriveVol := func(name string) kubevirtv1.Volume {
		return kubevirtv1.Volume{Name: name, VolumeSource: kubevirtv1.VolumeSource{CloudInitConfigDrive: &kubevirtv1.CloudInitConfigDriveSource{UserData: "#cloud-config\n"}}}
	}
	build := func(disks []kubevirtv1.Disk, volumes []kubevirtv1.Volume) *VMImporter {
		return &VMImporter{VirtualMachine: &kubevirtv1.VirtualMachine{Spec: kubevirtv1.VirtualMachineSpec{Template: &kubevirtv1.VirtualMachineInstanceTemplateSpec{Spec: kubevirtv1.VirtualMachineInstanceSpec{Domain: kubevirtv1.DomainSpec{Devices: kubevirtv1.Devices{Disks: disks}}, Volumes: volumes}}}}}
	}
	// fields holds the per-disk values the importer derives directly (the surface
	// the refactor moves around); volume-specific fields like volume_name are set
	// by pvcVolume and asserted via extra.
	type wantDisk struct {
		name      string
		diskType  string
		bus       string
		bootOrder uint
		cache     string
		extra     map[string]any
	}

	testcases := []struct {
		name          string
		importer      *VMImporter
		wantDisks     []wantDisk
		wantCloudInit bool
		wantErr       bool
	}{
		{
			name: "pvc root disk + noCloud cloud-init is skipped",
			importer: build(
				[]kubevirtv1.Disk{
					disk(diskname, builder.DiskTypeDisk, kubevirtv1.DiskBusVirtio, 1, writeback),
					disk(builder.CloudInitDiskName, builder.DiskTypeDisk, kubevirtv1.DiskBusVirtio, 0, ""),
				},
				[]kubevirtv1.Volume{
					pvcVol(diskname), noCloudVol(builder.CloudInitDiskName),
				},
			),
			wantDisks: []wantDisk{
				{name: diskname, diskType: builder.DiskTypeDisk, bus: virtio, bootOrder: 1, cache: writeback, extra: map[string]any{constants.FieldDiskVolumeName: diskname}},
			},
			wantCloudInit: true,
		},
		{
			name: "configDrive cloud-init is also skipped",
			importer: build(
				[]kubevirtv1.Disk{
					disk(diskname, builder.DiskTypeDisk, kubevirtv1.DiskBusVirtio, 1, ""),
					disk(builder.CloudInitDiskName, builder.DiskTypeDisk, kubevirtv1.DiskBusSATA, 0, ""),
				},
				[]kubevirtv1.Volume{
					pvcVol(diskname), configDriveVol(builder.CloudInitDiskName),
				},
			),
			wantDisks: []wantDisk{
				{name: diskname, diskType: builder.DiskTypeDisk, bus: virtio, bootOrder: 1},
			},
			wantCloudInit: true,
		},
		{
			name: "container disk reported, no cloud-init",
			importer: build(
				[]kubevirtv1.Disk{
					disk(diskname, builder.DiskTypeDisk, kubevirtv1.DiskBusVirtio, 1, ""),
				},
				[]kubevirtv1.Volume{
					containerVol("rootdisk", "example/image:latest"),
				},
			),
			wantDisks: []wantDisk{
				{name: diskname, diskType: builder.DiskTypeDisk, bus: virtio, bootOrder: 1, extra: map[string]any{constants.FieldDiskContainerImageName: "example/image:latest"}},
			},
			wantCloudInit: false,
		},
		{
			// cloud-init in the middle of the disk list must still be skipped and
			// must not shift the surrounding disks.
			name: "cd-rom and a cloud-init disk in the middle",
			importer: build(
				[]kubevirtv1.Disk{
					disk(diskname, builder.DiskTypeDisk, kubevirtv1.DiskBusSCSI, 1, ""),
					disk(builder.CloudInitDiskName, builder.DiskTypeDisk, kubevirtv1.DiskBusVirtio, 0, ""),
					disk("iso", builder.DiskTypeCDRom, kubevirtv1.DiskBusSATA, 2, ""),
				},
				[]kubevirtv1.Volume{
					pvcVol(diskname), noCloudVol(builder.CloudInitDiskName),
				},
			),
			wantDisks: []wantDisk{
				{name: diskname, diskType: builder.DiskTypeDisk, bus: scsi, bootOrder: 1, extra: map[string]any{constants.FieldDiskVolumeName: diskname}},
				{name: "iso", diskType: builder.DiskTypeCDRom, bus: "sata", bootOrder: 2},
			},
			wantCloudInit: true,
		},
		{
			name: "no cloud-init at all",
			importer: build(
				[]kubevirtv1.Disk{
					disk(diskname, builder.DiskTypeDisk, kubevirtv1.DiskBusVirtio, 1, ""),
				},
				[]kubevirtv1.Volume{
					pvcVol(diskname),
				},
			),
			wantDisks: []wantDisk{
				{name: diskname, diskType: builder.DiskTypeDisk, bus: virtio, bootOrder: 1},
			},
			wantCloudInit: false,
		},
		{
			// not reachable via this provider (a VM always has a real disk), but the
			// importer must not panic and yields an empty disk list.
			name: "cloud-init only yields an empty disk list",
			importer: build(
				[]kubevirtv1.Disk{
					disk(builder.CloudInitDiskName, builder.DiskTypeDisk, kubevirtv1.DiskBusVirtio, 0, ""),
				},
				[]kubevirtv1.Volume{
					noCloudVol(builder.CloudInitDiskName),
				},
			),
			wantDisks:     []wantDisk{},
			wantCloudInit: true,
		},
		{
			name:     "disk with neither cdrom nor disk errors",
			importer: build([]kubevirtv1.Disk{{Name: "broken"}}, nil),
			wantErr:  true,
		},
	}

	for _, tc := range testcases {
		t.Run(tc.name, func(t *testing.T) {
			diskStates, cloudInitState, err := tc.importer.Volume()
			if tc.wantErr {
				if err == nil {
					t.Fatal("expected an error, got nil")
				}
				return
			}
			if err != nil {
				t.Fatalf("Volume() error: %v", err)
			}
			if len(diskStates) != len(tc.wantDisks) {
				t.Fatalf("got %d disks, want %d: %v", len(diskStates), len(tc.wantDisks), diskStates)
			}
			for i, want := range tc.wantDisks {
				got := diskStates[i]
				if got[constants.FieldDiskName] != want.name {
					t.Errorf("disk[%d] name = %v, want %v", i, got[constants.FieldDiskName], want.name)
				}
				if got[constants.FieldDiskType] != want.diskType {
					t.Errorf("disk[%d] type = %v, want %v", i, got[constants.FieldDiskType], want.diskType)
				}
				if got[constants.FieldDiskBus] != want.bus {
					t.Errorf("disk[%d] bus = %v, want %v", i, got[constants.FieldDiskBus], want.bus)
				}
				if bo, ok := got[constants.FieldDiskBootOrder].(*uint); !ok || bo == nil || *bo != want.bootOrder {
					t.Errorf("disk[%d] boot_order = %v, want %v", i, got[constants.FieldDiskBootOrder], want.bootOrder)
				}
				if string(got[constants.FieldDiskCacheMode].(kubevirtv1.DriverCache)) != want.cache {
					t.Errorf("disk[%d] cache_mode = %v, want %q", i, got[constants.FieldDiskCacheMode], want.cache)
				}
				for k, v := range want.extra {
					if got[k] != v {
						t.Errorf("disk[%d] %s = %v, want %v", i, k, got[k], v)
					}
				}
			}
			if hasCloudInit := len(cloudInitState) > 0; hasCloudInit != tc.wantCloudInit {
				t.Errorf("cloud-init present = %v, want %v", hasCloudInit, tc.wantCloudInit)
			}
		})
	}
}

func TestStateRunningNetworkInterfaceNoIP(t *testing.T) {
	// Ensure that of `wait_for_lease` is set on a network interface, the state isn't reported as
	// `ready` as long as there is no IP address
	oldInstanceUID := "oldUid"
	networkInterfaces := []map[string]any{
		{
			constants.FieldNetworkInterfaceWaitForLease: true,
		},
	}
	vmi := kubevirtv1.VirtualMachineInstance{
		ObjectMeta: metav1.ObjectMeta{
			UID: "newUid",
		},
		Status: kubevirtv1.VirtualMachineInstanceStatus{
			Phase: "Running",
		},
	}

	vmImporter := NewVMImporter(nil, &vmi)
	state := vmImporter.State(networkInterfaces, oldInstanceUID)
	assert.Equal(t, state, constants.StateVirtualMachineRunning, "IP address not set results in state running")

	networkInterfaces[0][constants.FieldNetworkInterfaceIPAddress] = ""
	state = vmImporter.State(networkInterfaces, oldInstanceUID)
	assert.Equal(t, state, constants.StateVirtualMachineRunning, "IP address set to empty string results in state running")

	networkInterfaces[0][constants.FieldNetworkInterfaceIPAddress] = "123.123.123.123"
	state = vmImporter.State(networkInterfaces, oldInstanceUID)
	assert.Equal(t, state, constants.StateCommonReady, "IP address set to non-empty string results in state ready")
}

func TestVirtualMachineFeatures(t *testing.T) {
	make_importer := func(features *kubevirtv1.Features) *VMImporter {
		importer := VMImporter{
			VirtualMachine: &kubevirtv1.VirtualMachine{
				Spec: kubevirtv1.VirtualMachineSpec{
					Template: &kubevirtv1.VirtualMachineInstanceTemplateSpec{
						Spec: kubevirtv1.VirtualMachineInstanceSpec{
							Domain: kubevirtv1.DomainSpec{
								Features: features,
							},
						},
					},
				},
			},
		}
		return &importer
	}

	type testcase struct {
		name     string
		importer *VMImporter
		expected map[string]any
	}

	testcases := []testcase{
		{
			name:     "no features",
			importer: make_importer(&kubevirtv1.Features{}),
			expected: map[string]any{},
		},
		{
			name: "ACPI enabled",
			importer: make_importer(
				&kubevirtv1.Features{
					ACPI: kubevirtv1.FeatureState{
						Enabled: new(true),
					}}),
			expected: map[string]any{
				constants.FieldFeatureACPI: true,
			},
		},
		{
			name: "APIC enabled",
			importer: make_importer(
				&kubevirtv1.Features{
					APIC: &kubevirtv1.FeatureAPIC{
						FeatureState: kubevirtv1.FeatureState{
							Enabled: new(true),
						},
						EndOfInterrupt: true,
					}}),
			expected: map[string]any{
				constants.FieldFeatureAPIC: map[string]any{
					constants.FieldFeatureAPICEnabled:        true,
					constants.FieldFeatureAPICEndOfInterrupt: true,
				}},
		},
		{
			name: "HyperV - EVMCS",
			importer: make_importer(
				&kubevirtv1.Features{
					Hyperv: &kubevirtv1.FeatureHyperv{
						EVMCS: &kubevirtv1.FeatureState{
							Enabled: new(true),
						}}}),
			expected: map[string]any{
				constants.FieldFeatureHyperV: map[string]any{
					constants.FieldFeatureHyperVEVMCS: true,
				}},
		},
		{
			name: "HyperV - Frequencies",
			importer: make_importer(
				&kubevirtv1.Features{
					Hyperv: &kubevirtv1.FeatureHyperv{
						Frequencies: &kubevirtv1.FeatureState{
							Enabled: new(true),
						}}}),
			expected: map[string]any{
				constants.FieldFeatureHyperV: map[string]any{
					constants.FieldFeatureHyperVFrequencies: true,
				}},
		},
		{
			name: "HyperV - IPI",
			importer: make_importer(
				&kubevirtv1.Features{
					Hyperv: &kubevirtv1.FeatureHyperv{
						IPI: &kubevirtv1.FeatureState{
							Enabled: new(true),
						}}}),
			expected: map[string]any{
				constants.FieldFeatureHyperV: map[string]any{
					constants.FieldFeatureHyperVIPI: true,
				}},
		},
		{
			name: "HyperV - Reenlightenment",
			importer: make_importer(
				&kubevirtv1.Features{
					Hyperv: &kubevirtv1.FeatureHyperv{
						Reenlightenment: &kubevirtv1.FeatureState{
							Enabled: new(true),
						}}}),
			expected: map[string]any{
				constants.FieldFeatureHyperV: map[string]any{
					constants.FieldFeatureHyperVReenlightenment: true,
				}},
		},
		{
			name: "HyperV - Relaxed",
			importer: make_importer(
				&kubevirtv1.Features{
					Hyperv: &kubevirtv1.FeatureHyperv{
						Relaxed: &kubevirtv1.FeatureState{
							Enabled: new(true),
						}}}),
			expected: map[string]any{
				constants.FieldFeatureHyperV: map[string]any{
					constants.FieldFeatureHyperVRelaxed: true,
				}},
		},
		{
			name: "HyperV - Runtime",
			importer: make_importer(
				&kubevirtv1.Features{
					Hyperv: &kubevirtv1.FeatureHyperv{
						Runtime: &kubevirtv1.FeatureState{
							Enabled: new(true),
						}}}),
			expected: map[string]any{
				constants.FieldFeatureHyperV: map[string]any{
					constants.FieldFeatureHyperVRuntime: true,
				}},
		},
		{
			name: "HyperV - Spinlocks",
			importer: make_importer(
				&kubevirtv1.Features{
					Hyperv: &kubevirtv1.FeatureHyperv{
						Spinlocks: &kubevirtv1.FeatureSpinlocks{
							FeatureState: kubevirtv1.FeatureState{
								Enabled: new(true),
							},
							Retries: func() *uint32 { v := uint32(8192); return &v }(),
						}}}),
			expected: map[string]any{
				constants.FieldFeatureHyperV: map[string]any{
					constants.FieldFeatureHyperVSpinlocks: map[string]any{
						constants.FieldFeatureHyperVSpinlocksEnabled: true,
						constants.FieldFeatureHyperVSpinlocksRetries: uint32(8192),
					}}},
		},
		{
			name: "HyperV - SyNIC",
			importer: make_importer(
				&kubevirtv1.Features{
					Hyperv: &kubevirtv1.FeatureHyperv{
						SyNIC: &kubevirtv1.FeatureState{
							Enabled: new(true),
						}}}),
			expected: map[string]any{
				constants.FieldFeatureHyperV: map[string]any{
					constants.FieldFeatureHyperVSyNIC: true,
				}},
		},
		{
			name: "HyperV - SyNIC Timer",
			importer: make_importer(
				&kubevirtv1.Features{
					Hyperv: &kubevirtv1.FeatureHyperv{
						SyNICTimer: &kubevirtv1.SyNICTimer{
							FeatureState: kubevirtv1.FeatureState{
								Enabled: new(true),
							},
							Direct: &kubevirtv1.FeatureState{
								Enabled: new(true),
							}}}}),
			expected: map[string]any{
				constants.FieldFeatureHyperV: map[string]any{
					constants.FieldFeatureHyperVSyNICTimer: map[string]any{
						constants.FieldFeatureHyperVSyNICTimerEnabled: true,
						constants.FieldFeatureHyperVSyNICTimerDirect:  true,
					}}},
		},
		{
			name: "HyperV - TLB Flush",
			importer: make_importer(
				&kubevirtv1.Features{
					Hyperv: &kubevirtv1.FeatureHyperv{
						TLBFlush: &kubevirtv1.TLBFlush{
							FeatureState: kubevirtv1.FeatureState{
								Enabled: new(true),
							},
							Direct: &kubevirtv1.FeatureState{
								Enabled: new(true),
							},
							Extended: &kubevirtv1.FeatureState{
								Enabled: new(true),
							},
						}}}),
			expected: map[string]any{
				constants.FieldFeatureHyperV: map[string]any{
					constants.FieldFeatureHyperVTLBFlush: map[string]any{
						constants.FieldFeatureHyperVTLBFlushEnabled:  true,
						constants.FieldFeatureHyperVTLBFlushDirect:   true,
						constants.FieldFeatureHyperVTLBFlushExtended: true,
					}}},
		},
		{
			name: "HyperV - VAPIC",
			importer: make_importer(
				&kubevirtv1.Features{
					Hyperv: &kubevirtv1.FeatureHyperv{
						VAPIC: &kubevirtv1.FeatureState{
							Enabled: new(true),
						}}}),
			expected: map[string]any{
				constants.FieldFeatureHyperV: map[string]any{
					constants.FieldFeatureHyperVVAPIC: true,
				}},
		},
		{
			name: "HyperV - VP Index",
			importer: make_importer(
				&kubevirtv1.Features{
					Hyperv: &kubevirtv1.FeatureHyperv{
						VPIndex: &kubevirtv1.FeatureState{
							Enabled: new(true),
						}}}),
			expected: map[string]any{
				constants.FieldFeatureHyperV: map[string]any{
					constants.FieldFeatureHyperVVPIndex: true,
				}},
		},
		{
			name: "HyperV Passthrough",
			importer: make_importer(
				&kubevirtv1.Features{
					HypervPassthrough: &kubevirtv1.HyperVPassthrough{
						Enabled: new(true),
					}}),
			expected: map[string]any{
				constants.FieldFeatureHyperVPassthrough: true,
			},
		},
		{
			name: "KVM hidden",
			importer: make_importer(
				&kubevirtv1.Features{
					KVM: &kubevirtv1.FeatureKVM{
						Hidden: true,
					}}),
			expected: map[string]any{
				constants.FieldFeatureKVM: map[string]any{
					constants.FieldFeatureKVMHidden: true,
				}},
		},
		{
			name: "PV Spinlock",
			importer: make_importer(
				&kubevirtv1.Features{
					Pvspinlock: &kubevirtv1.FeatureState{
						Enabled: new(true),
					}}),
			expected: map[string]any{
				constants.FieldFeaturePVSpinLock: true,
			},
		},
		{
			name: "SMM",
			importer: make_importer(
				&kubevirtv1.Features{
					SMM: &kubevirtv1.FeatureState{
						Enabled: new(true),
					}}),
			expected: map[string]any{
				constants.FieldFeatureSMM: true,
			},
		},
	}

	for _, tc := range testcases {
		t.Run(tc.name, func(t *testing.T) {
			features, err := tc.importer.Features()
			if err != nil {
				t.Errorf("Error while importing VM features")
			}
			if !reflect.DeepEqual(features, tc.expected) {
				t.Errorf("Unexpected features returned: %v, expected: %v", features, tc.expected)
			}
		})
	}
}

func TestHostDevice(t *testing.T) {
	gpu := kubevirtv1.HostDevice{Name: "gpu", DeviceName: "nvidia.com/GA100_A30"}
	gmm := kubevirtv1.HostDevice{Name: "gmm", DeviceName: "intel.com/1911"}
	runStrategy := kubevirtv1.RunStrategyHalted
	build := func(hostDevices ...kubevirtv1.HostDevice) *kubevirtv1.VirtualMachine {
		return &kubevirtv1.VirtualMachine{Spec: kubevirtv1.VirtualMachineSpec{RunStrategy: &runStrategy, Template: &kubevirtv1.VirtualMachineInstanceTemplateSpec{ObjectMeta: metav1.ObjectMeta{Annotations: map[string]string{builder.AnnotationKeyVirtualMachineSSHNames: "[]"}}, Spec: kubevirtv1.VirtualMachineInstanceSpec{Domain: kubevirtv1.DomainSpec{CPU: &kubevirtv1.CPU{}, Machine: &kubevirtv1.Machine{Type: "q35"}, Devices: kubevirtv1.Devices{HostDevices: hostDevices}}}}}}
	}
	state := func(hostDevice kubevirtv1.HostDevice) map[string]interface{} {
		return map[string]interface{}{constants.FieldHostDeviceName: hostDevice.Name, constants.FieldHostDeviceDeviceName: hostDevice.DeviceName}
	}

	testcases := []struct {
		name     string
		vm       *kubevirtv1.VirtualMachine
		expected []map[string]interface{}
	}{
		{
			name:     "no host device",
			vm:       build(),
			expected: []map[string]interface{}{},
		},
		{
			name:     "one host device",
			vm:       build(gmm),
			expected: []map[string]interface{}{state(gmm)},
		},
		{
			name:     "several host devices keep their order",
			vm:       build(gpu, gmm),
			expected: []map[string]interface{}{state(gpu), state(gmm)},
		},
	}
	for _, tc := range testcases {
		t.Run(tc.name, func(t *testing.T) {
			stateGetter, err := ResourceVirtualMachineStateGetter(tc.vm, nil, "")
			if err != nil {
				t.Fatalf("ResourceVirtualMachineStateGetter() error: %v", err)
			}
			got, ok := stateGetter.States[constants.FieldVirtualMachineHostDevice]
			if !ok {
				t.Fatalf("%s is not read back", constants.FieldVirtualMachineHostDevice)
			}
			if !reflect.DeepEqual(got, tc.expected) {
				t.Errorf("%s = %v, want %v", constants.FieldVirtualMachineHostDevice, got, tc.expected)
			}
		})
	}
}

// TestNetworkInterfaceBinding checks the interface type read back for each
// binding: managedtap, set by the Harvester webhook on KubeOVN subnets with
// DHCP, is reported as the bridge type the provider wrote.
func TestNetworkInterfaceBinding(t *testing.T) {
	bridge := kubevirtv1.InterfaceBindingMethod{Bridge: &kubevirtv1.InterfaceBridge{}}
	masquerade := kubevirtv1.InterfaceBindingMethod{Masquerade: &kubevirtv1.InterfaceMasquerade{}}
	managedTap := &kubevirtv1.PluginBinding{Name: constants.NetworkInterfaceBindingManagedTap}
	testcases := []struct {
		name       string
		interfaces []kubevirtv1.Interface
		expected   []string
		wantErr    bool
	}{
		{name: "bridge", interfaces: []kubevirtv1.Interface{{InterfaceBindingMethod: bridge}}, expected: []string{builder.NetworkInterfaceTypeBridge}},
		{name: "masquerade", interfaces: []kubevirtv1.Interface{{InterfaceBindingMethod: masquerade}}, expected: []string{builder.NetworkInterfaceTypeMasquerade}},
		{name: "managedtap set by the Harvester webhook", interfaces: []kubevirtv1.Interface{{Binding: managedTap}}, expected: []string{builder.NetworkInterfaceTypeBridge}},
		{
			name:       "several interfaces keep their order",
			interfaces: []kubevirtv1.Interface{{InterfaceBindingMethod: masquerade}, {Binding: managedTap}, {InterfaceBindingMethod: bridge}},
			expected:   []string{builder.NetworkInterfaceTypeMasquerade, builder.NetworkInterfaceTypeBridge, builder.NetworkInterfaceTypeBridge},
		},
		{name: "other binding plugin", interfaces: []kubevirtv1.Interface{{Binding: &kubevirtv1.PluginBinding{Name: "passt"}}}, wantErr: true},
		{name: "no binding", interfaces: []kubevirtv1.Interface{{}}, wantErr: true},
		{name: "unsupported binding after a valid one", interfaces: []kubevirtv1.Interface{{InterfaceBindingMethod: bridge}, {Binding: &kubevirtv1.PluginBinding{Name: "passt"}}}, wantErr: true},
	}
	for _, tc := range testcases {
		t.Run(tc.name, func(t *testing.T) {
			networks := make([]kubevirtv1.Network, 0, len(tc.interfaces))
			for i := range tc.interfaces {
				tc.interfaces[i].Name = fmt.Sprintf("nic-%d", i)
				networks = append(networks, kubevirtv1.Network{Name: tc.interfaces[i].Name, NetworkSource: kubevirtv1.NetworkSource{Multus: &kubevirtv1.MultusNetwork{NetworkName: "default/ovn-overlay"}}})
			}
			importer := &VMImporter{VirtualMachine: &kubevirtv1.VirtualMachine{Spec: kubevirtv1.VirtualMachineSpec{Template: &kubevirtv1.VirtualMachineInstanceTemplateSpec{
				Spec: kubevirtv1.VirtualMachineInstanceSpec{
					Domain:   kubevirtv1.DomainSpec{Devices: kubevirtv1.Devices{Interfaces: tc.interfaces}},
					Networks: networks,
				},
			}}}}
			states, err := importer.NetworkInterface()
			if tc.wantErr {
				if err == nil {
					t.Fatal("NetworkInterface() error = nil, want an error")
				}
				return
			}
			if err != nil {
				t.Fatalf("NetworkInterface() error = %v", err)
			}
			got := make([]string, 0, len(states))
			for _, state := range states {
				got = append(got, state[constants.FieldNetworkInterfaceType].(string))
			}
			if !slices.Equal(got, tc.expected) {
				t.Errorf("types = %v, want %v", got, tc.expected)
			}
		})
	}
}
