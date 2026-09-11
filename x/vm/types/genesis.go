package types

import (
	"fmt"

	"github.com/ethereum/go-ethereum/common"

	"github.com/cosmos/evm/utils"
)

// Validate performs a basic validation of a GenesisAccount fields.
func (ga GenesisAccount) Validate() error {
	if err := utils.ValidateAddress(ga.Address); err != nil {
		return err
	}
	return ga.Storage.Validate()
}

// DefaultGenesisState sets default evm genesis state with empty accounts and default params and
// chain config values.
func DefaultGenesisState() *GenesisState {
	return &GenesisState{
		Accounts:    []GenesisAccount{},
		Params:      DefaultParams(),
		Preinstalls: []Preinstall{},
	}
}

// NewGenesisState creates a new genesis state.
func NewGenesisState(params Params, accounts []GenesisAccount, preinstalls []Preinstall) *GenesisState {
	return &GenesisState{
		Accounts:    accounts,
		Params:      params,
		Preinstalls: preinstalls,
	}
}

// Validate performs basic genesis state validation returning an error upon any
// failure.
func (gs GenesisState) Validate() error {
	// Addresses are compared in their canonical (EIP-55 checksummed) form so
	// that two spellings of the same address that differ only in letter case
	// are treated as the same account. ExportGenesis writes checksummed
	// addresses, while hand-written genesis files (and DefaultPreinstalls
	// historically) may use lowercase.
	seenAccounts := make(map[string]bool)
	for _, acc := range gs.Accounts {
		if err := acc.Validate(); err != nil {
			return fmt.Errorf("invalid genesis account %s: %w", acc.Address, err)
		}
		canonical := common.HexToAddress(acc.Address).Hex()
		if seenAccounts[canonical] {
			return fmt.Errorf("duplicated genesis account %s", acc.Address)
		}
		seenAccounts[canonical] = true
	}

	// Validate preinstalls
	seenPreinstalls := make(map[string]bool)
	for _, preinstall := range gs.Preinstalls {
		if err := preinstall.Validate(); err != nil {
			return fmt.Errorf("invalid preinstall %s: %w", preinstall.Address, err)
		}
		canonical := common.HexToAddress(preinstall.Address).Hex()
		if seenPreinstalls[canonical] {
			return fmt.Errorf("duplicated preinstall address %s", preinstall.Address)
		}

		// Check that preinstall address doesn't conflict with any genesis account
		// Both genesis accounts and preinstalls use Ethereum hex addresses
		if seenAccounts[canonical] {
			return fmt.Errorf("preinstall address %s conflicts with genesis account %s", preinstall.Address, canonical)
		}

		seenPreinstalls[canonical] = true
	}

	return gs.Params.Validate()
}
