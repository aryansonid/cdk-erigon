## Issue
- https://github.com/0xPolygon/cdk-erigon/issues/1259

## Why We Picked This Issue
- It improves operator experience by reducing required L1 address configuration.
- It avoids misconfiguration by deriving addresses from the L1 ZkEvm contract.
- It directly unblocks devnet/offline workflows by allowing retrieval to be disabled.
- Learned the L1 contract roles in the zkEVM flow.
- Got hands-on with sequencer-related configuration and validation.

## Changes Made, Why, and How They Fix The Issue
- Added a dedicated `zkevm.l1-contract-address-retrieve` flag that controls whether L1 addresses are derived from the ZkEvm contract.
- Deprecated `zkevm.l1-contract-address-check` and made it a no-op (kept only for backward compatibility).
- When retrieval is enabled, addresses are fetched from L1 and used everywhere else in startup.
- When retrieval is disabled, configured addresses are accepted as-is (no L1 validation), which enables devnets without L1.

These changes implement the issue’s requirement: only `address-zkevm` is mandatory, and the rest can be derived from L1 unless explicitly disabled.

## Why We Shifted The Logic Earlier In Startup
- Address retrieval must run before `cfg.AddressRollup` is first used to build L1 contract lists. See the usage in `backend.go` [here](https://github.com/0xPolygon/cdk-erigon/blob/8169bb6a0581f127da97e83ef99608c6605f28e3/eth/backend.go#L807).
- `seqAndVerifL1Contracts` and `l1Contracts` depend on `cfg.AddressRollup`.
- If retrieval runs later, the syncers would be built with empty or stale addresses, ie [seqVerSyncer](https://github.com/0xPolygon/cdk-erigon/blob/8169bb6a0581f127da97e83ef99608c6605f28e3/eth/backend.go#L829) and [backend.l1Syncer](https://github.com/0xPolygon/cdk-erigon/blob/8169bb6a0581f127da97e83ef99608c6605f28e3/eth/backend.go#L839).
- Placing it immediately after L1 RPC clients are created, ensures addresses are populated before any L1 contract lists are built.

Relevant code:

```
ethermanClients := make([]syncer.IEtherman, len(backend.etherManClients))
// ...
addressSyncer := syncer.NewL1Syncer(ctx, ethermanClients, nil, nil, cfg.L1BlockRange, cfg.L1QueryDelay, cfg.L1HighestBlockType)
if err := l1ContractAddressProcess(ctx, cfg.Zk, addressSyncer); err != nil {
	panic(err.Error())
}
```

## Important Note: Bug In The Merged PR
In [PR 1284](https://github.com/0xPolygon/cdk-erigon/pull/1284), the `checkFlag` incorrectly used the check flag value instead of the retrieve flag value:

Incorrect:
```
checkFlag(utils.L1ContractAddressCheckFlag.Name, cfg.L1ContractAddressCheck)
checkFlag(utils.L1ContractAddressRetrieveFlag.Name, cfg.L1ContractAddressCheck) // ❌ wrong value
```

Correct:
```
checkFlag(utils.L1ContractAddressCheckFlag.Name, cfg.L1ContractAddressCheck)
checkFlag(utils.L1ContractAddressRetrieveFlag.Name, cfg.L1ContractAddressRetrieve) // ✅ correct value
```

## Testing
### Unit Test: `l1_contract_addresses_test.go`
- What it checks:
  - Retrieve mode: verifies addresses are fetched from L1 and written to config.
  - No-retrieve mode: verifies no L1 calls are made and configured addresses are left unchanged.
- How to run:
```
go test ./eth -run L1ContractAddressProcess -v
```

### Flag Behavior (Manual)
- **Build**
```
go build -o build/bin/cdk-erigon ./cmd/cdk-erigon
```
- **Run (example)**
```
./build/bin/cdk-erigon \
  --config hermezconfig-mainnet.yaml \
  --datadir <path-to-data-dir> \
  --zkevm.l1-contract-address-check=true \
  --zkevm.l1-contract-address-retrieve=false \
```
- **Config source**
  - `hermezconfig-mainnet.yaml` is created from `hermezconfig-mainnet.yaml.example`.
- **Flag combinations tested**
  - `--zkevm.l1-contract-address-check=true|false`
  - `--zkevm.l1-contract-address-retrieve=true|false`
- **Expected behavior**
  - `zkevm.l1-contract-address-check`:
    - `true` → deprecation warning
    - `false` (default) → no warning
  - `zkevm.l1-contract-address-retrieve`:
    - `true` (default) → retrieve contract addresses from L1
    - `false` → use configured addresses; missing address flags in the config cause `panic: Flag not set: <missing_address_flag>`