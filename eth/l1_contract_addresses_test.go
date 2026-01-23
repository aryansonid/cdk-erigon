package eth

import (
	"context"
	"encoding/hex"
	"math/big"
	"testing"

	libcommon "github.com/gateway-fm/cdk-erigon-lib/common"
	ethereum "github.com/ledgerwatch/erigon"
	"github.com/ledgerwatch/erigon/core/types"
	"github.com/ledgerwatch/erigon/eth/ethconfig"
	"github.com/ledgerwatch/erigon/zk/syncer"
)

const (
	rollupManagerSig         = "49b7b802"
	globalExitRootManagerSig = "d02103ca"
	trustedSequencerSig      = "cfa8ed47"
)

type mockEtherman struct {
	t             *testing.T
	callCount     int
	responseBySig map[string]libcommon.Address
}

func (m *mockEtherman) HeaderByNumber(context.Context, *big.Int) (*types.Header, error) {
	return nil, nil
}

func (m *mockEtherman) BlockByNumber(context.Context, *big.Int) (*types.Block, error) {
	return nil, nil
}

func (m *mockEtherman) FilterLogs(context.Context, ethereum.FilterQuery) ([]types.Log, error) {
	return nil, nil
}

func (m *mockEtherman) CallContract(_ context.Context, msg ethereum.CallMsg, _ *big.Int) ([]byte, error) {
	m.callCount++
	sig := hex.EncodeToString(msg.Data)
	addr, ok := m.responseBySig[sig]
	if !ok {
		m.t.Fatalf("unexpected call signature %q", sig)
	}
	resp := make([]byte, 32)
	copy(resp[12:], addr.Bytes())
	return resp, nil
}

func (m *mockEtherman) TransactionByHash(context.Context, libcommon.Hash) (types.Transaction, bool, error) {
	return nil, false, nil
}

func (m *mockEtherman) TransactionReceipt(context.Context, libcommon.Hash) (*types.Receipt, error) {
	return nil, nil
}

func (m *mockEtherman) StorageAt(context.Context, libcommon.Address, libcommon.Hash, *big.Int) ([]byte, error) {
	return nil, nil
}

func TestL1ContractAddressProcessRetrieve(t *testing.T) {
	t.Parallel()

	rollupAddr := libcommon.HexToAddress("0x00000000000000000000000000000000000000aa")
	gerAddr := libcommon.HexToAddress("0x00000000000000000000000000000000000000bb")
	seqAddr := libcommon.HexToAddress("0x00000000000000000000000000000000000000cc")

	mock := &mockEtherman{
		t: t,
		responseBySig: map[string]libcommon.Address{
			rollupManagerSig:         rollupAddr,
			globalExitRootManagerSig: gerAddr,
			trustedSequencerSig:      seqAddr,
		},
	}

	l1Syncer := syncer.NewL1Syncer(context.Background(), []syncer.IEtherman{mock}, nil, nil, 0, 0, "")
	cfg := &ethconfig.Zk{
		AddressZkevm:              libcommon.HexToAddress("0x0000000000000000000000000000000000000123"),
		L1ContractAddressRetrieve: true,
	}

	if err := l1ContractAddressProcess(context.Background(), cfg, l1Syncer); err != nil {
		t.Fatalf("unexpected error: %v", err)
	}

	if cfg.AddressRollup != rollupAddr {
		t.Fatalf("rollup address mismatch: expected %s got %s", rollupAddr.Hex(), cfg.AddressRollup.Hex())
	}
	if cfg.AddressGerManager != gerAddr {
		t.Fatalf("ger manager address mismatch: expected %s got %s", gerAddr.Hex(), cfg.AddressGerManager.Hex())
	}
	if cfg.AddressSequencer != seqAddr {
		t.Fatalf("sequencer address mismatch: expected %s got %s", seqAddr.Hex(), cfg.AddressSequencer.Hex())
	}
}

func TestL1ContractAddressProcessNoRetrieve(t *testing.T) {
	t.Parallel()

	mock := &mockEtherman{
		t:             t,
		responseBySig: map[string]libcommon.Address{},
	}

	l1Syncer := syncer.NewL1Syncer(context.Background(), []syncer.IEtherman{mock}, nil, nil, 0, 0, "")
	cfg := &ethconfig.Zk{
		AddressRollup:             libcommon.HexToAddress("0x00000000000000000000000000000000000000aa"),
		AddressGerManager:         libcommon.HexToAddress("0x00000000000000000000000000000000000000bb"),
		AddressSequencer:          libcommon.HexToAddress("0x00000000000000000000000000000000000000cc"),
		L1ContractAddressRetrieve: false,
	}

	if err := l1ContractAddressProcess(context.Background(), cfg, l1Syncer); err != nil {
		t.Fatalf("unexpected error: %v", err)
	}
	if mock.callCount != 0 {
		t.Fatalf("expected no L1 calls, got %d", mock.callCount)
	}
}
