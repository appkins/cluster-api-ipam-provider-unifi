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

const (
	// AuthenticationFailedReason is used when authentication to Unifi controller fails
	AuthenticationFailedReason = "AuthenticationFailed"
	// ConnectionFailedReason is used when connection to Unifi controller fails
	ConnectionFailedReason = "ConnectionFailed"
	// ConfigurationValidReason is used when the configuration is valid
	ConfigurationValidReason = "ConfigurationValid"
	// NetworkNotFoundReason is used when the specified network is not found
	NetworkNotFoundReason = "NetworkNotFound"
)

// UnifiInstanceSpec defines the desired state of UnifiInstance
type UnifiInstanceSpec struct {
	// Host is the Unifi controller hostname or IP address
	// +kubebuilder:validation:Required
	Host string `json:"host"`

	// Port is the Unifi controller port (default: 443)
	// +optional
	// +kubebuilder:default=443
	Port int `json:"port,omitempty"`

	// Site is the Unifi site name (default: "default")
	// +optional
	// +kubebuilder:default="default"
	Site string `json:"site,omitempty"`

	// DisableTLSVerification allows connections to Unifi controllers with self-signed certificates
	// +optional
	DisableTLSVerification bool `json:"disableTLSVerification,omitempty"`

	// CredentialsSecretRef is a reference to a secret containing the Unifi credentials
	// The secret should contain "username" and "password" keys
	// +kubebuilder:validation:Required
	CredentialsSecretRef corev1.LocalObjectReference `json:"credentialsSecretRef"`

	// DefaultNetworkName is the default network name to use for IP allocation
	// +optional
	DefaultNetworkName string `json:"defaultNetworkName,omitempty"`
}

// UnifiInstanceStatus defines the observed state of UnifiInstance
type UnifiInstanceStatus struct {
	// Conditions defines current state of the UnifiInstance.
	// +optional
	Conditions []metav1.Condition `json:"conditions,omitempty"`
}

// +kubebuilder:object:root=true
// +kubebuilder:subresource:status
// +kubebuilder:resource:categories=cluster-api
// +kubebuilder:printcolumn:name="Host",type="string",JSONPath=".spec.host",description="Unifi controller host"
// +kubebuilder:printcolumn:name="Site",type="string",JSONPath=".spec.site",description="Unifi site name"
// +kubebuilder:printcolumn:name="Ready",type="string",JSONPath=".status.conditions[?(@.type=='Ready')].status"

// UnifiInstance is the Schema for the unifiinstances API
type UnifiInstance struct {
	metav1.TypeMeta   `json:",inline"`
	metav1.ObjectMeta `json:"metadata,omitempty"`

	Spec   UnifiInstanceSpec   `json:"spec,omitempty"`
	Status UnifiInstanceStatus `json:"status,omitempty"`
}

// +kubebuilder:object:root=true

// UnifiInstanceList contains a list of UnifiInstance
type UnifiInstanceList struct {
	metav1.TypeMeta `json:",inline"`
	metav1.ListMeta `json:"metadata,omitempty"`
	Items           []UnifiInstance `json:"items"`
}

// GetConditions gets the conditions.
func (u *UnifiInstance) GetConditions() []metav1.Condition {
	return u.Status.Conditions
}

// SetConditions sets the conditions.
func (u *UnifiInstance) SetConditions(conditions []metav1.Condition) {
	u.Status.Conditions = conditions
}

func init() {
	SchemeBuilder.Register(&UnifiInstance{}, &UnifiInstanceList{})
}