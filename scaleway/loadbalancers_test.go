/*
Copyright 2021 Scaleway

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
	"encoding/json"
	"errors"
	"fmt"
	"reflect"
	"strings"
	"testing"
	"time"

	scwlb "github.com/scaleway/scaleway-sdk-go/api/lb/v1"
	"github.com/scaleway/scaleway-sdk-go/scw"
	v1 "k8s.io/api/core/v1"
	metav1 "k8s.io/apimachinery/pkg/apis/meta/v1"
	"k8s.io/apimachinery/pkg/util/intstr"
	"k8s.io/cloud-provider/api"
	"k8s.io/utils/ptr"
)

func TestGetValueForPort(t *testing.T) {
	testCase := []struct {
		name       string
		svc        *v1.Service
		nodePort   int32
		fullValue  string
		result     string
		errMessage string
	}{
		{
			name: "simple",
			svc: &v1.Service{
				Spec: v1.ServiceSpec{
					Ports: []v1.ServicePort{
						{
							NodePort: 33333,
							Port:     33,
						},
					},
				},
			},
			nodePort:   33333,
			fullValue:  "foo",
			errMessage: "",
			result:     "foo",
		},
		{
			name: "split-1",
			svc: &v1.Service{
				Spec: v1.ServiceSpec{
					Ports: []v1.ServicePort{
						{
							NodePort: 33333,
							Port:     33,
						},
						{
							NodePort: 33334,
							Port:     34,
						},
					},
				},
			},
			nodePort:   33333,
			fullValue:  "33:foo;34:bar",
			errMessage: "",
			result:     "foo",
		},
		{
			name: "split-2",
			svc: &v1.Service{
				Spec: v1.ServiceSpec{
					Ports: []v1.ServicePort{
						{
							NodePort: 33333,
							Port:     33,
						},
						{
							NodePort: 33334,
							Port:     34,
						},
					},
				},
			},
			nodePort:   33334,
			fullValue:  "33:foo;34:bar",
			errMessage: "",
			result:     "bar",
		},
		{
			name: "default-1",
			svc: &v1.Service{
				Spec: v1.ServiceSpec{
					Ports: []v1.ServicePort{
						{
							NodePort: 33333,
							Port:     33,
						},
						{
							NodePort: 33334,
							Port:     34,
						},
					},
				},
			},
			nodePort:   33333,
			fullValue:  "foo;34:bar",
			errMessage: "",
			result:     "foo",
		},
		{
			name: "default-2",
			svc: &v1.Service{
				Spec: v1.ServiceSpec{
					Ports: []v1.ServicePort{
						{
							NodePort: 33333,
							Port:     33,
						},
						{
							NodePort: 33334,
							Port:     34,
						},
					},
				},
			},
			nodePort:   33333,
			fullValue:  "34:bar;foo",
			errMessage: "",
			result:     "foo",
		},
		{
			name: "default-3",
			svc: &v1.Service{
				Spec: v1.ServiceSpec{
					Ports: []v1.ServicePort{
						{
							NodePort: 33333,
							Port:     33,
						},
						{
							NodePort: 33334,
							Port:     34,
						},
					},
				},
			},
			nodePort:   33334,
			fullValue:  "34:bar;foo",
			errMessage: "",
			result:     "bar",
		},
		{
			name: "default-3",
			svc: &v1.Service{
				Spec: v1.ServiceSpec{
					Ports: []v1.ServicePort{
						{
							NodePort: 33333,
							Port:     33,
						},
						{
							NodePort: 33334,
							Port:     34,
						},
					},
				},
			},
			nodePort:   33334,
			fullValue:  "foo;34:bar",
			errMessage: "",
			result:     "bar",
		},
		{
			name: "complex-1",
			svc: &v1.Service{
				Spec: v1.ServiceSpec{
					Ports: []v1.ServicePort{
						{
							NodePort: 33333,
							Port:     33,
						},
						{
							NodePort: 33334,
							Port:     34,
						},
					},
				},
			},
			nodePort:   33334,
			fullValue:  "22:ssh;foo;34:bar;test",
			errMessage: "",
			result:     "bar",
		},
		{
			name: "multiple-1",
			svc: &v1.Service{
				Spec: v1.ServiceSpec{
					Ports: []v1.ServicePort{
						{
							NodePort: 33333,
							Port:     33,
						},
						{
							NodePort: 33334,
							Port:     34,
						},
					},
				},
			},
			nodePort:   33333,
			fullValue:  "34,35,35,33:bar;test",
			errMessage: "",
			result:     "bar",
		},

		// errors
		{
			name: "error-1",
			svc: &v1.Service{
				Spec: v1.ServiceSpec{
					Ports: []v1.ServicePort{
						{
							NodePort: 33333,
							Port:     33,
						},
						{
							NodePort: 33334,
							Port:     34,
						},
					},
				},
			},
			nodePort:   33333,
			fullValue:  ":;34:::4;;:::44::",
			errMessage: "annotation with value :;34:::4;;:::44:: is wrongly formatted, should be `port1:value1;port2,port3:value2`",
			result:     "",
		},
		{
			name: "error-2",
			svc: &v1.Service{
				Spec: v1.ServiceSpec{
					Ports: []v1.ServicePort{
						{
							NodePort: 33333,
							Port:     33,
						},
						{
							NodePort: 33334,
							Port:     34,
						},
					},
				},
			},
			nodePort:   33333,
			fullValue:  "foo:bar",
			errMessage: `strconv.ParseInt: parsing "foo": invalid syntax`,
			result:     "",
		},
	}

	for i := range testCase {
		t.Run(testCase[i].name, func(t *testing.T) {
			result, err := getValueForPort(testCase[i].svc, testCase[i].nodePort, testCase[i].fullValue)
			if result != testCase[i].result || err == nil && testCase[i].errMessage != "" || err != nil && testCase[i].errMessage == "" || err != nil && testCase[i].errMessage != err.Error() {
				t.Errorf("%s", err.Error())
				t.Errorf("getValueForPort: got %s, %v expected %s, %s", result, err, testCase[i].result, testCase[i].errMessage)
			}
		})
	}
}

func TestFilterNodes(t *testing.T) {
	service := &v1.Service{
		ObjectMeta: metav1.ObjectMeta{
			Annotations: map[string]string{
				"service.beta.kubernetes.io/scw-loadbalancer-target-node-labels": "key1=value1,key2=,key3,k8s.scaleway.com/pool-name=default",
			},
		},
	}
	nodes := []*v1.Node{
		{
			ObjectMeta: metav1.ObjectMeta{
				Name: "node-ok-exact-match",
				Labels: map[string]string{
					"key1":                       "value1",
					"key2":                       "",
					"key3":                       "",
					"k8s.scaleway.com/pool-name": "default",
				},
			},
		},
		{
			ObjectMeta: metav1.ObjectMeta{
				Name: "node-ok-with-value-in-empty-keys",
				Labels: map[string]string{
					"key1":                       "value1",
					"key2":                       "value2",
					"key3":                       "value3",
					"k8s.scaleway.com/pool-name": "default",
				},
			},
		},
		{
			ObjectMeta: metav1.ObjectMeta{
				Name: "node-ok-with-extra-keys",
				Labels: map[string]string{
					"key1":                       "value1",
					"key2":                       "value2",
					"key3":                       "value3",
					"k8s.scaleway.com/pool-name": "default",
					"extra":                      "extra",
				},
			},
		},
		{
			ObjectMeta: metav1.ObjectMeta{
				Name: "node-ko-invalid-value-key",
				Labels: map[string]string{
					"key1":                       "unexpected",
					"key2":                       "value2",
					"key3":                       "value3",
					"k8s.scaleway.com/pool-name": "default",
				},
			},
		},
		{
			ObjectMeta: metav1.ObjectMeta{
				Name: "node-ko-missing-value-key",
				Labels: map[string]string{
					"key2":                       "value2",
					"key3":                       "value3",
					"k8s.scaleway.com/pool-name": "default",
				},
			},
		},
		{
			ObjectMeta: metav1.ObjectMeta{
				Name: "node-ko-missing-empty-key",
				Labels: map[string]string{
					"key1":                       "value1",
					"key3":                       "value3",
					"k8s.scaleway.com/pool-name": "default",
				},
			},
		},
	}

	want := []string{}
	for _, n := range nodes {
		if strings.Contains(n.Name, "ok") {
			want = append(want, n.Name)
		}
	}

	filteredNodes := filterNodes(service, nodes)
	got := []string{}
	for _, n := range filteredNodes {
		got = append(got, n.Name)
	}

	if !reflect.DeepEqual(got, want) {
		t.Errorf("want: %s, got: %s", want, got)
	}
}

func TestServicePortToFrontend(t *testing.T) {
	defaultTimeout, _ := time.ParseDuration("10m")
	otherTimeout, _ := time.ParseDuration("15m")

	matrix := []struct {
		name    string
		service *v1.Service
		want    *scwlb.Frontend
		wantErr bool
	}{
		{
			"simple",
			&v1.Service{
				ObjectMeta: metav1.ObjectMeta{
					UID:         "uid",
					Annotations: map[string]string{},
				},
			},
			&scwlb.Frontend{
				Name:           "uid_tcp_1234",
				InboundPort:    1234,
				Backend:        &scwlb.Backend{ForwardPort: 0},
				TimeoutClient:  &defaultTimeout,
				CertificateIDs: []string{},
			},
			false,
		},
		{
			"with timeout",
			&v1.Service{
				ObjectMeta: metav1.ObjectMeta{
					UID: "uid",
					Annotations: map[string]string{
						"service.beta.kubernetes.io/scw-loadbalancer-timeout-client": "15m",
					},
				},
			},
			&scwlb.Frontend{
				Name:           "uid_tcp_1234",
				InboundPort:    1234,
				Backend:        &scwlb.Backend{ForwardPort: 0},
				TimeoutClient:  &otherTimeout,
				CertificateIDs: []string{},
			},
			false,
		},
		{
			"with one certificate",
			&v1.Service{
				ObjectMeta: metav1.ObjectMeta{
					UID: "uid",
					Annotations: map[string]string{
						"service.beta.kubernetes.io/scw-loadbalancer-certificate-ids": "uid-1",
					},
				},
			},
			&scwlb.Frontend{
				Name:           "uid_tcp_1234",
				InboundPort:    1234,
				Backend:        &scwlb.Backend{ForwardPort: 0},
				TimeoutClient:  &defaultTimeout,
				CertificateIDs: []string{"uid-1"},
			},
			false,
		},
		{
			"with one zoned certificate",
			&v1.Service{
				ObjectMeta: metav1.ObjectMeta{
					UID: "uid",
					Annotations: map[string]string{
						"service.beta.kubernetes.io/scw-loadbalancer-certificate-ids": "fr-par-1/uid-1",
					},
				},
			},
			&scwlb.Frontend{
				Name:           "uid_tcp_1234",
				InboundPort:    1234,
				Backend:        &scwlb.Backend{ForwardPort: 0},
				TimeoutClient:  &defaultTimeout,
				CertificateIDs: []string{"uid-1"},
			},
			false,
		},
		{
			"with one certificate in complex form",
			&v1.Service{
				ObjectMeta: metav1.ObjectMeta{
					UID: "uid",
					Annotations: map[string]string{
						"service.beta.kubernetes.io/scw-loadbalancer-certificate-ids": "1234:uid-1;9876:uid-2",
					},
				},
			},
			&scwlb.Frontend{
				Name:           "uid_tcp_1234",
				InboundPort:    1234,
				Backend:        &scwlb.Backend{ForwardPort: 0},
				TimeoutClient:  &defaultTimeout,
				CertificateIDs: []string{"uid-1"},
			},
			false,
		},
		{
			"with certificates",
			&v1.Service{
				ObjectMeta: metav1.ObjectMeta{
					UID: "uid",
					Annotations: map[string]string{
						"service.beta.kubernetes.io/scw-loadbalancer-certificate-ids": "uid-1,uid-2",
					},
				},
			},
			&scwlb.Frontend{
				Name:           "uid_tcp_1234",
				InboundPort:    1234,
				Backend:        &scwlb.Backend{ForwardPort: 0},
				TimeoutClient:  &defaultTimeout,
				CertificateIDs: []string{"uid-1", "uid-2"},
			},
			false,
		},
		{
			"with certificates in complex form",
			&v1.Service{
				ObjectMeta: metav1.ObjectMeta{
					UID: "uid",
					Annotations: map[string]string{
						"service.beta.kubernetes.io/scw-loadbalancer-certificate-ids": "1234:uid-1,uid-2;9876:uid-3,uid-4",
					},
				},
			},
			&scwlb.Frontend{
				Name:           "uid_tcp_1234",
				InboundPort:    1234,
				Backend:        &scwlb.Backend{ForwardPort: 0},
				TimeoutClient:  &defaultTimeout,
				CertificateIDs: []string{"uid-1", "uid-2"},
			},
			false,
		},
		{
			"with connection rate limit",
			&v1.Service{
				ObjectMeta: metav1.ObjectMeta{
					UID: "uid",
					Annotations: map[string]string{
						"service.beta.kubernetes.io/scw-loadbalancer-connection-rate-limit": "100",
					},
				},
			},
			&scwlb.Frontend{
				Name:                "uid_tcp_1234",
				InboundPort:         1234,
				Backend:             &scwlb.Backend{ForwardPort: 0},
				TimeoutClient:       &defaultTimeout,
				CertificateIDs:      []string{},
				ConnectionRateLimit: func() *uint32 { v := uint32(100); return &v }(),
			},
			false,
		},
		{
			"with enable access logs",
			&v1.Service{
				ObjectMeta: metav1.ObjectMeta{
					UID: "uid",
					Annotations: map[string]string{
						"service.beta.kubernetes.io/scw-loadbalancer-enable-access-logs": "true",
					},
				},
			},
			&scwlb.Frontend{
				Name:             "uid_tcp_1234",
				InboundPort:      1234,
				Backend:          &scwlb.Backend{ForwardPort: 0},
				TimeoutClient:    &defaultTimeout,
				CertificateIDs:   []string{},
				EnableAccessLogs: true,
			},
			false,
		},
		{
			"with enable http3",
			&v1.Service{
				ObjectMeta: metav1.ObjectMeta{
					UID: "uid",
					Annotations: map[string]string{
						"service.beta.kubernetes.io/scw-loadbalancer-enable-http3": "true",
					},
				},
			},
			&scwlb.Frontend{
				Name:           "uid_tcp_1234",
				InboundPort:    1234,
				Backend:        &scwlb.Backend{ForwardPort: 0},
				TimeoutClient:  &defaultTimeout,
				CertificateIDs: []string{},
				EnableHTTP3:    true,
			},
			false,
		},
		{
			"with invalid timeout",
			&v1.Service{
				ObjectMeta: metav1.ObjectMeta{
					UID: "uid",
					Annotations: map[string]string{
						"service.beta.kubernetes.io/scw-loadbalancer-timeout-client": "garbage",
					},
				},
			},
			nil,
			true,
		},
		{
			"with invalid certificate format",
			&v1.Service{
				ObjectMeta: metav1.ObjectMeta{
					UID: "uid",
					Annotations: map[string]string{
						"service.beta.kubernetes.io/scw-loadbalancer-certificate-ids": "uid-1:uid-2",
					},
				},
			},
			nil,
			true,
		},
		{
			"with invalid connection rate limit",
			&v1.Service{
				ObjectMeta: metav1.ObjectMeta{
					UID: "uid",
					Annotations: map[string]string{
						"service.beta.kubernetes.io/scw-loadbalancer-connection-rate-limit": "not-a-number",
					},
				},
			},
			nil,
			true,
		},
		{
			"with invalid enable access logs",
			&v1.Service{
				ObjectMeta: metav1.ObjectMeta{
					UID: "uid",
					Annotations: map[string]string{
						"service.beta.kubernetes.io/scw-loadbalancer-enable-access-logs": "not-a-bool",
					},
				},
			},
			nil,
			true,
		},
		{
			"with invalid enable http3",
			&v1.Service{
				ObjectMeta: metav1.ObjectMeta{
					UID: "uid",
					Annotations: map[string]string{
						"service.beta.kubernetes.io/scw-loadbalancer-enable-http3": "invalid-bool",
					},
				},
			},
			nil,
			true,
		},
	}

	for _, tt := range matrix {
		t.Run(tt.name, func(t *testing.T) {
			got, err := servicePortToFrontend(tt.service, &scwlb.LB{ID: "lbid"}, v1.ServicePort{Port: 1234, Protocol: v1.ProtocolTCP})
			if tt.wantErr != (err != nil) {
				t.Errorf("got error: %s, expected: %v", err, tt.wantErr)
				return
			}

			if !reflect.DeepEqual(got, tt.want) {
				t.Errorf("want: %##v, got: %##v", tt.want, got)
			}
		})
	}
}

func TestFrontendEquals(t *testing.T) {
	defaultTimeout, _ := time.ParseDuration("10m")
	defaultTimeout2, _ := time.ParseDuration("10m")
	otherTimeout, _ := time.ParseDuration("15m")

	matrix := []struct {
		name string
		a    *scwlb.Frontend
		b    *scwlb.Frontend
		want bool
	}{
		{
			"simple",
			&scwlb.Frontend{
				Name:           "uid_tcp_1234",
				InboundPort:    1234,
				TimeoutClient:  &defaultTimeout,
				CertificateIDs: []string{},
			},
			&scwlb.Frontend{
				ID:             "uid-1",
				Name:           "uid_tcp_1234",
				InboundPort:    1234,
				TimeoutClient:  &defaultTimeout2,
				CertificateIDs: []string{},
			},
			true,
		},
		{
			"with first nil",
			nil,
			&scwlb.Frontend{
				Name:           "uid_tcp_1234",
				InboundPort:    1234,
				TimeoutClient:  &defaultTimeout,
				CertificateIDs: []string{},
			},
			false,
		},
		{
			"with last nil",
			&scwlb.Frontend{
				Name:           "uid_tcp_1234",
				InboundPort:    1234,
				TimeoutClient:  &defaultTimeout,
				CertificateIDs: []string{},
			},
			nil,
			false,
		},
		{
			"with both nil",
			nil,
			nil,
			true,
		},
		{
			"full",
			&scwlb.Frontend{
				Name:           "uid_tcp_1234",
				InboundPort:    1234,
				TimeoutClient:  &otherTimeout,
				CertificateIDs: []string{"uid-1", "uid-2"},
			},
			&scwlb.Frontend{
				ID:             "uid-1",
				Name:           "uid_tcp_1234",
				InboundPort:    1234,
				TimeoutClient:  &otherTimeout,
				CertificateIDs: []string{"uid-2", "uid-1"},
			},
			true,
		},
		{
			"with a different name",
			&scwlb.Frontend{
				Name:           "uid_tcp_1234",
				InboundPort:    1234,
				TimeoutClient:  &otherTimeout,
				CertificateIDs: []string{"uid-1", "uid-2"},
			},
			&scwlb.Frontend{
				ID:             "uid-1",
				Name:           "different",
				InboundPort:    1234,
				TimeoutClient:  &otherTimeout,
				CertificateIDs: []string{"uid-2", "uid-1"},
			},
			false,
		},
		{
			"with a different port",
			&scwlb.Frontend{
				Name:           "uid_tcp_1234",
				InboundPort:    1234,
				TimeoutClient:  &otherTimeout,
				CertificateIDs: []string{"uid-1", "uid-2"},
			},
			&scwlb.Frontend{
				ID:             "uid-1",
				Name:           "uid_tcp_1234",
				InboundPort:    0,
				TimeoutClient:  &otherTimeout,
				CertificateIDs: []string{"uid-2", "uid-1"},
			},
			false,
		},
		{
			// A frontend still wired to a backend with a stale ForwardPort (e.g. after
			// the service's NodePort changed) must not be considered equal, otherwise it
			// never gets rewired before the stale backend is deleted.
			"with a different backend forward port",
			&scwlb.Frontend{
				Name:           "uid_tcp_1234",
				InboundPort:    1234,
				Backend:        &scwlb.Backend{ForwardPort: 30001},
				TimeoutClient:  &otherTimeout,
				CertificateIDs: []string{"uid-1", "uid-2"},
			},
			&scwlb.Frontend{
				ID:             "uid-1",
				Name:           "uid_tcp_1234",
				InboundPort:    1234,
				Backend:        &scwlb.Backend{ForwardPort: 30002},
				TimeoutClient:  &otherTimeout,
				CertificateIDs: []string{"uid-2", "uid-1"},
			},
			false,
		},
		{
			"with a different timeout",
			&scwlb.Frontend{
				Name:           "uid_tcp_1234",
				InboundPort:    1234,
				TimeoutClient:  &defaultTimeout,
				CertificateIDs: []string{"uid-1", "uid-2"},
			},
			&scwlb.Frontend{
				ID:             "uid-1",
				Name:           "uid_tcp_1234",
				InboundPort:    1234,
				TimeoutClient:  &otherTimeout,
				CertificateIDs: []string{"uid-2", "uid-1"},
			},
			false,
		},
		{
			"with different certificate list",
			&scwlb.Frontend{
				Name:           "uid_tcp_1234",
				InboundPort:    1234,
				TimeoutClient:  &otherTimeout,
				CertificateIDs: []string{"uid-1"},
			},
			&scwlb.Frontend{
				ID:             "uid-1",
				Name:           "uid_tcp_1234",
				InboundPort:    1234,
				TimeoutClient:  &otherTimeout,
				CertificateIDs: []string{"uid-2"},
			},
			false,
		},
		{
			"with extra certificate in list",
			&scwlb.Frontend{
				Name:           "uid_tcp_1234",
				InboundPort:    1234,
				TimeoutClient:  &otherTimeout,
				CertificateIDs: []string{"uid-1"},
			},
			&scwlb.Frontend{
				ID:             "uid-1",
				Name:           "uid_tcp_1234",
				InboundPort:    1234,
				TimeoutClient:  &otherTimeout,
				CertificateIDs: []string{"uid-1", "uid-2"},
			},
			false,
		},
		{
			"with missing certificate in list",
			&scwlb.Frontend{
				Name:           "uid_tcp_1234",
				InboundPort:    1234,
				TimeoutClient:  &otherTimeout,
				CertificateIDs: []string{"uid-1", "uid-2"},
			},
			&scwlb.Frontend{
				ID:             "uid-1",
				Name:           "uid_tcp_1234",
				InboundPort:    1234,
				TimeoutClient:  &otherTimeout,
				CertificateIDs: []string{"uid-1"},
			},
			false,
		},
		{
			"with same connection rate limit",
			&scwlb.Frontend{
				Name:                "uid_tcp_1234",
				InboundPort:         1234,
				TimeoutClient:       &defaultTimeout,
				CertificateIDs:      []string{},
				ConnectionRateLimit: func() *uint32 { v := uint32(100); return &v }(),
			},
			&scwlb.Frontend{
				ID:                  "uid-1",
				Name:                "uid_tcp_1234",
				InboundPort:         1234,
				TimeoutClient:       &defaultTimeout,
				CertificateIDs:      []string{},
				ConnectionRateLimit: func() *uint32 { v := uint32(100); return &v }(),
			},
			true,
		},
		{
			"with different connection rate limit",
			&scwlb.Frontend{
				Name:                "uid_tcp_1234",
				InboundPort:         1234,
				TimeoutClient:       &defaultTimeout,
				CertificateIDs:      []string{},
				ConnectionRateLimit: func() *uint32 { v := uint32(100); return &v }(),
			},
			&scwlb.Frontend{
				ID:                  "uid-1",
				Name:                "uid_tcp_1234",
				InboundPort:         1234,
				TimeoutClient:       &defaultTimeout,
				CertificateIDs:      []string{},
				ConnectionRateLimit: func() *uint32 { v := uint32(200); return &v }(),
			},
			false,
		},
		{
			"with nil connection rate limit",
			&scwlb.Frontend{
				Name:                "uid_tcp_1234",
				InboundPort:         1234,
				TimeoutClient:       &defaultTimeout,
				CertificateIDs:      []string{},
				ConnectionRateLimit: nil,
			},
			&scwlb.Frontend{
				ID:                  "uid-1",
				Name:                "uid_tcp_1234",
				InboundPort:         1234,
				TimeoutClient:       &defaultTimeout,
				CertificateIDs:      []string{},
				ConnectionRateLimit: nil,
			},
			true,
		},
		{
			"with one nil connection rate limit",
			&scwlb.Frontend{
				Name:                "uid_tcp_1234",
				InboundPort:         1234,
				TimeoutClient:       &defaultTimeout,
				CertificateIDs:      []string{},
				ConnectionRateLimit: func() *uint32 { v := uint32(100); return &v }(),
			},
			&scwlb.Frontend{
				ID:                  "uid-1",
				Name:                "uid_tcp_1234",
				InboundPort:         1234,
				TimeoutClient:       &defaultTimeout,
				CertificateIDs:      []string{},
				ConnectionRateLimit: nil,
			},
			false,
		},
		{
			"with same enable access logs",
			&scwlb.Frontend{
				Name:             "uid_tcp_1234",
				InboundPort:      1234,
				TimeoutClient:    &defaultTimeout,
				CertificateIDs:   []string{},
				EnableAccessLogs: true,
			},
			&scwlb.Frontend{
				ID:               "uid-1",
				Name:             "uid_tcp_1234",
				InboundPort:      1234,
				TimeoutClient:    &defaultTimeout,
				CertificateIDs:   []string{},
				EnableAccessLogs: true,
			},
			true,
		},
		{
			"with different enable access logs",
			&scwlb.Frontend{
				Name:             "uid_tcp_1234",
				InboundPort:      1234,
				TimeoutClient:    &defaultTimeout,
				CertificateIDs:   []string{},
				EnableAccessLogs: true,
			},
			&scwlb.Frontend{
				ID:               "uid-1",
				Name:             "uid_tcp_1234",
				InboundPort:      1234,
				TimeoutClient:    &defaultTimeout,
				CertificateIDs:   []string{},
				EnableAccessLogs: false,
			},
			false,
		},
		{
			"with same enable http3",
			&scwlb.Frontend{
				Name:           "uid_tcp_1234",
				InboundPort:    1234,
				TimeoutClient:  &defaultTimeout,
				CertificateIDs: []string{},
				EnableHTTP3:    true,
			},
			&scwlb.Frontend{
				ID:             "uid-1",
				Name:           "uid_tcp_1234",
				InboundPort:    1234,
				TimeoutClient:  &defaultTimeout,
				CertificateIDs: []string{},
				EnableHTTP3:    true,
			},
			true,
		},
		{
			"with different enable http3",
			&scwlb.Frontend{
				Name:           "uid_tcp_1234",
				InboundPort:    1234,
				TimeoutClient:  &defaultTimeout,
				CertificateIDs: []string{},
				EnableHTTP3:    false,
			},
			&scwlb.Frontend{
				ID:             "uid-1",
				Name:           "uid_tcp_1234",
				InboundPort:    1234,
				TimeoutClient:  &defaultTimeout,
				CertificateIDs: []string{},
				EnableHTTP3:    true,
			},
			false,
		},
	}

	for _, tt := range matrix {
		t.Run(tt.name, func(t *testing.T) {
			got := frontendEquals(tt.a, tt.b)
			if got != tt.want {
				t.Errorf("want: %v, got: %v", tt.want, got)
			}
		})
	}
}

func TestBackendEquals(t *testing.T) {
	defaultDelay, _ := time.ParseDuration("1s")
	defaultTimeout, _ := time.ParseDuration("2s")
	defaultTimeoutServer, _ := time.ParseDuration("3s")
	defaultTimeoutConnect, _ := time.ParseDuration("4s")
	defaultTimeoutTunnel, _ := time.ParseDuration("5s")
	defaultTimeoutQueueTime, _ := time.ParseDuration("5s")
	defaultTimeoutQueue := scw.NewDurationFromTimeDuration(defaultTimeoutQueueTime)
	otherDuration, _ := time.ParseDuration("50m")
	defaultString := "default"
	otherString := "other"
	boolTrue := true
	boolFalse := false
	var int0 int32 = 0
	var int1 int32 = 1
	var intOther int32 = 5

	reference := &scwlb.Backend{
		Name:                     "name",
		ForwardProtocol:          "proto",
		ForwardPort:              1234,
		ForwardPortAlgorithm:     "algo",
		StickySessions:           "mode",
		StickySessionsCookieName: "cookie",
		HealthCheck: &scwlb.HealthCheck{
			Port:                1234,
			CheckDelay:          &defaultDelay,
			CheckTimeout:        &defaultTimeout,
			CheckMaxRetries:     0,
			TCPConfig:           &scwlb.HealthCheckTCPConfig{},
			MysqlConfig:         nil,
			PgsqlConfig:         nil,
			LdapConfig:          nil,
			RedisConfig:         nil,
			HTTPConfig:          nil,
			HTTPSConfig:         nil,
			CheckSendProxy:      false,
			TransientCheckDelay: &scw.Duration{Seconds: 1},
		},
		Pool:                   []string{"1.2.3.4", "2.3.4.5"},
		SendProxyV2:            &boolTrue,
		SslBridging:            &boolFalse,
		IgnoreSslServerVerify:  &boolFalse,
		TimeoutServer:          &defaultTimeoutServer,
		TimeoutConnect:         &defaultTimeoutConnect,
		TimeoutTunnel:          &defaultTimeoutTunnel,
		TimeoutQueue:           defaultTimeoutQueue,
		OnMarkedDownAction:     "action",
		ProxyProtocol:          "proxy",
		RedispatchAttemptCount: &int0,
		MaxConnections:         &int1,
		MaxRetries:             &int1,
		FailoverHost:           &defaultString,
	}

	matrix := []struct {
		Name string
		a    *scwlb.Backend
		b    *scwlb.Backend
		want bool
	}{
		{
			"simple",
			reference,
			deepCloneBackend(reference),
			true,
		},
		{
			"with first nil",
			nil,
			deepCloneBackend(reference),
			false,
		},
		{
			"with last nil",
			deepCloneBackend(reference),
			nil,
			false,
		},
		{
			"with both nil",
			nil,
			nil,
			true,
		},
	}

	diff := deepCloneBackend(reference)
	diff.Name = "other"
	matrix = append(matrix, struct {
		Name string
		a    *scwlb.Backend
		b    *scwlb.Backend
		want bool
	}{"with a different Name", reference, diff, false})

	diff = deepCloneBackend(reference)
	diff.ForwardPort = 2345
	matrix = append(matrix, struct {
		Name string
		a    *scwlb.Backend
		b    *scwlb.Backend
		want bool
	}{"with a different ForwardPort", reference, diff, false})

	diff = deepCloneBackend(reference)
	diff.ForwardPortAlgorithm = "other"
	matrix = append(matrix, struct {
		Name string
		a    *scwlb.Backend
		b    *scwlb.Backend
		want bool
	}{"with a different ForwardPortAlgorithm", reference, diff, false})

	diff = deepCloneBackend(reference)
	diff.ForwardProtocol = "other"
	matrix = append(matrix, struct {
		Name string
		a    *scwlb.Backend
		b    *scwlb.Backend
		want bool
	}{"with a different ForwardProtocol", reference, diff, false})

	diff = deepCloneBackend(reference)
	diff.MaxConnections = &intOther
	matrix = append(matrix, struct {
		Name string
		a    *scwlb.Backend
		b    *scwlb.Backend
		want bool
	}{"with a different MaxConnections", reference, diff, false})

	diff = deepCloneBackend(reference)
	diff.MaxRetries = &intOther
	matrix = append(matrix, struct {
		Name string
		a    *scwlb.Backend
		b    *scwlb.Backend
		want bool
	}{"with a different MaxRetries", reference, diff, false})

	diff = deepCloneBackend(reference)
	diff.OnMarkedDownAction = "other"
	matrix = append(matrix, struct {
		Name string
		a    *scwlb.Backend
		b    *scwlb.Backend
		want bool
	}{"with a different OnMarkedDownAction", reference, diff, false})

	diff = deepCloneBackend(reference)
	diff.Pool = []string{"2.3.4.5"}
	matrix = append(matrix, struct {
		Name string
		a    *scwlb.Backend
		b    *scwlb.Backend
		want bool
	}{"with a different Pool", reference, diff, true})

	diff = deepCloneBackend(reference)
	diff.ProxyProtocol = "other"
	matrix = append(matrix, struct {
		Name string
		a    *scwlb.Backend
		b    *scwlb.Backend
		want bool
	}{"with a different ProxyProtocol", reference, diff, false})

	diff = deepCloneBackend(reference)
	diff.RedispatchAttemptCount = &intOther
	matrix = append(matrix, struct {
		Name string
		a    *scwlb.Backend
		b    *scwlb.Backend
		want bool
	}{"with a different RedispatchAttemptCount", reference, diff, false})

	diff = deepCloneBackend(reference)
	diff.StickySessions = "other"
	matrix = append(matrix, struct {
		Name string
		a    *scwlb.Backend
		b    *scwlb.Backend
		want bool
	}{"with a different StickySessions", reference, diff, false})

	diff = deepCloneBackend(reference)
	diff.StickySessionsCookieName = "other"
	matrix = append(matrix, struct {
		Name string
		a    *scwlb.Backend
		b    *scwlb.Backend
		want bool
	}{"with a different StickySessionsCookieName", reference, diff, false})

	diff = deepCloneBackend(reference)
	diff.TimeoutConnect = &otherDuration
	matrix = append(matrix, struct {
		Name string
		a    *scwlb.Backend
		b    *scwlb.Backend
		want bool
	}{"with a different TimeoutConnect", reference, diff, false})

	diff = deepCloneBackend(reference)
	diff.TimeoutServer = &otherDuration
	matrix = append(matrix, struct {
		Name string
		a    *scwlb.Backend
		b    *scwlb.Backend
		want bool
	}{"with a different TimeoutServer", reference, diff, false})

	diff = deepCloneBackend(reference)
	diff.TimeoutTunnel = &otherDuration
	matrix = append(matrix, struct {
		Name string
		a    *scwlb.Backend
		b    *scwlb.Backend
		want bool
	}{"with a different TimeoutTunnel", reference, diff, false})

	diff = deepCloneBackend(reference)
	diff.TimeoutQueue = scw.NewDurationFromTimeDuration(otherDuration)
	matrix = append(matrix, struct {
		Name string
		a    *scwlb.Backend
		b    *scwlb.Backend
		want bool
	}{"with a different TimeoutQueue", reference, diff, false})

	diff = deepCloneBackend(reference)
	diff.FailoverHost = &otherString
	matrix = append(matrix, struct {
		Name string
		a    *scwlb.Backend
		b    *scwlb.Backend
		want bool
	}{"with a different FailoverHost", reference, diff, false})

	httpRef := deepCloneBackend(reference)
	httpRef.HealthCheck.TCPConfig = nil
	httpRef.HealthCheck.HTTPConfig = &scwlb.HealthCheckHTTPConfig{
		URI:    "/",
		Method: "POST",
		Code:   scw.Int32Ptr(200),
	}
	httpDiff := deepCloneBackend(httpRef)
	matrix = append(matrix, struct {
		Name string
		a    *scwlb.Backend
		b    *scwlb.Backend
		want bool
	}{"with same HTTP healthchecks", httpRef, httpDiff, true})

	httpDiff = deepCloneBackend(httpRef)
	httpDiff.HealthCheck.HTTPConfig.Code = scw.Int32Ptr(404)
	matrix = append(matrix, struct {
		Name string
		a    *scwlb.Backend
		b    *scwlb.Backend
		want bool
	}{"with different HTTP healthchecks", httpRef, httpDiff, false})

	for _, tt := range matrix {
		t.Run(tt.Name, func(t *testing.T) {
			got := backendEquals(tt.a, tt.b)
			if got != tt.want {
				t.Errorf("want: %v, got: %v", tt.want, got)
			}
		})
	}
}

func TestStringArrayEqual(t *testing.T) {
	matrix := []struct {
		name string
		a    []string
		b    []string
		want bool
	}{
		{"same", []string{"a", "b"}, []string{"a", "b"}, true},
		{"with a different order", []string{"a", "b"}, []string{"b", "a"}, true},
		{"with a different element", []string{"a", "b"}, []string{"a", "c"}, false},
		{"with a missing element", []string{"a", "b"}, []string{"a"}, false},
		{"with an extra element", []string{"a", "b"}, []string{"a", "b", "c"}, false},
		{"with first empty", nil, []string{"a", "b"}, false},
		{"with last empty", []string{"a", "b"}, nil, false},
		{"with both empty", nil, nil, true},
	}

	for _, tt := range matrix {
		t.Run(tt.name, func(t *testing.T) {
			got := stringArrayEqual(tt.a, tt.b)
			if got != tt.want {
				t.Errorf("want: %v, got: %v", tt.want, got)
			}
		})
	}
}
func TestStringPtrArrayEqual(t *testing.T) {
	matrix := []struct {
		name string
		a    []*string
		b    []*string
		want bool
	}{
		{"same", scw.StringSlicePtr([]string{"a", "b"}), scw.StringSlicePtr([]string{"a", "b"}), true},
		{"with a different order", scw.StringSlicePtr([]string{"a", "b"}), scw.StringSlicePtr([]string{"b", "a"}), true},
		{"with a different element", scw.StringSlicePtr([]string{"a", "b"}), scw.StringSlicePtr([]string{"a", "c"}), false},
		{"with a missing element", scw.StringSlicePtr([]string{"a", "b"}), scw.StringSlicePtr([]string{"a"}), false},
		{"with an extra element", scw.StringSlicePtr([]string{"a", "b"}), scw.StringSlicePtr([]string{"a", "b", "c"}), false},
		{"with first empty", nil, scw.StringSlicePtr([]string{"a", "b"}), false},
		{"with last empty", scw.StringSlicePtr([]string{"a", "b"}), nil, false},
		{"with both empty", nil, nil, true},
	}

	for _, tt := range matrix {
		t.Run(tt.name, func(t *testing.T) {
			got := stringPtrArrayEqual(tt.a, tt.b)
			if got != tt.want {
				t.Errorf("want: %v, got: %v", tt.want, got)
			}
		})
	}
}
func TestDurationPtrEqual(t *testing.T) {
	duration1, _ := time.ParseDuration("10m")
	otherDuration1, _ := time.ParseDuration("10m")
	duration2, _ := time.ParseDuration("5s")

	matrix := []struct {
		name string
		a    *time.Duration
		b    *time.Duration
		want bool
	}{
		{"same", &duration1, &duration1, true},
		{"same with different ptr", &duration1, &otherDuration1, true},
		{"with first nil", &duration1, nil, false},
		{"with last nil", nil, &duration1, false},
		{"with both nil", nil, nil, true},
		{"with different values", &duration1, &duration2, false},
	}

	for _, tt := range matrix {
		t.Run(tt.name, func(t *testing.T) {
			got := durationPtrEqual(tt.a, tt.b)
			if got != tt.want {
				t.Errorf("want: %v, got: %v", tt.want, got)
			}
		})
	}
}
func TestScwDurationPtrEqual(t *testing.T) {
	duration1 := scw.Duration{Seconds: 10, Nanos: 1000}
	otherDuration1 := scw.Duration{Seconds: 10, Nanos: 1000}
	duration2 := scw.Duration{Seconds: 20, Nanos: 2000}

	matrix := []struct {
		name string
		a    *scw.Duration
		b    *scw.Duration
		want bool
	}{
		{"same", &duration1, &duration1, true},
		{"same with different ptr", &duration1, &otherDuration1, true},
		{"with first nil", &duration1, nil, false},
		{"with last nil", nil, &duration1, false},
		{"with both nil", nil, nil, true},
		{"with different values", &duration1, &duration2, false},
	}

	for _, tt := range matrix {
		t.Run(tt.name, func(t *testing.T) {
			got := scwDurationPtrEqual(tt.a, tt.b)
			if got != tt.want {
				t.Errorf("want: %v, got: %v", tt.want, got)
			}
		})
	}
}
func TestInt32PtrEqual(t *testing.T) {
	var int1 int32 = 1
	var otherInt1 int32 = 1
	var int2 int32 = 2

	matrix := []struct {
		name string
		a    *int32
		b    *int32
		want bool
	}{
		{"same", &int1, &int1, true},
		{"same with different ptr", &int1, &otherInt1, true},
		{"with first nil", &int1, nil, false},
		{"with last nil", nil, &int1, false},
		{"with both nil", nil, nil, true},
		{"with different values", &int1, &int2, false},
	}

	for _, tt := range matrix {
		t.Run(tt.name, func(t *testing.T) {
			got := int32PtrEqual(tt.a, tt.b)
			if got != tt.want {
				t.Errorf("want: %v, got: %v", tt.want, got)
			}
		})
	}
}

func TestUint32PtrEqual(t *testing.T) {
	var uint1 uint32 = 1
	var otherUint1 uint32 = 1
	var uint2 uint32 = 2

	matrix := []struct {
		name string
		a    *uint32
		b    *uint32
		want bool
	}{
		{"same", &uint1, &uint1, true},
		{"same with different ptr", &uint1, &otherUint1, true},
		{"with first nil", &uint1, nil, false},
		{"with last nil", nil, &uint1, false},
		{"with both nil", nil, nil, true},
		{"with different values", &uint1, &uint2, false},
	}

	for _, tt := range matrix {
		t.Run(tt.name, func(t *testing.T) {
			got := uint32PtrEqual(tt.a, tt.b)
			if got != tt.want {
				t.Errorf("want: %v, got: %v", tt.want, got)
			}
		})
	}
}

func TestPtrUint32ToString(t *testing.T) {
	var uint1 uint32 = 42
	var uint2 uint32 = 0

	matrix := []struct {
		name string
		a    *uint32
		want string
	}{
		{"with value", &uint1, "42"},
		{"with zero", &uint2, "0"},
		{"with nil", nil, "<nil>"},
	}

	for _, tt := range matrix {
		t.Run(tt.name, func(t *testing.T) {
			got := ptrUint32ToString(tt.a)
			if got != tt.want {
				t.Errorf("want: %v, got: %v", tt.want, got)
			}
		})
	}
}
func TestStrPtrEqual(t *testing.T) {
	var str1 string = "test"
	var otherStr1 string = "test"
	var str2 string = "test2"

	matrix := []struct {
		name string
		a    *string
		b    *string
		want bool
	}{
		{"same", &str1, &str1, true},
		{"same with different ptr", &str1, &otherStr1, true},
		{"with first nil", &str1, nil, false},
		{"with last nil", nil, &str1, false},
		{"with both nil", nil, nil, true},
		{"with different values", &str1, &str2, false},
	}

	for _, tt := range matrix {
		t.Run(tt.name, func(t *testing.T) {
			got := ptrStringEqual(tt.a, tt.b)
			if got != tt.want {
				t.Errorf("want: %v, got: %v", tt.want, got)
			}
		})
	}
}
func TestChunkArray(t *testing.T) {
	matrix := []struct {
		name  string
		array []string
		want  [][]string
	}{
		{"nil", nil, [][]string{}},
		{"empty", []string{}, [][]string{}},
		{"less than chunksize", []string{"1", "2"}, [][]string{
			{"1", "2"},
		}},
		{"equal to chunksize", []string{"1", "2", "3"}, [][]string{
			{"1", "2", "3"},
		}},
		{"more than chunksize", []string{"1", "2", "3", "4"}, [][]string{
			{"1", "2", "3"},
			{"4"},
		}},
	}

	for _, tt := range matrix {
		t.Run(tt.name, func(t *testing.T) {
			got := chunkArray(tt.array, 3)
			if !reflect.DeepEqual(got, tt.want) {
				t.Errorf("want: %v, got: %v", tt.want, got)
			}
		})
	}
}
func TestMakeACLPrefix(t *testing.T) {
	matrix := []struct {
		name     string
		frontend *scwlb.Frontend
		want     string
	}{
		{"with nil", nil, "lb-source-range"},
		{"with empty frontend", &scwlb.Frontend{}, "-lb-source-range"},
		{"with frontend", &scwlb.Frontend{ID: "uid"}, "uid-lb-source-range"},
	}

	for _, tt := range matrix {
		t.Run(tt.name, func(t *testing.T) {
			got := makeACLPrefix(tt.frontend)
			if got != tt.want {
				t.Errorf("want: %v, got: %v", tt.want, got)
			}
		})
	}
}

func TestMakeACLSpecs(t *testing.T) {
	allowACL := &scwlb.ACLAction{Type: scwlb.ACLActionTypeAllow}
	denyACL := &scwlb.ACLAction{Type: scwlb.ACLActionTypeDeny}
	denyAllMatch := &scwlb.ACLMatch{IPSubnet: scw.StringSlicePtr([]string{"0.0.0.0/0", "::/0"})}

	t.Run("no source ranges returns empty acls", func(t *testing.T) {
		got := makeACLSpecs(&v1.Service{}, nil, nil)
		want := []*scwlb.ACLSpec{}
		if !reflect.DeepEqual(got, want) {
			t.Errorf("want: %v, got: %v", want, got)
		}
	})

	matrix := []struct {
		name         string
		sourceRanges []string
		nodes        []*v1.Node
		frontend     *scwlb.Frontend
		want         []*scwlb.ACLSpec
	}{
		{
			name:         "ipv4 /32 mask is stripped",
			sourceRanges: []string{"1.2.3.4/32"},
			want: []*scwlb.ACLSpec{
				{
					Name:   "lb-source-range-0",
					Action: allowACL,
					Index:  0,
					Match:  &scwlb.ACLMatch{IPSubnet: scw.StringSlicePtr([]string{"1.2.3.4"})},
				},
				{
					Name:   "lb-source-range-end",
					Action: denyACL,
					Index:  1,
					Match:  denyAllMatch,
				},
			},
		},
		{
			name:         "ipv4 non-/32 mask is kept",
			sourceRanges: []string{"10.0.0.0/24"},
			want: []*scwlb.ACLSpec{
				{
					Name:   "lb-source-range-0",
					Action: allowACL,
					Index:  0,
					Match:  &scwlb.ACLMatch{IPSubnet: scw.StringSlicePtr([]string{"10.0.0.0/24"})},
				},
				{
					Name:   "lb-source-range-end",
					Action: denyACL,
					Index:  1,
					Match:  denyAllMatch,
				},
			},
		},
		{
			name:         "ipv6 /128 mask is stripped",
			sourceRanges: []string{"2001:db8::1/128"},
			want: []*scwlb.ACLSpec{
				{
					Name:   "lb-source-range-0",
					Action: allowACL,
					Index:  0,
					Match:  &scwlb.ACLMatch{IPSubnet: scw.StringSlicePtr([]string{"2001:db8::1"})},
				},
				{
					Name:   "lb-source-range-end",
					Action: denyACL,
					Index:  1,
					Match:  denyAllMatch,
				},
			},
		},
		{
			name:         "ipv6 non-/128 mask is kept",
			sourceRanges: []string{"2001:db8::/32"},
			want: []*scwlb.ACLSpec{
				{
					Name:   "lb-source-range-0",
					Action: allowACL,
					Index:  0,
					Match:  &scwlb.ACLMatch{IPSubnet: scw.StringSlicePtr([]string{"2001:db8::/32"})},
				},
				{
					Name:   "lb-source-range-end",
					Action: denyACL,
					Index:  1,
					Match:  denyAllMatch,
				},
			},
		},
		{
			name:         "invalid CIDR is ignored",
			sourceRanges: []string{"not-a-cidr", "1.2.3.4/32"},
			want: []*scwlb.ACLSpec{
				{
					Name:   "lb-source-range-0",
					Action: allowACL,
					Index:  0,
					Match:  &scwlb.ACLMatch{IPSubnet: scw.StringSlicePtr([]string{"1.2.3.4"})},
				},
				{
					Name:   "lb-source-range-end",
					Action: denyACL,
					Index:  1,
					Match:  denyAllMatch,
				},
			},
		},
		{
			name:         "source ranges are combined with node ips, sorted, and use the frontend prefix",
			sourceRanges: []string{"1.2.3.4/32"},
			nodes: []*v1.Node{
				{Status: v1.NodeStatus{Addresses: []v1.NodeAddress{
					{Type: v1.NodeInternalIP, Address: "10.0.0.1"},
					{Type: v1.NodeExternalIP, Address: "51.15.0.1"},
				}}},
			},
			frontend: &scwlb.Frontend{ID: "uid"},
			want: []*scwlb.ACLSpec{
				{
					Name:   "uid-lb-source-range-0",
					Action: allowACL,
					Index:  0,
					Match:  &scwlb.ACLMatch{IPSubnet: scw.StringSlicePtr([]string{"1.2.3.4", "10.0.0.1", "51.15.0.1"})},
				},
				{
					Name:   "uid-lb-source-range-end",
					Action: denyACL,
					Index:  1,
					Match:  denyAllMatch,
				},
			},
		},
	}

	for _, tt := range matrix {
		t.Run(tt.name, func(t *testing.T) {
			svc := &v1.Service{
				Spec: v1.ServiceSpec{LoadBalancerSourceRanges: tt.sourceRanges},
			}
			got := makeACLSpecs(svc, tt.nodes, tt.frontend)
			if !reflect.DeepEqual(got, tt.want) {
				t.Errorf("want: %v, got: %v", tt.want, got)
			}
		})
	}

	edgeSvc := func(value string, ranges ...string) *v1.Service {
		return &v1.Service{
			ObjectMeta: metav1.ObjectMeta{Annotations: map[string]string{serviceAnnotationLoadBalancerACLMatchIPsEdgeServices: value}},
			Spec:       v1.ServiceSpec{LoadBalancerSourceRanges: ranges},
		}
	}

	t.Run("edge services annotation without source ranges", func(t *testing.T) {
		got := makeACLSpecs(edgeSvc("true"), nil, nil)
		want := []*scwlb.ACLSpec{
			{Name: "lb-source-range-edge-services", Action: allowACL, Index: 0, Match: &scwlb.ACLMatch{IPsEdgeServices: true}},
			{Name: "lb-source-range-end", Action: denyACL, Index: 1, Match: denyAllMatch},
		}
		if !reflect.DeepEqual(got, want) {
			t.Errorf("want: %v, got: %v", want, got)
		}
	})

	t.Run("edge services annotation with source ranges", func(t *testing.T) {
		got := makeACLSpecs(edgeSvc("true", "1.2.3.4/32"), nil, nil)
		want := []*scwlb.ACLSpec{
			{Name: "lb-source-range-0", Action: allowACL, Index: 0, Match: &scwlb.ACLMatch{IPSubnet: scw.StringSlicePtr([]string{"1.2.3.4"})}},
			{Name: "lb-source-range-edge-services", Action: allowACL, Index: 1, Match: &scwlb.ACLMatch{IPsEdgeServices: true}},
			{Name: "lb-source-range-end", Action: denyACL, Index: 2, Match: denyAllMatch},
		}
		if !reflect.DeepEqual(got, want) {
			t.Errorf("want: %v, got: %v", want, got)
		}
	})

	t.Run("edge services annotation false or invalid is ignored", func(t *testing.T) {
		for _, v := range []string{"false", "nope"} {
			if got := makeACLSpecs(edgeSvc(v), nil, nil); len(got) != 0 {
				t.Errorf("value %q: expected no acls, got %v", v, got)
			}
		}
	})

	t.Run("aclsEquals detects ips_edge_services difference", func(t *testing.T) {
		got := []*scwlb.ACL{{Name: "a", Index: 0, Action: allowACL, Match: &scwlb.ACLMatch{}}}
		want := []*scwlb.ACLSpec{{Name: "a", Index: 0, Action: allowACL, Match: &scwlb.ACLMatch{IPsEdgeServices: true}}}
		if aclsEquals(got, want) {
			t.Error("expected acls to differ")
		}
	})

	t.Run("whitelist is split into multiple ACL chunks", func(t *testing.T) {
		sourceRanges := make([]string, 0, MaxEntriesPerACL+1)
		for i := 0; i <= MaxEntriesPerACL; i++ {
			sourceRanges = append(sourceRanges, fmt.Sprintf("10.0.%d.1/32", i))
		}

		svc := &v1.Service{
			Spec: v1.ServiceSpec{LoadBalancerSourceRanges: sourceRanges},
		}
		got := makeACLSpecs(svc, nil, nil)

		if len(got) != 3 {
			t.Fatalf("expected 3 acls, got %d", len(got))
		}
		if got[0].Name != "lb-source-range-0" || got[0].Index != 0 || len(got[0].Match.IPSubnet) != MaxEntriesPerACL {
			t.Errorf("unexpected first chunk: %+v", got[0])
		}
		if got[1].Name != "lb-source-range-1" || got[1].Index != 1 || len(got[1].Match.IPSubnet) != 1 {
			t.Errorf("unexpected second chunk: %+v", got[1])
		}
		if got[2].Name != "lb-source-range-end" || got[2].Index != 2 || got[2].Action.Type != scwlb.ACLActionTypeDeny {
			t.Errorf("unexpected last chunk: %+v", got[2])
		}
	})
}

func TestGetHTTPHealthCheck(t *testing.T) {
	matrix := []struct {
		name string
		svc  *v1.Service
		want *scwlb.HealthCheckHTTPConfig
	}{
		{"with empty config", &v1.Service{
			ObjectMeta: metav1.ObjectMeta{
				Annotations: map[string]string{
					"service.beta.kubernetes.io/scw-loadbalancer-health-check-type": "http",
				},
			},
		}, &scwlb.HealthCheckHTTPConfig{URI: "/", Method: "GET", Code: scw.Int32Ptr(200)}},

		{"with just a domain", &v1.Service{
			ObjectMeta: metav1.ObjectMeta{
				Annotations: map[string]string{
					"service.beta.kubernetes.io/scw-loadbalancer-health-check-type":     "http",
					"service.beta.kubernetes.io/scw-loadbalancer-health-check-http-uri": "domain.tld",
				},
			},
		}, &scwlb.HealthCheckHTTPConfig{URI: "/", Method: "GET", Code: scw.Int32Ptr(200), HostHeader: "domain.tld"}},

		{"with a domain and path", &v1.Service{
			ObjectMeta: metav1.ObjectMeta{
				Annotations: map[string]string{
					"service.beta.kubernetes.io/scw-loadbalancer-health-check-type":     "http",
					"service.beta.kubernetes.io/scw-loadbalancer-health-check-http-uri": "domain.tld/path",
				},
			},
		}, &scwlb.HealthCheckHTTPConfig{URI: "/path", Method: "GET", Code: scw.Int32Ptr(200), HostHeader: "domain.tld"}},

		{"with a domain, path and query params", &v1.Service{
			ObjectMeta: metav1.ObjectMeta{
				Annotations: map[string]string{
					"service.beta.kubernetes.io/scw-loadbalancer-health-check-type":     "http",
					"service.beta.kubernetes.io/scw-loadbalancer-health-check-http-uri": "domain.tld/path?password=xxxx",
				},
			},
		}, &scwlb.HealthCheckHTTPConfig{URI: "/path?password=xxxx", Method: "GET", Code: scw.Int32Ptr(200), HostHeader: "domain.tld"}},

		{"with just a path", &v1.Service{
			ObjectMeta: metav1.ObjectMeta{
				Annotations: map[string]string{
					"service.beta.kubernetes.io/scw-loadbalancer-health-check-type":     "http",
					"service.beta.kubernetes.io/scw-loadbalancer-health-check-http-uri": "/path",
				},
			},
		}, &scwlb.HealthCheckHTTPConfig{URI: "/path", Method: "GET", Code: scw.Int32Ptr(200)}},

		{"with a specific code", &v1.Service{
			ObjectMeta: metav1.ObjectMeta{
				Annotations: map[string]string{
					"service.beta.kubernetes.io/scw-loadbalancer-health-check-type":      "http",
					"service.beta.kubernetes.io/scw-loadbalancer-health-check-http-code": "404",
				},
			},
		}, &scwlb.HealthCheckHTTPConfig{URI: "/", Method: "GET", Code: scw.Int32Ptr(404)}},

		{"with a specific method", &v1.Service{
			ObjectMeta: metav1.ObjectMeta{
				Annotations: map[string]string{
					"service.beta.kubernetes.io/scw-loadbalancer-health-check-type":        "http",
					"service.beta.kubernetes.io/scw-loadbalancer-health-check-http-method": "POST",
				},
			},
		}, &scwlb.HealthCheckHTTPConfig{URI: "/", Method: "POST", Code: scw.Int32Ptr(200)}},
	}

	for _, tt := range matrix {
		t.Run(tt.name, func(t *testing.T) {
			got, _ := getHTTPHealthCheck(tt.svc, int32(80))
			if !reflect.DeepEqual(got, tt.want) {
				t.Errorf("want: %v, got: %v", tt.want, got)
			}
		})
	}
}

func deepCloneBackend(original *scwlb.Backend) *scwlb.Backend {
	originalJSON, err := json.Marshal(original)
	if err != nil {
		panic(err)
	}

	var clone *scwlb.Backend

	err = json.Unmarshal(originalJSON, &clone)
	if err != nil {
		panic(err)
	}

	return clone
}

func Test_hasEqualLoadBalancerStaticIPs(t *testing.T) {
	type args struct {
		service *v1.Service
		lb      *scwlb.LB
	}
	tests := []struct {
		name string
		args args
		want bool
	}{
		{
			name: "no static ip set",
			args: args{
				service: &v1.Service{},
				lb:      &scwlb.LB{},
			},
			want: true,
		},
		{
			name: "static ip set with field but mismatch",
			args: args{
				service: &v1.Service{
					Spec: v1.ServiceSpec{
						LoadBalancerIP: "127.0.0.1",
					},
				},
				lb: &scwlb.LB{
					IP: []*scwlb.IP{
						{
							IPAddress: "127.0.0.2",
						},
					},
				},
			},
			want: false,
		},
		{
			name: "static ip set with field match",
			args: args{
				service: &v1.Service{
					Spec: v1.ServiceSpec{
						LoadBalancerIP: "127.0.0.1",
					},
				},
				lb: &scwlb.LB{
					IP: []*scwlb.IP{
						{
							IPAddress: "127.0.0.1",
						},
					},
				},
			},
			want: true,
		},
		{
			name: "static ip set with annotation mismatch",
			args: args{
				service: &v1.Service{
					ObjectMeta: metav1.ObjectMeta{
						Annotations: map[string]string{serviceAnnotationLoadBalancerIPIDs: "fakeid"},
					},
				},
				lb: &scwlb.LB{
					IP: []*scwlb.IP{
						{
							ID: "fakeid",
						},
					},
				},
			},
			want: true,
		},
		{
			name: "static ip set with annotation, count mismatch",
			args: args{
				service: &v1.Service{
					ObjectMeta: metav1.ObjectMeta{
						Annotations: map[string]string{serviceAnnotationLoadBalancerIPIDs: "fakeid1,fakeid2"},
					},
				},
				lb: &scwlb.LB{
					IP: []*scwlb.IP{
						{
							ID: "fakeid1",
						},
					},
				},
			},
			want: false,
		},
		{
			name: "static ip set with annotation, match many",
			args: args{
				service: &v1.Service{
					ObjectMeta: metav1.ObjectMeta{
						Annotations: map[string]string{serviceAnnotationLoadBalancerIPIDs: "fakeid1,fakeid2"},
					},
				},
				lb: &scwlb.LB{
					IP: []*scwlb.IP{
						{
							ID: "fakeid1",
						},
						{
							ID: "fakeid2",
						},
					},
				},
			},
			want: true,
		},
		{
			name: "static ip set with annotation, ignore field",
			args: args{
				service: &v1.Service{
					ObjectMeta: metav1.ObjectMeta{
						Annotations: map[string]string{serviceAnnotationLoadBalancerIPIDs: "fakeid1,fakeid2"},
					},
					Spec: v1.ServiceSpec{
						LoadBalancerIP: "127.0.0.1",
					},
				},
				lb: &scwlb.LB{
					IP: []*scwlb.IP{
						{
							ID:        "fakeid1",
							IPAddress: "127.0.0.2",
						},
						{
							ID: "fakeid2",
						},
					},
				},
			},
			want: true,
		},
	}
	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			if got := hasEqualLoadBalancerStaticIPs(tt.args.service, tt.args.lb); got != tt.want {
				t.Errorf("hasEqualLoadBalancerStaticIPs() = %v, want %v", got, tt.want)
			}
		})
	}
}

func Test_nodesInitialized(t *testing.T) {
	type args struct {
		nodes          []*v1.Node
		useInternalIPs bool
	}
	tests := []struct {
		name    string
		args    args
		wantErr bool
	}{
		{
			name: "node initialized with external IP",
			args: args{
				nodes: []*v1.Node{
					{
						ObjectMeta: metav1.ObjectMeta{
							Name:              "test",
							CreationTimestamp: metav1.NewTime(time.Now().Add(-10 * time.Second)),
						},
						Status: v1.NodeStatus{
							Addresses: []v1.NodeAddress{{
								Type:    v1.NodeExternalIP,
								Address: "12.34.56.78",
							}},
						},
					},
				},
			},
			wantErr: false,
		},
		{
			name: "node initialized with internal IP",
			args: args{
				nodes: []*v1.Node{
					{
						ObjectMeta: metav1.ObjectMeta{
							Name:              "test",
							CreationTimestamp: metav1.NewTime(time.Now().Add(-10 * time.Second)),
						},
						Status: v1.NodeStatus{
							Addresses: []v1.NodeAddress{{
								Type:    v1.NodeInternalIP,
								Address: "10.0.0.1",
							}},
						},
					},
				},
				useInternalIPs: true,
			},
			wantErr: false,
		},
		{
			name: "node not initialized but created 5 minutes ago",
			args: args{
				nodes: []*v1.Node{
					{
						ObjectMeta: metav1.ObjectMeta{
							Name:              "test",
							CreationTimestamp: metav1.NewTime(time.Now().Add(-5 * time.Minute)),
						},
						Spec: v1.NodeSpec{
							Taints: []v1.Taint{
								{
									Key:    api.TaintExternalCloudProvider,
									Value:  "true",
									Effect: v1.TaintEffectNoSchedule,
								},
							},
						},
					},
				},
			},
			wantErr: false,
		},
		{
			name: "node not initialized, created 10 seconds ago",
			args: args{
				nodes: []*v1.Node{
					{
						ObjectMeta: metav1.ObjectMeta{
							Name:              "test",
							CreationTimestamp: metav1.NewTime(time.Now().Add(-10 * time.Second)),
						},
						Spec: v1.NodeSpec{
							Taints: []v1.Taint{
								{
									Key:    api.TaintExternalCloudProvider,
									Value:  "true",
									Effect: v1.TaintEffectNoSchedule,
								},
							},
						},
					},
				},
			},
			wantErr: true,
		},
		{
			name: "node initialized but missing external IP",
			args: args{
				nodes: []*v1.Node{
					{
						ObjectMeta: metav1.ObjectMeta{
							Name:              "test",
							CreationTimestamp: metav1.NewTime(time.Now().Add(-10 * time.Second)),
						},
						Status: v1.NodeStatus{
							Addresses: []v1.NodeAddress{},
						},
					},
				},
			},
			wantErr: true,
		},
	}
	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			if err := nodesInitialized(tt.args.nodes, tt.args.useInternalIPs); (err != nil) != tt.wantErr {
				t.Errorf("nodesInitialized() error = %v, wantErr %v", err, tt.wantErr)
			}
		})
	}
}

func TestGetSSLCompatibilityLevel(t *testing.T) {
	matrix := []struct {
		name    string
		service *v1.Service
		want    scwlb.SSLCompatibilityLevel
		wantErr bool
	}{
		{
			"with empty annotation",
			&v1.Service{
				ObjectMeta: metav1.ObjectMeta{
					Annotations: map[string]string{},
				},
			},
			scwlb.SSLCompatibilityLevelSslCompatibilityLevelIntermediate,
			false,
		},
		{
			"with valid intermediate level",
			&v1.Service{
				ObjectMeta: metav1.ObjectMeta{
					Annotations: map[string]string{
						"service.beta.kubernetes.io/scw-loadbalancer-ssl-compatibility-level": "ssl_compatibility_level_intermediate",
					},
				},
			},
			scwlb.SSLCompatibilityLevelSslCompatibilityLevelIntermediate,
			false,
		},
		{
			"with valid modern level",
			&v1.Service{
				ObjectMeta: metav1.ObjectMeta{
					Annotations: map[string]string{
						"service.beta.kubernetes.io/scw-loadbalancer-ssl-compatibility-level": "ssl_compatibility_level_modern",
					},
				},
			},
			scwlb.SSLCompatibilityLevelSslCompatibilityLevelModern,
			false,
		},
		{
			"with valid old level",
			&v1.Service{
				ObjectMeta: metav1.ObjectMeta{
					Annotations: map[string]string{
						"service.beta.kubernetes.io/scw-loadbalancer-ssl-compatibility-level": "ssl_compatibility_level_old",
					},
				},
			},
			scwlb.SSLCompatibilityLevelSslCompatibilityLevelOld,
			false,
		},
		{
			"with invalid level",
			&v1.Service{
				ObjectMeta: metav1.ObjectMeta{
					Annotations: map[string]string{
						"service.beta.kubernetes.io/scw-loadbalancer-ssl-compatibility-level": "invalid_level",
					},
				},
			},
			"",
			true,
		},
	}

	for _, tt := range matrix {
		t.Run(tt.name, func(t *testing.T) {
			got, err := getSSLCompatibilityLevel(tt.service)
			if tt.wantErr != (err != nil) {
				t.Errorf("got error: %s, expected: %v", err, tt.wantErr)
				return
			}

			if got != tt.want {
				t.Errorf("want: %v, got: %v", tt.want, got)
			}
		})
	}
}

func TestGetFlexibleIPTypes(t *testing.T) {
	matrix := []struct {
		name     string
		service  *v1.Service
		wantIPv4 bool
		wantIPv6 bool
		wantErr  bool
	}{
		{
			"with no annotation",
			&v1.Service{
				ObjectMeta: metav1.ObjectMeta{
					Annotations: map[string]string{},
				},
			},
			true,
			false,
			false,
		},
		{
			"with ipv4",
			&v1.Service{
				ObjectMeta: metav1.ObjectMeta{
					Annotations: map[string]string{
						"service.beta.kubernetes.io/scw-loadbalancer-flexible-ip-types": "ipv4",
					},
				},
			},
			true,
			false,
			false,
		},
		{
			"with ipv6 only (unsupported)",
			&v1.Service{
				ObjectMeta: metav1.ObjectMeta{
					Annotations: map[string]string{
						"service.beta.kubernetes.io/scw-loadbalancer-flexible-ip-types": "ipv6",
					},
				},
			},
			false,
			false,
			true,
		},
		{
			"with ipv4,ipv6",
			&v1.Service{
				ObjectMeta: metav1.ObjectMeta{
					Annotations: map[string]string{
						"service.beta.kubernetes.io/scw-loadbalancer-flexible-ip-types": "ipv4,ipv6",
					},
				},
			},
			true,
			true,
			false,
		},
		{
			"with spaces and uppercase values",
			&v1.Service{
				ObjectMeta: metav1.ObjectMeta{
					Annotations: map[string]string{
						"service.beta.kubernetes.io/scw-loadbalancer-flexible-ip-types": "IPV4, IPV6",
					},
				},
			},
			true,
			true,
			false,
		},
		{
			"with invalid value",
			&v1.Service{
				ObjectMeta: metav1.ObjectMeta{
					Annotations: map[string]string{
						"service.beta.kubernetes.io/scw-loadbalancer-flexible-ip-types": "invalid",
					},
				},
			},
			false,
			false,
			true,
		},
	}

	for _, tt := range matrix {
		t.Run(tt.name, func(t *testing.T) {
			gotIPv4, gotIPv6, err := getFlexibleIPTypes(tt.service)
			if tt.wantErr != (err != nil) {
				t.Errorf("got error: %s, expected: %v", err, tt.wantErr)
				return
			}

			if gotIPv4 != tt.wantIPv4 || gotIPv6 != tt.wantIPv6 {
				t.Errorf("want: (%v, %v), got: (%v, %v)", tt.wantIPv4, tt.wantIPv6, gotIPv4, gotIPv6)
			}
		})
	}
}

func Test_ipMode(t *testing.T) {
	type args struct {
		service *v1.Service
	}
	tests := []struct {
		name    string
		args    args
		want    *v1.LoadBalancerIPMode
		wantErr bool
	}{
		{
			name: "no ports",
			args: args{
				service: newFakeService(),
			},
			want: ptr.To(v1.LoadBalancerIPModeVIP),
		},
		{
			name: "no proxy protocol",
			args: args{
				service: &v1.Service{
					Spec: v1.ServiceSpec{
						Ports: []v1.ServicePort{
							{
								Port:       80,
								TargetPort: intstr.FromInt(80),
								NodePort:   30000,
							},
							{
								Port:       443,
								TargetPort: intstr.FromInt(443),
								NodePort:   30001,
							},
						},
					},
				},
			},
			want: ptr.To(v1.LoadBalancerIPModeVIP),
		},
		{
			name: "proxy protocol on one port only",
			args: args{
				service: &v1.Service{
					ObjectMeta: metav1.ObjectMeta{
						Labels: map[string]string{
							serviceAnnotationLoadBalancerProxyProtocolV2: "80",
						},
					},
					Spec: v1.ServiceSpec{
						Ports: []v1.ServicePort{
							{
								Port:       80,
								TargetPort: intstr.FromInt(80),
								NodePort:   30000,
							},
							{
								Port:       443,
								TargetPort: intstr.FromInt(443),
								NodePort:   30001,
							},
						},
					},
				},
			},
			want: ptr.To(v1.LoadBalancerIPModeVIP),
		},
		{
			name: "proxy protocol on all ports",
			args: args{
				service: &v1.Service{
					ObjectMeta: metav1.ObjectMeta{
						Annotations: map[string]string{
							serviceAnnotationLoadBalancerProxyProtocolV2: "true",
						},
					},
					Spec: v1.ServiceSpec{
						Ports: []v1.ServicePort{
							{
								Port:       80,
								TargetPort: intstr.FromInt(80),
								NodePort:   30000,
							},
							{
								Port:       443,
								TargetPort: intstr.FromInt(443),
								NodePort:   30001,
							},
						},
					},
				},
			},
			want: ptr.To(v1.LoadBalancerIPModeProxy),
		},
		{
			name: "proxy protocol on all ports, overriden by annotation",
			args: args{
				service: &v1.Service{
					ObjectMeta: metav1.ObjectMeta{
						Annotations: map[string]string{
							serviceAnnotationLoadBalancerProxyProtocolV2: "true",
							serviceAnnotationLoadBalancerIPMode:          string(v1.LoadBalancerIPModeVIP),
						},
					},
					Spec: v1.ServiceSpec{
						Ports: []v1.ServicePort{
							{
								Port:       80,
								TargetPort: intstr.FromInt(80),
								NodePort:   30000,
							},
							{
								Port:       443,
								TargetPort: intstr.FromInt(443),
								NodePort:   30001,
							},
						},
					},
				},
			},
			want: ptr.To(v1.LoadBalancerIPModeVIP),
		},
	}
	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			got, err := ipMode(tt.args.service)
			if (err != nil) != tt.wantErr {
				t.Errorf("ipMode() error = %v, wantErr %v", err, tt.wantErr)
				return
			}
			if !reflect.DeepEqual(got, tt.want) {
				t.Errorf("ipMode() = %v, want %v", got, tt.want)
			}
		})
	}
}

func TestGetHealthCheckFromService(t *testing.T) {
	testCases := []struct {
		name            string
		service         *v1.Service
		port            int32
		wantEnabled     bool
		wantErr         bool
		wantErrContains string
	}{
		{
			name: "annotation not set",
			service: &v1.Service{
				ObjectMeta: metav1.ObjectMeta{
					Annotations: map[string]string{},
				},
			},
			port:        80,
			wantEnabled: false,
			wantErr:     false,
		},
		{
			name: "annotation set to true",
			service: &v1.Service{
				ObjectMeta: metav1.ObjectMeta{
					Annotations: map[string]string{
						serviceAnnotationLoadBalancerHealthCheckFromService: "true",
					},
				},
			},
			port:        80,
			wantEnabled: true,
			wantErr:     false,
		},
		{
			name: "annotation set to false",
			service: &v1.Service{
				ObjectMeta: metav1.ObjectMeta{
					Annotations: map[string]string{
						serviceAnnotationLoadBalancerHealthCheckFromService: "false",
					},
				},
			},
			port:        80,
			wantEnabled: false,
			wantErr:     false,
		},
		{
			name: "annotation set to * (all ports)",
			service: &v1.Service{
				ObjectMeta: metav1.ObjectMeta{
					Annotations: map[string]string{
						serviceAnnotationLoadBalancerHealthCheckFromService: "*",
					},
				},
			},
			port:        443,
			wantEnabled: true,
			wantErr:     false,
		},
		{
			name: "annotation set to specific port - match",
			service: &v1.Service{
				ObjectMeta: metav1.ObjectMeta{
					Annotations: map[string]string{
						serviceAnnotationLoadBalancerHealthCheckFromService: "80",
					},
				},
			},
			port:        80,
			wantEnabled: true,
			wantErr:     false,
		},
		{
			name: "annotation set to specific port - no match",
			service: &v1.Service{
				ObjectMeta: metav1.ObjectMeta{
					Annotations: map[string]string{
						serviceAnnotationLoadBalancerHealthCheckFromService: "80",
					},
				},
			},
			port:        443,
			wantEnabled: false,
			wantErr:     false,
		},
		{
			name: "annotation set to comma-separated ports - match first",
			service: &v1.Service{
				ObjectMeta: metav1.ObjectMeta{
					Annotations: map[string]string{
						serviceAnnotationLoadBalancerHealthCheckFromService: "80,443",
					},
				},
			},
			port:        80,
			wantEnabled: true,
			wantErr:     false,
		},
		{
			name: "annotation set to comma-separated ports - match second",
			service: &v1.Service{
				ObjectMeta: metav1.ObjectMeta{
					Annotations: map[string]string{
						serviceAnnotationLoadBalancerHealthCheckFromService: "80,443",
					},
				},
			},
			port:        443,
			wantEnabled: true,
			wantErr:     false,
		},
		{
			name: "annotation set to comma-separated ports - no match",
			service: &v1.Service{
				ObjectMeta: metav1.ObjectMeta{
					Annotations: map[string]string{
						serviceAnnotationLoadBalancerHealthCheckFromService: "80,443",
					},
				},
			},
			port:        8080,
			wantEnabled: false,
			wantErr:     false,
		},
		{
			name: "annotation with invalid value",
			service: &v1.Service{
				ObjectMeta: metav1.ObjectMeta{
					Annotations: map[string]string{
						serviceAnnotationLoadBalancerHealthCheckFromService: "invalid",
					},
				},
			},
			port:            80,
			wantEnabled:     false,
			wantErr:         true,
			wantErrContains: "invalid health check annotation",
		},
		{
			name: "annotation with negative port",
			service: &v1.Service{
				ObjectMeta: metav1.ObjectMeta{
					Annotations: map[string]string{
						serviceAnnotationLoadBalancerHealthCheckFromService: "-1",
					},
				},
			},
			port:            80,
			wantEnabled:     false,
			wantErr:         true,
			wantErrContains: "outside valid range",
		},
		{
			name: "annotation with port 0",
			service: &v1.Service{
				ObjectMeta: metav1.ObjectMeta{
					Annotations: map[string]string{
						serviceAnnotationLoadBalancerHealthCheckFromService: "0",
					},
				},
			},
			port:            80,
			wantEnabled:     false,
			wantErr:         true,
			wantErrContains: "outside valid range",
		},
		{
			name: "annotation with port > 65535",
			service: &v1.Service{
				ObjectMeta: metav1.ObjectMeta{
					Annotations: map[string]string{
						serviceAnnotationLoadBalancerHealthCheckFromService: "99999",
					},
				},
			},
			port:            80,
			wantEnabled:     false,
			wantErr:         true,
			wantErrContains: "outside valid range",
		},
		{
			name: "annotation with mixed valid and invalid ports",
			service: &v1.Service{
				ObjectMeta: metav1.ObjectMeta{
					Annotations: map[string]string{
						serviceAnnotationLoadBalancerHealthCheckFromService: "80,-1,443",
					},
				},
			},
			port:            443,
			wantEnabled:     false,
			wantErr:         true,
			wantErrContains: "outside valid range",
		},
	}

	for _, tc := range testCases {
		t.Run(tc.name, func(t *testing.T) {
			// Set healthCheckNodePort to test annotation parsing
			tc.service.Spec.HealthCheckNodePort = 30100

			hc, err := getNativeHealthCheck(tc.service, tc.port)

			// Check error cases
			if (err != nil) != tc.wantErr {
				t.Errorf("getNativeHealthCheck() error = %v, wantErr %v", err, tc.wantErr)
				return
			}

			if tc.wantErr && err != nil && tc.wantErrContains != "" {
				if !strings.Contains(err.Error(), tc.wantErrContains) {
					t.Errorf("getNativeHealthCheck() error = %q, want error containing %q", err.Error(), tc.wantErrContains)
				}
			}

			// Check native health check is enabled/disabled as expected
			isEnabled := (hc != nil)
			if isEnabled != tc.wantEnabled {
				t.Errorf("getNativeHealthCheck() returned healthCheck = %v (enabled=%v), want enabled=%v", hc, isEnabled, tc.wantEnabled)
			}
		})
	}
}

func TestServicePortToBackendWithHealthCheckFromService(t *testing.T) {
	const nonDefaultHealthCheckDelay = "2s"
	const nonDefaultHealthCheckTimeout = "2s"
	const nonDefaultHealthCheckMaxRetries = "2"
	const nonDefaultHealthCheckTransientCheckDelay = "2s"

	testCases := []struct {
		name            string
		service         *v1.Service
		port            v1.ServicePort
		wantNativeHC    bool
		wantHealthPort  int32
		wantErr         bool
		wantErrContains string
	}{
		{
			name: "native health check enabled",
			service: &v1.Service{
				ObjectMeta: metav1.ObjectMeta{
					UID: "test-uid",
					Annotations: map[string]string{
						serviceAnnotationLoadBalancerHealthCheckFromService: "true",
					},
				},
				Spec: v1.ServiceSpec{
					HealthCheckNodePort: 30100,
					Ports: []v1.ServicePort{
						{Port: 80, NodePort: 30000},
					},
				},
			},
			port: v1.ServicePort{
				Port:     80,
				NodePort: 30000,
			},
			wantNativeHC:   true,
			wantHealthPort: 30100,
		},
		{
			name: "native health check disabled - uses classic",
			service: &v1.Service{
				ObjectMeta: metav1.ObjectMeta{
					UID: "test-uid",
					Annotations: map[string]string{
						serviceAnnotationLoadBalancerHealthCheckType:    "http",
						serviceAnnotationLoadBalancerHealthCheckHTTPURI: "/custom",
					},
				},
				Spec: v1.ServiceSpec{
					HealthCheckNodePort: 30100,
					Ports: []v1.ServicePort{
						{Port: 80, NodePort: 30000},
					},
				},
			},
			port: v1.ServicePort{
				Port:     80,
				NodePort: 30000,
			},
			wantNativeHC:   false,
			wantHealthPort: 30000, // uses NodePort
		},
		{
			name: "native enabled but healthCheckNodePort is 0 - falls back to classic",
			service: &v1.Service{
				ObjectMeta: metav1.ObjectMeta{
					UID: "test-uid",
					Annotations: map[string]string{
						serviceAnnotationLoadBalancerHealthCheckFromService: "true",
						serviceAnnotationLoadBalancerHealthCheckType:        "tcp",
					},
				},
				Spec: v1.ServiceSpec{
					HealthCheckNodePort: 0,
					Ports: []v1.ServicePort{
						{Port: 80, NodePort: 30000},
					},
				},
			},
			port: v1.ServicePort{
				Port:     80,
				NodePort: 30000,
			},
			wantNativeHC:   false,
			wantHealthPort: 30000,
		},
		{
			name: "invalid healthCheckNodePort - negative",
			service: &v1.Service{
				ObjectMeta: metav1.ObjectMeta{
					UID: "test-uid",
					Annotations: map[string]string{
						serviceAnnotationLoadBalancerHealthCheckFromService: "true",
					},
				},
				Spec: v1.ServiceSpec{
					HealthCheckNodePort: -1,
					Ports: []v1.ServicePort{
						{Port: 80, NodePort: 30000},
					},
				},
			},
			port: v1.ServicePort{
				Port:     80,
				NodePort: 30000,
			},
			wantErr:         true,
			wantErrContains: "invalid healthCheckNodePort",
		},
		{
			name: "invalid healthCheckNodePort - too high",
			service: &v1.Service{
				ObjectMeta: metav1.ObjectMeta{
					UID: "test-uid",
					Annotations: map[string]string{
						serviceAnnotationLoadBalancerHealthCheckFromService: "true",
					},
				},
				Spec: v1.ServiceSpec{
					HealthCheckNodePort: 99999,
					Ports: []v1.ServicePort{
						{Port: 80, NodePort: 30000},
					},
				},
			},
			port: v1.ServicePort{
				Port:     80,
				NodePort: 30000,
			},
			wantErr:         true,
			wantErrContains: "invalid healthCheckNodePort",
		},
		{
			name: "native health check enabled - keep health check config",
			service: &v1.Service{
				ObjectMeta: metav1.ObjectMeta{
					UID: "test-uid",
					Annotations: map[string]string{
						serviceAnnotationLoadBalancerHealthCheckFromService:    "true",
						serviceAnnotationLoadBalancerHealthCheckDelay:          nonDefaultHealthCheckDelay,
						serviceAnnotationLoadBalancerHealthCheckTimeout:        nonDefaultHealthCheckTimeout,
						serviceAnnotationLoadBalancerHealthCheckMaxRetries:     nonDefaultHealthCheckMaxRetries,
						serviceAnnotationLoadBalancerHealthTransientCheckDelay: nonDefaultHealthCheckTransientCheckDelay,
					},
				},
				Spec: v1.ServiceSpec{
					HealthCheckNodePort: 30100,
					Ports: []v1.ServicePort{
						{Port: 80, NodePort: 30000},
					},
				},
			},
			port: v1.ServicePort{
				Port:     80,
				NodePort: 30000,
			},
			wantNativeHC:   true,
			wantHealthPort: 30100,
		},
	}

	for _, tc := range testCases {
		t.Run(tc.name, func(t *testing.T) {
			backend, err := servicePortToBackend(tc.service, &scwlb.LB{ID: "test-lb"}, tc.port, []string{"10.0.0.1"})

			// Check error cases
			if tc.wantErr {
				if err == nil {
					t.Fatal("Expected error but got nil")
				}
				if tc.wantErrContains != "" && !strings.Contains(err.Error(), tc.wantErrContains) {
					t.Errorf("Expected error containing %q, got %q", tc.wantErrContains, err.Error())
				}
				return
			}

			// Check success cases
			if err != nil {
				t.Fatalf("servicePortToBackend() error = %v", err)
			}

			if backend == nil {
				t.Fatal("servicePortToBackend() returned nil backend")
			}

			if backend.HealthCheck == nil {
				t.Fatal("backend.HealthCheck is nil")
			}

			// Verify health check port
			if backend.HealthCheck.Port != tc.wantHealthPort {
				t.Errorf("HealthCheck.Port = %v, want %v", backend.HealthCheck.Port, tc.wantHealthPort)
			}

			// Verify native health check configuration
			if tc.wantNativeHC {
				if backend.HealthCheck.HTTPConfig == nil {
					t.Error("Expected HTTPConfig for native health check, got nil")
				} else {
					wantHTTPConfig := &scwlb.HealthCheckHTTPConfig{
						Method: "GET",
						Code:   scw.Int32Ptr(200),
						URI:    "/healthz",
					}
					if !reflect.DeepEqual(backend.HealthCheck.HTTPConfig, wantHTTPConfig) {
						t.Errorf("HealthCheck.HTTPConfig = %v, want %v", backend.HealthCheck.HTTPConfig, wantHTTPConfig)
					}
					notAlteredDelay, err := getHealthCheckDelay(tc.service)
					if err != nil {
						t.Errorf("error getting health check delay %q", err.Error())
					}
					if *backend.HealthCheck.CheckDelay != notAlteredDelay {
						t.Errorf("HealthCheck.CheckDelay = %v, want %v", backend.HealthCheck.CheckDelay, notAlteredDelay)
					}
					notAlteredTimeout, err := getHealthCheckTimeout(tc.service)
					if err != nil {
						t.Errorf("error getting health check timeout %q", err.Error())
					}
					if *backend.HealthCheck.CheckTimeout != notAlteredTimeout {
						t.Errorf("HealthCheck.CheckTimeout = %v, want %v", backend.HealthCheck.CheckTimeout, notAlteredTimeout)
					}
					notAlteredMaxRetries, err := getHealthCheckMaxRetries(tc.service)
					if err != nil {
						t.Errorf("error getting health check maxRetries %q", err.Error())
					}
					if !reflect.DeepEqual(backend.HealthCheck.CheckMaxRetries, notAlteredMaxRetries) {
						t.Errorf("HealthCheck.CheckMaxRetries = %v, want %v", backend.HealthCheck.CheckMaxRetries, notAlteredMaxRetries)
					}
					notAlteredTranscientCheckDelay, err := getHealthCheckTransientCheckDelay(tc.service)
					if err != nil {
						t.Errorf("error getting health check transcientCheckDelay %q", err.Error())
					}
					if !reflect.DeepEqual(backend.HealthCheck.TransientCheckDelay, notAlteredTranscientCheckDelay) {
						t.Errorf("HealthCheck.CheckMaxRetries = %v, want %v", backend.HealthCheck.TransientCheckDelay, notAlteredTranscientCheckDelay)
					}
					if tc.wantNativeHC {
						if backend.HealthCheck.CheckSendProxy {
							t.Errorf("HealthCheck.CheckSendProxy should be false when native kubernetes health check is used")
						}
					}
				}
			}

			// Exactly one health check config must be set
			configs := []struct {
				name string
				set  bool
			}{
				{"HTTPConfig", backend.HealthCheck.HTTPConfig != nil},
				{"HTTPSConfig", backend.HealthCheck.HTTPSConfig != nil},
				{"TCPConfig", backend.HealthCheck.TCPConfig != nil},
				{"MysqlConfig", backend.HealthCheck.MysqlConfig != nil},
				{"PgsqlConfig", backend.HealthCheck.PgsqlConfig != nil},
				{"RedisConfig", backend.HealthCheck.RedisConfig != nil},
				{"LdapConfig", backend.HealthCheck.LdapConfig != nil},
			}

			var setConfigs []string
			for _, cfg := range configs {
				if cfg.set {
					setConfigs = append(setConfigs, cfg.name)
				}
			}

			if len(setConfigs) != 1 {
				t.Errorf("Expected exactly 1 health check config to be set, got %d: %v", len(setConfigs), setConfigs)
			}
		})
	}
}

func TestServiceToLB_UDPPortsIgnored(t *testing.T) {
	service := &v1.Service{
		ObjectMeta: metav1.ObjectMeta{
			UID:         "test-uid",
			Annotations: map[string]string{},
		},
		Spec: v1.ServiceSpec{
			Ports: []v1.ServicePort{
				{Port: 80, NodePort: 30080, Protocol: v1.ProtocolTCP},
				{Port: 53, NodePort: 30053, Protocol: v1.ProtocolUDP},
			},
		},
	}

	frontends, backends, err := serviceToLB(service, &scwlb.LB{ID: "test-lb"}, []string{"10.0.0.1"})
	if err != nil {
		t.Fatalf("serviceToLB() error = %v", err)
	}

	if _, ok := frontends[80]; !ok {
		t.Error("expected frontend for TCP port 80")
	}
	if _, ok := frontends[53]; ok {
		t.Error("unexpected frontend for UDP port 53")
	}

	if _, ok := backends[30080]; !ok {
		t.Error("expected backend for TCP nodePort 30080")
	}
	if _, ok := backends[30053]; ok {
		t.Error("unexpected backend for UDP nodePort 30053")
	}

	if len(frontends) != 1 {
		t.Errorf("expected 1 frontend, got %d", len(frontends))
	}
	if len(backends) != 1 {
		t.Errorf("expected 1 backend, got %d", len(backends))
	}
}

func Test_getLoadBalancerID(t *testing.T) {
	const lbUUID = "11111111-1111-1111-1111-11111111111a"

	tests := []struct {
		name       string
		annotation *string
		wantZone   scw.Zone
		wantID     string
		wantErr    error
	}{
		{name: "missing annotation", wantErr: errLoadBalancerInvalidAnnotation},
		{name: "zone and uuid", annotation: ptr.To("fr-par-1/" + lbUUID), wantZone: scw.ZoneFrPar1, wantID: lbUUID},
		{name: "region and uuid", annotation: ptr.To("fr-par/" + lbUUID), wantZone: scw.ZoneFrPar1, wantID: lbUUID},
		{name: "uppercase", annotation: ptr.To("FR-PAR-2/11111111-1111-1111-1111-11111111111A"), wantZone: scw.ZoneFrPar2, wantID: lbUUID},
		{name: "not a uuid", annotation: ptr.To("fr-par-1/fake-lb-id"), wantErr: errLoadBalancerInvalidLoadBalancerID},
		{name: "missing zone", annotation: ptr.To(lbUUID), wantErr: errLoadBalancerInvalidLoadBalancerID},
		{name: "empty", annotation: ptr.To(""), wantErr: errLoadBalancerInvalidLoadBalancerID},
		{name: "too many parts", annotation: ptr.To("fr-par-1/" + lbUUID + "/x"), wantErr: errLoadBalancerInvalidLoadBalancerID},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			svc := &v1.Service{ObjectMeta: metav1.ObjectMeta{Annotations: map[string]string{}}}
			if tt.annotation != nil {
				svc.Annotations[serviceAnnotationLoadBalancerID] = *tt.annotation
			}

			zone, id, err := getLoadBalancerID(svc)
			if tt.wantErr != nil {
				if !errors.Is(err, tt.wantErr) {
					t.Fatalf("expected error %v, got %v", tt.wantErr, err)
				}
				return
			}
			if err != nil {
				t.Fatalf("unexpected error: %v", err)
			}
			if zone != tt.wantZone || id != tt.wantID {
				t.Errorf("got %s/%s, want %s/%s", zone, id, tt.wantZone, tt.wantID)
			}
		})
	}
}

// An invalid load balancer ID can never match an existing load balancer:
//   - cleanup (GetLoadBalancer + EnsureLoadBalancerDeleted) must succeed, otherwise the
//     finalizer is never removed and the service controller keeps retrying the deletion of
//     its cached copy of the service, blocking a service recreated with the same name;
//   - EnsureLoadBalancer must return a clear error and must not create a load balancer.
func TestInvalidLoadBalancerID(t *testing.T) {
	for _, externallyManaged := range []string{"false", "true"} {
		t.Run("externally-managed="+externallyManaged, func(t *testing.T) {
			// api is nil: any call to the Scaleway API panics and fails the test.
			l := &loadbalancers{}

			svc := &v1.Service{
				ObjectMeta: metav1.ObjectMeta{
					Name:      "demo-nginx",
					Namespace: "default",
					Annotations: map[string]string{
						serviceAnnotationLoadBalancerID:                "fr-par-1/fake-lb-id",
						serviceAnnotationLoadBalancerExternallyManaged: externallyManaged,
					},
				},
				Spec: v1.ServiceSpec{Type: v1.ServiceTypeLoadBalancer},
			}

			status, exists, err := l.GetLoadBalancer(context.Background(), "", svc)
			if err != nil || exists || status != nil {
				t.Errorf("GetLoadBalancer: got (%v, %v, %v), want (nil, false, nil)", status, exists, err)
			}

			if err := l.EnsureLoadBalancerDeleted(context.Background(), "", svc); err != nil {
				t.Errorf("EnsureLoadBalancerDeleted: unexpected error: %v", err)
			}

			if _, err := l.EnsureLoadBalancer(context.Background(), "", svc, nil); !errors.Is(err, errLoadBalancerInvalidLoadBalancerID) {
				t.Errorf("EnsureLoadBalancer: expected %v, got %v", errLoadBalancerInvalidLoadBalancerID, err)
			}
		})
	}
}
