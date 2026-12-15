# Configure Auth

If auth is enabled on the DNS3L server, the dns3l-certmgr-issuer needs to be configured with the correct credentials to be able to create certificates. The following authentication methods are supported:

  - OAuth2


## OAuth2 Config

With `spec.auth.oauth2` the dns3l-certmgr-issuer can be configured to use OAuth2 authentication. The following fields are supported:


| Field | Description | Required | Supported Values |
|-------|-------------|----------|------------------|
| `grantType` | The OAuth2 grant type | yes | `client_credentials`, `password`|
| `tokenURL` | The URL to retrieve the OAuth2 token | yes | any valid URL |
| `secret` | The secret containing the OAuth2 credentials | yes | - |
| `secretNamespace` | The namespace of the secret containing the OAuth2 credentials. Only required for ClusterIssuers. If not provided uses namespace of Issuer | no | - |
| `scopes` | The OAuth2 scopes to request | no | - |
| `authStyle` | The OAuth2 authentication style | no | `auto`, `in_header`, `in_params` |


`secret` is a reference to a Kubernetes secret containing the OAuth2 credentials. Depending on the `grantType`, the secret must contain different keys.

**Example**:

```yaml
apiVersion: dns3l.github.io/v1alpha1
kind: Issuer
metadata:
  name: dns3l-example
spec:
  caid: example-ca
  url: https://dns3l.example.com/api/v1
  auth:
    oauth2:
      grantType: client_credentials
      tokenURL: https://auth.example.com/auth/token
      secret: dns3l-example-oauth2
      scopes: [openid, email, groups]
```

### Client Credentials Grant

To use the `client_credentials` grant type, the secret must contain the following keys:

| Key | Description |
|-----|-------------|
| `client_id` | The OAuth2 client ID |
| `client_secret` | The OAuth2 client secret |


**Example**:

```yaml
apiVersion: v1
kind: Secret
metadata:
  name: dns3l-example-oauth2
type: Opaque
stringData:
  client_id: my-client-id
  client_secret: my-client-secret
```

### Password Grant

To use the `password` grant type, the secret must contain the following keys:

| Key | Description |
|-----|-------------|
| `client_id` | The OAuth2 client ID |
| `client_secret` | The OAuth2 client secret. (not required if the client is public) |
| `username` | The OAuth2 username |
| `password` | The OAuth2 password |


**Example**:

```yaml
apiVersion: v1
kind: Secret
metadata:
  name: dns3l-example-oauth2
type: Opaque
stringData:
    client_id: my-client-id
    client_secret: my-client-secret
    username: my-username
    password: my-password
```

**Example for [dns3l/auth](github.com/dns3l/auth)**

```yaml
apiVersion: dns3l.github.io/v1alpha1
kind: Issuer
metadata:
  name: dns3l-example
spec:
  caid: example-ca
  url: https://dns3l.example.com/api/v1
  auth:
    oauth2:
      grantType: password
      tokenURL: https://auth.example.com/auth/token
      secret: dns3l-example-oauth2
      scopes: [openid, email, groups, profile, audience:server:client_id:dns3ld]
```

```yaml
apiVersion: v1
kind: Secret
metadata:
  name: dns3l-example-oauth2
type: Opaque
stringData:
    client_id: dns3l-api-pub 
    username: my-username
    password: my-password
```
