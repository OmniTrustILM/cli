## ilmctl platform generate

Scaffold a Platform CR

### Synopsis

Scaffold a Platform custom resource. A --profile seeds defaults (minimal|external|managed-ha); any explicit flag always overrides the profile, and the effective values are echoed as YAML comments. Use --apply to server-side apply directly, or --dry-run=server to validate against the cluster's CEL rules; --apply is refused while the output still holds placeholders.

```
ilmctl platform generate [flags]
```

### Options

```
      --apply[=true|false]             Server-side apply the generated CR (field manager ilmctl)
      --broker-type string             Broker type: rabbitmq|servicebus
      --db-mode string                 Database mode: external|managed
      --deletion-policy string         Deletion policy: Retain|Delete
      --dry-run string                 Dry-run mode for --apply: none|client|server (server runs CEL validation) (default "none")
      --edge string                    Edge type: ingress|gatewayAPI
      --force-conflicts[=true|false]   Force-apply on field-manager conflicts
      --ha[=true|false]                Enable the high-availability profile
  -h, --help[=true|false]              help for generate
      --host string                    Public FQDN for the platform edge (sets common.hostName)
      --interactive[=true|false]       Run an interactive TTY wizard
      --keycloak-mode string           Keycloak mode: none|external|managed (none omits spec.keycloak)
      --messaging-mode string          Messaging mode: external|managed
      --name string                    Platform resource name (required)
  -n, --namespace string               Target namespace
      --network-policy[=true|false]    Render default-deny NetworkPolicies (default true)
      --profile string                 Profile: minimal|external|managed-ha (default "external")
      --provisioning-mode string       Provisioning mode: external|deploy
      --tls-source string              TLS source: internal|letsEncrypt|issuerRef|secret
      --version string                 Platform version bundle (default: the operator's default version)
```

### Options inherited from parent commands

```
      --allow-missing-template-keys[=true|false]   If true, ignore any errors in templates when a field or map key is missing in the template. Only applies to golang and jsonpath output formats. (default true)
      --as string                                  Username to impersonate for the operation. User could be a regular user or a service account in a namespace.
      --as-group stringArray                       Group to impersonate for the operation, this flag can be repeated to specify multiple groups.
      --as-uid string                              UID to impersonate for the operation.
      --as-user-extra stringArray                  User extras to impersonate for the operation, this flag can be repeated to specify multiple values for the same key.
      --cache-dir string                           Default cache directory (default "$HOME/.kube/cache")
      --certificate-authority string               Path to a cert file for the certificate authority
      --client-certificate string                  Path to a client certificate file for TLS
      --client-key string                          Path to a client key file for TLS
      --cluster string                             The name of the kubeconfig cluster to use
      --color[=true|false]                         Force colored output even when not a TTY.
      --context string                             The name of the kubeconfig context to use
      --disable-compression[=true|false]           If true, opt-out of response compression for all requests to the server
      --ilmconfig string                           Path to the ilmctl context file (reserved for the ILM Core layer; overrides $ILMCONFIG).
      --insecure-skip-tls-verify[=true|false]      If true, the server's certificate will not be checked for validity. This will make your HTTPS connections insecure
      --kubeconfig string                          Path to the kubeconfig file to use for CLI requests.
      --no-color[=true|false]                      Disable colored output.
  -o, --output string                              Output format. One of: (json, yaml, kyaml, name, go-template, go-template-file, template, templatefile, jsonpath, jsonpath-as-json, jsonpath-file).
      --proxy-url string                           Proxy URL to use for requests to the API server
      --request-timeout string                     The length of time to wait before giving up on a single server request. Non-zero values should contain a corresponding time unit (e.g. 1s, 2m, 3h). A value of zero means don't timeout requests. (default "0")
  -s, --server string                              The address and port of the Kubernetes API server
      --show-managed-fields[=true|false]           If true, keep the managedFields when printing objects in JSON or YAML format.
      --template string                            Template string or path to template file to use when -o=go-template, -o=go-template-file. The template format is golang templates [http://golang.org/pkg/text/template/#pkg-overview].
      --tls-server-name string                     Server name to use for server certificate validation. If it is not provided, the hostname used to contact the server is used
      --token string                               Bearer token for authentication to the API server
      --user string                                The name of the kubeconfig user to use
```

### SEE ALSO

* [ilmctl platform](ilmctl_platform.md)	 - Inspect ILM Platform instances

###### Auto generated by spf13/cobra
