/*
Copyright The ILM Authors.

SPDX-License-Identifier: Apache-2.0
*/

package manifest

import (
	"context"
	"fmt"
	"strings"
	"testing"
	"time"

	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"
	appsv1 "k8s.io/api/apps/v1"
	rbacv1 "k8s.io/api/rbac/v1"
	apierrors "k8s.io/apimachinery/pkg/api/errors"
	"k8s.io/apimachinery/pkg/apis/meta/v1/unstructured"
	"k8s.io/apimachinery/pkg/runtime"
	"k8s.io/apimachinery/pkg/runtime/schema"
	ctrlclient "sigs.k8s.io/controller-runtime/pkg/client"
	ctrlfake "sigs.k8s.io/controller-runtime/pkg/client/fake"
	"sigs.k8s.io/controller-runtime/pkg/client/interceptor"

	"github.com/OmniTrustILM/cli/internal/capabilities"
)

// cannedManifests maps each pinned URL to a minimal-but-valid YAML manifest.
// These stand in for the real upstream releases so the tests run without a
// network and can assert exactly which URLs each dep fetches.
var cannedManifests = map[string]string{
	urlCertManager: "" +
		"apiVersion: v1\nkind: Namespace\nmetadata:\n  name: cert-manager\n" +
		"---\n" +
		"apiVersion: apiextensions.k8s.io/v1\nkind: CustomResourceDefinition\nmetadata:\n  name: certificates.cert-manager.io\n" +
		"---\n" +
		"apiVersion: apps/v1\nkind: Deployment\nmetadata:\n  name: cert-manager\n  namespace: cert-manager\n",

	urlCNPG: "" +
		"apiVersion: v1\nkind: Namespace\nmetadata:\n  name: cnpg-system\n" +
		"---\n" +
		"apiVersion: apiextensions.k8s.io/v1\nkind: CustomResourceDefinition\nmetadata:\n  name: clusters.postgresql.cnpg.io\n" +
		"---\n" +
		"apiVersion: apps/v1\nkind: Deployment\nmetadata:\n  name: cnpg-controller-manager\n  namespace: cnpg-system\n",

	urlRabbitMQCluster: "" +
		"apiVersion: v1\nkind: Namespace\nmetadata:\n  name: rabbitmq-system\n" +
		"---\n" +
		"apiVersion: apiextensions.k8s.io/v1\nkind: CustomResourceDefinition\nmetadata:\n  name: rabbitmqclusters.rabbitmq.com\n" +
		"---\n" +
		"apiVersion: apps/v1\nkind: Deployment\nmetadata:\n  name: rabbitmq-cluster-operator\n  namespace: rabbitmq-system\n",

	urlRabbitMQTopology: "" +
		"apiVersion: apiextensions.k8s.io/v1\nkind: CustomResourceDefinition\nmetadata:\n  name: queues.rabbitmq.com\n" +
		"---\n" +
		"apiVersion: apps/v1\nkind: Deployment\nmetadata:\n  name: messaging-topology-operator\n  namespace: rabbitmq-system\n",

	testKeycloakBase + "keycloakoidcclients.k8s.keycloak.org-v1.yml":  keycloakCRD("keycloakoidcclients"),
	testKeycloakBase + "keycloakrealmimports.k8s.keycloak.org-v1.yml": keycloakCRD("keycloakrealmimports"),
	testKeycloakBase + "keycloaks.k8s.keycloak.org-v1.yml":            keycloakCRD("keycloaks"),
	testKeycloakBase + "keycloaksamlclients.k8s.keycloak.org-v1.yml":  keycloakCRD("keycloaksamlclients"),
	testKeycloakBase + "kubernetes.yml":                               keycloakResources(),
}

const testKeycloakBase = "https://raw.githubusercontent.com/keycloak/keycloak-k8s-resources/26.8.1/kubernetes/cluster-wide/"

func keycloakCRD(name string) string {
	return "apiVersion: apiextensions.k8s.io/v1\nkind: CustomResourceDefinition\nmetadata:\n  name: " + name + ".k8s.keycloak.org\n"
}

// Mirror the upstream namespace omissions without vendoring the release.
func keycloakResources() string {
	const subject = "subjects:\n- kind: ServiceAccount\n  name: keycloak-operator\n"
	const binding = "---\napiVersion: rbac.authorization.k8s.io/v1\nkind: ClusterRoleBinding\nmetadata:\n  name: "
	resources := "apiVersion: v1\nkind: ServiceAccount\nmetadata:\n  name: keycloak-operator\n" +
		binding + "keycloak-operator-clusterrole-binding\n" + subject + "  namespace: keycloak\n" +
		"---\napiVersion: rbac.authorization.k8s.io/v1\nkind: RoleBinding\nmetadata:\n  name: keycloak-operator-view\n" + subject
	env := ""
	for _, name := range []string{"keycloak", "keycloakrealmimport", "keycloakoidcclient", "keycloaksamlclient"} {
		resources += binding + name + "controller-cluster-role-binding\n" + subject
		env += "        - name: QUARKUS_OPERATOR_SDK_CONTROLLERS_" + strings.ToUpper(name) + "CONTROLLER_NAMESPACES\n          value: JOSDK_ALL_NAMESPACES\n"
	}
	return resources + `---
apiVersion: apps/v1
kind: Deployment
metadata:
  name: keycloak-operator
spec:
  template:
    spec:
      containers:
      - name: keycloak-operator
        image: quay.io/keycloak/keycloak-operator:26.8.1
        env:
` + env
}

// recordingFetch returns a depFetch stand-in that serves cannedManifests and
// records the URLs requested, in order.
func recordingFetch(t *testing.T) (fetch func(context.Context, string) ([]byte, error), fetched *[]string) {
	t.Helper()
	var urls []string
	f := func(_ context.Context, url string) ([]byte, error) {
		urls = append(urls, url)
		body, ok := cannedManifests[url]
		if !ok {
			return nil, fmt.Errorf("unexpected fetch URL: %s", url)
		}
		return []byte(body), nil
	}
	return f, &urls
}

// withFetch swaps depFetch for the duration of a test and restores it after.
func withFetch(t *testing.T, f func(context.Context, string) ([]byte, error)) {
	t.Helper()
	orig := depFetch
	depFetch = f
	t.Cleanup(func() { depFetch = orig })
}

func TestInstallDeps_All_FetchesPinnedURLs(t *testing.T) {
	fetch, fetched := recordingFetch(t)
	withFetch(t, fetch)

	c := testClient(t)
	a := &Applier{Client: c, FieldManager: manifestILMCtl, DryRun: DryRunClient}

	res, err := InstallDeps(context.Background(), a, nil)
	require.NoError(t, err)

	// Every pinned URL is fetched; RabbitMQ fetches BOTH of its URLs and
	// Keycloak fetches all five of its files.
	want := []string{
		urlCertManager,
		urlCNPG,
		urlRabbitMQCluster, urlRabbitMQTopology,
		testKeycloakBase + "keycloakoidcclients.k8s.keycloak.org-v1.yml",
		testKeycloakBase + "keycloakrealmimports.k8s.keycloak.org-v1.yml",
		testKeycloakBase + "keycloaks.k8s.keycloak.org-v1.yml",
		testKeycloakBase + "keycloaksamlclients.k8s.keycloak.org-v1.yml",
		testKeycloakBase + "kubernetes.yml",
	}
	assert.Equal(t, want, *fetched, "deps must fetch their exact pinned URLs in order")

	// Each dep contributed its namespace/identifying objects.
	assert.Contains(t, res.Applied, "Namespace//cert-manager (dry-run)")
	assert.Contains(t, res.Applied, "Namespace//cnpg-system (dry-run)")
	assert.Contains(t, res.Applied, "Namespace//rabbitmq-system (dry-run)")
	assert.Contains(t, res.Applied, "Namespace//keycloak (dry-run)")

	// No object is applied twice.
	seen := map[string]int{}
	for _, id := range res.Applied {
		seen[id]++
	}
	for id, n := range seen {
		assert.Equalf(t, 1, n, "object %q applied %d times (want 1)", id, n)
	}
}

func TestInstallDeps_Only_CNPG(t *testing.T) {
	fetch, fetched := recordingFetch(t)
	withFetch(t, fetch)

	c := testClient(t)
	a := &Applier{Client: c, FieldManager: manifestILMCtl, DryRun: DryRunClient}

	res, err := InstallDeps(context.Background(), a, []capabilities.Dep{capabilities.DepCNPG})
	require.NoError(t, err)

	// Only the CNPG URL is fetched.
	assert.Equal(t, []string{urlCNPG}, *fetched)

	assert.Contains(t, res.Applied, "Namespace//cnpg-system (dry-run)")
	for _, id := range res.Applied {
		assert.NotContains(t, []string{
			"Namespace//cert-manager (dry-run)",
			"Namespace//rabbitmq-system (dry-run)",
			"Namespace//keycloak (dry-run)",
		}, id, "object from non-selected dep leaked into Applied: %s", id)
	}
}

func TestInstallDeps_DetectionOnly_FetchesNothing(t *testing.T) {
	var called bool
	withFetch(t, func(context.Context, string) ([]byte, error) {
		called = true
		return nil, nil
	})

	c := testClient(t)
	a := &Applier{Client: c, FieldManager: manifestILMCtl, DryRun: DryRunClient}

	_, err := InstallDeps(context.Background(), a, []capabilities.Dep{capabilities.DepGatewayAPI})
	require.Error(t, err)
	assert.Contains(t, err.Error(), "gateway-api")
	assert.False(t, called, "detection-only dep must error before any fetch")
}

func TestInstallDeps_UnknownDep_Errors(t *testing.T) {
	var called bool
	withFetch(t, func(context.Context, string) ([]byte, error) {
		called = true
		return nil, nil
	})

	c := testClient(t)
	a := &Applier{Client: c, FieldManager: manifestILMCtl, DryRun: DryRunClient}

	_, err := InstallDeps(context.Background(), a, []capabilities.Dep{capabilities.Dep("bogus")})
	require.Error(t, err)
	assert.Contains(t, err.Error(), "bogus")
	assert.False(t, called, "unknown dep must error before any fetch")
}

func TestInstallDeps_FetchError_NamesDepAndURL(t *testing.T) {
	withFetch(t, func(_ context.Context, url string) ([]byte, error) {
		if url == urlCNPG {
			return nil, fmt.Errorf("boom")
		}
		return []byte(cannedManifests[url]), nil
	})

	c := testClient(t)
	a := &Applier{Client: c, FieldManager: manifestILMCtl, DryRun: DryRunClient}

	_, err := InstallDeps(context.Background(), a, []capabilities.Dep{capabilities.DepCNPG})
	require.Error(t, err)
	assert.Contains(t, err.Error(), "cnpg", "error must name the dep")
	assert.Contains(t, err.Error(), urlCNPG, "error must name the offending URL")
}

func TestInstallDeps_Keycloak_NamespaceEnvRBAC(t *testing.T) {
	fetch, _ := recordingFetch(t)
	withFetch(t, fetch)
	crds, controller := keycloakObjects(t)
	require.Len(t, crds, 5)
	assert.Equal(t, kindNamespace, crds[0].GetKind())
	assert.Equal(t, keycloakNamespace, crds[0].GetName())
	dep := findObj(controller, kindDeployment, keycloakOperatorSA)
	require.NotNil(t, dep)
	assert.Equal(t, keycloakNamespace, dep.GetNamespace())
	env := operatorEnvKeys(t, dep)
	require.Len(t, env, 4)
	for _, name := range []string{"keycloak", "keycloakrealmimport", "keycloakoidcclient", "keycloaksamlclient"} {
		require.NotNil(t, findObj(crds, kindCRD, name+"s.k8s.keycloak.org"))
		assert.Equal(t, "JOSDK_ALL_NAMESPACES", env["QUARKUS_OPERATOR_SDK_CONTROLLERS_"+strings.ToUpper(name)+"CONTROLLER_NAMESPACES"])
		assertBindingNamespace(t, controller, kindClusterRoleBinding, name+"controller-cluster-role-binding", "")
	}
	assertBindingNamespace(t, controller, kindClusterRoleBinding, "keycloak-operator-clusterrole-binding", "")
	assertBindingNamespace(t, controller, "RoleBinding", "keycloak-operator-view", keycloakNamespace)
	for _, obj := range controller {
		assert.NotContains(t, obj.GetName(), "keycloak-operator-allns-")
	}
}

func TestBuildKeycloak_PreservesExplicitNamespaceAndNonServiceAccounts(t *testing.T) {
	withFetch(t, fetchWithKeycloakResources(keycloakResources()+`---
apiVersion: rbac.authorization.k8s.io/v1
kind: RoleBinding
metadata: {name: mixed, namespace: other}
subjects:
- {kind: User, name: user}
- {kind: ServiceAccount, name: example, namespace: other}
- {kind: ServiceAccount, name: keycloak-operator}
`))
	_, controller := keycloakObjects(t)
	b := findObj(controller, "RoleBinding", "mixed")
	require.NotNil(t, b)
	assert.Equal(t, "other", b.GetNamespace())
	assert.Equal(t, []any{
		map[string]any{keyKind: "User", keyName: "user"},
		map[string]any{keyKind: kindServiceAccount, keyName: "example", keyNamespace: "other"},
		map[string]any{keyKind: kindServiceAccount, keyName: keycloakOperatorSA, keyNamespace: keycloakNamespace},
	}, b.Object["subjects"])
}

// keycloakObjects runs the Keycloak builder and returns its (crds, controller)
// split. Kept separate so the assertions read cleanly.
func keycloakObjects(t *testing.T) (crds, controller []*unstructured.Unstructured) {
	t.Helper()
	crds, controller, err := buildKeycloak(context.Background())
	require.NoError(t, err)
	return crds, controller
}

// findObj returns the first object of the given kind/name, or nil.
func findObj(objs []*unstructured.Unstructured, kind, name string) *unstructured.Unstructured {
	for _, o := range objs {
		if o.GetKind() == kind && o.GetName() == name {
			return o
		}
	}
	return nil
}

// operatorEnvKeys reads the env of the first container of dep into a name→value map.
func operatorEnvKeys(t *testing.T, dep *unstructured.Unstructured) map[string]string {
	t.Helper()
	containers, found, err := unstructured.NestedSlice(dep.Object, keySpec, "template", keySpec, "containers")
	require.NoError(t, err)
	require.True(t, found)
	require.NotEmpty(t, containers)

	out := map[string]string{}
	for _, cAny := range containers {
		c, ok := cAny.(map[string]any)
		require.True(t, ok)
		env, _ := c["env"].([]any)
		for _, eAny := range env {
			e, ok := eAny.(map[string]any)
			require.True(t, ok)
			out[fmt.Sprint(e["name"])] = fmt.Sprint(e["value"])
		}
	}
	return out
}

func assertBindingNamespace(t *testing.T, objs []*unstructured.Unstructured, kind, name, ns string) {
	t.Helper()
	b := findObj(objs, kind, name)
	require.NotNil(t, b, name)
	assert.Equal(t, ns, b.GetNamespace(), name)
	assert.Equal(t, []any{map[string]any{keyKind: kindServiceAccount, keyName: keycloakOperatorSA, keyNamespace: keycloakNamespace}}, b.Object["subjects"], name)
}

// TestInstallDeps_DeterministicOrder asserts the deps are applied in the fixed
// cert-manager → cnpg → rabbitmq → keycloak order regardless of the order the
// caller lists them in --only.
func TestInstallDeps_DeterministicOrder(t *testing.T) {
	fetch, fetched := recordingFetch(t)
	withFetch(t, fetch)

	c := testClient(t)
	a := &Applier{Client: c, FieldManager: manifestILMCtl, DryRun: DryRunClient}

	// Caller lists them out of order.
	_, err := InstallDeps(context.Background(), a, []capabilities.Dep{
		capabilities.DepKeycloak, capabilities.DepCertManager, capabilities.DepCNPG,
	})
	require.NoError(t, err)

	// cert-manager fetched before cnpg before keycloak's files.
	certIdx := indexOf(*fetched, urlCertManager)
	cnpgIdx := indexOf(*fetched, urlCNPG)
	keycloakIdx := indexOf(*fetched, urlKeycloakCRDKeycloak)
	require.NotEqual(t, -1, certIdx)
	require.NotEqual(t, -1, cnpgIdx)
	require.NotEqual(t, -1, keycloakIdx)
	assert.True(t, certIdx < cnpgIdx && cnpgIdx < keycloakIdx,
		"deterministic order violated: %v", *fetched)
}

func indexOf(s []string, v string) int {
	for i, x := range s {
		if x == v {
			return i
		}
	}
	return -1
}

// TestInstallDeps_DefaultsKeycloakNamespace confirms namespaced objects lacking
// a namespace are defaulted to keycloak while cluster-scoped objects are left
// untouched.
func TestInstallDeps_DefaultsKeycloakNamespace(t *testing.T) {
	fetch, _ := recordingFetch(t)
	withFetch(t, fetch)

	crds, controller := keycloakObjects(t)

	// The ServiceAccount (namespaced, published without a namespace) is defaulted.
	sa := findObj(controller, kindServiceAccount, keycloakOperatorSA)
	require.NotNil(t, sa)
	assert.Equal(t, keycloakNamespace, sa.GetNamespace())

	// CRDs stay cluster-scoped (no namespace).
	for _, c := range crds {
		if c.GetKind() == kindCRD {
			assert.Empty(t, c.GetNamespace(), "CRD %s must remain cluster-scoped", c.GetName())
		}
	}
}

// fetchWithKeycloakResources serves cannedManifests but overrides the Keycloak
// resources file with the supplied YAML, so a test can vary the operator layout.
func fetchWithKeycloakResources(resourcesYAML string) func(context.Context, string) ([]byte, error) {
	return func(_ context.Context, url string) ([]byte, error) {
		if url == urlKeycloakResources {
			return []byte(resourcesYAML), nil
		}
		body, ok := cannedManifests[url]
		if !ok {
			return nil, fmt.Errorf("unexpected fetch URL: %s", url)
		}
		return []byte(body), nil
	}
}

func TestBuildKeycloak_MissingOperatorDeployment_Errors(t *testing.T) {
	withFetch(t, fetchWithKeycloakResources(
		"apiVersion: v1\nkind: ServiceAccount\nmetadata:\n  name: keycloak-operator\n"))

	_, _, err := buildKeycloak(context.Background())
	require.Error(t, err)
	assert.Contains(t, err.Error(), "not found")
	assert.Contains(t, err.Error(), versionKeycloak)
}

func TestInstallDeps_KeycloakCleanup(t *testing.T) {
	fetch, _ := recordingFetch(t)
	withFetch(t, fetch)
	deployments := schema.GroupResource{Group: "apps", Resource: "deployments"}
	crds, controller := keycloakObjects(t)
	established := []*unstructured.Unstructured{crd("clusters.postgresql.cnpg.io", true)}
	for _, obj := range crds[1:] {
		established = append(established, crd(obj.GetName(), true))
	}
	legacy := []string{
		"ClusterRoleBinding/keycloak-operator-allns-controller",
		"ClusterRoleBinding/keycloak-operator-allns-realmimport",
		"ClusterRoleBinding/keycloak-operator-allns-role",
		"ClusterRole/keycloak-operator-allns-role",
	}
	for _, tt := range []struct {
		name                                      string
		mode                                      DryRunMode
		other, conflict, missing, pending, denied bool
		wantErr                                   string
		wantDeletes                               []string
	}{
		{name: "upgrade", wantDeletes: legacy},
		{name: "client dry run", mode: DryRunClient},
		{name: "server dry run", mode: DryRunServer},
		{name: "cnpg only", other: true},
		{name: "apply conflict", conflict: true, wantErr: "conflict"},
		{name: "missing deployment", missing: true, wantErr: "context canceled"},
		{name: "previous deployment available", pending: true, wantErr: "context canceled"},
		{name: "cleanup forbidden", denied: true, wantErr: "keycloak-operator-allns-realmimport", wantDeletes: legacy[:2]},
	} {
		t.Run(tt.name, func(t *testing.T) {
			ctx, cancel := context.WithTimeout(t.Context(), 2*time.Second)
			defer cancel()
			c := testClient(t, established...)
			var deleted []string
			applied, reads := 0, 0
			c.Typed = ctrlfake.NewClientBuilder().WithScheme(c.Scheme).WithInterceptorFuncs(interceptor.Funcs{
				Apply: func(_ context.Context, _ ctrlclient.WithWatch, _ runtime.ApplyConfiguration, _ ...ctrlclient.ApplyOption) error {
					applied++
					if tt.conflict {
						return apierrors.NewConflict(deployments, keycloakOperatorSA, fmt.Errorf("conflict"))
					}
					return nil
				},
				Get: func(_ context.Context, _ ctrlclient.WithWatch, k ctrlclient.ObjectKey, o ctrlclient.Object, _ ...ctrlclient.GetOption) error {
					reads++
					assert.Equal(t, len(crds)+len(controller), applied)
					assert.Equal(t, ctrlclient.ObjectKey{Namespace: keycloakNamespace, Name: keycloakOperatorSA}, k)
					if tt.missing {
						cancel()
						return apierrors.NewNotFound(deployments, k.Name)
					}
					d := availableDeployment(k.Name, k.Namespace)
					d.Status.Replicas = 1
					if tt.pending {
						d.Generation++
						cancel()
					}
					*o.(*appsv1.Deployment) = *d
					return nil
				},
				Delete: func(_ context.Context, _ ctrlclient.WithWatch, o ctrlclient.Object, _ ...ctrlclient.DeleteOption) error {
					assert.Positive(t, reads)
					kind := kindClusterRoleBinding
					if _, ok := o.(*rbacv1.ClusterRole); ok {
						kind = kindClusterRole
					} else {
						assert.IsType(t, &rbacv1.ClusterRoleBinding{}, o)
					}
					deleted = append(deleted, kind+"/"+o.GetName())
					if len(deleted) == 2 && tt.denied {
						return fmt.Errorf("permission denied")
					}
					if len(deleted) == 1 {
						return apierrors.NewNotFound(schema.GroupResource{Resource: "clusterrolebindings"}, o.GetName())
					}
					return nil
				},
			}).Build()
			dep := capabilities.DepKeycloak
			if tt.other {
				dep = capabilities.DepCNPG
			}
			res, err := InstallDeps(ctx, &Applier{Client: c, DryRun: tt.mode}, []capabilities.Dep{dep})
			if tt.wantErr != "" {
				require.ErrorContains(t, err, tt.wantErr)
			} else {
				require.NoError(t, err)
			}
			if tt.conflict {
				assert.NotEmpty(t, res.Conflicts)
			} else {
				assert.NotEmpty(t, res.Applied)
			}
			if tt.mode != DryRunNone || tt.other || tt.conflict {
				assert.Zero(t, reads)
			}
			assert.Equal(t, tt.wantDeletes, deleted)
		})
	}
}
