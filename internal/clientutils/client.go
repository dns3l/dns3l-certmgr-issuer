package clientutils

import (
	"net/http"
	"net/url"

	k8sclient "sigs.k8s.io/controller-runtime/pkg/client"

	dns3lissuerapi "github.com/dns3l/dns3l-certmgr-issuer/api/v1alpha1"
	dns3lclient "github.com/dns3l/dns3l-go/client"
)

func ClientFromIssuer(spec *dns3lissuerapi.IssuerSpec, client k8sclient.Client, namespace string) (dns3lclient.Client, error) {
	dns3lURL, err := url.Parse(spec.URL)
	if err != nil {
		return nil, err
	}

	if spec.Auth == nil {
		return dns3lclient.NewUnauthenticated(dns3lURL, http.DefaultClient), nil
	}

	if config := spec.Auth.OAuth2; config != nil {
		client, err := NewOAuthClientFactory(client).ClientFromConfig(config, namespace)
		if err != nil {
			return nil, err
		}
		// Note that this client will use the OAuth2 client retrieved
		// from the config, which will take care of setting and refreshing
		// the access token as needed.
		return dns3lclient.NewUnauthenticated(dns3lURL, client), nil
	}

	return dns3lclient.NewUnauthenticated(dns3lURL, http.DefaultClient), nil
}
