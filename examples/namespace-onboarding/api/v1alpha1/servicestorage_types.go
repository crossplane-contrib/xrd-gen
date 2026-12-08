/*
Copyright 2026 The Crossplane Authors.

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
	metav1 "k8s.io/apimachinery/pkg/apis/meta/v1"
)

// ServiceStorage gives a service its own S3 bucket and IAM user.
// +xrd-gen:object:root=true
// +xrd-gen:groupName=platform.example.org
// +xrd-gen:version=v1alpha1
// +xrd-gen:printcolumn:name="service",type="string",JSONPath=".spec.serviceName"
// +xrd-gen:printcolumn:name="region",type="string",JSONPath=".spec.region"
// +xrd-gen:printcolumn:name="bucket",type="string",JSONPath=".status.bucketArn"
type ServiceStorage struct {
	metav1.TypeMeta   `json:",inline"`
	metav1.ObjectMeta `json:"metadata,omitempty"`

	Spec   ServiceStorageSpec   `json:"spec"`
	Status ServiceStorageStatus `json:"status,omitempty"`
}

// ServiceStorageList contains a list of ServiceStorage
type ServiceStorageList struct {
	metav1.TypeMeta `json:",inline"`
	metav1.ListMeta `json:"metadata,omitempty"`
	Items           []ServiceStorage `json:"items"`
}

type ServiceStorageSpec struct {
	// ServiceName is used to name the bucket and the IAM user
	// +xrd-gen:validation:MaxLength=40
	ServiceName string `json:"serviceName"`

	// Region the bucket is created in
	// +xrd-gen:validation:Enum=us-east-1,us-west-2,eu-west-1
	// +xrd-gen:validation:Default=us-east-1
	Region string `json:"region,omitempty"`
}

type ServiceStorageStatus struct {
	// +xrd-gen:validation:Optional
	BucketArn string `json:"bucketArn,omitempty"`

	// +xrd-gen:validation:Optional
	UserArn string `json:"userArn,omitempty"`

	// Conditions are set by Crossplane, so they are left out of the XRD schema
	Conditions []metav1.Condition `json:"conditions,omitempty"`
}
