// Package v1beta1 contains the input type for this Function
// +kubebuilder:object:generate=true
// +groupName=template.fn.crossplane.io
// +versionName=v1beta1
package v1beta1

import (
	"github.com/crossplane/crossplane-runtime/v2/apis/common"
	metav1 "k8s.io/apimachinery/pkg/apis/meta/v1"
)

// This isn't a custom resource, in the sense that we never install its CRD.
// It is a KRM-like object, so we generate a CRD to describe its schema.

// TODO: Add your input type here! It doesn't need to be called 'Input', you can
// rename it to anything you like.

type InputSpec struct {

	// Version is the Kubernetes Version
	Version string `json:"version"`

	// ProviderConfigRef is a reference to the provider config
	ProviderConfigRef *common.ProviderConfigReference `json:"providerConfigRef,omitempty"`
}

// EKSCluster a high level API for managing AWS EKS Clusters.
// +kubebuilder:object:root=true
// +kubebuilder:storageversion
// +kubebuilder:resource:categories=crossplane
type Input struct {
	metav1.TypeMeta   `json:",inline"`
	metav1.ObjectMeta `json:"metadata,omitempty"`

	// Example is an example field. Replace it with whatever input you need. :)
	Spec InputSpec `json:"spec"`
}
