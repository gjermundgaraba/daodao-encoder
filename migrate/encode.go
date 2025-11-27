package migrate

import (
	"encoding/base64"
	"fmt"

	codectypes "github.com/cosmos/cosmos-sdk/codec/types"
	moduletestutil "github.com/cosmos/cosmos-sdk/types/module/testutil"
	authztypes "github.com/cosmos/cosmos-sdk/x/authz"
	wasm "github.com/cosmos/ibc-go/modules/light-clients/08-wasm/v10"
	"github.com/cosmos/ibc-go/modules/light-clients/08-wasm/v10/types"
)

func EncodeWrappedMigrateMsg(signer string, clientId string, newChecksum string, base64MigrateMsg string) (string, error) {
	checksum, err := base64.StdEncoding.DecodeString(newChecksum)
	if err != nil {
		return "", fmt.Errorf("failed to decode checksum: %w", err)
	}

	migrateMsg, err := base64.StdEncoding.DecodeString(base64MigrateMsg)
	if err != nil {
		return "", fmt.Errorf("failed to decode migrate message: %w", err)
	}

	migrateContractMsg := &types.MsgMigrateContract{
		Signer:   signer,
		ClientId: clientId,
		Checksum: checksum,
		Msg:      migrateMsg,
	}

	encodingCfg := moduletestutil.MakeTestEncodingConfig(wasm.AppModuleBasic{})

	anyEncodedMigrateContractMsg, err := codectypes.NewAnyWithValue(migrateContractMsg)
	if err != nil {
		return "", fmt.Errorf("failed to create any value: %w", err)
	}

	authzMsgExec := &authztypes.MsgExec{
		Grantee: "cosmos1k9hkmn7upap546a4tfn908sfuuseru640dwu2nzem3zxklwrm4vqhzkwdk",
		Msgs:    []*codectypes.Any{anyEncodedMigrateContractMsg},
	}

	encodedAuthzMsgExec, err := encodingCfg.Codec.Marshal(authzMsgExec)
	if err != nil {
		return "", fmt.Errorf("failed to marshal authz message: %w", err)
	}

	base64EncodedAuthzMsgExec := base64.StdEncoding.EncodeToString(encodedAuthzMsgExec)
	return base64EncodedAuthzMsgExec, nil
}
