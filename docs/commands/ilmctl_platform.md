## ilmctl platform

Inspect ILM Platform instances

### Options

```
  -h, --help[=true|false]   help for platform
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
  -n, --namespace string                           If present, the namespace scope for this CLI request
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
* [ilmctl platform apply](ilmctl_platform_apply.md)	 - Apply a Platform CR from a file (server-side apply)
* [ilmctl platform credentials](ilmctl_platform_credentials.md)	 - Show first-admin credential references (never generates)
* [ilmctl platform delete](ilmctl_platform_delete.md)	 - Delete a Platform
* [ilmctl platform describe](ilmctl_platform_describe.md)	 - Spec summary, conditions, child resources, events and resolved endpoints
* [ilmctl platform edit](ilmctl_platform_edit.md)	 - Edit a Platform CR in $EDITOR and apply the result
* [ilmctl platform events](ilmctl_platform_events.md)	 - Show recent events for a Platform and its children
* [ilmctl platform generate](ilmctl_platform_generate.md)	 - Scaffold a Platform CR
* [ilmctl platform get](ilmctl_platform_get.md)	 - List or get Platform instances (wide: phase, version, ready, age)
* [ilmctl platform logs](ilmctl_platform_logs.md)	 - Tail a Platform component's logs
* [ilmctl platform migrate](ilmctl_platform_migrate.md)	 - Convert a Helm values.yaml into a Platform CR scaffold
* [ilmctl platform status](ilmctl_platform_status.md)	 - Show one Platform's phase, state and condition summary
* [ilmctl platform upgrade](ilmctl_platform_upgrade.md)	 - Upgrade a Platform to a newer version (forward-only)
* [ilmctl platform wait](ilmctl_platform_wait.md)	 - Block until a Platform reaches a condition or phase

###### Auto generated by spf13/cobra
