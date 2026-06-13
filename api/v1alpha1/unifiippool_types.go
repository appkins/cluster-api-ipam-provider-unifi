/*
Copyright 2025.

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

package v1alpha1

import (
	corev1 "k8s.io/api/core/v1"
	metav1 "k8s.io/apimachinery/pkg/apis/meta/v1"
)

// Subnet defines a subnet to allocate from
type Subnet struct {
	// CIDR is the subnet in CIDR notation
	// +kubebuilder:validation:Required
	CIDR string `json:"cidr"`

	// Gateway is the gateway IP address for the subnet
	// +optional
	Gateway string `json:"gateway,omitempty"`

	// ExcludedAddresses is a list of IP addresses or ranges to exclude from allocation
	// +optional
	ExcludedAddresses []string `json:"excludedAddresses,omitempty"`
}

// UnifiIPPoolSpec defines the desired state of UnifiIPPool
type UnifiIPPoolSpec struct {
	// InstanceRef is a reference to the UnifiInstance to use
	// +kubebuilder:validation:Required
	InstanceRef corev1.LocalObjectReference `json:"instanceRef"`

	// NetworkName is the Unifi network name to allocate IPs from
	// If not specified, the default network from the UnifiInstance will be used
	// +optional
	NetworkName string `json:"networkName,omitempty"`

	// Subnets is a list of subnets to allocate from
	// +kubebuilder:validation:Required
	// +kubebuilder:validation:MinItems=1
	Subnets []Subnet `json:"subnets"`

	// DNSServers is a list of DNS servers to configure for allocated IPs
	// +optional
	DNSServers []string `json:"dnsServers,omitempty"`

	// DNSSearchDomain is the DNS search domain for allocated IPs
	// +optional
	DNSSearchDomain string `json:"dnsSearchDomain,omitempty"`
}

// UnifiIPPoolStatus defines the observed state of UnifiIPPool
type UnifiIPPoolStatus struct {
	// Conditions defines current state of the UnifiIPPool.
	// +optional
	Conditions []metav1.Condition `json:"conditions,omitempty"`
}

// +kubebuilder:object:root=true
// +kubebuilder:subresource:status
// +kubebuilder:resource:categories=cluster-api
// +kubebuilder:printcolumn:name="Network",type="string",JSONPath=".spec.networkName",description="Unifi network name"
// +kubebuilder:printcolumn:name="Subnets",type="string",JSONPath=".spec.subnets[*].cidr",description="Subnet CIDRs"
// +kubebuilder:printcolumn:name="Ready",type="string",JSONPath=".status.conditions[?(@.type=='Ready')].status"

// UnifiIPPool is the Schema for the unifiippools API
type UnifiIPPool struct {
	metav1.TypeMeta   `json:",inline"`
	metav1.ObjectMeta `json:"metadata,omitempty"`

	Spec   UnifiIPPoolSpec   `json:"spec,omitempty"`
	Status UnifiIPPoolStatus `json:"status,omitempty"`
}

// +kubebuilder:object:root=true

// UnifiIPPoolList contains a list of UnifiIPPool
type UnifiIPPoolList struct {
	metav1.TypeMeta `json:",inline"`
	metav1.ListMeta `json:"metadata,omitempty"`
	Items           []UnifiIPPool `json:"items"`
}

// GetConditions gets the conditions.
func (u *UnifiIPPool) GetConditions() []metav1.Condition {
	return u.Status.Conditions
}

// SetConditions sets the conditions.
func (u *UnifiIPPool) SetConditions(conditions []metav1.Condition) {
	u.Status.Conditions = conditions
}

func init() {
	SchemeBuilder.Register(&UnifiIPPool{}, &UnifiIPPoolList{})
}
