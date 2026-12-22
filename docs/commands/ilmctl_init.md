## ilmctl init

Install the ILM operator

### Synopsis

Install the ILM operator using the manifest method (CRDs-first ordered server-side apply) or the OLM method (CatalogSource, OperatorGroup, Subscription). With no source flag the latest published operator release is installed; release manifests are verified against the release checksums before anything is applied. Use --dry-run=client|server to render the resolved objects without applying (GitOps).

```
ilmctl init [flags]
```

### Options

```
      --catalog-image string            OLM catalog image override (method=olm)
      --channel string                  OLM subscription channel (method=olm) (default "stable")
      --create-namespace[=true|false]   create the operator namespace if absent
      --dry-run string                  dry-run mode: client|server (omit to apply)
      --force-conflicts[=true|false]    force server-side apply on field-ownership conflict
      --from-source string              local operator checkout path (development only)
  -h, --help[=true|false]               help for init
      --manifest string                 explicit manifest file or URL
      --method string                   install method: manifest|olm (default "manifest")
  -n, --namespace string                operator namespace (default "ilm-operator-system")
      --ref string                      git commit, tag, or branch to read committed manifests from
      --timeout duration                wait timeout (used with --wait) (default 5m0s)
      --version string                  operator release tag to install (default: the latest published release)
      --wait[=true|false]               wait for the applied Deployments to become Available (ignored with --dry-run)
      --with-deps[=true|false]          also install pinned upstream dependencies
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

* [ilmctl](ilmctl.md)	 - ilmctl — manage ILM on Kubernetes

###### Auto generated by spf13/cobra
