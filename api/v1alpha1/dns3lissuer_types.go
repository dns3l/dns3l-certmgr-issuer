/*
Copyright 2026.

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
	issuerlib "github.com/cert-manager/issuer-lib/api/v1alpha1"

	metav1 "k8s.io/apimachinery/pkg/apis/meta/v1"
	"k8s.io/apimachinery/pkg/runtime"
)

// IssuerSpec defines the desired state of DNS3LIssuer
type IssuerSpec struct {
	// URL is the URL of the DNS3L service to be used by the issuer.
	// +required
	// +kubebuilder:validation:Required
	// +kubebuilder:validation:Format=uri
	URL string `json:"url"`

	// CAID is the CAID to be used by the issuer.
	// +required
	// +kubebuilder:validation:Required
	CAID string `json:"caid,omitempty"`

	// Authz defines the authorization configuration for the issuer.
	// +optional
	Auth *AuthConfig `json:"auth,omitempty"`
}

// AuthConfig defines the authorization configuration for the issuer.
type AuthConfig struct {
	OAuth2 *OAuth2Config `json:"oauth2,omitempty"`
}

// OAuth2GrantType is one of the OAuth2 grant types.
type OAuth2GrantType string

const (
	OAuthGrantTypeClientCredentials OAuth2GrantType = "client_credentials"
	OAuthGrantTypePassword          OAuth2GrantType = "password"
)

// OAuth2AuthStyle is one of the OAuth2 authentication styles. Corresponds
// to the AuthStyle field of golang.org/x/oauth2.Config.
type OAuth2AuthStyle string

const (
	OAuthAuthStyleAutoDetect OAuth2AuthStyle = "auto"
	OAuthAuthStyleInParams   OAuth2AuthStyle = "in_params"
	OAuthAuthStyleInHeader   OAuth2AuthStyle = "in_header"
)

type OAuth2Config struct {
	// GrantType defines the OAuth2 grant type to be used for authentication.
	// +required
	// +kubebuilder:validation:Required
	// +kubebuilder:validation:Enum=client_credentials;password
	GrantType OAuth2GrantType `json:"grantType,omitempty"`

	// TokenURL is the URL of the OAuth2 token endpoint.
	// +required
	// +kubebuilder:validation:Required
	// +kubebuilder:validation:Format=uri
	TokenURL string `json:"tokenURL,omitempty"`

	// Secret is a reference to a secret containing the OAuth2 client secret.
	// +required
	// +kubebuilder:validation:Required
	Secret string `json:"secret,omitempty"`

	// SecretNamespace is the namespace of the secret containing the OAuth2 client secret.
	// Only needed for [ClusterIssuer]
	// +optional
	SecretNamespace string `json:"secretNamespace,omitempty"`

	// Scopes is a list of OAuth2 scopes to be used.
	// +optional
	Scopes []string `json:"scopes,omitempty"`

	// AuthStyle defines the OAuth2 authentication style to be used.
	// +optional
	// +kubebuilder:validation:Enum=auto;in_params;in_header
	AuthStyle OAuth2AuthStyle `json:"authStyle,omitempty"`
}

// +kubebuilder:printcolumn:name="Ready",type="string",JSONPath=".status.conditions[?(@.type==\"Ready\")].status"
// +kubebuilder:printcolumn:name="Reason",type="string",JSONPath=".status.conditions[?(@.type==\"Ready\")].reason"
// +kubebuilder:printcolumn:name="Message",type="string",JSONPath=".status.conditions[?(@.type==\"Ready\")].message"
// +kubebuilder:printcolumn:name="LastTransition",type="string",type="date",JSONPath=".status.conditions[?(@.type==\"Ready\")].lastTransitionTime"
// +kubebuilder:printcolumn:name="ObservedGeneration",type="integer",JSONPath=".status.conditions[?(@.type==\"Ready\")].observedGeneration"
// +kubebuilder:printcolumn:name="Generation",type="integer",JSONPath=".metadata.generation"
// +kubebuilder:printcolumn:name="Age",type="date",JSONPath=".metadata.creationTimestamp"
// +kubebuilder:object:root=true
// +kubebuilder:subresource:status

// Issuer is the Schema for the dns3lissuers API
type Issuer struct {
	metav1.TypeMeta `json:",inline"`

	// metadata is a standard object metadata
	// +optional
	metav1.ObjectMeta `json:"metadata,omitzero"`

	// spec defines the desired state of DNS3LIssuer
	// +required
	Spec IssuerSpec `json:"spec"`

	// status defines the observed state of DNS3LIssuer
	// +optional
	Status issuerlib.IssuerStatus `json:"status,omitzero"`
}

func (i *Issuer) GetConditions() []metav1.Condition {
	return i.Status.Conditions
}

func (i *Issuer) GetIssuerTypeIdentifier() string {
	return "issuer.dns3l-issuer.dns3l.github.io"
}

// +kubebuilder:object:root=true

// IssuerList contains a list of DNS3LIssuer
type IssuerList struct {
	metav1.TypeMeta `json:",inline"`
	metav1.ListMeta `json:"metadata,omitzero"`
	Items           []Issuer `json:"items"`
}

func init() {
	SchemeBuilder.Register(func(s *runtime.Scheme) error {
		s.AddKnownTypes(SchemeGroupVersion, &Issuer{}, &IssuerList{})
		return nil
	})
}
