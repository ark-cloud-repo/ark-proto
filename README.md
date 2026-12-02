# ark-proto

Central Protobuf / gRPC / ConnectRPC contracts and Plugin Manifest JSON Schema for **Ark**.

## Domains (`ark.v1`)

- `common.proto` — Tenants, revision metadata, `ResourceRelations`, 3-Stage validation timings, workload states, semantic `ActionType` enum
- `transaction.proto` — `TransactionService` (Unified batch `ValidateTransaction` / `CommitTransaction` with `IMMEDIATE` / `STAGED` modes)
- `workload.proto` — `WorkloadService` (VM + Pod unified lifecycle, LiveMigrate, Console tickets, streaming)
- `network.proto` — `NetworkService` (Kube-OVN VPC, Subnet, VLAN, Security Groups, Floating IP, Topology stream)
- `storage.proto` — `StorageService` (CSI Pools, RWX Volumes, Snapshots, streaming)
- `node.proto` — `NodeService` (Talos OS, Node Roles, Multi/Single-Node Upgrade gating, streaming)
- `activity.proto` — `ActivityService` (Action-centric audit timeline, Rollback Impact Preview, `GetRevisionSnapshot`, atomic rollback)
- `plugin.proto` — `PluginService` (Plugin lifecycle & JSON Schema UI Hook descriptors)
- `schemas/plugin-manifest.schema.json` — `plugin.yaml` contract for Harness UI slots

## Commands

```bash
buf lint
buf generate
```
