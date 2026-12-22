/*
Copyright The ILM Authors.

SPDX-License-Identifier: Apache-2.0
*/

// Package manifest — deps.go fetches upstream-operator install manifests from
// pinned release URLs at install time and applies them through the Applier.
// Nothing is vendored: a version bump is a one-line URL/constant change here.
package manifest

import (
	"context"
	"fmt"
	"time"

	rbacv1 "k8s.io/api/rbac/v1"
	metav1 "k8s.io/apimachinery/pkg/apis/meta/v1"
	"k8s.io/apimachinery/pkg/apis/meta/v1/unstructured"
	ctrlclient "sigs.k8s.io/controller-runtime/pkg/client"

	"github.com/OmniTrustILM/cli/internal/capabilities"
)

// Pinned upstream versions. Bumping a dependency is a one-line change here plus
// the matching URL below; no manifests are vendored, so nothing goes stale.
const (
	versionCertManager      = "v1.20.2"
	versionCNPG             = "1.29.1"
	versionRabbitMQ         = "v2.21.0"
	versionRabbitMQTopology = "v1.19.2"
	versionKeycloak         = "26.8.1"
)

// Pinned upstream source URLs, kept next to the versions they encode.
const (
	urlCertManager = "https://github.com/cert-manager/cert-manager/releases/download/v1.20.2/cert-manager.yaml"

	urlCNPG = "https://github.com/cloudnative-pg/cloudnative-pg/releases/download/v1.29.1/cnpg-1.29.1.yaml"

	urlRabbitMQCluster  = "https://github.com/rabbitmq/cluster-operator/releases/download/v2.21.0/cluster-operator.yml"
	urlRabbitMQTopology = "https://github.com/rabbitmq/messaging-topology-operator/releases/download/v1.19.2/messaging-topology-operator-with-certmanager.yaml"

	keycloakBase           = "https://raw.githubusercontent.com/keycloak/keycloak-k8s-resources/" + versionKeycloak + "/kubernetes/cluster-wide"
	urlKeycloakCRDOIDC     = keycloakBase + "/keycloakoidcclients.k8s.keycloak.org-v1.yml"
	urlKeycloakCRDSAML     = keycloakBase + "/keycloaksamlclients.k8s.keycloak.org-v1.yml"
	urlKeycloakCRDKeycloak = keycloakBase + "/keycloaks.k8s.keycloak.org-v1.yml"
	urlKeycloakCRDRealm    = keycloakBase + "/keycloakrealmimports.k8s.keycloak.org-v1.yml"
	urlKeycloakResources   = keycloakBase + "/kubernetes.yml"
)

// Use the original installation namespace for both fresh installs and upgrades.
const keycloakNamespace = "keycloak"

var keycloakURLs = []string{
	urlKeycloakCRDOIDC, urlKeycloakCRDRealm, urlKeycloakCRDKeycloak, urlKeycloakCRDSAML, urlKeycloakResources,
}

// Object kinds referenced across builders (deduped for consistency and to keep
// string literals in one place).
const (
	kindDeployment         = "Deployment"
	kindServiceAccount     = "ServiceAccount"
	kindRoleBinding        = "RoleBinding"
	kindClusterRole        = "ClusterRole"
	kindClusterRoleBinding = "ClusterRoleBinding"
	kindNamespace          = "Namespace"
	kindCRD                = "CustomResourceDefinition"
	kindCatalogSource      = "CatalogSource"

	apiCore = "v1"

	groupApps = "apps"

	// Unstructured object keys the builders assemble manifests from.
	keyAPIVersion = "apiVersion"
	keyName       = "name"
	keyKind       = "kind"
	keyMetadata   = "metadata"
	keyNamespace  = "namespace"
	keySpec       = "spec"

	keycloakOperatorSA = "keycloak-operator"
)

// depFetch is the fetch seam. It defaults to the package-level Fetch and is
// overridden in tests to serve canned manifests without network access.
var depFetch = Fetch

// SetDepFetchForTest overrides the dependency-manifest fetch seam with fn and
// returns a restore function. It exists so tests in dependent packages can
// exercise InstallDeps hermetically without network access; production code
// must not call it.
func SetDepFetchForTest(fn func(ctx context.Context, ref string) ([]byte, error)) (restore func()) {
	prev := depFetch
	depFetch = fn
	return func() { depFetch = prev }
}

// depSpec describes one installable dependency: its enum value, pinned version,
// the URLs it reads, and the builder that turns fetched bytes into an ordered
// (crds, controller) object split for ApplyOrdered.
type depSpec struct {
	dep     capabilities.Dep
	version string
	urls    []string
	build   func(ctx context.Context) (crds, controller []*unstructured.Unstructured, err error)
}

// installableDeps lists the deps the CLI can install, in deterministic order.
// DepGatewayAPI and DepServiceMonitor are detection-only and are absent here;
// InstallDeps returns an error if asked to install either.
var installableDeps = []depSpec{
	{capabilities.DepCertManager, versionCertManager, []string{urlCertManager}, buildCertManager},
	{capabilities.DepCNPG, versionCNPG, []string{urlCNPG}, buildCNPG},
	{capabilities.DepRabbitMQ, versionRabbitMQ, []string{urlRabbitMQCluster, urlRabbitMQTopology}, buildRabbitMQ},
	{capabilities.DepKeycloak, versionKeycloak, keycloakURLs, buildKeycloak},
}

// fetchSplit fetches one URL and splits it into unstructured objects, wrapping
// any error with the URL for actionable diagnostics.
func fetchSplit(ctx context.Context, url string) ([]*unstructured.Unstructured, error) {
	raw, err := depFetch(ctx, url)
	if err != nil {
		return nil, fmt.Errorf("fetch %s: %w", url, err)
	}
	objs, err := Split(raw)
	if err != nil {
		return nil, fmt.Errorf("parse %s: %w", url, err)
	}
	return objs, nil
}

// buildCertManager fetches the single cert-manager release manifest. It carries
// its own CRDs, so ApplyOrdered separates them from the rest.
func buildCertManager(ctx context.Context) (crds, controller []*unstructured.Unstructured, err error) {
	objs, err := fetchSplit(ctx, urlCertManager)
	if err != nil {
		return nil, nil, err
	}
	crds, controller = partitionCRDs(objs)
	return crds, controller, nil
}

// buildCNPG fetches the single CNPG release manifest. Its CRDs are large and
// rely on server-side apply, which the Applier already uses.
func buildCNPG(ctx context.Context) (crds, controller []*unstructured.Unstructured, err error) {
	objs, err := fetchSplit(ctx, urlCNPG)
	if err != nil {
		return nil, nil, err
	}
	crds, controller = partitionCRDs(objs)
	return crds, controller, nil
}

// buildRabbitMQ fetches the cluster-operator manifest first, then the
// messaging-topology-operator manifest, and applies the combined set. The
// topology operator depends on cert-manager, which the user installs first.
func buildRabbitMQ(ctx context.Context) (crds, controller []*unstructured.Unstructured, err error) {
	cluster, err := fetchSplit(ctx, urlRabbitMQCluster)
	if err != nil {
		return nil, nil, err
	}
	topology, err := fetchSplit(ctx, urlRabbitMQTopology)
	if err != nil {
		return nil, nil, err
	}
	crds, controller = partitionCRDs(append(cluster, topology...))
	return crds, controller, nil
}

// partitionCRDs splits objects into CustomResourceDefinitions and everything
// else, preserving order within each group so ApplyOrdered can install CRDs
// first and wait for them to become Established.
func partitionCRDs(objs []*unstructured.Unstructured) (crds, rest []*unstructured.Unstructured) {
	for _, o := range objs {
		if o.GetKind() == kindCRD {
			crds = append(crds, o)
			continue
		}
		rest = append(rest, o)
	}
	return crds, rest
}

// buildKeycloak follows the upstream cluster-wide kustomization. The operator
// already watches all namespaces and ships the corresponding RBAC.
func buildKeycloak(ctx context.Context) (crds, controller []*unstructured.Unstructured, err error) {
	var all []*unstructured.Unstructured
	for _, url := range keycloakURLs {
		objs, err := fetchSplit(ctx, url)
		if err != nil {
			return nil, nil, err
		}
		all = append(all, objs...)
	}
	defaultKeycloakNamespace(all)
	crds, controller = partitionCRDs(all)
	for _, o := range controller {
		if o.GetKind() == kindDeployment && o.GetName() == keycloakOperatorSA && o.GetNamespace() == keycloakNamespace {
			return append([]*unstructured.Unstructured{newKeycloakNamespace()}, crds...), controller, nil
		}
	}
	return nil, nil, fmt.Errorf("keycloak: expected Deployment %s/%s not found in version %s", keycloakNamespace, keycloakOperatorSA, versionKeycloak)
}

// newKeycloakNamespace constructs the keycloak Namespace object.
func newKeycloakNamespace() *unstructured.Unstructured {
	return &unstructured.Unstructured{Object: map[string]any{
		keyAPIVersion: apiCore,
		keyKind:       kindNamespace,
		keyMetadata:   map[string]any{keyName: keycloakNamespace},
	}}
}

// The upstream NamespaceTransformer also fills ServiceAccount subjects, even
// inside cluster-scoped bindings. Only default fields omitted by the manifest.
func defaultKeycloakNamespace(objs []*unstructured.Unstructured) {
	for _, o := range objs {
		if !isClusterScoped(o.GetKind()) && o.GetNamespace() == "" {
			o.SetNamespace(keycloakNamespace)
		}
		if o.GetKind() != kindRoleBinding && o.GetKind() != kindClusterRoleBinding {
			continue
		}
		subjects, _ := o.Object["subjects"].([]any)
		for _, raw := range subjects {
			subject, _ := raw.(map[string]any)
			if subject[keyKind] == kindServiceAccount && (subject[keyNamespace] == nil || subject[keyNamespace] == "") {
				subject[keyNamespace] = keycloakNamespace
			}
		}
	}
}

// isClusterScoped reports whether a kind is applied without a namespace.
func isClusterScoped(kind string) bool {
	switch kind {
	case kindCRD, kindClusterRole, kindClusterRoleBinding, kindNamespace:
		return true
	default:
		return false
	}
}

// InstallDeps applies the selected upstream operators through the supplied
// Applier, fetching each dependency's pinned manifests at install time. When
// only is empty every installable dep is applied, in deterministic order
// (cert-manager, cnpg, rabbitmq, keycloak). When only is non-empty, only the
// named subset is applied (still in deterministic order, deduped). An unknown
// or detection-only dep in only returns an error before any fetch or apply is
// attempted.
func InstallDeps(ctx context.Context, a *Applier, only []capabilities.Dep) (ApplyResult, error) {
	selected, err := selectDeps(only)
	if err != nil {
		return ApplyResult{}, err
	}

	var res ApplyResult
	for _, s := range selected {
		crds, controller, berr := s.build(ctx)
		if berr != nil {
			return res, fmt.Errorf("install %s: %w", s.dep, berr)
		}
		r, aerr := a.ApplyOrdered(ctx, crds, controller)
		res.merge(r)
		if aerr != nil {
			return res, fmt.Errorf("install %s: apply failed: %w", s.dep, aerr)
		}
		if s.dep == capabilities.DepKeycloak && a.DryRun == DryRunNone {
			if err := a.retireKeycloakGrants(ctx); err != nil {
				return res, fmt.Errorf("install keycloak: %w", err)
			}
		}
	}
	return res, nil
}

// Only remove the four grants created by older installers. Missing grants are
// normal on fresh installs and when retrying a partially completed upgrade.
func (a *Applier) retireKeycloakGrants(ctx context.Context) error {
	key := ctrlclient.ObjectKey{Namespace: keycloakNamespace, Name: keycloakOperatorSA}
	if err := a.waitForDeployment(ctx, key, 5*time.Minute, keycloakRolloutComplete); err != nil {
		return fmt.Errorf("waiting for deployment %s to roll out before removing legacy grants: %w", key, err)
	}
	const legacyRole = "keycloak-operator-allns-role"
	for _, name := range []string{"keycloak-operator-allns-controller", "keycloak-operator-allns-realmimport", legacyRole} {
		binding := &rbacv1.ClusterRoleBinding{ObjectMeta: metav1.ObjectMeta{Name: name}}
		if err := ctrlclient.IgnoreNotFound(a.Client.Typed.Delete(ctx, binding)); err != nil {
			return fmt.Errorf("delete legacy ClusterRoleBinding %s: %w", name, err)
		}
	}
	role := &rbacv1.ClusterRole{ObjectMeta: metav1.ObjectMeta{Name: legacyRole}}
	if err := ctrlclient.IgnoreNotFound(a.Client.Typed.Delete(ctx, role)); err != nil {
		return fmt.Errorf("delete legacy ClusterRole %s: %w", legacyRole, err)
	}
	return nil
}

// selectDeps resolves the requested subset against installableDeps, returning
// an error for an unknown or detection-only dep before any fetch/apply happens.
func selectDeps(only []capabilities.Dep) ([]depSpec, error) {
	if len(only) == 0 {
		return installableDeps, nil
	}
	known := make(map[capabilities.Dep]bool, len(installableDeps))
	for _, s := range installableDeps {
		known[s.dep] = true
	}
	wanted := make(map[capabilities.Dep]bool, len(only))
	for _, d := range only {
		if !known[d] {
			return nil, fmt.Errorf("dependency %q is detection-only and cannot be installed by the CLI", d)
		}
		wanted[d] = true
	}
	var selected []depSpec
	for _, s := range installableDeps {
		if wanted[s.dep] {
			selected = append(selected, s)
		}
	}
	return selected, nil
}
