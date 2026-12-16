/*
Copyright 2018 Scaleway

Licensed under the Apache License, Version 2.0 (the "License");
you may not use this file except in compliance with the License.
You may obtain a copy of the License at

    http://www.apache.org/licenses/LICENSE-2.0

Unless required by applicable law or agreed to in writing, software
distributed under the License is distributed on an "AS IS" BASIS,
WITHOUT WARRANTIES OR CONDITIONS OF ANY KIND, either express or implied.
See the License for the specific language governing permissions and
limitations under the License.
*/

package scaleway

import (
	"context"
	"errors"
	"testing"

	v1 "k8s.io/api/core/v1"
	metav1 "k8s.io/apimachinery/pkg/apis/meta/v1"
	cloudprovider "k8s.io/cloud-provider"
)

// erroringServers is a Servers implementation whose InstanceMetadata always fails
type erroringServers struct {
	Servers
	err error
}

func (e *erroringServers) InstanceMetadata(ctx context.Context, node *v1.Node) (*cloudprovider.InstanceMetadata, error) {
	return nil, e.err
}

func TestServers_InstanceMetadata(t *testing.T) {
	s := &servers{
		instances: newFakeInstances(),
		baremetal: newFakeBaremetal(),
	}

	providerID := "scaleway://instance/fr-par-1/232bf860-9ffe-4b08-97da-158c0316ed15"
	discoveredNode := func(labels map[string]string) *v1.Node {
		return &v1.Node{
			ObjectMeta: metav1.ObjectMeta{
				Name:   "scw-nervous-mccarthy",
				Labels: labels,
			},
			Spec: v1.NodeSpec{
				ProviderID: providerID,
			},
		}
	}

	t.Run("Public IP label overrides discovered addresses", func(t *testing.T) {
		metadata, err := s.InstanceMetadata(context.TODO(), discoveredNode(map[string]string{
			nodeLabelNodePublicIP: "51.15.0.1",
		}))

		AssertNoError(t, err)
		Equals(t, []v1.NodeAddress{
			{Type: v1.NodeExternalIP, Address: "51.15.0.1"},
			{Type: v1.NodeHostName, Address: "scw-nervous-mccarthy"},
			{Type: v1.NodeExternalDNS, Address: "232bf860-9ffe-4b08-97da-158c0316ed15.pub.instances.scw.cloud"},
			{Type: v1.NodeInternalIP, Address: "10.14.0.1"},
			{Type: v1.NodeInternalDNS, Address: "232bf860-9ffe-4b08-97da-158c0316ed15.priv.instances.scw.cloud"},
		}, metadata.NodeAddresses)
		Equals(t, "GP1-XS", metadata.InstanceType)
		Equals(t, providerID, metadata.ProviderID)
		Equals(t, "fr-par-1", metadata.Zone)
	})

	t.Run("Public and private IP labels override discovered addresses", func(t *testing.T) {
		metadata, err := s.InstanceMetadata(context.TODO(), discoveredNode(map[string]string{
			nodeLabelNodePublicIP:  "51.15.0.1",
			nodeLabelNodePrivateIP: "172.16.0.1",
		}))

		AssertNoError(t, err)
		Equals(t, []v1.NodeAddress{
			{Type: v1.NodeExternalIP, Address: "51.15.0.1"},
			{Type: v1.NodeInternalIP, Address: "172.16.0.1"},
			{Type: v1.NodeHostName, Address: "scw-nervous-mccarthy"},
			{Type: v1.NodeExternalDNS, Address: "232bf860-9ffe-4b08-97da-158c0316ed15.pub.instances.scw.cloud"},
			{Type: v1.NodeInternalDNS, Address: "232bf860-9ffe-4b08-97da-158c0316ed15.priv.instances.scw.cloud"},
		}, metadata.NodeAddresses)
		Equals(t, providerID, metadata.ProviderID)
	})

	t.Run("Invalid IP labels are ignored", func(t *testing.T) {
		metadata, err := s.InstanceMetadata(context.TODO(), discoveredNode(map[string]string{
			nodeLabelNodePublicIP:  "not-an-ip",
			nodeLabelNodePrivateIP: "172.16.0.1",
		}))

		AssertNoError(t, err)
		Equals(t, []v1.NodeAddress{
			{Type: v1.NodeInternalIP, Address: "172.16.0.1"},
			{Type: v1.NodeHostName, Address: "scw-nervous-mccarthy"},
			{Type: v1.NodeExternalIP, Address: "62.210.16.2"},
			{Type: v1.NodeExternalDNS, Address: "232bf860-9ffe-4b08-97da-158c0316ed15.pub.instances.scw.cloud"},
			{Type: v1.NodeInternalDNS, Address: "232bf860-9ffe-4b08-97da-158c0316ed15.priv.instances.scw.cloud"},
		}, metadata.NodeAddresses)
	})

	t.Run("Discovered addresses duplicating overrides are dropped", func(t *testing.T) {
		metadata, err := s.InstanceMetadata(context.TODO(), discoveredNode(map[string]string{
			nodeLabelNodePrivateIP: "62.210.16.2",
		}))

		AssertNoError(t, err)
		Equals(t, []v1.NodeAddress{
			{Type: v1.NodeInternalIP, Address: "62.210.16.2"},
			{Type: v1.NodeHostName, Address: "scw-nervous-mccarthy"},
			{Type: v1.NodeExternalDNS, Address: "232bf860-9ffe-4b08-97da-158c0316ed15.pub.instances.scw.cloud"},
			{Type: v1.NodeInternalDNS, Address: "232bf860-9ffe-4b08-97da-158c0316ed15.priv.instances.scw.cloud"},
		}, metadata.NodeAddresses)
	})

	t.Run("Public IP label overrides addresses of a node discovered by name", func(t *testing.T) {
		node := discoveredNode(map[string]string{
			nodeLabelNodePublicIP: "51.15.0.1",
		})
		node.Spec.ProviderID = ""
		metadata, err := s.InstanceMetadata(context.TODO(), node)

		AssertNoError(t, err)
		Equals(t, v1.NodeAddress{Type: v1.NodeExternalIP, Address: "51.15.0.1"}, metadata.NodeAddresses[0])
		Equals(t, providerID, metadata.ProviderID)
		Equals(t, "GP1-XS", metadata.InstanceType)
	})

	t.Run("Public IP label overrides baremetal discovered addresses", func(t *testing.T) {
		bmProviderID := "scaleway://baremetal/fr-par-2/53a6ca14-0d8d-4f2e-9887-2f1bcfba58ed"
		metadata, err := s.InstanceMetadata(context.TODO(), &v1.Node{
			ObjectMeta: metav1.ObjectMeta{
				Name: "bm-keen-feistel",
				Labels: map[string]string{
					nodeLabelNodePublicIP: "51.15.0.1",
				},
			},
			Spec: v1.NodeSpec{
				ProviderID: bmProviderID,
			},
		})

		AssertNoError(t, err)
		Equals(t, v1.NodeAddress{Type: v1.NodeExternalIP, Address: "51.15.0.1"}, metadata.NodeAddresses[0])
		for _, address := range metadata.NodeAddresses[1:] {
			if address.Type == v1.NodeExternalIP {
				t.Fatalf("unexpected discovered external ip %s", address.Address)
			}
		}
		Equals(t, bmProviderID, metadata.ProviderID)
		Equals(t, "TEST1-L", metadata.InstanceType)
		Equals(t, "fr-par-2", metadata.Zone)
	})

	t.Run("Overrides without discoverable server", func(t *testing.T) {
		metadata, err := s.InstanceMetadata(context.TODO(), &v1.Node{
			ObjectMeta: metav1.ObjectMeta{
				Name: "scw-kosmos-external",
				Labels: map[string]string{
					nodeLabelNodePublicIP:  "51.15.0.1",
					nodeLabelNodePrivateIP: "172.16.0.1",
				},
			},
			Spec: v1.NodeSpec{
				ProviderID: "scaleway://external/unknown/8eae5b91-aa9a-4d2a-9ee3-ffa3951fef67",
			},
			Status: v1.NodeStatus{
				Addresses: []v1.NodeAddress{
					{Type: v1.NodeInternalIP, Address: "192.168.1.10"},
					{Type: v1.NodeHostName, Address: "scw-kosmos-external"},
				},
			},
		})

		AssertNoError(t, err)
		Equals(t, []v1.NodeAddress{
			{Type: v1.NodeExternalIP, Address: "51.15.0.1"},
			{Type: v1.NodeInternalIP, Address: "172.16.0.1"},
			{Type: v1.NodeHostName, Address: "scw-kosmos-external"},
		}, metadata.NodeAddresses)
		Equals(t, "", metadata.ProviderID)
	})

	t.Run("No overrides without discoverable server", func(t *testing.T) {
		_, err := s.InstanceMetadata(context.TODO(), &v1.Node{
			ObjectMeta: metav1.ObjectMeta{
				Name: "scw-kosmos-external",
			},
			Spec: v1.NodeSpec{
				ProviderID: "scaleway://external/unknown/8eae5b91-aa9a-4d2a-9ee3-ffa3951fef67",
			},
		})

		if !errors.Is(err, cloudprovider.InstanceNotFound) {
			t.Fatalf("expected InstanceNotFound, got %v", err)
		}
	})

	t.Run("Discovery errors are returned despite overrides", func(t *testing.T) {
		apiErr := errors.New("internal server error")
		s := &servers{
			instances: &erroringServers{err: apiErr},
			baremetal: newFakeBaremetal(),
		}

		_, err := s.InstanceMetadata(context.TODO(), discoveredNode(map[string]string{
			nodeLabelNodePublicIP: "51.15.0.1",
		}))

		if !errors.Is(err, apiErr) {
			t.Fatalf("expected %v, got %v", apiErr, err)
		}
	})
}
