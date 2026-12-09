package clientutils

import (
	"context"
	"errors"
	"net/http"

	corev1 "k8s.io/api/core/v1"
	k8sclient "sigs.k8s.io/controller-runtime/pkg/client"

	dns3lissuerapi "github.com/dns3l/dns3l-certmgr-issuer/api/v1alpha1"
	"golang.org/x/oauth2"
	"golang.org/x/oauth2/clientcredentials"
)

const (
	ParamClientID         = "client_id"
	ParamNameClientSecret = "client_secret"
	ParamNameUsername     = "username"
	ParamNamePassword     = "password"
)

type OAuthClientFactory struct {
	client k8sclient.Client
}

func NewOAuthClientFactory(client k8sclient.Client) *OAuthClientFactory {
	return &OAuthClientFactory{
		client: client,
	}
}

func (o *OAuthClientFactory) ClientFromConfig(config *dns3lissuerapi.OAuth2Config, issuerNamespace string) (*http.Client, error) {
	if config == nil {
		return nil, errors.New("OAuth2Config is nil")
	}

	if config.SecretNamespace == "" && issuerNamespace == "" {
		return nil, errors.New("issuer namespace is empty and SecretNamespace is not set")
	}

	switch config.GrantType {
	case dns3lissuerapi.OAuthGrantTypeClientCredentials:
		return o.clientCredentialsClient(config, issuerNamespace)
	case dns3lissuerapi.OAuthGrantTypePassword:
		return o.passwordClient(config, issuerNamespace)
	default:
		return nil, errors.New("unsupported OAuth2 grant type: " + string(config.GrantType))
	}
}

func (o *OAuthClientFactory) clientCredentialsClient(config *dns3lissuerapi.OAuth2Config, issuerNamespace string) (*http.Client, error) {

	var secret corev1.Secret
	err := o.client.Get(context.Background(), k8sclient.ObjectKey{
		Name:      config.Secret,
		Namespace: secretNamespaceElseIssuerNamespace(config.SecretNamespace, issuerNamespace),
	}, &secret)
	if err != nil {
		return nil, err
	}

	oauthConfig := &clientcredentials.Config{
		ClientID:     string(secret.Data[ParamClientID]),
		ClientSecret: string(secret.Data[ParamNameClientSecret]),
		TokenURL:     config.TokenURL,
		Scopes:       config.Scopes,
		AuthStyle:    authStyle(config.AuthStyle),
	}

	return oauthConfig.Client(context.Background()), nil
}

func (o *OAuthClientFactory) passwordClient(config *dns3lissuerapi.OAuth2Config, issuerNamespace string) (*http.Client, error) {

	var secret corev1.Secret
	err := o.client.Get(context.Background(), k8sclient.ObjectKey{
		Name:      config.Secret,
		Namespace: secretNamespaceElseIssuerNamespace(config.SecretNamespace, issuerNamespace),
	}, &secret)
	if err != nil {
		return nil, err
	}

	oauthConfig := &oauth2.Config{
		ClientID:     string(secret.Data[ParamClientID]),
		ClientSecret: string(secret.Data[ParamNameClientSecret]),
		Scopes:       config.Scopes,
		Endpoint: oauth2.Endpoint{
			TokenURL:  config.TokenURL,
			AuthStyle: authStyle(config.AuthStyle),
		},
	}

	token, err := oauthConfig.PasswordCredentialsToken(
		context.Background(),
		string(secret.Data[ParamNameUsername]),
		string(secret.Data[ParamNamePassword]),
	)
	if err != nil {
		return nil, err
	}

	return oauthConfig.Client(context.Background(), token), nil
}

func secretNamespaceElseIssuerNamespace(secretNamespace, issuerNamespace string) string {
	if secretNamespace != "" {
		return secretNamespace
	}
	return issuerNamespace
}

func authStyle(style dns3lissuerapi.OAuth2AuthStyle) oauth2.AuthStyle {
	switch style {
	case dns3lissuerapi.OAuthAuthStyleAutoDetect:
		return oauth2.AuthStyleAutoDetect
	case dns3lissuerapi.OAuthAuthStyleInParams:
		return oauth2.AuthStyleInParams
	case dns3lissuerapi.OAuthAuthStyleInHeader:
		return oauth2.AuthStyleInHeader
	default:
		return oauth2.AuthStyleAutoDetect
	}
}
