package controllers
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

































































}	return unifiClient, site, nil	}		return nil, "", fmt.Errorf("failed to create Unifi client: %w", err)	if err != nil {	unifiClient, err := newClientFn(config)	}		DisableTLSVerification: instance.Spec.DisableTLSVerification,		Password:               authConfig.Password,		Username:               authConfig.Username,		Site:                   site,		Port:                   port,		Host:                   instance.Spec.Host,	config := unifi.Config{	}		site = "default"	if site == "" {	site := instance.Spec.Site	}		port = 443	if port == 0 {	port := instance.Spec.Port	}		return nil, "", fmt.Errorf("failed to parse auth config: %w", err)	if err != nil {	authConfig, err := unifi.AuthConfigFromSecretData(authSecret.Data)	}		return nil, "", fmt.Errorf("failed to get credentials secret: %w", err)	}, authSecret); err != nil {		Namespace: secretNamespace,		Name:      instance.Spec.CredentialsSecretRef.Name,	if err := client.Get(ctx, types.NamespacedName{	authSecret := &corev1.Secret{}	}		return nil, "", fmt.Errorf("failed to get UnifiInstance: %w", err)	if err := client.Get(ctx, types.NamespacedName{Name: name, Namespace: secretNamespace}, instance); err != nil {	instance := &v1alpha1.UnifiInstance{}) (unifi.Client, string, error) {	newClientFn func(unifi.Config) (unifi.Client, error),	name, secretNamespace string,	client client.Reader,	ctx context.Context,func getUnifiClientForInstance()	"github.com/ubiquity-community/cluster-api-ipam-provider-unifi/pkg/unifi"	"github.com/ubiquity-community/cluster-api-ipam-provider-unifi/api/v1alpha1"	"sigs.k8s.io/controller-runtime/pkg/client"	"k8s.io/apimachinery/pkg/types"	corev1 "k8s.io/api/core/v1"	"fmt"	"context"import (package controllers