---
sidebar_position: 5
---

# Upgrades

ILM upgrades are **forward-only**. There is no downgrade and no rollback command.
Attempting to set a `spec.version` lower than the current `observedVersion` is
rejected with a clear error.

## Operator upgrade vs platform upgrade

There are two separate upgrade operations. Use the right one for your intent.

| What to upgrade | Command | Effect |
|---|---|---|
| The operator (controller) | `ilmctl upgrade --version vX.Y.Z` | Re-applies a newer pinned operator manifest (CRDs + controller). Reports CRD/RBAC deltas before applying. |
| A Platform instance | `ilmctl platform upgrade NAME --to X.Y.Z` | Patches `spec.version` forward only. Rejected if `--to` ≤ `observedVersion`. |

## Upgrading the operator

The examples below pair `ilmctl` v1.2.0 and operator v1.2.0 for ILM 2.21.0.
Use the published releases of both tools before following these steps.

```console
# Preview the upgrade (server-side dry run — validates, does not apply).
$ ilmctl upgrade --version v1.2.0 --dry-run=server

# Apply the upgrade.
$ ilmctl upgrade --version v1.2.0

# Omit --version to move to the latest published operator release.
$ ilmctl upgrade

# Development only — upgrade to a specific commit.
$ ilmctl upgrade --ref <commit-sha>
```

`--from-source <path>` resolves the manifest from a local operator checkout and
is intended for local development only; it is not for production upgrades.

The upgrade resolves the manifest source using the same priority as `init`:
`--manifest` > `--from-source` > `--ref` > `--version` (release assets), falling
back to the latest published release when no source flag is given.

Release sources — an explicit `--version` and the default latest release — are
verified: both manifests are checked against the release's `checksums.txt`
before anything is applied, and a mismatched or missing entry aborts the run.
`--manifest`, `--from-source` and `--ref` are developer sources and carry no
published checksums, so they are applied as fetched.

## Upgrading a Platform instance

Before moving from 2.20.0 to 2.21.0, verify that you can restore a PostgreSQL
backup. The Core schema migration is one-way. If the operator manages RabbitMQ,
schedule a maintenance window for the conversion to quorum queues. External
traffic stops during the cutover. Disable `spec.core.timeQualityMonitor` before
the migration and re-enable it afterwards if you use it. Review the
[operator's migration steps](https://docs.otilm.com/docs/certificate-key/installation-guide/deployment/deployment-operator/upgrading#worked-example-2200-to-2210-quorum-queues)
before issuing the upgrade.

```console
# Forward-only: --to must be strictly higher than the current observedVersion.
$ ilmctl platform upgrade ilm --to 2.21.0

# A major bump of managed database/messaging/Keycloak is held by the operator
# until you explicitly acknowledge it.
$ ilmctl platform upgrade ilm --to X.Y.Z --ack-database
$ ilmctl platform upgrade ilm --to X.Y.Z --ack-database --ack-messaging
```

Platform versions are written without a `v` prefix, exactly as the operator's
bill of materials names them.

## Managed-infra upgrade guard

When a Platform uses managed mode for CloudNativePG, RabbitMQ, or Keycloak, the
operator blocks a major version bump of that component until you acknowledge it.
The operator surfaces this as a `DatabaseUpgradeBlocked`, `MessagingUpgradeBlocked`,
or `KeycloakUpgradeBlocked` condition on the Platform. Acknowledge with:

| Flag | Acknowledges |
|---|---|
| `--ack-database` | Managed CloudNativePG major upgrade |
| `--ack-messaging` | Managed RabbitMQ major upgrade |
| `--ack-keycloak` | Managed Keycloak major upgrade |

Each flag sets `upgradeAcknowledged: true` on that managed block, and the
acknowledgement stays in the spec. Set it back to `false` once the upgrade
completes, so a later major bump is held again:

```console
$ kubectl patch platform ilm -n ilm --type=merge \
    -p '{"spec":{"database":{"managed":{"upgradeAcknowledged":false}}}}'
```

## Version skew

`ilmctl` uses the released platform versions in the operator's bill of materials
(BOM) embedded at build time. Upgrading the operator on the cluster does not
change that list. Use a matching CLI release when upgrading the platform.

`ilmctl platform upgrade --to` rejects a preview or unknown version by default.
For example, the v1.2.0 BOM lists 2.21.0 as released and 2.22.0 as a preview.
To opt in to an unsupported forward upgrade, pass `--force`. The CLI writes a
warning to stderr and identifies a known preview. The target must still be newer
than the current version. Use `--dry-run` to check the request without patching
the Platform.

`ilmctl check` and `ilmctl diagnostics analyze` warn about a Platform running
a version outside the supported list. The operator `--version` used by
`ilmctl init` and `ilmctl upgrade` is independent of the platform version check.
