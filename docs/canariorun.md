# CanarioRun

One-shot canary experiment. Creating the object **is** the manual trigger.

API: `canario.rhpds.com/v1alpha1` · Kind: `CanarioRun`

## Spec

| Field | Default | Notes |
|-------|---------|-------|
| `type` | `guest` | Only `guest` in v1 (temporary KubeVirt VM) |
| `profile` | `small` | `small` \| `default` (VM sizing) |
| `workers` | `all` | `all` \| `busiest` \| a worker node name. `all`/`busiest` use NodeMetrics usage (+ profile request headroom) vs `CANARIO_NODE_USAGE_CEILING` (default 0.80). Metrics unavailable → Run Failed (`unable to get node metrics`). Explicit node name bypasses scoring. |
| `guestImage` | — | Optional if operator ConfigMap has `CANARIO_DEFAULT_GUEST_*` |
| `guestImage.dataSource` | — | CDI DataSource `{name, namespace}` |
| `guestImage.registry` | — | CDI registry URL (exactly one of dataSource / registry) |
| `storage` | `default` | `default` (cluster default SC) \| `list` |
| `storageClasses` | — | Required for meaningful `storage: list` (one data disk per SC) |
| `suite.sections` | operator / `all` | Comma list or `all` |
| `suite.timeout` | operator / `30m` | Per-worker deadline (Go duration). Covers never-Ready and unfinished suite. Operator env: `CANARIO_WORKER_SUITE_TIMEOUT` |
| `network.*` | operator defaults | `mode` `auto`\|`on`\|`off`; ping/DNS/download/git |
| `scoringRef` | — | Name of a same-namespace `CanarioScore`. Omit = no grading |

Suite sections include: storage, fileops, responsive, packages, compile, cpu, memory, network, git.

If a worker exceeds `suite.timeout` after its CioVM is first observed, that worker is **Failed** (`CioVM not ready before timeout` or `suite timeout`). Timeout / pending worker messages are enriched with VMI phase, Ready conditions, virt-launcher waiting state, and warning Events (e.g. `FailedMapVolume`) when available — not only bare `printableStatus`.

`ErrorUnschedulable` is not failed immediately (hostpath / WaitForFirstConsumer bind races). The worker stays Pending for **60s** after the VM Ready condition flips (else VM creation time), then Fails if still unschedulable. `CrashLoopBackOff` / `ErrImagePull` / `DataVolumeError` remain immediate fails.

Run phase when all workers are terminal: all Succeeded → `Succeeded`; all Failed → `Failed`; mix → `Degraded` (terminal; Schedule may fire again). Scoring remains **worst worker** (a Failed worker with no suite data gets worst-band points so it drives the rollup).

## Lifecycle

1. Place on selected worker(s) under node/storage ceilings.
2. Create CioVM(s) (KubeVirt `VirtualMachine` owned by the Run) + data disks.
3. Run in-guest suite; mirror results into `status.workers[]`.
4. On terminal suite: apply `scoringRef` if set → `status.scores`.
5. Publish Prometheus gauges; delete CioVMs / cloud-init Secrets.
6. On Run delete: remove metric series (finalizer `canario.rhpds.com/metrics`).

Phases: `Pending` → `Running` → `Succeeded` \| `Failed` \| `Degraded`.

## Status (high level)

| Field | Meaning |
|-------|---------|
| `phase` / `message` | Run outcome |
| `suiteStatus` | Aggregate suite |
| `workers[]` | Per-worker CioVM, node, disk + guest timings, `suiteStartedTime`, optional `scores` |
| `scores` | Worst-worker rollup: `total`, `verdict`, `scoringRef` |
| `startTime` / `completionTime` | Wall clock |

Point fields that were graded show `0` when best band matched (not omitted).

## Metrics

Recorded when the Run finishes (not continuous mid-suite). Common labels: `run`, `uid` (8-char), `profile`; guest series add `node`; disk series add `storage_class`.

Examples: `canario_run_info`, `canario_guest_dnf_install_ms`, `canario_disk_fio_rand_read_iops`, …

**Scores are status-only** — not Prometheus metrics. Enable scrape with the [monitoring overlay](install.md#metrics-opt-in).

## Example

```yaml
apiVersion: canario.rhpds.com/v1alpha1
kind: CanarioRun
metadata:
  name: bench
  namespace: canario-operator
spec:
  type: guest
  profile: small
  workers: busiest
  storage: list
  storageClasses:
    - ocs-external-storagecluster-ceph-rbd
  scoringRef: default
```

Sample: `config/samples/canario_v1alpha1_canariorun.yaml`.

## Related

- Periodic creation: [CanarioSchedule](canarioschedule.md)
- Grading policy: [CanarioScore](canarioscore.md)
- Context: [overview](overview.md)
