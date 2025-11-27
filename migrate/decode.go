package migrate

import (
	"encoding/base64"
	"fmt"

	moduletestutil "github.com/cosmos/cosmos-sdk/types/module/testutil"

	authztypes "github.com/cosmos/cosmos-sdk/x/authz"

	wasm "github.com/cosmos/ibc-go/modules/light-clients/08-wasm/v10"
	"github.com/cosmos/ibc-go/modules/light-clients/08-wasm/v10/types"
)

func DecodeWrappedMigrateMsg(base64Str string) (string, string, string, error) {
	bz, err := base64.StdEncoding.DecodeString(base64Str)
	if err != nil {
		return "", "", "", fmt.Errorf("failed to decode base64 string: %w", err)
	}

	encodingCfg := moduletestutil.MakeTestEncodingConfig(wasm.AppModuleBasic{})

	authzMsgExec := &authztypes.MsgExec{}
	err = encodingCfg.Codec.Unmarshal(bz, authzMsgExec)
	if err != nil {
		return "", "", "", fmt.Errorf("failed to unmarshal authz message: %w", err)
	}

	migrateContractMsg := &types.MsgMigrateContract{}
	err = encodingCfg.Codec.Unmarshal(authzMsgExec.Msgs[0].Value, migrateContractMsg)
	if err != nil {
		return "", "", "", fmt.Errorf("failed to unmarshal migrate contract message: %w", err)
	}

	authzJSON, err := encodingCfg.Codec.MarshalJSON(authzMsgExec)
	if err != nil {
		return "", "", "", fmt.Errorf("failed to marshal authz message: %w", err)
	}

	migrateContractJSON, err := encodingCfg.Codec.MarshalJSON(migrateContractMsg)
	if err != nil {
		return "", "", "", fmt.Errorf("failed to marshal migrate contract message: %w", err)
	}

	return string(authzJSON), string(migrateContractJSON), string(migrateContractMsg.Msg), nil
}
