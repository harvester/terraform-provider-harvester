package util

import (
	"testing"

	kubeovnv1 "github.com/kubeovn/kube-ovn/pkg/apis/kubeovn/v1"
	metav1 "k8s.io/apimachinery/pkg/apis/meta/v1"
)

func TestMergePatch(t *testing.T) {
	const gateway = "10.0.0.1"

	original := &kubeovnv1.Subnet{
		ObjectMeta: metav1.ObjectMeta{Name: "subnet", ResourceVersion: "7", Labels: map[string]string{"a": "1"}},
		Spec: kubeovnv1.SubnetSpec{
			CIDRBlock:  "10.0.0.0/24",
			Gateway:    gateway,
			ExcludeIps: []string{gateway, "10.0.0.50"},
		},
	}

	testcases := []struct {
		name     string
		modify   func(*kubeovnv1.Subnet)
		expected string
	}{
		{
			name:     "no change",
			modify:   func(*kubeovnv1.Subnet) {},
			expected: `{}`,
		},
		{
			name:     "only the changed field is sent",
			modify:   func(s *kubeovnv1.Subnet) { s.Spec.Gateway = "10.0.0.254" },
			expected: `{"spec":{"gateway":"10.0.0.254"}}`,
		},
		{
			name:     "a changed list is sent whole",
			modify:   func(s *kubeovnv1.Subnet) { s.Spec.ExcludeIps = []string{gateway} },
			expected: `{"spec":{"excludeIps":["10.0.0.1"]}}`,
		},
		{
			name: "removed label and several fields",
			modify: func(s *kubeovnv1.Subnet) {
				s.Labels = nil
				s.Spec.NatOutgoing = true
				s.Spec.ExcludeIps = nil
			},
			expected: `{"metadata":{"labels":null},"spec":{"excludeIps":null,"natOutgoing":true}}`,
		},
	}

	for _, tc := range testcases {
		t.Run(tc.name, func(t *testing.T) {
			modified := original.DeepCopy()
			tc.modify(modified)
			patch, err := MergePatch(original, modified)
			if err != nil {
				t.Fatalf("unexpected error: %v", err)
			}
			if string(patch) != tc.expected {
				t.Errorf("expected patch %s, got %s", tc.expected, patch)
			}
		})
	}
}
