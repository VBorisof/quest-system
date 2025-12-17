package relayer

import (
	"context"
	"math/big"
	"strings"

	"github.com/VBorisof/quest-system/contracts"
	"github.com/ethereum/go-ethereum/accounts/abi/bind"
	"github.com/ethereum/go-ethereum/common"
	"github.com/ethereum/go-ethereum/crypto"
	"github.com/ethereum/go-ethereum/ethclient"
)

// Simple API layer for the QuestSystem smart contract.
type Relayer struct {
	client   *ethclient.Client
	auth     *bind.TransactOpts
	questSys *contracts.QuestSystem
}

func MakeRelayer(rpcUrl string, privKeyAddr string, contractAddr string) (*Relayer, error) {
	client, err := ethclient.Dial(rpcUrl)
	if err != nil {
		return nil, err
	}

	privKey, err := crypto.HexToECDSA(strings.TrimPrefix(privKeyAddr, "0x"))
	if err != nil {
		return nil, err
	}
	chainId, err := client.ChainID(context.Background())
	if err != nil {
		return nil, err
	}

	auth, err := bind.NewKeyedTransactorWithChainID(privKey, chainId)
	if err != nil {
		return nil, err
	}
	address := common.HexToAddress(contractAddr)
	instance, err := contracts.NewQuestSystem(address, client)
	if err != nil {
		return nil, err
	}

	return &Relayer{client, auth, instance}, nil
}

// GrantPoints gives an amount of points to the given user address for given questId.
func (r *Relayer) GrantPoints(userAddr string, amount int64, questId string) (string, error) {
	user := common.HexToAddress(userAddr)
	bigAmount := big.NewInt(amount)

	tx, err := r.questSys.GrantPoints(r.auth, user, bigAmount, questId)
	if err != nil {
		return "", err
	}

	return tx.Hash().Hex(), nil
}

// GetPoints retrieves points from the given user address.
func (r *Relayer) GetPoints(userAddr string) (int64, error) {
	user := common.HexToAddress(userAddr)

	pointsBigInt, err := r.questSys.QuestPoints(nil, user)
	if err != nil {
		return 0, err
	}

	return pointsBigInt.Int64(), nil
}
