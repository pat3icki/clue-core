// Code generated - DO NOT EDIT.
// This file is a generated binding and any manual changes will be lost.

package treasury

import (
	"errors"
	"math/big"
	"strings"

	ethereum "github.com/ethereum/go-ethereum"
	"github.com/ethereum/go-ethereum/accounts/abi"
	"github.com/ethereum/go-ethereum/accounts/abi/bind"
	"github.com/ethereum/go-ethereum/common"
	"github.com/ethereum/go-ethereum/core/types"
	"github.com/ethereum/go-ethereum/event"
)

// Reference imports to suppress errors if they are not otherwise used.
var (
	_ = errors.New
	_ = big.NewInt
	_ = strings.NewReader
	_ = ethereum.NotFound
	_ = bind.Bind
	_ = common.Big1
	_ = types.BloomLookup
	_ = event.NewSubscription
	_ = abi.ConvertType
)

// ClueConstantsNetwork is an auto generated low-level Go binding around an user-defined struct.
type ClueConstantsNetwork struct {
	Blockchain string
	ShortName  string
}

// IClueTreasuryData is an auto generated low-level Go binding around an user-defined struct.
type IClueTreasuryData struct {
	Checksum    [32]byte
	BlockNumber uint64
	Network     string
}

// IClueTreasuryExecutor is an auto generated low-level Go binding around an user-defined struct.
type IClueTreasuryExecutor struct {
	Name       string
	Account    common.Address
	Ed25519Key [32]byte
}

// IClueTreasuryOrganisation is an auto generated low-level Go binding around an user-defined struct.
type IClueTreasuryOrganisation struct {
	Id                uint64
	Name              string
	ContractAddress   common.Address
	VerificationLevel uint8
}

// ClueTreasuryMetaData contains all meta data concerning the ClueTreasury contract.
var ClueTreasuryMetaData = &bind.MetaData{
	ABI: "[{\"inputs\":[{\"internalType\":\"address\",\"name\":\"initialAdmin\",\"type\":\"address\"},{\"internalType\":\"contractIClueCode\",\"name\":\"clueCode_\",\"type\":\"address\"}],\"stateMutability\":\"nonpayable\",\"type\":\"constructor\"},{\"inputs\":[],\"name\":\"AccessControlBadConfirmation\",\"type\":\"error\"},{\"inputs\":[{\"internalType\":\"address\",\"name\":\"account\",\"type\":\"address\"},{\"internalType\":\"bytes32\",\"name\":\"neededRole\",\"type\":\"bytes32\"}],\"name\":\"AccessControlUnauthorizedAccount\",\"type\":\"error\"},{\"inputs\":[{\"internalType\":\"uint256\",\"name\":\"count\",\"type\":\"uint256\"},{\"internalType\":\"uint256\",\"name\":\"max\",\"type\":\"uint256\"}],\"name\":\"BatchTooLarge\",\"type\":\"error\"},{\"inputs\":[{\"internalType\":\"address\",\"name\":\"account\",\"type\":\"address\"}],\"name\":\"CannotRemoveLastTreasuryAdmin\",\"type\":\"error\"},{\"inputs\":[{\"internalType\":\"uint32\",\"name\":\"code\",\"type\":\"uint32\"}],\"name\":\"CodeAlreadyRegistered\",\"type\":\"error\"},{\"inputs\":[{\"internalType\":\"uint32\",\"name\":\"code\",\"type\":\"uint32\"},{\"internalType\":\"uint64\",\"name\":\"orgId\",\"type\":\"uint64\"}],\"name\":\"CodeAlreadyVaulted\",\"type\":\"error\"},{\"inputs\":[{\"internalType\":\"uint32\",\"name\":\"code\",\"type\":\"uint32\"},{\"internalType\":\"enumIClueTreasury.CodeStatus\",\"name\":\"current\",\"type\":\"uint8\"}],\"name\":\"CodeNotArchivable\",\"type\":\"error\"},{\"inputs\":[{\"internalType\":\"uint32\",\"name\":\"code\",\"type\":\"uint32\"},{\"internalType\":\"uint64\",\"name\":\"orgId\",\"type\":\"uint64\"}],\"name\":\"CodeNotOwnedByOrganisation\",\"type\":\"error\"},{\"inputs\":[{\"internalType\":\"uint32\",\"name\":\"code\",\"type\":\"uint32\"}],\"name\":\"CodeNotRoute\",\"type\":\"error\"},{\"inputs\":[{\"internalType\":\"uint32\",\"name\":\"code\",\"type\":\"uint32\"},{\"internalType\":\"enumIClueTreasury.CodeStatus\",\"name\":\"current\",\"type\":\"uint8\"}],\"name\":\"CodeNotStateless\",\"type\":\"error\"},{\"inputs\":[{\"internalType\":\"uint32\",\"name\":\"code\",\"type\":\"uint32\"}],\"name\":\"CodeNotStatic\",\"type\":\"error\"},{\"inputs\":[{\"internalType\":\"uint32\",\"name\":\"code\",\"type\":\"uint32\"},{\"internalType\":\"enumIClueTreasury.CodeStatus\",\"name\":\"current\",\"type\":\"uint8\"}],\"name\":\"CodeNotVault\",\"type\":\"error\"},{\"inputs\":[{\"internalType\":\"uint32\",\"name\":\"code\",\"type\":\"uint32\"}],\"name\":\"CodeNotVaulted\",\"type\":\"error\"},{\"inputs\":[{\"internalType\":\"uint32\",\"name\":\"code\",\"type\":\"uint32\"}],\"name\":\"DuplicateCodeInBatch\",\"type\":\"error\"},{\"inputs\":[],\"name\":\"EmptyCodeList\",\"type\":\"error\"},{\"inputs\":[{\"internalType\":\"uint256\",\"name\":\"index\",\"type\":\"uint256\"}],\"name\":\"ExecutorIndexOutOfBounds\",\"type\":\"error\"},{\"inputs\":[{\"internalType\":\"bytes32\",\"name\":\"key\",\"type\":\"bytes32\"},{\"internalType\":\"address\",\"name\":\"account\",\"type\":\"address\"}],\"name\":\"ExecutorKeyInUse\",\"type\":\"error\"},{\"inputs\":[{\"internalType\":\"address\",\"name\":\"account\",\"type\":\"address\"}],\"name\":\"ExecutorNotFound\",\"type\":\"error\"},{\"inputs\":[],\"name\":\"InvalidClueCode\",\"type\":\"error\"},{\"inputs\":[],\"name\":\"InvalidCodeChecksum\",\"type\":\"error\"},{\"inputs\":[{\"internalType\":\"address\",\"name\":\"sender\",\"type\":\"address\"}],\"name\":\"InvalidERC721Sender\",\"type\":\"error\"},{\"inputs\":[{\"internalType\":\"address\",\"name\":\"account\",\"type\":\"address\"}],\"name\":\"InvalidExecutorAccount\",\"type\":\"error\"},{\"inputs\":[{\"internalType\":\"bytes32\",\"name\":\"key\",\"type\":\"bytes32\"}],\"name\":\"InvalidExecutorKey\",\"type\":\"error\"},{\"inputs\":[],\"name\":\"InvalidExecutorName\",\"type\":\"error\"},{\"inputs\":[],\"name\":\"InvalidNetwork\",\"type\":\"error\"},{\"inputs\":[],\"name\":\"InvalidOrganisationAddress\",\"type\":\"error\"},{\"inputs\":[{\"internalType\":\"string\",\"name\":\"blockchain\",\"type\":\"string\"}],\"name\":\"NetworkAlreadyAdded\",\"type\":\"error\"},{\"inputs\":[{\"internalType\":\"string\",\"name\":\"network\",\"type\":\"string\"}],\"name\":\"NetworkNotApproved\",\"type\":\"error\"},{\"inputs\":[{\"internalType\":\"uint32\",\"name\":\"code\",\"type\":\"uint32\"},{\"internalType\":\"address\",\"name\":\"account\",\"type\":\"address\"}],\"name\":\"NotCodeOwner\",\"type\":\"error\"},{\"inputs\":[{\"internalType\":\"address\",\"name\":\"organisation\",\"type\":\"address\"},{\"internalType\":\"address\",\"name\":\"account\",\"type\":\"address\"}],\"name\":\"NotOrganisationController\",\"type\":\"error\"},{\"inputs\":[{\"internalType\":\"uint32\",\"name\":\"code\",\"type\":\"uint32\"},{\"internalType\":\"address\",\"name\":\"caller\",\"type\":\"address\"}],\"name\":\"NotOwningOrganisation\",\"type\":\"error\"},{\"inputs\":[],\"name\":\"OrganisationIdOverflow\",\"type\":\"error\"},{\"inputs\":[{\"internalType\":\"uint64\",\"name\":\"orgId\",\"type\":\"uint64\"}],\"name\":\"OrganisationNotRegistered\",\"type\":\"error\"},{\"inputs\":[],\"name\":\"ReentrancyGuardReentrantCall\",\"type\":\"error\"},{\"inputs\":[{\"internalType\":\"uint32\",\"name\":\"routeCode\",\"type\":\"uint32\"},{\"internalType\":\"uint32\",\"name\":\"staticCode\",\"type\":\"uint32\"},{\"internalType\":\"string\",\"name\":\"network\",\"type\":\"string\"}],\"name\":\"RouteNetworkAlreadyLinked\",\"type\":\"error\"},{\"inputs\":[{\"internalType\":\"uint32\",\"name\":\"routeCode\",\"type\":\"uint32\"},{\"internalType\":\"enumIClueTreasury.CodeStatus\",\"name\":\"current\",\"type\":\"uint8\"}],\"name\":\"RouteNotUnlinkable\",\"type\":\"error\"},{\"inputs\":[{\"internalType\":\"uint32\",\"name\":\"staticCode\",\"type\":\"uint32\"},{\"internalType\":\"uint32\",\"name\":\"routeCode\",\"type\":\"uint32\"}],\"name\":\"StaticAlreadyLinked\",\"type\":\"error\"},{\"inputs\":[],\"name\":\"StaticChecksumLengthMismatch\",\"type\":\"error\"},{\"inputs\":[],\"name\":\"StaticNetworkLengthMismatch\",\"type\":\"error\"},{\"inputs\":[{\"internalType\":\"uint32\",\"name\":\"staticCode\",\"type\":\"uint32\"},{\"internalType\":\"uint32\",\"name\":\"routeCode\",\"type\":\"uint32\"}],\"name\":\"StaticNotLinked\",\"type\":\"error\"},{\"inputs\":[{\"internalType\":\"uint32\",\"name\":\"code\",\"type\":\"uint32\"},{\"internalType\":\"uint256\",\"name\":\"count\",\"type\":\"uint256\"},{\"internalType\":\"uint32\",\"name\":\"max\",\"type\":\"uint32\"}],\"name\":\"TooManyLinkedStatics\",\"type\":\"error\"},{\"anonymous\":false,\"inputs\":[{\"indexed\":true,\"internalType\":\"uint32\",\"name\":\"code\",\"type\":\"uint32\"},{\"indexed\":true,\"internalType\":\"uint64\",\"name\":\"orgId\",\"type\":\"uint64\"},{\"indexed\":true,\"internalType\":\"address\",\"name\":\"organisation\",\"type\":\"address\"},{\"indexed\":false,\"internalType\":\"enumIClueTreasury.CodeType\",\"name\":\"codeType\",\"type\":\"uint8\"},{\"indexed\":false,\"internalType\":\"address\",\"name\":\"sender\",\"type\":\"address\"}],\"name\":\"CodeRegistered\",\"type\":\"event\"},{\"anonymous\":false,\"inputs\":[{\"indexed\":true,\"internalType\":\"uint32\",\"name\":\"code\",\"type\":\"uint32\"},{\"indexed\":true,\"internalType\":\"uint64\",\"name\":\"orgId\",\"type\":\"uint64\"},{\"indexed\":true,\"internalType\":\"address\",\"name\":\"receiver\",\"type\":\"address\"}],\"name\":\"CodeReleased\",\"type\":\"event\"},{\"anonymous\":false,\"inputs\":[{\"indexed\":true,\"internalType\":\"uint32\",\"name\":\"code\",\"type\":\"uint32\"},{\"indexed\":false,\"internalType\":\"enumIClueTreasury.CodeStatus\",\"name\":\"newStatus\",\"type\":\"uint8\"}],\"name\":\"CodeStatusSet\",\"type\":\"event\"},{\"anonymous\":false,\"inputs\":[{\"indexed\":true,\"internalType\":\"uint32\",\"name\":\"code\",\"type\":\"uint32\"},{\"indexed\":true,\"internalType\":\"uint64\",\"name\":\"orgId\",\"type\":\"uint64\"},{\"indexed\":true,\"internalType\":\"address\",\"name\":\"organisation\",\"type\":\"address\"},{\"indexed\":false,\"internalType\":\"address\",\"name\":\"sender\",\"type\":\"address\"}],\"name\":\"CodeVaulted\",\"type\":\"event\"},{\"anonymous\":false,\"inputs\":[{\"indexed\":true,\"internalType\":\"address\",\"name\":\"account\",\"type\":\"address\"},{\"indexed\":false,\"internalType\":\"string\",\"name\":\"name\",\"type\":\"string\"},{\"indexed\":true,\"internalType\":\"bytes32\",\"name\":\"ed25519Key\",\"type\":\"bytes32\"},{\"indexed\":true,\"internalType\":\"address\",\"name\":\"sender\",\"type\":\"address\"}],\"name\":\"ExecutorApproved\",\"type\":\"event\"},{\"anonymous\":false,\"inputs\":[{\"indexed\":true,\"internalType\":\"address\",\"name\":\"account\",\"type\":\"address\"},{\"indexed\":true,\"internalType\":\"address\",\"name\":\"sender\",\"type\":\"address\"}],\"name\":\"ExecutorRevoked\",\"type\":\"event\"},{\"anonymous\":false,\"inputs\":[{\"indexed\":false,\"internalType\":\"string\",\"name\":\"blockchain\",\"type\":\"string\"},{\"indexed\":false,\"internalType\":\"string\",\"name\":\"shortName\",\"type\":\"string\"},{\"indexed\":false,\"internalType\":\"address\",\"name\":\"sender\",\"type\":\"address\"}],\"name\":\"NetworkAdded\",\"type\":\"event\"},{\"anonymous\":false,\"inputs\":[{\"indexed\":true,\"internalType\":\"uint64\",\"name\":\"orgId\",\"type\":\"uint64\"},{\"indexed\":true,\"internalType\":\"address\",\"name\":\"organisation\",\"type\":\"address\"},{\"indexed\":true,\"internalType\":\"address\",\"name\":\"sender\",\"type\":\"address\"}],\"name\":\"OrganisationRegistered\",\"type\":\"event\"},{\"anonymous\":false,\"inputs\":[{\"indexed\":true,\"internalType\":\"uint64\",\"name\":\"orgId\",\"type\":\"uint64\"},{\"indexed\":false,\"internalType\":\"uint8\",\"name\":\"verificationLevel\",\"type\":\"uint8\"},{\"indexed\":true,\"internalType\":\"address\",\"name\":\"sender\",\"type\":\"address\"}],\"name\":\"OrganisationVerificationLevelSet\",\"type\":\"event\"},{\"anonymous\":false,\"inputs\":[{\"indexed\":true,\"internalType\":\"uint32\",\"name\":\"routeCode\",\"type\":\"uint32\"},{\"indexed\":false,\"internalType\":\"uint32[]\",\"name\":\"code\",\"type\":\"uint32[]\"},{\"indexed\":true,\"internalType\":\"uint64\",\"name\":\"orgId\",\"type\":\"uint64\"},{\"indexed\":true,\"internalType\":\"address\",\"name\":\"organisation\",\"type\":\"address\"},{\"indexed\":false,\"internalType\":\"address\",\"name\":\"sender\",\"type\":\"address\"}],\"name\":\"RegisterStaticCodesLinked\",\"type\":\"event\"},{\"anonymous\":false,\"inputs\":[{\"indexed\":true,\"internalType\":\"bytes32\",\"name\":\"role\",\"type\":\"bytes32\"},{\"indexed\":true,\"internalType\":\"bytes32\",\"name\":\"previousAdminRole\",\"type\":\"bytes32\"},{\"indexed\":true,\"internalType\":\"bytes32\",\"name\":\"newAdminRole\",\"type\":\"bytes32\"}],\"name\":\"RoleAdminChanged\",\"type\":\"event\"},{\"anonymous\":false,\"inputs\":[{\"indexed\":true,\"internalType\":\"bytes32\",\"name\":\"role\",\"type\":\"bytes32\"},{\"indexed\":true,\"internalType\":\"address\",\"name\":\"account\",\"type\":\"address\"},{\"indexed\":true,\"internalType\":\"address\",\"name\":\"sender\",\"type\":\"address\"}],\"name\":\"RoleGranted\",\"type\":\"event\"},{\"anonymous\":false,\"inputs\":[{\"indexed\":true,\"internalType\":\"bytes32\",\"name\":\"role\",\"type\":\"bytes32\"},{\"indexed\":true,\"internalType\":\"address\",\"name\":\"account\",\"type\":\"address\"},{\"indexed\":true,\"internalType\":\"address\",\"name\":\"sender\",\"type\":\"address\"}],\"name\":\"RoleRevoked\",\"type\":\"event\"},{\"anonymous\":false,\"inputs\":[{\"indexed\":true,\"internalType\":\"uint32\",\"name\":\"code\",\"type\":\"uint32\"},{\"indexed\":true,\"internalType\":\"uint64\",\"name\":\"orgId\",\"type\":\"uint64\"},{\"indexed\":true,\"internalType\":\"address\",\"name\":\"organisation\",\"type\":\"address\"},{\"indexed\":false,\"internalType\":\"address\",\"name\":\"sender\",\"type\":\"address\"}],\"name\":\"RouteCodeRegistered\",\"type\":\"event\"},{\"anonymous\":false,\"inputs\":[{\"indexed\":true,\"internalType\":\"uint32\",\"name\":\"routeCode\",\"type\":\"uint32\"},{\"indexed\":false,\"internalType\":\"uint32[]\",\"name\":\"code\",\"type\":\"uint32[]\"},{\"indexed\":true,\"internalType\":\"uint64\",\"name\":\"orgId\",\"type\":\"uint64\"},{\"indexed\":true,\"internalType\":\"address\",\"name\":\"organisation\",\"type\":\"address\"},{\"indexed\":false,\"internalType\":\"address\",\"name\":\"sender\",\"type\":\"address\"}],\"name\":\"StaticCodesLinked\",\"type\":\"event\"},{\"anonymous\":false,\"inputs\":[{\"indexed\":true,\"internalType\":\"uint64\",\"name\":\"orgId\",\"type\":\"uint64\"},{\"indexed\":true,\"internalType\":\"address\",\"name\":\"organisation\",\"type\":\"address\"},{\"indexed\":false,\"internalType\":\"uint32[]\",\"name\":\"codes\",\"type\":\"uint32[]\"},{\"indexed\":false,\"internalType\":\"address\",\"name\":\"sender\",\"type\":\"address\"}],\"name\":\"StaticCodesRegistered\",\"type\":\"event\"},{\"anonymous\":false,\"inputs\":[{\"indexed\":true,\"internalType\":\"uint32\",\"name\":\"routeCode\",\"type\":\"uint32\"},{\"indexed\":false,\"internalType\":\"uint32[]\",\"name\":\"code\",\"type\":\"uint32[]\"},{\"indexed\":true,\"internalType\":\"uint64\",\"name\":\"orgId\",\"type\":\"uint64\"},{\"indexed\":true,\"internalType\":\"address\",\"name\":\"organisation\",\"type\":\"address\"},{\"indexed\":false,\"internalType\":\"address\",\"name\":\"sender\",\"type\":\"address\"}],\"name\":\"StaticCodesUnlinked\",\"type\":\"event\"},{\"inputs\":[],\"name\":\"DEFAULT_ADMIN_ROLE\",\"outputs\":[{\"internalType\":\"bytes32\",\"name\":\"\",\"type\":\"bytes32\"}],\"stateMutability\":\"view\",\"type\":\"function\"},{\"inputs\":[],\"name\":\"DELEGATOR_ROLE\",\"outputs\":[{\"internalType\":\"bytes32\",\"name\":\"\",\"type\":\"bytes32\"}],\"stateMutability\":\"view\",\"type\":\"function\"},{\"inputs\":[],\"name\":\"EXECUTOR_MANAGER_ROLE\",\"outputs\":[{\"internalType\":\"bytes32\",\"name\":\"\",\"type\":\"bytes32\"}],\"stateMutability\":\"view\",\"type\":\"function\"},{\"inputs\":[],\"name\":\"MAX_LINKED_STATICS_GRADE_A\",\"outputs\":[{\"internalType\":\"uint32\",\"name\":\"\",\"type\":\"uint32\"}],\"stateMutability\":\"view\",\"type\":\"function\"},{\"inputs\":[],\"name\":\"MAX_LINKED_STATICS_GRADE_S\",\"outputs\":[{\"internalType\":\"uint32\",\"name\":\"\",\"type\":\"uint32\"}],\"stateMutability\":\"view\",\"type\":\"function\"},{\"inputs\":[],\"name\":\"MAX_SERIAL_ALLOCATION_GRADE_A\",\"outputs\":[{\"internalType\":\"uint32\",\"name\":\"\",\"type\":\"uint32\"}],\"stateMutability\":\"view\",\"type\":\"function\"},{\"inputs\":[],\"name\":\"MAX_SERIAL_ALLOCATION_GRADE_B\",\"outputs\":[{\"internalType\":\"uint32\",\"name\":\"\",\"type\":\"uint32\"}],\"stateMutability\":\"view\",\"type\":\"function\"},{\"inputs\":[],\"name\":\"MAX_SERIAL_ALLOCATION_GRADE_S\",\"outputs\":[{\"internalType\":\"uint32\",\"name\":\"\",\"type\":\"uint32\"}],\"stateMutability\":\"view\",\"type\":\"function\"},{\"inputs\":[],\"name\":\"MINTER_ROLE\",\"outputs\":[{\"internalType\":\"bytes32\",\"name\":\"\",\"type\":\"bytes32\"}],\"stateMutability\":\"view\",\"type\":\"function\"},{\"inputs\":[],\"name\":\"REGISTRY_ROLE\",\"outputs\":[{\"internalType\":\"bytes32\",\"name\":\"\",\"type\":\"bytes32\"}],\"stateMutability\":\"view\",\"type\":\"function\"},{\"inputs\":[{\"internalType\":\"uint32\",\"name\":\"code\",\"type\":\"uint32\"}],\"name\":\"activateCode\",\"outputs\":[],\"stateMutability\":\"nonpayable\",\"type\":\"function\"},{\"inputs\":[{\"internalType\":\"string\",\"name\":\"blockchain\",\"type\":\"string\"},{\"internalType\":\"string\",\"name\":\"shortName\",\"type\":\"string\"}],\"name\":\"addNetwork\",\"outputs\":[],\"stateMutability\":\"nonpayable\",\"type\":\"function\"},{\"inputs\":[],\"name\":\"allVaultCodes\",\"outputs\":[{\"internalType\":\"uint32[]\",\"name\":\"codes\",\"type\":\"uint32[]\"},{\"internalType\":\"uint32\",\"name\":\"total\",\"type\":\"uint32\"}],\"stateMutability\":\"view\",\"type\":\"function\"},{\"inputs\":[{\"components\":[{\"internalType\":\"string\",\"name\":\"name\",\"type\":\"string\"},{\"internalType\":\"address\",\"name\":\"account\",\"type\":\"address\"},{\"internalType\":\"bytes32\",\"name\":\"ed25519Key\",\"type\":\"bytes32\"}],\"internalType\":\"structIClueTreasury.Executor\",\"name\":\"executor_\",\"type\":\"tuple\"}],\"name\":\"approveExecutor\",\"outputs\":[],\"stateMutability\":\"nonpayable\",\"type\":\"function\"},{\"inputs\":[{\"internalType\":\"string\",\"name\":\"blockchain\",\"type\":\"string\"}],\"name\":\"approvedNetwork\",\"outputs\":[{\"internalType\":\"bool\",\"name\":\"\",\"type\":\"bool\"}],\"stateMutability\":\"view\",\"type\":\"function\"},{\"inputs\":[{\"internalType\":\"uint32\",\"name\":\"code\",\"type\":\"uint32\"}],\"name\":\"archiveCode\",\"outputs\":[],\"stateMutability\":\"nonpayable\",\"type\":\"function\"},{\"inputs\":[],\"name\":\"clueCode\",\"outputs\":[{\"internalType\":\"address\",\"name\":\"\",\"type\":\"address\"}],\"stateMutability\":\"view\",\"type\":\"function\"},{\"inputs\":[{\"internalType\":\"uint32\",\"name\":\"code\",\"type\":\"uint32\"}],\"name\":\"codeData\",\"outputs\":[{\"components\":[{\"internalType\":\"bytes32\",\"name\":\"checksum\",\"type\":\"bytes32\"},{\"internalType\":\"uint64\",\"name\":\"blockNumber\",\"type\":\"uint64\"},{\"internalType\":\"string\",\"name\":\"network\",\"type\":\"string\"}],\"internalType\":\"structIClueTreasury.Data\",\"name\":\"\",\"type\":\"tuple\"}],\"stateMutability\":\"view\",\"type\":\"function\"},{\"inputs\":[{\"internalType\":\"uint32\",\"name\":\"code\",\"type\":\"uint32\"}],\"name\":\"codeOrg\",\"outputs\":[{\"internalType\":\"uint64\",\"name\":\"\",\"type\":\"uint64\"}],\"stateMutability\":\"view\",\"type\":\"function\"},{\"inputs\":[{\"internalType\":\"uint32\",\"name\":\"code\",\"type\":\"uint32\"}],\"name\":\"codeStatus\",\"outputs\":[{\"internalType\":\"enumIClueTreasury.CodeStatus\",\"name\":\"\",\"type\":\"uint8\"}],\"stateMutability\":\"view\",\"type\":\"function\"},{\"inputs\":[{\"internalType\":\"uint32\",\"name\":\"code\",\"type\":\"uint32\"}],\"name\":\"codeType\",\"outputs\":[{\"internalType\":\"enumIClueTreasury.CodeType\",\"name\":\"\",\"type\":\"uint8\"}],\"stateMutability\":\"view\",\"type\":\"function\"},{\"inputs\":[{\"internalType\":\"uint256\",\"name\":\"index\",\"type\":\"uint256\"}],\"name\":\"executorAt\",\"outputs\":[{\"components\":[{\"internalType\":\"string\",\"name\":\"name\",\"type\":\"string\"},{\"internalType\":\"address\",\"name\":\"account\",\"type\":\"address\"},{\"internalType\":\"bytes32\",\"name\":\"ed25519Key\",\"type\":\"bytes32\"}],\"internalType\":\"structIClueTreasury.Executor\",\"name\":\"\",\"type\":\"tuple\"}],\"stateMutability\":\"view\",\"type\":\"function\"},{\"inputs\":[{\"internalType\":\"bytes32\",\"name\":\"ed25519Key\",\"type\":\"bytes32\"}],\"name\":\"executorByKey\",\"outputs\":[{\"components\":[{\"internalType\":\"string\",\"name\":\"name\",\"type\":\"string\"},{\"internalType\":\"address\",\"name\":\"account\",\"type\":\"address\"},{\"internalType\":\"bytes32\",\"name\":\"ed25519Key\",\"type\":\"bytes32\"}],\"internalType\":\"structIClueTreasury.Executor\",\"name\":\"\",\"type\":\"tuple\"}],\"stateMutability\":\"view\",\"type\":\"function\"},{\"inputs\":[],\"name\":\"executorCount\",\"outputs\":[{\"internalType\":\"uint256\",\"name\":\"\",\"type\":\"uint256\"}],\"stateMutability\":\"view\",\"type\":\"function\"},{\"inputs\":[{\"internalType\":\"address\",\"name\":\"account\",\"type\":\"address\"}],\"name\":\"executorOf\",\"outputs\":[{\"components\":[{\"internalType\":\"string\",\"name\":\"name\",\"type\":\"string\"},{\"internalType\":\"address\",\"name\":\"account\",\"type\":\"address\"},{\"internalType\":\"bytes32\",\"name\":\"ed25519Key\",\"type\":\"bytes32\"}],\"internalType\":\"structIClueTreasury.Executor\",\"name\":\"\",\"type\":\"tuple\"}],\"stateMutability\":\"view\",\"type\":\"function\"},{\"inputs\":[{\"internalType\":\"bytes32\",\"name\":\"role\",\"type\":\"bytes32\"}],\"name\":\"getRoleAdmin\",\"outputs\":[{\"internalType\":\"bytes32\",\"name\":\"\",\"type\":\"bytes32\"}],\"stateMutability\":\"view\",\"type\":\"function\"},{\"inputs\":[{\"internalType\":\"bytes32\",\"name\":\"role\",\"type\":\"bytes32\"},{\"internalType\":\"uint256\",\"name\":\"index\",\"type\":\"uint256\"}],\"name\":\"getRoleMember\",\"outputs\":[{\"internalType\":\"address\",\"name\":\"\",\"type\":\"address\"}],\"stateMutability\":\"view\",\"type\":\"function\"},{\"inputs\":[{\"internalType\":\"bytes32\",\"name\":\"role\",\"type\":\"bytes32\"}],\"name\":\"getRoleMemberCount\",\"outputs\":[{\"internalType\":\"uint256\",\"name\":\"\",\"type\":\"uint256\"}],\"stateMutability\":\"view\",\"type\":\"function\"},{\"inputs\":[{\"internalType\":\"bytes32\",\"name\":\"role\",\"type\":\"bytes32\"},{\"internalType\":\"address\",\"name\":\"account\",\"type\":\"address\"}],\"name\":\"grantRole\",\"outputs\":[],\"stateMutability\":\"nonpayable\",\"type\":\"function\"},{\"inputs\":[{\"internalType\":\"bytes32\",\"name\":\"role\",\"type\":\"bytes32\"},{\"internalType\":\"address\",\"name\":\"account\",\"type\":\"address\"}],\"name\":\"hasRole\",\"outputs\":[{\"internalType\":\"bool\",\"name\":\"\",\"type\":\"bool\"}],\"stateMutability\":\"view\",\"type\":\"function\"},{\"inputs\":[{\"internalType\":\"address\",\"name\":\"account\",\"type\":\"address\"}],\"name\":\"isExecutor\",\"outputs\":[{\"internalType\":\"bool\",\"name\":\"\",\"type\":\"bool\"}],\"stateMutability\":\"view\",\"type\":\"function\"},{\"inputs\":[{\"internalType\":\"string\",\"name\":\"blockchain\",\"type\":\"string\"}],\"name\":\"isNetwork\",\"outputs\":[{\"internalType\":\"bool\",\"name\":\"\",\"type\":\"bool\"}],\"stateMutability\":\"view\",\"type\":\"function\"},{\"inputs\":[{\"internalType\":\"uint32\",\"name\":\"routeCode\",\"type\":\"uint32\"},{\"internalType\":\"uint32[]\",\"name\":\"staticCodes\",\"type\":\"uint32[]\"}],\"name\":\"linkStaticCodes\",\"outputs\":[{\"internalType\":\"uint64\",\"name\":\"orgId\",\"type\":\"uint64\"}],\"stateMutability\":\"nonpayable\",\"type\":\"function\"},{\"inputs\":[{\"internalType\":\"address\",\"name\":\"to\",\"type\":\"address\"},{\"internalType\":\"uint32\",\"name\":\"code\",\"type\":\"uint32\"}],\"name\":\"mint\",\"outputs\":[],\"stateMutability\":\"nonpayable\",\"type\":\"function\"},{\"inputs\":[{\"internalType\":\"address\",\"name\":\"to\",\"type\":\"address\"},{\"internalType\":\"uint32[]\",\"name\":\"codes\",\"type\":\"uint32[]\"}],\"name\":\"mintBatch\",\"outputs\":[],\"stateMutability\":\"nonpayable\",\"type\":\"function\"},{\"inputs\":[{\"internalType\":\"string\",\"name\":\"blockchain\",\"type\":\"string\"}],\"name\":\"networkOf\",\"outputs\":[{\"components\":[{\"internalType\":\"string\",\"name\":\"blockchain\",\"type\":\"string\"},{\"internalType\":\"string\",\"name\":\"shortName\",\"type\":\"string\"}],\"internalType\":\"structClueConstants.Network\",\"name\":\"\",\"type\":\"tuple\"}],\"stateMutability\":\"view\",\"type\":\"function\"},{\"inputs\":[{\"internalType\":\"address\",\"name\":\"\",\"type\":\"address\"},{\"internalType\":\"address\",\"name\":\"\",\"type\":\"address\"},{\"internalType\":\"uint256\",\"name\":\"tokenId\",\"type\":\"uint256\"},{\"internalType\":\"bytes\",\"name\":\"\",\"type\":\"bytes\"}],\"name\":\"onERC721Received\",\"outputs\":[{\"internalType\":\"bytes4\",\"name\":\"\",\"type\":\"bytes4\"}],\"stateMutability\":\"view\",\"type\":\"function\"},{\"inputs\":[{\"internalType\":\"uint64\",\"name\":\"orgId\",\"type\":\"uint64\"}],\"name\":\"organisationAddress\",\"outputs\":[{\"internalType\":\"address\",\"name\":\"\",\"type\":\"address\"}],\"stateMutability\":\"view\",\"type\":\"function\"},{\"inputs\":[],\"name\":\"organisationCount\",\"outputs\":[{\"internalType\":\"uint64\",\"name\":\"\",\"type\":\"uint64\"}],\"stateMutability\":\"view\",\"type\":\"function\"},{\"inputs\":[{\"internalType\":\"address\",\"name\":\"organisation\",\"type\":\"address\"}],\"name\":\"organisationId\",\"outputs\":[{\"internalType\":\"uint64\",\"name\":\"\",\"type\":\"uint64\"}],\"stateMutability\":\"view\",\"type\":\"function\"},{\"inputs\":[{\"internalType\":\"uint64\",\"name\":\"orgId\",\"type\":\"uint64\"}],\"name\":\"organisationOf\",\"outputs\":[{\"components\":[{\"internalType\":\"uint64\",\"name\":\"id\",\"type\":\"uint64\"},{\"internalType\":\"string\",\"name\":\"name\",\"type\":\"string\"},{\"internalType\":\"address\",\"name\":\"contractAddress\",\"type\":\"address\"},{\"internalType\":\"uint8\",\"name\":\"verificationLevel\",\"type\":\"uint8\"}],\"internalType\":\"structIClueTreasury.Organisation\",\"name\":\"\",\"type\":\"tuple\"}],\"stateMutability\":\"view\",\"type\":\"function\"},{\"inputs\":[{\"internalType\":\"uint64\",\"name\":\"orgId\",\"type\":\"uint64\"}],\"name\":\"organisationVaultCodes\",\"outputs\":[{\"internalType\":\"uint32[]\",\"name\":\"\",\"type\":\"uint32[]\"}],\"stateMutability\":\"view\",\"type\":\"function\"},{\"inputs\":[{\"internalType\":\"uint32\",\"name\":\"code\",\"type\":\"uint32\"},{\"internalType\":\"bytes32\",\"name\":\"routeChecksum\",\"type\":\"bytes32\"},{\"internalType\":\"uint32[]\",\"name\":\"staticCodes\",\"type\":\"uint32[]\"},{\"internalType\":\"string[]\",\"name\":\"staticNetworks\",\"type\":\"string[]\"},{\"internalType\":\"bytes32[]\",\"name\":\"staticChecksums\",\"type\":\"bytes32[]\"}],\"name\":\"registerRouteCode\",\"outputs\":[{\"internalType\":\"uint64\",\"name\":\"orgId\",\"type\":\"uint64\"}],\"stateMutability\":\"nonpayable\",\"type\":\"function\"},{\"inputs\":[{\"internalType\":\"uint32\",\"name\":\"code\",\"type\":\"uint32\"},{\"internalType\":\"bytes32\",\"name\":\"checksum\",\"type\":\"bytes32\"},{\"internalType\":\"string\",\"name\":\"network\",\"type\":\"string\"}],\"name\":\"registerStaticCode\",\"outputs\":[{\"internalType\":\"uint64\",\"name\":\"orgId\",\"type\":\"uint64\"}],\"stateMutability\":\"nonpayable\",\"type\":\"function\"},{\"inputs\":[{\"internalType\":\"uint32[]\",\"name\":\"codes\",\"type\":\"uint32[]\"},{\"internalType\":\"string[]\",\"name\":\"networks\",\"type\":\"string[]\"},{\"internalType\":\"bytes32[]\",\"name\":\"checksums\",\"type\":\"bytes32[]\"}],\"name\":\"registerStaticCodes\",\"outputs\":[{\"internalType\":\"uint64\",\"name\":\"orgId\",\"type\":\"uint64\"}],\"stateMutability\":\"nonpayable\",\"type\":\"function\"},{\"inputs\":[{\"internalType\":\"bytes32\",\"name\":\"role\",\"type\":\"bytes32\"},{\"internalType\":\"address\",\"name\":\"callerConfirmation\",\"type\":\"address\"}],\"name\":\"renounceRole\",\"outputs\":[],\"stateMutability\":\"nonpayable\",\"type\":\"function\"},{\"inputs\":[{\"internalType\":\"address\",\"name\":\"account\",\"type\":\"address\"}],\"name\":\"revokeExecutor\",\"outputs\":[],\"stateMutability\":\"nonpayable\",\"type\":\"function\"},{\"inputs\":[{\"internalType\":\"bytes32\",\"name\":\"role\",\"type\":\"bytes32\"},{\"internalType\":\"address\",\"name\":\"account\",\"type\":\"address\"}],\"name\":\"revokeRole\",\"outputs\":[],\"stateMutability\":\"nonpayable\",\"type\":\"function\"},{\"inputs\":[{\"internalType\":\"uint32\",\"name\":\"code\",\"type\":\"uint32\"}],\"name\":\"routeStaticCodes\",\"outputs\":[{\"internalType\":\"uint32[]\",\"name\":\"\",\"type\":\"uint32[]\"}],\"stateMutability\":\"view\",\"type\":\"function\"},{\"inputs\":[{\"internalType\":\"uint32\",\"name\":\"code\",\"type\":\"uint32\"}],\"name\":\"routeStaticCount\",\"outputs\":[{\"internalType\":\"uint256\",\"name\":\"\",\"type\":\"uint256\"}],\"stateMutability\":\"view\",\"type\":\"function\"},{\"inputs\":[{\"internalType\":\"uint64\",\"name\":\"orgId\",\"type\":\"uint64\"},{\"internalType\":\"uint8\",\"name\":\"verificationLevel\",\"type\":\"uint8\"}],\"name\":\"setOrganisationVerificationLevel\",\"outputs\":[],\"stateMutability\":\"nonpayable\",\"type\":\"function\"},{\"inputs\":[{\"internalType\":\"uint32\",\"name\":\"staticCode\",\"type\":\"uint32\"}],\"name\":\"staticRoute\",\"outputs\":[{\"internalType\":\"uint32\",\"name\":\"routeCode\",\"type\":\"uint32\"}],\"stateMutability\":\"view\",\"type\":\"function\"},{\"inputs\":[{\"internalType\":\"bytes4\",\"name\":\"id\",\"type\":\"bytes4\"}],\"name\":\"supportsInterface\",\"outputs\":[{\"internalType\":\"bool\",\"name\":\"\",\"type\":\"bool\"}],\"stateMutability\":\"view\",\"type\":\"function\"},{\"inputs\":[{\"internalType\":\"uint32\",\"name\":\"routeCode\",\"type\":\"uint32\"},{\"internalType\":\"uint32[]\",\"name\":\"staticCodes\",\"type\":\"uint32[]\"}],\"name\":\"unlinkStaticCodes\",\"outputs\":[{\"internalType\":\"uint64\",\"name\":\"orgId\",\"type\":\"uint64\"}],\"stateMutability\":\"nonpayable\",\"type\":\"function\"},{\"inputs\":[{\"internalType\":\"uint32\",\"name\":\"code\",\"type\":\"uint32\"},{\"internalType\":\"address\",\"name\":\"organisation\",\"type\":\"address\"}],\"name\":\"vaultCodeAndRegister\",\"outputs\":[{\"internalType\":\"uint64\",\"name\":\"orgId\",\"type\":\"uint64\"}],\"stateMutability\":\"nonpayable\",\"type\":\"function\"},{\"inputs\":[{\"internalType\":\"uint32\",\"name\":\"code\",\"type\":\"uint32\"}],\"name\":\"withdrawCode\",\"outputs\":[],\"stateMutability\":\"nonpayable\",\"type\":\"function\"}]",
	Bin: "0x60a034620005335762005cf090601f38839003908101601f19168201906001600160401b03821183831017620005385780839160409586948552833981010312620005335780516001600160a01b038082169190828203620005335760208094015190811680820362000533576001620000786200054e565b620000826200054e565b6008815267457468657265756d60c01b888201528152620000c2620000a66200054e565b916003928381526208aa8960eb1b8a82015289820152620005ed565b62000111620000d06200054e565b620000da6200054e565b600781526642696e616e636560c81b8a8201528152620000f96200054e565b8381526221272160e91b8a82015289820152620005ed565b620001606200011f6200054e565b620001296200054e565b60078152662837b63cb3b7b760c91b8a8201528152620001486200054e565b838152621413d360ea1b8a82015289820152620005ed565b620001b06200016e6200054e565b620001786200054e565b6008815267417262697472756d60c01b8a8201528152620001986200054e565b8381526220a92160e91b8a82015289820152620005ed565b62000200620001be6200054e565b620001c86200054e565b60088152674f7074696d69736d60c01b8a8201528152620001e86200054e565b600281526104f560f41b8a82015289820152620005ed565b6200024e6200020e6200054e565b620002186200054e565b60048152634261736560e01b8a8201528152620002346200054e565b60048152634241534560e01b8a82015289820152620005ed565b620002a16200025c6200054e565b620002666200054e565b60098152684176616c616e63686560b81b8a8201528152620002876200054e565b6004815263082ac82b60e31b8a82015289820152620005ed565b620002ef620002af6200054e565b620002b96200054e565b6006815265536f6c616e6160d01b8a8201528152620002d76200054e565b8381526214d3d360ea1b8a82015289820152620005ed565b6200033b620002fd6200054e565b620003076200054e565b60048152632a3937b760e11b8a8201528152620003236200054e565b838152620a8a4b60eb1b8a82015289820152620005ed565b6200038a620003496200054e565b620003536200054e565b60078152662134ba31b7b4b760c91b8a8201528152620003726200054e565b8381526242544360e81b8a82015289820152620005ed565b5515620005225790849160805260008051602062005cb08339815191526200045a600092828452600187526001858520019283549360008051602062005cd0833981519152809155807fbd79b86ffe0ab8e8776151514217cd7cacd52c909f66475c3af44e129f0b00ff9583878980a48060008051602062005c90833981519152958688528660018a8a20019183835493558980a46200042a8362000947565b62000506575b6200043b83620009c8565b620004ea575b506200044d8262000a5a565b620004ce575b5062000ae7565b620004b0575b825161504f908162000c01823960805181818161087c0152818161133d015281816121980152818161266601528181612af801528181612b8601528181614452015281816149200152614a7a0152f35b620004c2946002918352522062000b73565b50388082818062000460565b845260028752620004e28686862062000b73565b503862000453565b855260028852620004fe8787872062000b73565b503862000441565b858052600289526200051b8888882062000b73565b5062000430565b8451633d219c1d60e01b8152600490fd5b600080fd5b634e487b7160e01b600052604160045260246000fd5b60408051919082016001600160401b038111838210176200053857604052565b90600182811c92168015620005a0575b60208310146200058a57565b634e487b7160e01b600052602260045260246000fd5b91607f16916200057e565b919082519283825260005b848110620005d8575050826000602080949584010152601f8019910116010190565b602081830181015184830182015201620005b6565b80515115801562000939575b6200092757805180516020809201209160009280845283835260019062000626826040872001546200056e565b620008fb578452838352604084208251805190926001600160401b03929091838111620008e7579082916200065c82546200056e565b95601f9687811162000895575b5088908783116001146200082e578a91908362000822575b5050600019600383901b1c191690831b1781555b01928585019687519081519485116200080e57620006b486546200056e565b838111620007c6575b50879285116001146200074357938060008051602062005c708339815191529997946200072c979482946200071e9b989462000737575b50501b916000199060031b1c19161790555b519251604051948594606086526060860190620005ab565b9184830390850152620005ab565b3360408301520390a1565b015192503880620006f4565b9190601f949394198416868452888420935b818110620007b05750926200071e989592859260008051602062005c708339815191529b99966200072c99961062000796575b505050811b01905562000706565b015160001960f88460031b161c1916905538808062000788565b8284015185559386019392890192890162000755565b8682528882208480880160051c8201928b891062000804575b0160051c019085905b828110620007f8575050620006bd565b838155018590620007e8565b92508192620007df565b634e487b7160e01b81526041600452602490fd5b01519050388062000681565b838b52898b209190601f1984168c5b8c8282106200087e575050908487959493921062000864575b505050811b01815562000695565b015160001960f88460031b161c1916905538808062000856565b83850151865589989095019493840193016200083d565b9091928094508a52888a208780850160051c8201928b8610620008dd575b90879695949392910160051c01905b818110620008d1575062000669565b8b8155869501620008c2565b92508192620008b3565b634e487b7160e01b88526041600452602488fd5b50505190620009236040519283926313cd92f160e11b845260048401526024830190620005ab565b0390fd5b6040516386eab41b60e01b8152600490fd5b5060208101515115620005f9565b6001600160a01b031660008181527fa6eef7e35abe7026729641147f7915573c7e97b47efa546f5f6e3230263bcb49602052604081205490919060ff16620009c45781805260016020526040822081835260205260408220600160ff19825416179055339160008051602062005c508339815191528180a4600190565b5090565b6001600160a01b031660008181527f966290b26546d73b7cca91b16c62dd100e17d324de7c33c9f6281bfb2c4eaf10602052604081205490919060008051602062005cd08339815191529060ff1662000a555780835260016020526040832082845260205260408320600160ff1982541617905560008051602062005c50833981519152339380a4600190565b505090565b6001600160a01b031660008181527f64e21244e91af723e1b962171ed4828dcecc0d7b89872e516a5db8266da80000602052604081205490919060008051602062005cb08339815191529060ff1662000a555780835260016020526040832082845260205260408320600160ff1982541617905560008051602062005c50833981519152339380a4600190565b6001600160a01b031660008181527e25aaf7519c296722c64380f60289d9fc58c9ca0dc46e92e3da83dbdb0b5ecd602052604081205490919060008051602062005c908339815191529060ff1662000a555780835260016020526040832082845260205260408320600160ff1982541617905560008051602062005c50833981519152339380a4600190565b9190600183016000908282528060205260408220541560001462000bfa578454946801000000000000000086101562000be6576001860180825586101562000bd257836040949596828552602085200155549382526020522055600190565b634e487b7160e01b83526032600452602483fd5b634e487b7160e01b83526041600452602483fd5b5092505056fe6080604052600436101561001257600080fd5b60003560e01c806301ffc9a714610392578063042155b11461038d57806312ebfeaf1461038857806312fefeb814610383578063150b7a021461037e57806319ec6f9a146102de5780631c0f0b6b1461037957806322e18c9b14610374578063248a9ca31461036f5780632f2ff15d1461036a578063316d015b14610365578063317ac40b1461036057806336568abe1461035b578063385b8a5314610356578063393a82ef146103515780633d1f36711461034c5780633dde499a1461034757806342f1e8791461034257806343968aa01461033d5780634fe5d430146103385780635fdbccc91461033357806370c639421461032e578063758753be14610329578063848676a2146103245780638ab9efb51461031f5780638ec1f4ca1461031a5780638f3df2f8146103155780638f9e05f8146103105780639010d07c1461030b57806391d148541461030657806397b8a3a7146103015780639fdf639f146102fc578063a086d36d146102f7578063a217fddf146102f2578063b04ec463146102ed578063c104636d146102e8578063c48b95ce146102e3578063c93d24a0146102de578063ca15c873146102d9578063cbe574ca146102d4578063d35e29d7146102cf578063d5101251146102ca578063d52c842f146102c5578063d5391393146102c0578063d547741f146102bb578063d99930f2146102b6578063dd6d722f146102b1578063debfda30146102ac578063df8117d8146102a7578063e5a46e45146102a2578063e733054f1461029d578063e7402d2a14610298578063e75551cc14610293578063f1179d171461028e578063f33ae79d146102895763fd3482481461028457600080fd5b612d94565b612d21565b612d02565b612c83565b612c3e565b612b27565b612ae2565b6129f8565b6129b4565b612998565b6128dc565b612898565b61285d565b612836565b6126d9565b612625565b6125ea565b6125be565b61092b565b6120e5565b612030565b611eff565b611ee3565b611e9d565b611e1b565b611de0565b611d9c565b611d55565b611cb1565b611a4d565b611a2f565b6119e8565b61193c565b6118f8565b6118d9565b611687565b611642565b6115f4565b61157f565b611560565b6114e0565b6111cc565b611191565b611144565b610e90565b610e53565b610dde565b610daf565b610a99565b610964565b610831565b6106ce565b610685565b610446565b346104415760203660031901126104415760043563ffffffff60e01b8116809103610441576103e79063ce761f7760e01b8114908115610430575b81156103eb575b5060405190151581529081906020820190565b0390f35b635a05180f60e01b811491508115610405575b50386103d4565b637965db0b60e01b81149150811561041f575b50386103fe565b6301ffc9a760e01b14905038610418565b63d1c942dd60e01b811491506103cd565b600080fd5b346104415760031960203682011261044157600480356001600160401b0381116104415760608183019382360301126104415761048233613f7e565b61048e60248201612e2a565b6001600160a01b0392818416928315610652576104ab8680612e34565b9050156106425760440135938415610626576104e16104d4866000526012602052604060002090565b546001600160a01b031690565b90811684811515918261061b575b50506105ec5750506105986105a8946105928361052c7f097cdf439f8d831d04bd688858dc2c317cb26f23ab334f6bf728e754b8473cd695612e9f565b600181015461054b906001600160a01b03165b6001600160a01b031690565b6105ad575061055981612f6d565b60135461056582612eb9565b555b6105798361057483612e9f565b613065565b61058d876000526012602052604060002090565b612eea565b80612e34565b6040513396909283929083613169565b0390a4005b600201548781036105bf575b50610567565b6105d66105e6916000526012602052604060002090565b80546001600160a01b0319169055565b386105b9565b6040805163056f760960e31b81529283018681526001600160a01b0390921660208301528291010390fd5b0390fd5b1415905084386104ef565b60405163c3a8295f60e01b815280830186815281906020010390fd5b506040516311c3b22360e01b8152fd5b5060405163932b553760e01b81526001600160a01b0390921690820190815281906020010390fd5b600091031261044157565b3461044157600036600319011261044157602060405160288152f35b9181601f84011215610441578235916001600160401b038311610441576020838186019501011161044157565b34610441576040366003190112610441576001600160401b03600435818111610441576106ff9036906004016106a1565b91906024359182116104415761073f61071f6107489336906004016106a1565b91909261072b33614007565b6040519561073887613191565b3691613266565b84523691613266565b602082019080825282515115908115610816575b50610804578151602081519101206107896001610783836000526000602052604060002090565b01613e16565b6107e557916107cc816107c77fcd26cf13f682bfb1c1349c1ef6d91a1c560b0f1e471add6d423ffe58ac786a3f956000526000602052604060002090565b614147565b5190516107e0604051928392339184614230565b0390a1005b82516040516313cd92f160e11b81529081906106179060048301614136565b6040516386eab41b60e01b8152600490fd5b905051153861075c565b6001600160a01b0381160361044157565b346104415760803660031901126104415761084d600435610820565b610858602435610820565b6064356001600160401b038111610441576108779036906004016106a1565b5050337f00000000000000000000000000000000000000000000000000000000000000006001600160a01b0316148015906108f0575b80156108e2575b6108ca57604051630a85bd0160e11b8152602090f35b60405163ac35c5c360e01b8152336004820152602490fd5b5060165460443514156108b4565b5060ff60155416156108ad565b602060031982011261044157600435906001600160401b03821161044157610927916004016106a1565b9091565b3461044157602061094461093e366108fd565b90613e20565b6040519015158152f35b600435906001600160401b038216820361044157565b346104415760403660031901126104415761097d61094e565b6024359060ff82168203610441576001600160401b039061099d33614007565b16600081815260066020526040902060020180546001600160a01b031615610a0a57805460ff60a01b191660a084901b60ff60a01b1617905560405160ff909216825233917f159082828c407e210329ae2db273c8835a233a934a030e2a2d27d839b0b7538d90602090a3005b604051635377822360e01b815260048101839052602490fd5b63ffffffff81160361044157565b9181601f84011215610441578235916001600160401b038311610441576020808501948460051b01011161044157565b90604060031983011261044157600435610a7a81610a23565b91602435906001600160401b0382116104415761092791600401610a31565b3461044157610aa736610a61565b610aaf61426a565b8015610d9d5760328111610d7c57610ac881808461428d565b610ad0614312565b610aec610adf869593956132cf565b546001600160401b031690565b6001600160401b03858116949116849003610d6057610b14610b0d876132e5565b5460ff1690565b610b1d816119d9565b6002809103610d4257610b32610b0d886132fb565b610b3b81612c27565b600281141580610d2e575b610d105750610b5487613311565b60005b838110610bcf576103e7888a89897f47a1870e87a77f0461a97259141847727026ad82b205f65ee519247fb8b845918a8a610ba860405192839263ffffffff60018060a01b038316991696846133aa565b0390a4610bb56001600355565b604051918291826001600160401b03909116815260200190565b610be2610bdd828689613390565b6133a0565b87610bfe610bf2610adf846132cf565b6001600160401b031690565b03610cf1576001610c11610b0d836132e5565b610c1a816119d9565b03610cd257610c2b610b0d826132fb565b610c3481612c27565b848103610cb55750610c52610c4882613327565b5463ffffffff1690565b63ffffffff808c16911603610c8e5790610c88610c7b83610c768d60019688614375565b613327565b805463ffffffff19169055565b01610b57565b604051630fb1568360e31b815263ffffffff9182166004820152908a166024820152604490fd5b604051637d6bc46b60e11b81529182916106179160048401613373565b60405162dbab4160e01b815263ffffffff919091166004820152602490fd5b6040516312a262b560e31b8152908190610617908b9060048401613353565b604051637f2bb86f60e01b8152908190610617908a60048401613373565b50610d3881612c27565b6004811415610b46565b604051634a5bf41560e01b815263ffffffff88166004820152602490fd5b6040516312a262b560e31b815280610617878960048401613353565b60405163bb1cb70b60e01b8152600481019190915260326024820152604490fd5b60405163ad6d482f60e01b8152600490fd5b346104415760203660031901126104415760043560005260016020526020600160406000200154604051908152f35b3461044157604036600319011261044157602435600435610dfe82610820565b6000918183526001602052610e1b6001604085200154339061411d565b610e258183614d3e565b610e2d578280f35b908252600260205260408220610e4c916001600160a01b031690614e16565b5038808280f35b34610441576020366003190112610441576020600435610e7281610a23565b63ffffffff8091166000526010825260406000205416604051908152f35b3461044157610e9e36610a61565b91610ea761426a565b8215610d9d576032831161112457610ec083808461428d565b610ec8614312565b9092610ed6610adf846132cf565b6001600160401b0385811693911683900361110457610ef7610b0d856132e5565b90610f01826119d9565b60028092036110e657610f16610b0d866132fb565b610f1f81612c27565b600281036110c85750610f3185613311565b91610f3d88845461342b565b92610f478761442f565b9363ffffffff9485811682116110aa57505060005b898110610fa857505050957fdf6b8fce35ee3f8d7816d4718109e08dbd851af8913c66ced2e6441b4fccb6e991610ba86103e79860405193849360018060a01b038316991696846133aa565b610fb6610bdd828c89613390565b87610fc6610bf2610adf846132cf565b0361108b576001610fd9610b0d836132e5565b610fe2816119d9565b03610cd257610ff3610b0d826132fb565b610ffc81612c27565b848103610cb55750611010610c4882613327565b86811661106557509061105f8961104a846110406110398961103360019961333d565b016134ee565b8885614512565b610c7681886135ac565b9063ffffffff1663ffffffff19825416179055565b01610f5c565b6040516347e3af6760e01b815263ffffffff928316600482015291166024820152604490fd5b6040516312a262b560e31b8152908190610617908c9060048401613353565b60405163bda1d91160e01b8152918291610617918b60048501613438565b604051637d6bc46b60e11b8152908190610617908860048401613373565b604051634a5bf41560e01b815263ffffffff86166004820152602490fd5b50506040516312a262b560e31b8152928392610617925060048401613353565b60405163bb1cb70b60e01b81526004810184905260326024820152604490fd5b346104415760403660031901126104415760243561116181610820565b336001600160a01b0382160361117f5761117d906004356145aa565b005b60405163334bd91960e11b8152600490fd5b346104415760003660031901126104415760206040517f9932ac90c712958ddf268e2164fb3d9392ce2e7e670a8ecda984ca525e159ca88152f35b346104415760203660031901126104415760048035906111eb82610a23565b6111f361426a565b6111ff610adf836132cf565b6001600160401b038116801561143a5761122b600261121d8461329d565b01546001600160a01b031690565b604051632474521560e21b81526001600160a01b0393919060208180611253338a8301612e66565b03818886165afa9081156113bd5760009161140b575b50156113df5750849061127e610b0d836132fb565b61128781612c27565b600181036113c25750906112fb916112b26112a1836132cf565b805467ffffffffffffffff19169055565b6112c86112be836132e5565b805460ff19169055565b6112d96112d48361333d565b61363c565b6112ea6112e583613311565b613653565b6112f6610c7b83613327565b614652565b61130484614710565b339063ffffffff85167ffa56434d860ca230f5b10990865d9857eaf93fb598fbdf5cd266334355a63e43600080a461133b836147d5565b7f00000000000000000000000000000000000000000000000000000000000000001691823b156104415761138b9260009283604051809681958294632142170760e11b845233903090850161367d565b03925af180156113bd576113a4575b61117d6001600355565b806113b16113b7926131ac565b8061067a565b3861139a565b6135e7565b604051630a48f29960e41b81529081906106179085838a01613373565b60408051639b5f6cd160e01b81526001600160a01b039092168287019081523360208201528291010390fd5b61142d915060203d602011611433575b6114258183613210565b8101906135cf565b38611269565b503d61141b565b505060405163418c05d760e11b815263ffffffff90921690820190815281906020010390fd5b60005b8381106114735750506000910152565b8181015183820152602001611463565b9060209161149c81518092818552858086019101611460565b601f01601f1916010190565b60208152606060406114c584518360208601526080850190611483565b60208501516001600160a01b03168483015293015191015290565b34610441576020366003190112610441576004356114fc6136a4565b5060135481101561154857600080516020614fda83398151915201546001600160a01b031660009081526011602052604090206103e79061153c906136c4565b604051918291826114a8565b60249060405190637c7dd30960e11b82526004820152fd5b346104415760003660031901126104415760206040516308f0d1808152f35b346104415760003660031901126104415760206040517fc2979137d1774e40fe2638d355bf7a7b092be4c67f242aad1655e1e27f9df9cc8152f35b90815180825260208080930193019160005b8281106115da575050505090565b835163ffffffff16855293810193928101926001016115cc565b34610441576020366003190112610441576001600160401b0361161561094e565b1660005260086020526103e761162e6040600020613703565b6040519182916020835260208301906115ba565b34610441576020366003190112610441576001600160401b0361166361094e565b166000526006602052602060018060a01b0360026040600020015416604051908152f35b346104415760003660031901126104415760408051600a548082529091908260208101600a6000527fc65a7bb8d6351c1cf70c95a316cc6a92839c986682d98bc35f958f4883f9d2a8926000905b8060078301106118165761172b9454918181106117ff575b8181106117e5575b8181106117ca575b8181106117af575b818110611794575b818110611779575b81811061175e575b10611750575b500383613210565b63ffffffff82511661174682519383859485528401906115ba565b9060208301520390f35b60e01c815260200138611723565b60c083901c63ffffffff16845292600190602001930161171d565b60a083901c63ffffffff168452926001906020019301611715565b608083901c63ffffffff16845292600190602001930161170d565b606083901c63ffffffff168452926001906020019301611705565b82871c63ffffffff168452926001906020905b0193016116fd565b602083811c63ffffffff16855290936001910193016116f5565b63ffffffff831684529260019060200193016116ed565b9160089193506101006001916118cb87546118c063ffffffff6118408582851663ffffffff169052565b61185760208285828901921c1663ffffffff169052565b63ffffffff838d1c821616858d01525b61187e60608285828901921c1663ffffffff169052565b61189560808285828901921c1663ffffffff169052565b6118ac60a08285828901921c1663ffffffff169052565b60c09083828701921c1663ffffffff169052565b60e090811c90830152565b0194019201859293916116d5565b34610441576000366003190112610441576020604051631dcd65008152f35b346104415760203660031901126104415763ffffffff60043561191a81610a23565b16600052600760205260206001600160401b0360406000205416604051908152f35b34610441576020366003190112610441576103e760043561195c81610820565b6119646136a4565b5060018060a01b038091166000526011602052600260406000206040519261198b846131bf565b6040516119a38161199c8186613458565b0382613210565b8452600182015416602084015201546040820152604051918291826114a8565b634e487b7160e01b600052602160045260246000fd5b600311156119e357565b6119c3565b346104415760203660031901126104415763ffffffff600435611a0a81610a23565b16600052600d60205260ff6040600020541660405160038210156119e3576020918152f35b34610441576000366003190112610441576020601354604051908152f35b346104415760603660031901126104415760046001600160401b03813581811161044157611a7e9036908401610a31565b919060243582811161044157611a979036908601610a31565b93909460443584811161044157611ab19036908301610a31565b96611aba61426a565b8315611c525760328411611c2c57868403611c1b57878403611c0a57611ae184808761428d565b611ae9614312565b9890978743169160005b878110611b4d57506103e78a8a8a7feabf21237cbb173cac0ad1153c7ef1a57500090ff05218be07c13465d164beea8f8c611b4060405192839260018060a01b03821697891696846133aa565b0390a3610bb56001600355565b611b58818388613390565b358015611bf957611b6a82858861382d565b611b7b611b778284613e20565b1590565b611bdd5791611bd28e611bc8611bd7948f968f611ba2610bdd8b611ba99360019d9c613390565b94856148f4565b611bb1613231565b9586526001600160401b038c166020870152610738565b604084015261333d565b61392f565b01611af3565b604051630bfda35f60e11b815291829161061791838d01613169565b604051634193c61160e01b81528890fd5b60405163ef0ec6d560e01b81528390fd5b604051634afaff6960e01b81528390fd5b50506040805163bb1cb70b60e01b81529182019283526032602084015290918291010390fd5b60405163ad6d482f60e01b81528390fd5b602081526001600160401b038251166020820152608060ff6060611c95602086015184604087015260a0860190611483565b60408601516001600160a01b0316858301529401511691015290565b34610441576020366003190112610441576103e7611ccd61094e565b6040600060608251611cde816131da565b828152816020820152828482015201526001600160401b03809216600052600660205260ff600282600020835194611d15866131da565b81541685528351611d2d8161199c8160018601613458565b602086015201546001600160a01b0381168385015260a01c1660608301525191829182611c63565b346104415760403660031901126104415760043560005260026020526020611d836024356040600020612f55565b905460405160039290921b1c6001600160a01b03168152f35b3461044157604036600319011261044157602060ff611dd4602435611dc081610820565b600435600052600184526040600020612ed3565b54166040519015158152f35b346104415760003660031901126104415760206040517f1948e62cb88693562db3600e12aba035ba28da4a0626473ef28234bb890540738152f35b346104415760a036600319011261044157600435611e3881610a23565b6001600160401b0360443581811161044157611e58903690600401610a31565b9260643583811161044157611e71903690600401610a31565b90608435948511610441576103e795611e91610bb5963690600401610a31565b959094602435906139fe565b3461044157602036600319011261044157600435611eba81610820565b60018060a01b0316600052600560205260206001600160401b0360406000205416604051908152f35b3461044157600036600319011261044157602060405160008152f35b3461044157606036600319011261044157600435611f1c81610a23565b602435906001600160401b0360443581811161044157611f409036906004016106a1565b929093611f4b61426a565b801561201e57611f5e611b778587613e20565b6120025793611fb16103e795611fa3611f75614312565b949097611f8289886148f4565b611f8a613231565b9384526001600160401b03438916166020850152610738565b6040820152611bd28461333d565b60408051600181526001600160a01b0392909216602083018190529385169263ffffffff16917fff1f289f0e7892e81da535db1123fc2ae9bce8ce4b5398a36d1690eabcb75dbd9181908101610ba8565b604051630bfda35f60e11b815280610617868860048401613169565b604051634193c61160e01b8152600490fd5b346104415761203e366108fd565b61206360409283519261205084613191565b6060845260606020809501523691613266565b818151910120600052600081526103e76001836120d281600020946120b583519661208d88613191565b845161209d8161199c8185613458565b88526120ae85518097819301613458565b0385613210565b808601938452825196879682885251918701526060860190611483565b915190601f198584030190850152611483565b346104415760408060031936011261044157600480359161210583610a23565b6024359161211283610820565b61211a61426a565b6001600160a01b03936000848616801580156125ac575b61259c578451632474521560e21b8152602090818180612153338a8301612e66565b0381865afa9081156113bd57849161257f575b501561255457612178610adf856132cf565b926001600160401b0393848116612538575086516331a9108f60e11b81527f00000000000000000000000000000000000000000000000000000000000000008a16999083818c81806121d78c828f0163ffffffff909116815260200190565b03915afa9283156113bd5792612509575b50339116036124ea576001600160a01b038716600090815260056020526040902061221290610adf565b96838816156123aa575b50509061231b9161223587612230866132cf565b613844565b61225b84612256896001600160401b03166000526008602052604060002090565b6135ac565b612278876001600160401b03166000526008602052604060002090565b5461229b856122868a6132b6565b9063ffffffff16600052602052604060002090565b556122a58461356d565b600a546122c28563ffffffff16600052600b602052604060002090565b55855133815263ffffffff85169288169083907f34e6d4294292dde99b5d82a49afada72c70b81868740f9ed618be4c1884676ef90602090a46123048361480c565b612316600160ff196015541617601555565b601655565b843b156104415761234794600092838551809881958294632142170760e11b845230903390850161367d565b03925af19283156113bd576103e793612397575b5061236b60ff1960155416601555565b6123756000601655565b61237f6001600355565b51918291826001600160401b03909116815260200190565b806113b16123a4926131ac565b3861235b565b92919096506123c085546001600160401b031690565b82808216146124da576123d290613bd5565b6123f2816001600160401b03166001600160401b03196004541617600455565b809787519063438b12d160e01b82526000828981875afa9182156113bd5761231b9661248593612470926000916124b7575b50516001600160a01b0382166000908152600560205260409020612449908790613844565b61245161323e565b6001600160401b0387168152938401526001600160a01b03168a830152565b600060608201526124808361329d565b613cd3565b81833392167fe22eb106577a7c663529e87e0512f31e3ba58336f9f504c5376d05489bcd4d6f600080a490913861221c565b6124d491503d806000833e6124cc8183613210565b810190613c3a565b38612424565b865163b9ee89bf60e01b81528690fd5b505083516312068bd960e01b8152928392610617925033918401613bb5565b61252a919250833d8511612531575b6125228183613210565b810190613ba0565b90386121e8565b503d612518565b87516324bb471160e01b81529081906106179088838b01613353565b8551639b5f6cd160e01b81526001600160a01b03881681870190815233602082015281906040010390fd5b6125969150823d8411611433576114258183613210565b38612166565b8451633f5962c360e21b81528490fd5b506125b9611b7787614c63565b612131565b346104415760203660031901126104415760043560005260026020526020604060002054604051908152f35b346104415760203660031901126104415763ffffffff60043561260c81610a23565b16600052600f6020526020604060002054604051908152f35b3461044157600060403660031901126126d65760043561264481610820565b816024359161265283610a23565b61265b3361406f565b6001600160a01b03907f0000000000000000000000000000000000000000000000000000000000000000821690813b156126d2578360449263ffffffff60405197889687956340c10f1960e01b87521660048601521660248401525af180156113bd576126c6575080f35b6126cf906131ac565b80f35b8380fd5b80fd5b34610441576020366003190112610441576004356126f681610820565b6126ff33613f7e565b61270881612e9f565b60018101546001600160a01b039190821615612815576105d660026127399201546000526012602052604060002090565b61274b61274583612eb9565b54613e50565b612756601354613e50565b8082036127af575b5050612768613e75565b600061277383612eb9565b5561278561278083612e9f565b613ebc565b3391167f7575ca93f396e55f3340b3093036ba963f2bddbd35a745f5a4ffed7d4b976f19600080a3005b6128076127d66127c161280d93612f35565b905460039190911b1c6001600160a01b031690565b92612802846127e483612f35565b90919060018060a01b038084549260031b9316831b921b1916179055565b613418565b91612eb9565b55388061275e565b6040516302cf3fb360e51b81526001600160a01b0384166004820152602490fd5b346104415760003660031901126104415760206001600160401b0360045416604051908152f35b346104415760003660031901126104415760206040517f9f2df0fed2c77648de5860a4cc508cd0818c85b8b8a1ab4ceeef8d981c8956a68152f35b346104415760403660031901126104415761117d6024356004356128bb82610820565b8060005260016020526128d7600160406000200154339061411d565b6145aa565b34610441576020366003190112610441576004356128f981610a23565b612902336140c6565b63ffffffff811660005260076020526001600160401b0361292f60406000206001600160401b0390541690565b161561297857612941610b0d826132fb565b9061294b82612c27565b6002820361295c5761117d90614846565b610617604051928392637d6bc46b60e11b845260048401613373565b60405163418c05d760e11b815263ffffffff919091166004820152602490fd5b34610441576000366003190112610441576020604051600f8152f35b346104415760203660031901126104415760206004356129d381610820565b60018060a01b0380911660005260118252600160406000200154161515604051908152f35b3461044157602036600319011261044157600435612a1581610a23565b612a21610adf826132cf565b6001600160401b03811615612ac45761053f600261121d612a419361329d565b3303612aa557612a53610b0d826132fb565b90612a5d82612c27565b600282141580612a91575b612a755761117d90614880565b61061760405192839263febaa4cb60e01b845260048401613373565b50612a9b82612c27565b6003821415612a68565b60405163fe9b069560e01b815290819061061790339060048401613bb5565b60405163418c05d760e11b815263ffffffff83166004820152602490fd5b34610441576000366003190112610441576040517f00000000000000000000000000000000000000000000000000000000000000006001600160a01b03168152602090f35b3461044157604036600319011261044157600435612b4481610820565b6024356001600160401b03811161044157612b63903690600401610a31565b9190612b6e3361406f565b612b7783613eeb565b9260005b818110612bf95750507f00000000000000000000000000000000000000000000000000000000000000006001600160a01b0316929050823b1561044157612bdc92600092836040518096819582946375ceb34160e01b845260048401613f31565b03925af180156113bd57612bec57005b806113b161117d926131ac565b80612c16612c0d610bdd6001948688613390565b63ffffffff1690565b612c208288613f1d565b5201612b7b565b600511156119e357565b9060058210156119e35752565b346104415760203660031901126104415763ffffffff600435612c6081610a23565b16600052600c602052602060ff60406000205416612c816040518092612c31565bf35b3461044157602036600319011261044157612c9c6136a4565b5060043560005260126020526103e760018060a01b036040818160002054166000526011602052600281600020825193612cd5856131bf565b8351612ce58161199c8186613458565b8552600182015416602085015201548183015251918291826114a8565b346104415760003660031901126104415760206040516311e1a3008152f35b346104415760203660031901126104415763ffffffff600435612d4381610a23565b16600052600f6020526103e761162e6040600020613703565b60806040612d919360208452805160208501526001600160401b03602082015116828501520151916060808201520190611483565b90565b34610441576020366003190112610441576103e7600435612db481610a23565b63ffffffff6040916060838051612dca816131bf565b6000815260006020820152015216600052600e60205280600020906002612e1c825193612df6856131bf565b805485526001600160401b03600182015416602086015261199c84518094819301613458565b818301525191829182612d5c565b35612d9181610820565b903590601e198136030182121561044157018035906001600160401b0382116104415760200191813603831361044157565b7f9715bba38d6b2b521dc14f3778a63487aefa916e5adf27d24b395e9e13d7dabc81526001600160a01b03909116602082015260400190565b6001600160a01b0316600090815260116020526040902090565b6001600160a01b0316600090815260146020526040902090565b9060018060a01b0316600052602052604060002090565b80546001600160a01b0319166001600160a01b03909216919091179055565b634e487b7160e01b600052604160045260246000fd5b634e487b7160e01b600052603260045260246000fd5b601354811015612f5057601360005260206000200190600090565b612f1f565b8054821015612f505760005260206000200190600090565b60135490600160401b821015612fac576001820180601355821015612f50576013600052612faa91600080516020614fda83398151915201612eea565b565b612f09565b90600182811c92168015612fe1575b6020831014612fcb57565b634e487b7160e01b600052602260045260246000fd5b91607f1691612fc0565b916130059183549060031b91821b91600019901b19161790565b9055565b818110613014575050565b60008155600101613009565b9190601f811161302f57505050565b612faa926000526020600020906020601f840160051c8301931061305b575b601f0160051c0190613009565b909150819061304e565b906130708180612e34565b906001600160401b038211612fac576130938261308d8654612fb1565b86613020565b600090601f83116001146130f75782604093600295936130ca936000926130ec575b50508160011b916000199060031b1c19161790565b84555b6130e56130dc60208301612e2a565b60018601612eea565b0135910155565b0135905038806130b5565b601f1983169161310c86600052602060002090565b92815b81811061315157509260019285926040966002989610613137575b505050811b0184556130cd565b0135600019600384901b60f8161c1916905538808061312a565b9193602060018192878701358155019501920161310f565b90918060409360208452816020850152848401376000828201840152601f01601f1916010190565b604081019081106001600160401b03821117612fac57604052565b6001600160401b038111612fac57604052565b606081019081106001600160401b03821117612fac57604052565b608081019081106001600160401b03821117612fac57604052565b60a081019081106001600160401b03821117612fac57604052565b90601f801991011681019081106001600160401b03821117612fac57604052565b60405190612faa826131bf565b60405190612faa826131da565b6001600160401b038111612fac57601f01601f191660200190565b9291926132728261324b565b916132806040519384613210565b829481845281830111610441578281602093846000960137010152565b6001600160401b03166000526006602052604060002090565b6001600160401b03166000526009602052604060002090565b63ffffffff166000526007602052604060002090565b63ffffffff16600052600d602052604060002090565b63ffffffff16600052600c602052604060002090565b63ffffffff16600052600f602052604060002090565b63ffffffff166000526010602052604060002090565b63ffffffff16600052600e602052604060002090565b63ffffffff90911681526001600160401b03909116602082015260400190565b916020612faa92949363ffffffff60408201961681520190612c31565b9190811015612f505760051b0190565b35612d9181610a23565b6040808252810183905292939291606083019060005b8181106133db575050602091509360018060a01b0316910152565b909160019063ffffffff85356133f081610a23565b168152602094850194019291016133c0565b634e487b7160e01b600052601160045260246000fd5b906001820180921161342657565b613402565b9190820180921161342657565b63ffffffff91821681526020810192909252909116604082015260600190565b80546000939261346782612fb1565b918282526020936001916001811690816000146134cf575060011461348e575b5050505050565b90939495506000929192528360002092846000945b8386106134bb57505050500101903880808080613487565b8054858701830152940193859082016134a3565b60ff19168685015250505090151560051b010191503880808080613487565b90612faa6135029260405193848092613458565b0383613210565b90600a54821015612f5057600a600052600382901c7fc65a7bb8d6351c1cf70c95a316cc6a92839c986682d98bc35f958f4883f9d2a8019160021b601c1690565b9190918054831015612f5057600052601c60206000208360031c019260021b1690565b600a5490600160401b821015612fac57613590826001612faa9401600a55613509565b90919063ffffffff8084549260031b9316831b921b1916179055565b80549190600160401b831015612fac5782613590916001612faa9501815561354a565b90816020910312610441575180151581036104415790565b6040513d6000823e3d90fd5b6135fd8154612fb1565b9081613607575050565b81601f60009311600114613619575055565b908083918252613638601f60208420940160051c840160018501613009565b5555565b6002612faa916000815560006001820155016135f3565b80546000825580613662575050565b612faa9160005260076020600020910160031c810190613009565b6001600160a01b0391821681529116602082015263ffffffff909116604082015260600190565b604051906136b1826131bf565b6000604083606081528260208201520152565b906040516136d1816131bf565b60406002829482516136e78161199c8185613458565b845260018101546001600160a01b031660208501520154910152565b9060408051809380549261372a61371e858560209181520190565b92600052602060002090565b936000915b8160078401106137ca5750612faa9454918181106137b3575b818110613799575b818110613780578181106117af57818110611794578181106117795781811061175e571061175057500383613210565b604083901c63ffffffff168452926001906020906117dd565b602083811c63ffffffff1685529093600191019301613750565b63ffffffff83168452926001906020019301613748565b935091600161010060089261381e88546118c063ffffffff6137f38582851663ffffffff169052565b61380a60208285828901921c1663ffffffff169052565b63ffffffff838c1c821616858c0152611867565b0195019101909391869361372f565b90821015612f50576109279160051b810190612e34565b906001600160401b03166001600160401b0319825416179055565b91909182516001600160401b038111612fac57613886816138808454612fb1565b84613020565b602080601f83116001146138c4575081906130059394956000926138b95750508160011b916000199060031b1c19161790565b0151905038806130b5565b90601f198316956138da85600052602060002090565b926000905b888210613917575050836001959697106138fe575b505050811b019055565b015160001960f88460031b161c191690553880806138f4565b806001859682949686015181550195019301906138df565b91908051835560016001600160401b03906040600260209661395a8560208801511660018301613844565b01930151948551928311612fac576139768361308d8654612fb1565b602091601f84116001146139aa57505081906130059394956000926138b95750508160011b916000199060031b1c19161790565b95601f929192198416966139c386600052602060002090565b936000915b8983106139e757505050836001959697106138fe57505050811b019055565b8385015186559485019493810193918101916139c8565b90959694919294613a0d61426a565b861561201e57808603613b6b57828603613b5957613a2a8261442f565b9063ffffffff918281168811613b3a5750908491613a46614312565b95819b91936001600160401b039b613a5e8689614a4e565b613a66613231565b9081526001600160401b03438e16166020820152613a82613b7d565b6040820152613a908861333d565b90613a9a9161392f565b6040516001600160a01b0389168082529188169a91908d8716908c907f1c883582a5a835be8371c1c7c7826ce7d41c53a24d47d99bd81f2fb11d3a9dd790602090a48a8c431696613aea98614b49565b6040516001600160a01b0382169587169490928392613b0b929091846133aa565b037f6aa949812794f9f889bf427dbb4863137504d5f668b8d07a4739e27732a91f5291a490612faa6001600355565b60405163bda1d91160e01b8152908190610617908a8760048501613438565b604051634afaff6960e01b8152600490fd5b60405163ef0ec6d560e01b8152600490fd5b60405190602082018281106001600160401b03821117612fac5760405260008252565b908160209103126104415751612d9181610820565b63ffffffff90911681526001600160a01b03909116602082015260400190565b6001600160401b038091169081146134265760010190565b81601f82011215610441578051613c038161324b565b92613c116040519485613210565b8184526020828401011161044157612d919160208085019101611460565b5190612faa82610a23565b6020818303126104415780516001600160401b039182821161044157019160a0838203126104415760405192613c6f846131f5565b80518381116104415782613c84918301613bed565b845260208101516003811015610441576020850152604081015192831161044157613cb6608092613ccb948301613bed565b60408501526060810151606085015201613c2f565b608082015290565b6001600160401b03613ce88184511683613844565b60019060018301916020906020860151908151938411612fac57613d1684613d108754612fb1565b87613020565b602092601f8511600114613d9757505093613d7d93613d5684606095600295612faa9a996000926138b95750508160011b916000199060031b1c19161790565b90555b604085015191019390613d75906001600160a01b031685612eea565b015160ff1690565b815460ff60a01b191660a09190911b60ff60a01b16179055565b929190601f19851690613daf87600052602060002090565b946000915b838310613dff5750505084600294612faa999894613d7d989460609860019510613de6575b505050811b019055613d59565b015160001960f88460031b161c19169055388080613dd9565b848601518755958601959481019491810191613db4565b612d919054612fb1565b613e2b913691613266565b602081519101206000526000602052613e4b600160406000200154612fb1565b151590565b60001981019190821161342657565b634e487b7160e01b600052603160045260246000fd5b6013548015613eb7576000198181019180831015612f5057601360008190529101600080516020614fda8339815191520180546001600160a01b031916905555565b613e5f565b6002600091613eca816135f3565b8260018201550155565b6001600160401b038111612fac5760051b60200190565b90613ef582613ed4565b613f026040519182613210565b8281528092613f13601f1991613ed4565b0190602036910137565b8051821015612f505760209160051b010190565b6001600160a01b03909116815260406020808301829052835191830182905260609092019282019160005b828110613f6a575050505090565b835185529381019392810192600101613f5c565b7f9932ac90c712958ddf268e2164fb3d9392ce2e7e670a8ecda984ca525e159ca86000819052600160205260ff613fd4837e25aaf7519c296722c64380f60289d9fc58c9ca0dc46e92e3da83dbdb0b5ecd612ed3565b541615613fdf575050565b60405163e2517d3f60e01b81526001600160a01b039092166004830152602482015260449150fd5b60008052600160205260ff61403c827fa6eef7e35abe7026729641147f7915573c7e97b47efa546f5f6e3230263bcb49612ed3565b5416156140465750565b60405163e2517d3f60e01b81526001600160a01b03909116600482015260006024820152604490fd5b7f9f2df0fed2c77648de5860a4cc508cd0818c85b8b8a1ab4ceeef8d981c8956a66000819052600160205260ff613fd4837f64e21244e91af723e1b962171ed4828dcecc0d7b89872e516a5db8266da80000612ed3565b7fc2979137d1774e40fe2638d355bf7a7b092be4c67f242aad1655e1e27f9df9cc6000819052600160205260ff613fd4837f17a69125dab863dd2aa3c165715f610b4133310ad7b451220ae51dcb46fb27ff612ed3565b80600052600160205260ff613fd4836040600020612ed3565b906020612d91928181520190611483565b91909182519283516001600160401b038111612fac576141718161416b8554612fb1565b85613020565b602080601f83116001146141b85750916141ac82602093600195612faa98996000926138b95750508160011b916000199060031b1c19161790565b84555b0151910161385f565b90601f198316966141ce86600052602060002090565b926000905b8982106142185750509260019492859260209583612faa9a9b106141ff575b505050811b0184556141af565b015160001960f88460031b161c191690553880806141f2565b806001859682949686015181550195019301906141d3565b9161425a9061424c604093969596606086526060860190611483565b908482036020860152611483565b6001600160a01b03909416910152565b60026003541461427b576002600355565b604051633ee5aeb560e01b8152600490fd5b9190916000805b8381106142a2575050505050565b6142ad818685613390565b356142b781610a23565b63ffffffff90811690835b8381106142d457505050600101614294565b82826142e1838b8a613390565b356142eb81610a23565b16146142f9576001016142c2565b60405163b115867b60e01b815260048101849052602490fd5b333360005260056020526001600160401b036040600020541691821561433457565b604051633f5962c360e21b8152600490fd5b80548015613eb7576000190190614372614360838361354a565b63ffffffff82549160031b1b19169055565b55565b9290919280549060005b8281106143ac57604051630fb1568360e31b815263ffffffff868116600483015287166024820152604490fd5b6143b6818361354a565b63ffffffff91549082600392818a1692841b1c16146143d957505060010161437f565b6135909293959750612faa96506143fb6143f561440896613e50565b8761354a565b9054911b1c16918461354a565b614346565b90816020910312610441575160048110156104415790565b600411156119e357565b604051630d64d3e960e11b815263ffffffff9190911660048201526020816024817f00000000000000000000000000000000000000000000000000000000000000006001600160a01b03165afa9081156113bd576000916144be575b5061449581614425565b600181146144b857806144a9600292614425565b146144b357600090565b600f90565b50602890565b6144e0915060203d6020116144e6575b6144d88183613210565b81019061440d565b3861448b565b503d6144ce565b606091612d91949363ffffffff80921683521660208201528160408201520190611483565b90929192835160209060208601209060005b83548110156145a15782614552600261103363ffffffff614545868a61354a565b90549060031b1c1661333d565b8381519101201461456557600101614524565b846106176145876145778a948861354a565b905463ffffffff9160031b1c1690565b9260405193849363170a65df60e11b8552600485016144ed565b50505050509050565b801580614631575b80614618575b6145f7576145c68282614e87565b91826145d157505090565b6000918252600260205260409091206145f3916001600160a01b031690614f24565b5090565b604051630d1ea59160e41b81526001600160a01b0383166004820152602490fd5b50806000526002602052600160406000205411156145b8565b5080600052600160205260ff61464b836040600020612ed3565b54166145b2565b906001600160401b038216908160005260096020526146858160406000209063ffffffff16600052602052604060002090565b54801561470a576000936146c76122869261437295875260086020526146ae6040882091613e50565b6146b88254613e50565b8082036146cc575b5050614346565b6132b6565b6146f863ffffffff6146e1614702938661354a565b90549060031b1c169261280284613590838861354a565b91612286866132b6565b5538806146c0565b50505050565b63ffffffff90818116600052600b60205260406000205480156147d0576000199281840191821161342657600a548481019081116134265780830361478a575b505050600a54908115613eb757600092614372920161477161436082613509565b600a5563ffffffff16600052600b602052604060002090565b6147c79161479a6147b092613509565b90549060031b1c16926128028461359083613509565b9163ffffffff16600052600b602052604060002090565b55388080614750565b505050565b63ffffffff1680600052600c602052604060002060ff198154169055600080516020614ffa833981519152602060405160008152a2565b63ffffffff1680600052600c6020526040600020600160ff19825416179055600080516020614ffa833981519152602060405160018152a2565b63ffffffff1680600052600c6020526040600020600360ff19825416179055600080516020614ffa833981519152602060405160038152a2565b63ffffffff1680600052600c6020526040600020600460ff19825416179055600080516020614ffa833981519152602060405160048152a2565b63ffffffff1680600052600c6020526040600020600260ff19825416179055600080516020614ffa833981519152602060405160028152a2565b6040516331a9108f60e11b815263ffffffff821660048201529091906001600160a01b036020826024817f000000000000000000000000000000000000000000000000000000000000000085165afa9182156113bd57600092614a2d575b5030911603612ac457614967610adf836132cf565b6001600160401b03808316911603614a105750614986610b0d826132e5565b61498f816119d9565b6149f05761499f610b0d826132fb565b6149a881612c27565b600181036149d35750806149ce6149c1612faa936132e5565b805460ff19166001179055565b6148ba565b604051630a48f29960e41b81529182916106179160048401613373565b60405163091fa4d160e01b815263ffffffff919091166004820152602490fd5b6040516312a262b560e31b81529182916106179160048401613353565b614a4791925060203d602011612531576125228183613210565b9038614952565b6040516331a9108f60e11b815263ffffffff821660048201529091906001600160a01b036020826024817f000000000000000000000000000000000000000000000000000000000000000085165afa9182156113bd57600092614b28575b5030911603612ac457614ac1610adf836132cf565b6001600160401b03808316911603614a105750614ae0610b0d826132e5565b614ae9816119d9565b6149f057614af9610b0d826132fb565b614b0281612c27565b600181036149d35750806149ce614b1b612faa936132e5565b805460ff19166002179055565b614b4291925060203d602011612531576125228183613210565b9038614aac565b95949690929397919760328911614c4357614b6589808661428d565b614b6e87613311565b9560005b8a8110614b86575050505050505050505050565b614b9181838c613390565b35801561201e57614ba382858a61382d565b614bb0611b778284613e20565b614c265761104a614bff8f8e8e61225689988f8f998f99610738614c209c60019f899d614bea610bdd614c0593610c769e611fa39a613390565b9c8d9b8b614bf936898b613266565b91614512565b8a6148f4565b614c0d613231565b9586526001600160401b03166020860152565b01614b72565b604051630bfda35f60e11b81529182916106179160048401613169565b60405163bb1cb70b60e01b8152600481018a905260326024820152604490fd5b6040519060208083018160006301ffc9a760e01b9586845286602482015260248152614c8e816131bf565b51617530938685fa933d6000519086614d33575b5085614d29575b5084614cc6575b50505081614cbc575090565b612d919150614db9565b83945090600091839460405185810192835263ffffffff60e01b602482015260248152614cf2816131bf565b5192fa60005190913d83614d1e575b505081614d14575b501590388080614cb0565b9050151538614d09565b101591503880614d01565b1515945038614ca9565b841115955038614ca2565b600090808252600160205260ff614d588460408520612ed3565b5416614db3578082526001602052614d738360408420612ed3565b805460ff1916600117905533926001600160a01b0316917f2f8788117e7eff1d82e926ec794901d17c78024a50270940304540a733656f0d9080a4600190565b50905090565b6000602091604051838101906301ffc9a760e01b8252632bef2c7d60e01b602482015260248152614de9816131bf565b5191617530fa6000513d82614e0a575b5081614e03575090565b9050151590565b60201115915038614df9565b6001810190826000528160205260406000205415600014614e7f578054600160401b811015612fac57614e6a614e53826001879401855584612f55565b819391549060031b91821b91600019901b19161790565b90555491600052602052604060002055600190565b505050600090565b600090808252600160205260ff614ea18460408520612ed3565b541615614db3578082526001602052614ebd8360408420612ed3565b805460ff1916905533926001600160a01b0316917ff6391f5c32d9c69d2a47ea670b442974b53935d1edc7fd64eb21e047a839171b9080a4600190565b8054908115613eb75760001991820191614f148383612f55565b909182549160031b1b1916905555565b6001810191806000528260205260406000205492831515600014614fd0576000199284840190858211613426578054948501948511613426576000958583614f8797614f789503614f8d575b505050614efa565b90600052602052604060002090565b55600190565b614fb7614fb191614fa1614fc79487612f55565b90549060031b1c92839187612f55565b90612feb565b8590600052602052604060002090565b55388080614f70565b5050505060009056fe66de8ffda797e3de9c05e8fc57b3bf0ec28a930d40b0d285d93c06501cf6a0900632b7fb573a4c200d7d040bcd746144e776feea5d07336d1a3a1402b229057aa2646970667358221220983ef90bdbf9b23a592d383b3d9ec46f32a540fb487bdaaf8ee76adbfc712e5664736f6c634300081800332f8788117e7eff1d82e926ec794901d17c78024a50270940304540a733656f0dcd26cf13f682bfb1c1349c1ef6d91a1c560b0f1e471add6d423ffe58ac786a3f9932ac90c712958ddf268e2164fb3d9392ce2e7e670a8ecda984ca525e159ca89f2df0fed2c77648de5860a4cc508cd0818c85b8b8a1ab4ceeef8d981c8956a61948e62cb88693562db3600e12aba035ba28da4a0626473ef28234bb89054073",
}

// ClueTreasuryABI is the input ABI used to generate the binding from.
// Deprecated: Use ClueTreasuryMetaData.ABI instead.
var ClueTreasuryABI = ClueTreasuryMetaData.ABI

// ClueTreasuryBin is the compiled bytecode used for deploying new contracts.
// Deprecated: Use ClueTreasuryMetaData.Bin instead.
var ClueTreasuryBin = ClueTreasuryMetaData.Bin

// DeployClueTreasury deploys a new Ethereum contract, binding an instance of ClueTreasury to it.
func DeployClueTreasury(auth *bind.TransactOpts, backend bind.ContractBackend, initialAdmin common.Address, clueCode_ common.Address) (common.Address, *types.Transaction, *ClueTreasury, error) {
	parsed, err := ClueTreasuryMetaData.GetAbi()
	if err != nil {
		return common.Address{}, nil, nil, err
	}
	if parsed == nil {
		return common.Address{}, nil, nil, errors.New("GetABI returned nil")
	}

	address, tx, contract, err := bind.DeployContract(auth, *parsed, common.FromHex(ClueTreasuryBin), backend, initialAdmin, clueCode_)
	if err != nil {
		return common.Address{}, nil, nil, err
	}
	return address, tx, &ClueTreasury{ClueTreasuryCaller: ClueTreasuryCaller{contract: contract}, ClueTreasuryTransactor: ClueTreasuryTransactor{contract: contract}, ClueTreasuryFilterer: ClueTreasuryFilterer{contract: contract}}, nil
}

// ClueTreasury is an auto generated Go binding around an Ethereum contract.
type ClueTreasury struct {
	ClueTreasuryCaller     // Read-only binding to the contract
	ClueTreasuryTransactor // Write-only binding to the contract
	ClueTreasuryFilterer   // Log filterer for contract events
}

// ClueTreasuryCaller is an auto generated read-only Go binding around an Ethereum contract.
type ClueTreasuryCaller struct {
	contract *bind.BoundContract // Generic contract wrapper for the low level calls
}

// ClueTreasuryTransactor is an auto generated write-only Go binding around an Ethereum contract.
type ClueTreasuryTransactor struct {
	contract *bind.BoundContract // Generic contract wrapper for the low level calls
}

// ClueTreasuryFilterer is an auto generated log filtering Go binding around an Ethereum contract events.
type ClueTreasuryFilterer struct {
	contract *bind.BoundContract // Generic contract wrapper for the low level calls
}

// ClueTreasurySession is an auto generated Go binding around an Ethereum contract,
// with pre-set call and transact options.
type ClueTreasurySession struct {
	Contract     *ClueTreasury     // Generic contract binding to set the session for
	CallOpts     bind.CallOpts     // Call options to use throughout this session
	TransactOpts bind.TransactOpts // Transaction auth options to use throughout this session
}

// ClueTreasuryCallerSession is an auto generated read-only Go binding around an Ethereum contract,
// with pre-set call options.
type ClueTreasuryCallerSession struct {
	Contract *ClueTreasuryCaller // Generic contract caller binding to set the session for
	CallOpts bind.CallOpts       // Call options to use throughout this session
}

// ClueTreasuryTransactorSession is an auto generated write-only Go binding around an Ethereum contract,
// with pre-set transact options.
type ClueTreasuryTransactorSession struct {
	Contract     *ClueTreasuryTransactor // Generic contract transactor binding to set the session for
	TransactOpts bind.TransactOpts       // Transaction auth options to use throughout this session
}

// ClueTreasuryRaw is an auto generated low-level Go binding around an Ethereum contract.
type ClueTreasuryRaw struct {
	Contract *ClueTreasury // Generic contract binding to access the raw methods on
}

// ClueTreasuryCallerRaw is an auto generated low-level read-only Go binding around an Ethereum contract.
type ClueTreasuryCallerRaw struct {
	Contract *ClueTreasuryCaller // Generic read-only contract binding to access the raw methods on
}

// ClueTreasuryTransactorRaw is an auto generated low-level write-only Go binding around an Ethereum contract.
type ClueTreasuryTransactorRaw struct {
	Contract *ClueTreasuryTransactor // Generic write-only contract binding to access the raw methods on
}

// NewClueTreasury creates a new instance of ClueTreasury, bound to a specific deployed contract.
func NewClueTreasury(address common.Address, backend bind.ContractBackend) (*ClueTreasury, error) {
	contract, err := bindClueTreasury(address, backend, backend, backend)
	if err != nil {
		return nil, err
	}
	return &ClueTreasury{ClueTreasuryCaller: ClueTreasuryCaller{contract: contract}, ClueTreasuryTransactor: ClueTreasuryTransactor{contract: contract}, ClueTreasuryFilterer: ClueTreasuryFilterer{contract: contract}}, nil
}

// NewClueTreasuryCaller creates a new read-only instance of ClueTreasury, bound to a specific deployed contract.
func NewClueTreasuryCaller(address common.Address, caller bind.ContractCaller) (*ClueTreasuryCaller, error) {
	contract, err := bindClueTreasury(address, caller, nil, nil)
	if err != nil {
		return nil, err
	}
	return &ClueTreasuryCaller{contract: contract}, nil
}

// NewClueTreasuryTransactor creates a new write-only instance of ClueTreasury, bound to a specific deployed contract.
func NewClueTreasuryTransactor(address common.Address, transactor bind.ContractTransactor) (*ClueTreasuryTransactor, error) {
	contract, err := bindClueTreasury(address, nil, transactor, nil)
	if err != nil {
		return nil, err
	}
	return &ClueTreasuryTransactor{contract: contract}, nil
}

// NewClueTreasuryFilterer creates a new log filterer instance of ClueTreasury, bound to a specific deployed contract.
func NewClueTreasuryFilterer(address common.Address, filterer bind.ContractFilterer) (*ClueTreasuryFilterer, error) {
	contract, err := bindClueTreasury(address, nil, nil, filterer)
	if err != nil {
		return nil, err
	}
	return &ClueTreasuryFilterer{contract: contract}, nil
}

// bindClueTreasury binds a generic wrapper to an already deployed contract.
func bindClueTreasury(address common.Address, caller bind.ContractCaller, transactor bind.ContractTransactor, filterer bind.ContractFilterer) (*bind.BoundContract, error) {
	parsed, err := ClueTreasuryMetaData.GetAbi()
	if err != nil {
		return nil, err
	}
	return bind.NewBoundContract(address, *parsed, caller, transactor, filterer), nil
}

// Call invokes the (constant) contract method with params as input values and
// sets the output to result. The result type might be a single field for simple
// returns, a slice of interfaces for anonymous returns and a struct for named
// returns.
func (_ClueTreasury *ClueTreasuryRaw) Call(opts *bind.CallOpts, result *[]interface{}, method string, params ...interface{}) error {
	return _ClueTreasury.Contract.ClueTreasuryCaller.contract.Call(opts, result, method, params...)
}

// Transfer initiates a plain transaction to move funds to the contract, calling
// its default method if one is available.
func (_ClueTreasury *ClueTreasuryRaw) Transfer(opts *bind.TransactOpts) (*types.Transaction, error) {
	return _ClueTreasury.Contract.ClueTreasuryTransactor.contract.Transfer(opts)
}

// Transact invokes the (paid) contract method with params as input values.
func (_ClueTreasury *ClueTreasuryRaw) Transact(opts *bind.TransactOpts, method string, params ...interface{}) (*types.Transaction, error) {
	return _ClueTreasury.Contract.ClueTreasuryTransactor.contract.Transact(opts, method, params...)
}

// Call invokes the (constant) contract method with params as input values and
// sets the output to result. The result type might be a single field for simple
// returns, a slice of interfaces for anonymous returns and a struct for named
// returns.
func (_ClueTreasury *ClueTreasuryCallerRaw) Call(opts *bind.CallOpts, result *[]interface{}, method string, params ...interface{}) error {
	return _ClueTreasury.Contract.contract.Call(opts, result, method, params...)
}

// Transfer initiates a plain transaction to move funds to the contract, calling
// its default method if one is available.
func (_ClueTreasury *ClueTreasuryTransactorRaw) Transfer(opts *bind.TransactOpts) (*types.Transaction, error) {
	return _ClueTreasury.Contract.contract.Transfer(opts)
}

// Transact invokes the (paid) contract method with params as input values.
func (_ClueTreasury *ClueTreasuryTransactorRaw) Transact(opts *bind.TransactOpts, method string, params ...interface{}) (*types.Transaction, error) {
	return _ClueTreasury.Contract.contract.Transact(opts, method, params...)
}

// DEFAULTADMINROLE is a free data retrieval call binding the contract method 0xa217fddf.
//
// Solidity: function DEFAULT_ADMIN_ROLE() view returns(bytes32)
func (_ClueTreasury *ClueTreasuryCaller) DEFAULTADMINROLE(opts *bind.CallOpts) ([32]byte, error) {
	var out []interface{}
	err := _ClueTreasury.contract.Call(opts, &out, "DEFAULT_ADMIN_ROLE")

	if err != nil {
		return *new([32]byte), err
	}

	out0 := *abi.ConvertType(out[0], new([32]byte)).(*[32]byte)

	return out0, err

}

// DEFAULTADMINROLE is a free data retrieval call binding the contract method 0xa217fddf.
//
// Solidity: function DEFAULT_ADMIN_ROLE() view returns(bytes32)
func (_ClueTreasury *ClueTreasurySession) DEFAULTADMINROLE() ([32]byte, error) {
	return _ClueTreasury.Contract.DEFAULTADMINROLE(&_ClueTreasury.CallOpts)
}

// DEFAULTADMINROLE is a free data retrieval call binding the contract method 0xa217fddf.
//
// Solidity: function DEFAULT_ADMIN_ROLE() view returns(bytes32)
func (_ClueTreasury *ClueTreasuryCallerSession) DEFAULTADMINROLE() ([32]byte, error) {
	return _ClueTreasury.Contract.DEFAULTADMINROLE(&_ClueTreasury.CallOpts)
}

// DELEGATORROLE is a free data retrieval call binding the contract method 0x97b8a3a7.
//
// Solidity: function DELEGATOR_ROLE() view returns(bytes32)
func (_ClueTreasury *ClueTreasuryCaller) DELEGATORROLE(opts *bind.CallOpts) ([32]byte, error) {
	var out []interface{}
	err := _ClueTreasury.contract.Call(opts, &out, "DELEGATOR_ROLE")

	if err != nil {
		return *new([32]byte), err
	}

	out0 := *abi.ConvertType(out[0], new([32]byte)).(*[32]byte)

	return out0, err

}

// DELEGATORROLE is a free data retrieval call binding the contract method 0x97b8a3a7.
//
// Solidity: function DELEGATOR_ROLE() view returns(bytes32)
func (_ClueTreasury *ClueTreasurySession) DELEGATORROLE() ([32]byte, error) {
	return _ClueTreasury.Contract.DELEGATORROLE(&_ClueTreasury.CallOpts)
}

// DELEGATORROLE is a free data retrieval call binding the contract method 0x97b8a3a7.
//
// Solidity: function DELEGATOR_ROLE() view returns(bytes32)
func (_ClueTreasury *ClueTreasuryCallerSession) DELEGATORROLE() ([32]byte, error) {
	return _ClueTreasury.Contract.DELEGATORROLE(&_ClueTreasury.CallOpts)
}

// EXECUTORMANAGERROLE is a free data retrieval call binding the contract method 0x385b8a53.
//
// Solidity: function EXECUTOR_MANAGER_ROLE() view returns(bytes32)
func (_ClueTreasury *ClueTreasuryCaller) EXECUTORMANAGERROLE(opts *bind.CallOpts) ([32]byte, error) {
	var out []interface{}
	err := _ClueTreasury.contract.Call(opts, &out, "EXECUTOR_MANAGER_ROLE")

	if err != nil {
		return *new([32]byte), err
	}

	out0 := *abi.ConvertType(out[0], new([32]byte)).(*[32]byte)

	return out0, err

}

// EXECUTORMANAGERROLE is a free data retrieval call binding the contract method 0x385b8a53.
//
// Solidity: function EXECUTOR_MANAGER_ROLE() view returns(bytes32)
func (_ClueTreasury *ClueTreasurySession) EXECUTORMANAGERROLE() ([32]byte, error) {
	return _ClueTreasury.Contract.EXECUTORMANAGERROLE(&_ClueTreasury.CallOpts)
}

// EXECUTORMANAGERROLE is a free data retrieval call binding the contract method 0x385b8a53.
//
// Solidity: function EXECUTOR_MANAGER_ROLE() view returns(bytes32)
func (_ClueTreasury *ClueTreasuryCallerSession) EXECUTORMANAGERROLE() ([32]byte, error) {
	return _ClueTreasury.Contract.EXECUTORMANAGERROLE(&_ClueTreasury.CallOpts)
}

// MAXLINKEDSTATICSGRADEA is a free data retrieval call binding the contract method 0xdd6d722f.
//
// Solidity: function MAX_LINKED_STATICS_GRADE_A() view returns(uint32)
func (_ClueTreasury *ClueTreasuryCaller) MAXLINKEDSTATICSGRADEA(opts *bind.CallOpts) (uint32, error) {
	var out []interface{}
	err := _ClueTreasury.contract.Call(opts, &out, "MAX_LINKED_STATICS_GRADE_A")

	if err != nil {
		return *new(uint32), err
	}

	out0 := *abi.ConvertType(out[0], new(uint32)).(*uint32)

	return out0, err

}

// MAXLINKEDSTATICSGRADEA is a free data retrieval call binding the contract method 0xdd6d722f.
//
// Solidity: function MAX_LINKED_STATICS_GRADE_A() view returns(uint32)
func (_ClueTreasury *ClueTreasurySession) MAXLINKEDSTATICSGRADEA() (uint32, error) {
	return _ClueTreasury.Contract.MAXLINKEDSTATICSGRADEA(&_ClueTreasury.CallOpts)
}

// MAXLINKEDSTATICSGRADEA is a free data retrieval call binding the contract method 0xdd6d722f.
//
// Solidity: function MAX_LINKED_STATICS_GRADE_A() view returns(uint32)
func (_ClueTreasury *ClueTreasuryCallerSession) MAXLINKEDSTATICSGRADEA() (uint32, error) {
	return _ClueTreasury.Contract.MAXLINKEDSTATICSGRADEA(&_ClueTreasury.CallOpts)
}

// MAXLINKEDSTATICSGRADES is a free data retrieval call binding the contract method 0x12ebfeaf.
//
// Solidity: function MAX_LINKED_STATICS_GRADE_S() view returns(uint32)
func (_ClueTreasury *ClueTreasuryCaller) MAXLINKEDSTATICSGRADES(opts *bind.CallOpts) (uint32, error) {
	var out []interface{}
	err := _ClueTreasury.contract.Call(opts, &out, "MAX_LINKED_STATICS_GRADE_S")

	if err != nil {
		return *new(uint32), err
	}

	out0 := *abi.ConvertType(out[0], new(uint32)).(*uint32)

	return out0, err

}

// MAXLINKEDSTATICSGRADES is a free data retrieval call binding the contract method 0x12ebfeaf.
//
// Solidity: function MAX_LINKED_STATICS_GRADE_S() view returns(uint32)
func (_ClueTreasury *ClueTreasurySession) MAXLINKEDSTATICSGRADES() (uint32, error) {
	return _ClueTreasury.Contract.MAXLINKEDSTATICSGRADES(&_ClueTreasury.CallOpts)
}

// MAXLINKEDSTATICSGRADES is a free data retrieval call binding the contract method 0x12ebfeaf.
//
// Solidity: function MAX_LINKED_STATICS_GRADE_S() view returns(uint32)
func (_ClueTreasury *ClueTreasuryCallerSession) MAXLINKEDSTATICSGRADES() (uint32, error) {
	return _ClueTreasury.Contract.MAXLINKEDSTATICSGRADES(&_ClueTreasury.CallOpts)
}

// MAXSERIALALLOCATIONGRADEA is a free data retrieval call binding the contract method 0xf1179d17.
//
// Solidity: function MAX_SERIAL_ALLOCATION_GRADE_A() view returns(uint32)
func (_ClueTreasury *ClueTreasuryCaller) MAXSERIALALLOCATIONGRADEA(opts *bind.CallOpts) (uint32, error) {
	var out []interface{}
	err := _ClueTreasury.contract.Call(opts, &out, "MAX_SERIAL_ALLOCATION_GRADE_A")

	if err != nil {
		return *new(uint32), err
	}

	out0 := *abi.ConvertType(out[0], new(uint32)).(*uint32)

	return out0, err

}

// MAXSERIALALLOCATIONGRADEA is a free data retrieval call binding the contract method 0xf1179d17.
//
// Solidity: function MAX_SERIAL_ALLOCATION_GRADE_A() view returns(uint32)
func (_ClueTreasury *ClueTreasurySession) MAXSERIALALLOCATIONGRADEA() (uint32, error) {
	return _ClueTreasury.Contract.MAXSERIALALLOCATIONGRADEA(&_ClueTreasury.CallOpts)
}

// MAXSERIALALLOCATIONGRADEA is a free data retrieval call binding the contract method 0xf1179d17.
//
// Solidity: function MAX_SERIAL_ALLOCATION_GRADE_A() view returns(uint32)
func (_ClueTreasury *ClueTreasuryCallerSession) MAXSERIALALLOCATIONGRADEA() (uint32, error) {
	return _ClueTreasury.Contract.MAXSERIALALLOCATIONGRADEA(&_ClueTreasury.CallOpts)
}

// MAXSERIALALLOCATIONGRADEB is a free data retrieval call binding the contract method 0x3dde499a.
//
// Solidity: function MAX_SERIAL_ALLOCATION_GRADE_B() view returns(uint32)
func (_ClueTreasury *ClueTreasuryCaller) MAXSERIALALLOCATIONGRADEB(opts *bind.CallOpts) (uint32, error) {
	var out []interface{}
	err := _ClueTreasury.contract.Call(opts, &out, "MAX_SERIAL_ALLOCATION_GRADE_B")

	if err != nil {
		return *new(uint32), err
	}

	out0 := *abi.ConvertType(out[0], new(uint32)).(*uint32)

	return out0, err

}

// MAXSERIALALLOCATIONGRADEB is a free data retrieval call binding the contract method 0x3dde499a.
//
// Solidity: function MAX_SERIAL_ALLOCATION_GRADE_B() view returns(uint32)
func (_ClueTreasury *ClueTreasurySession) MAXSERIALALLOCATIONGRADEB() (uint32, error) {
	return _ClueTreasury.Contract.MAXSERIALALLOCATIONGRADEB(&_ClueTreasury.CallOpts)
}

// MAXSERIALALLOCATIONGRADEB is a free data retrieval call binding the contract method 0x3dde499a.
//
// Solidity: function MAX_SERIAL_ALLOCATION_GRADE_B() view returns(uint32)
func (_ClueTreasury *ClueTreasuryCallerSession) MAXSERIALALLOCATIONGRADEB() (uint32, error) {
	return _ClueTreasury.Contract.MAXSERIALALLOCATIONGRADEB(&_ClueTreasury.CallOpts)
}

// MAXSERIALALLOCATIONGRADES is a free data retrieval call binding the contract method 0x70c63942.
//
// Solidity: function MAX_SERIAL_ALLOCATION_GRADE_S() view returns(uint32)
func (_ClueTreasury *ClueTreasuryCaller) MAXSERIALALLOCATIONGRADES(opts *bind.CallOpts) (uint32, error) {
	var out []interface{}
	err := _ClueTreasury.contract.Call(opts, &out, "MAX_SERIAL_ALLOCATION_GRADE_S")

	if err != nil {
		return *new(uint32), err
	}

	out0 := *abi.ConvertType(out[0], new(uint32)).(*uint32)

	return out0, err

}

// MAXSERIALALLOCATIONGRADES is a free data retrieval call binding the contract method 0x70c63942.
//
// Solidity: function MAX_SERIAL_ALLOCATION_GRADE_S() view returns(uint32)
func (_ClueTreasury *ClueTreasurySession) MAXSERIALALLOCATIONGRADES() (uint32, error) {
	return _ClueTreasury.Contract.MAXSERIALALLOCATIONGRADES(&_ClueTreasury.CallOpts)
}

// MAXSERIALALLOCATIONGRADES is a free data retrieval call binding the contract method 0x70c63942.
//
// Solidity: function MAX_SERIAL_ALLOCATION_GRADE_S() view returns(uint32)
func (_ClueTreasury *ClueTreasuryCallerSession) MAXSERIALALLOCATIONGRADES() (uint32, error) {
	return _ClueTreasury.Contract.MAXSERIALALLOCATIONGRADES(&_ClueTreasury.CallOpts)
}

// MINTERROLE is a free data retrieval call binding the contract method 0xd5391393.
//
// Solidity: function MINTER_ROLE() view returns(bytes32)
func (_ClueTreasury *ClueTreasuryCaller) MINTERROLE(opts *bind.CallOpts) ([32]byte, error) {
	var out []interface{}
	err := _ClueTreasury.contract.Call(opts, &out, "MINTER_ROLE")

	if err != nil {
		return *new([32]byte), err
	}

	out0 := *abi.ConvertType(out[0], new([32]byte)).(*[32]byte)

	return out0, err

}

// MINTERROLE is a free data retrieval call binding the contract method 0xd5391393.
//
// Solidity: function MINTER_ROLE() view returns(bytes32)
func (_ClueTreasury *ClueTreasurySession) MINTERROLE() ([32]byte, error) {
	return _ClueTreasury.Contract.MINTERROLE(&_ClueTreasury.CallOpts)
}

// MINTERROLE is a free data retrieval call binding the contract method 0xd5391393.
//
// Solidity: function MINTER_ROLE() view returns(bytes32)
func (_ClueTreasury *ClueTreasuryCallerSession) MINTERROLE() ([32]byte, error) {
	return _ClueTreasury.Contract.MINTERROLE(&_ClueTreasury.CallOpts)
}

// REGISTRYROLE is a free data retrieval call binding the contract method 0x42f1e879.
//
// Solidity: function REGISTRY_ROLE() view returns(bytes32)
func (_ClueTreasury *ClueTreasuryCaller) REGISTRYROLE(opts *bind.CallOpts) ([32]byte, error) {
	var out []interface{}
	err := _ClueTreasury.contract.Call(opts, &out, "REGISTRY_ROLE")

	if err != nil {
		return *new([32]byte), err
	}

	out0 := *abi.ConvertType(out[0], new([32]byte)).(*[32]byte)

	return out0, err

}

// REGISTRYROLE is a free data retrieval call binding the contract method 0x42f1e879.
//
// Solidity: function REGISTRY_ROLE() view returns(bytes32)
func (_ClueTreasury *ClueTreasurySession) REGISTRYROLE() ([32]byte, error) {
	return _ClueTreasury.Contract.REGISTRYROLE(&_ClueTreasury.CallOpts)
}

// REGISTRYROLE is a free data retrieval call binding the contract method 0x42f1e879.
//
// Solidity: function REGISTRY_ROLE() view returns(bytes32)
func (_ClueTreasury *ClueTreasuryCallerSession) REGISTRYROLE() ([32]byte, error) {
	return _ClueTreasury.Contract.REGISTRYROLE(&_ClueTreasury.CallOpts)
}

// AllVaultCodes is a free data retrieval call binding the contract method 0x5fdbccc9.
//
// Solidity: function allVaultCodes() view returns(uint32[] codes, uint32 total)
func (_ClueTreasury *ClueTreasuryCaller) AllVaultCodes(opts *bind.CallOpts) (struct {
	Codes []uint32
	Total uint32
}, error) {
	var out []interface{}
	err := _ClueTreasury.contract.Call(opts, &out, "allVaultCodes")

	outstruct := new(struct {
		Codes []uint32
		Total uint32
	})
	if err != nil {
		return *outstruct, err
	}

	outstruct.Codes = *abi.ConvertType(out[0], new([]uint32)).(*[]uint32)
	outstruct.Total = *abi.ConvertType(out[1], new(uint32)).(*uint32)

	return *outstruct, err

}

// AllVaultCodes is a free data retrieval call binding the contract method 0x5fdbccc9.
//
// Solidity: function allVaultCodes() view returns(uint32[] codes, uint32 total)
func (_ClueTreasury *ClueTreasurySession) AllVaultCodes() (struct {
	Codes []uint32
	Total uint32
}, error) {
	return _ClueTreasury.Contract.AllVaultCodes(&_ClueTreasury.CallOpts)
}

// AllVaultCodes is a free data retrieval call binding the contract method 0x5fdbccc9.
//
// Solidity: function allVaultCodes() view returns(uint32[] codes, uint32 total)
func (_ClueTreasury *ClueTreasuryCallerSession) AllVaultCodes() (struct {
	Codes []uint32
	Total uint32
}, error) {
	return _ClueTreasury.Contract.AllVaultCodes(&_ClueTreasury.CallOpts)
}

// ApprovedNetwork is a free data retrieval call binding the contract method 0x19ec6f9a.
//
// Solidity: function approvedNetwork(string blockchain) view returns(bool)
func (_ClueTreasury *ClueTreasuryCaller) ApprovedNetwork(opts *bind.CallOpts, blockchain string) (bool, error) {
	var out []interface{}
	err := _ClueTreasury.contract.Call(opts, &out, "approvedNetwork", blockchain)

	if err != nil {
		return *new(bool), err
	}

	out0 := *abi.ConvertType(out[0], new(bool)).(*bool)

	return out0, err

}

// ApprovedNetwork is a free data retrieval call binding the contract method 0x19ec6f9a.
//
// Solidity: function approvedNetwork(string blockchain) view returns(bool)
func (_ClueTreasury *ClueTreasurySession) ApprovedNetwork(blockchain string) (bool, error) {
	return _ClueTreasury.Contract.ApprovedNetwork(&_ClueTreasury.CallOpts, blockchain)
}

// ApprovedNetwork is a free data retrieval call binding the contract method 0x19ec6f9a.
//
// Solidity: function approvedNetwork(string blockchain) view returns(bool)
func (_ClueTreasury *ClueTreasuryCallerSession) ApprovedNetwork(blockchain string) (bool, error) {
	return _ClueTreasury.Contract.ApprovedNetwork(&_ClueTreasury.CallOpts, blockchain)
}

// ClueCode is a free data retrieval call binding the contract method 0xe5a46e45.
//
// Solidity: function clueCode() view returns(address)
func (_ClueTreasury *ClueTreasuryCaller) ClueCode(opts *bind.CallOpts) (common.Address, error) {
	var out []interface{}
	err := _ClueTreasury.contract.Call(opts, &out, "clueCode")

	if err != nil {
		return *new(common.Address), err
	}

	out0 := *abi.ConvertType(out[0], new(common.Address)).(*common.Address)

	return out0, err

}

// ClueCode is a free data retrieval call binding the contract method 0xe5a46e45.
//
// Solidity: function clueCode() view returns(address)
func (_ClueTreasury *ClueTreasurySession) ClueCode() (common.Address, error) {
	return _ClueTreasury.Contract.ClueCode(&_ClueTreasury.CallOpts)
}

// ClueCode is a free data retrieval call binding the contract method 0xe5a46e45.
//
// Solidity: function clueCode() view returns(address)
func (_ClueTreasury *ClueTreasuryCallerSession) ClueCode() (common.Address, error) {
	return _ClueTreasury.Contract.ClueCode(&_ClueTreasury.CallOpts)
}

// CodeData is a free data retrieval call binding the contract method 0xfd348248.
//
// Solidity: function codeData(uint32 code) view returns((bytes32,uint64,string))
func (_ClueTreasury *ClueTreasuryCaller) CodeData(opts *bind.CallOpts, code uint32) (IClueTreasuryData, error) {
	var out []interface{}
	err := _ClueTreasury.contract.Call(opts, &out, "codeData", code)

	if err != nil {
		return *new(IClueTreasuryData), err
	}

	out0 := *abi.ConvertType(out[0], new(IClueTreasuryData)).(*IClueTreasuryData)

	return out0, err

}

// CodeData is a free data retrieval call binding the contract method 0xfd348248.
//
// Solidity: function codeData(uint32 code) view returns((bytes32,uint64,string))
func (_ClueTreasury *ClueTreasurySession) CodeData(code uint32) (IClueTreasuryData, error) {
	return _ClueTreasury.Contract.CodeData(&_ClueTreasury.CallOpts, code)
}

// CodeData is a free data retrieval call binding the contract method 0xfd348248.
//
// Solidity: function codeData(uint32 code) view returns((bytes32,uint64,string))
func (_ClueTreasury *ClueTreasuryCallerSession) CodeData(code uint32) (IClueTreasuryData, error) {
	return _ClueTreasury.Contract.CodeData(&_ClueTreasury.CallOpts, code)
}

// CodeOrg is a free data retrieval call binding the contract method 0x758753be.
//
// Solidity: function codeOrg(uint32 code) view returns(uint64)
func (_ClueTreasury *ClueTreasuryCaller) CodeOrg(opts *bind.CallOpts, code uint32) (uint64, error) {
	var out []interface{}
	err := _ClueTreasury.contract.Call(opts, &out, "codeOrg", code)

	if err != nil {
		return *new(uint64), err
	}

	out0 := *abi.ConvertType(out[0], new(uint64)).(*uint64)

	return out0, err

}

// CodeOrg is a free data retrieval call binding the contract method 0x758753be.
//
// Solidity: function codeOrg(uint32 code) view returns(uint64)
func (_ClueTreasury *ClueTreasurySession) CodeOrg(code uint32) (uint64, error) {
	return _ClueTreasury.Contract.CodeOrg(&_ClueTreasury.CallOpts, code)
}

// CodeOrg is a free data retrieval call binding the contract method 0x758753be.
//
// Solidity: function codeOrg(uint32 code) view returns(uint64)
func (_ClueTreasury *ClueTreasuryCallerSession) CodeOrg(code uint32) (uint64, error) {
	return _ClueTreasury.Contract.CodeOrg(&_ClueTreasury.CallOpts, code)
}

// CodeStatus is a free data retrieval call binding the contract method 0xe7402d2a.
//
// Solidity: function codeStatus(uint32 code) view returns(uint8)
func (_ClueTreasury *ClueTreasuryCaller) CodeStatus(opts *bind.CallOpts, code uint32) (uint8, error) {
	var out []interface{}
	err := _ClueTreasury.contract.Call(opts, &out, "codeStatus", code)

	if err != nil {
		return *new(uint8), err
	}

	out0 := *abi.ConvertType(out[0], new(uint8)).(*uint8)

	return out0, err

}

// CodeStatus is a free data retrieval call binding the contract method 0xe7402d2a.
//
// Solidity: function codeStatus(uint32 code) view returns(uint8)
func (_ClueTreasury *ClueTreasurySession) CodeStatus(code uint32) (uint8, error) {
	return _ClueTreasury.Contract.CodeStatus(&_ClueTreasury.CallOpts, code)
}

// CodeStatus is a free data retrieval call binding the contract method 0xe7402d2a.
//
// Solidity: function codeStatus(uint32 code) view returns(uint8)
func (_ClueTreasury *ClueTreasuryCallerSession) CodeStatus(code uint32) (uint8, error) {
	return _ClueTreasury.Contract.CodeStatus(&_ClueTreasury.CallOpts, code)
}

// CodeType is a free data retrieval call binding the contract method 0x8ab9efb5.
//
// Solidity: function codeType(uint32 code) view returns(uint8)
func (_ClueTreasury *ClueTreasuryCaller) CodeType(opts *bind.CallOpts, code uint32) (uint8, error) {
	var out []interface{}
	err := _ClueTreasury.contract.Call(opts, &out, "codeType", code)

	if err != nil {
		return *new(uint8), err
	}

	out0 := *abi.ConvertType(out[0], new(uint8)).(*uint8)

	return out0, err

}

// CodeType is a free data retrieval call binding the contract method 0x8ab9efb5.
//
// Solidity: function codeType(uint32 code) view returns(uint8)
func (_ClueTreasury *ClueTreasurySession) CodeType(code uint32) (uint8, error) {
	return _ClueTreasury.Contract.CodeType(&_ClueTreasury.CallOpts, code)
}

// CodeType is a free data retrieval call binding the contract method 0x8ab9efb5.
//
// Solidity: function codeType(uint32 code) view returns(uint8)
func (_ClueTreasury *ClueTreasuryCallerSession) CodeType(code uint32) (uint8, error) {
	return _ClueTreasury.Contract.CodeType(&_ClueTreasury.CallOpts, code)
}

// ExecutorAt is a free data retrieval call binding the contract method 0x3d1f3671.
//
// Solidity: function executorAt(uint256 index) view returns((string,address,bytes32))
func (_ClueTreasury *ClueTreasuryCaller) ExecutorAt(opts *bind.CallOpts, index *big.Int) (IClueTreasuryExecutor, error) {
	var out []interface{}
	err := _ClueTreasury.contract.Call(opts, &out, "executorAt", index)

	if err != nil {
		return *new(IClueTreasuryExecutor), err
	}

	out0 := *abi.ConvertType(out[0], new(IClueTreasuryExecutor)).(*IClueTreasuryExecutor)

	return out0, err

}

// ExecutorAt is a free data retrieval call binding the contract method 0x3d1f3671.
//
// Solidity: function executorAt(uint256 index) view returns((string,address,bytes32))
func (_ClueTreasury *ClueTreasurySession) ExecutorAt(index *big.Int) (IClueTreasuryExecutor, error) {
	return _ClueTreasury.Contract.ExecutorAt(&_ClueTreasury.CallOpts, index)
}

// ExecutorAt is a free data retrieval call binding the contract method 0x3d1f3671.
//
// Solidity: function executorAt(uint256 index) view returns((string,address,bytes32))
func (_ClueTreasury *ClueTreasuryCallerSession) ExecutorAt(index *big.Int) (IClueTreasuryExecutor, error) {
	return _ClueTreasury.Contract.ExecutorAt(&_ClueTreasury.CallOpts, index)
}

// ExecutorByKey is a free data retrieval call binding the contract method 0xe75551cc.
//
// Solidity: function executorByKey(bytes32 ed25519Key) view returns((string,address,bytes32))
func (_ClueTreasury *ClueTreasuryCaller) ExecutorByKey(opts *bind.CallOpts, ed25519Key [32]byte) (IClueTreasuryExecutor, error) {
	var out []interface{}
	err := _ClueTreasury.contract.Call(opts, &out, "executorByKey", ed25519Key)

	if err != nil {
		return *new(IClueTreasuryExecutor), err
	}

	out0 := *abi.ConvertType(out[0], new(IClueTreasuryExecutor)).(*IClueTreasuryExecutor)

	return out0, err

}

// ExecutorByKey is a free data retrieval call binding the contract method 0xe75551cc.
//
// Solidity: function executorByKey(bytes32 ed25519Key) view returns((string,address,bytes32))
func (_ClueTreasury *ClueTreasurySession) ExecutorByKey(ed25519Key [32]byte) (IClueTreasuryExecutor, error) {
	return _ClueTreasury.Contract.ExecutorByKey(&_ClueTreasury.CallOpts, ed25519Key)
}

// ExecutorByKey is a free data retrieval call binding the contract method 0xe75551cc.
//
// Solidity: function executorByKey(bytes32 ed25519Key) view returns((string,address,bytes32))
func (_ClueTreasury *ClueTreasuryCallerSession) ExecutorByKey(ed25519Key [32]byte) (IClueTreasuryExecutor, error) {
	return _ClueTreasury.Contract.ExecutorByKey(&_ClueTreasury.CallOpts, ed25519Key)
}

// ExecutorCount is a free data retrieval call binding the contract method 0x8ec1f4ca.
//
// Solidity: function executorCount() view returns(uint256)
func (_ClueTreasury *ClueTreasuryCaller) ExecutorCount(opts *bind.CallOpts) (*big.Int, error) {
	var out []interface{}
	err := _ClueTreasury.contract.Call(opts, &out, "executorCount")

	if err != nil {
		return *new(*big.Int), err
	}

	out0 := *abi.ConvertType(out[0], new(*big.Int)).(**big.Int)

	return out0, err

}

// ExecutorCount is a free data retrieval call binding the contract method 0x8ec1f4ca.
//
// Solidity: function executorCount() view returns(uint256)
func (_ClueTreasury *ClueTreasurySession) ExecutorCount() (*big.Int, error) {
	return _ClueTreasury.Contract.ExecutorCount(&_ClueTreasury.CallOpts)
}

// ExecutorCount is a free data retrieval call binding the contract method 0x8ec1f4ca.
//
// Solidity: function executorCount() view returns(uint256)
func (_ClueTreasury *ClueTreasuryCallerSession) ExecutorCount() (*big.Int, error) {
	return _ClueTreasury.Contract.ExecutorCount(&_ClueTreasury.CallOpts)
}

// ExecutorOf is a free data retrieval call binding the contract method 0x848676a2.
//
// Solidity: function executorOf(address account) view returns((string,address,bytes32))
func (_ClueTreasury *ClueTreasuryCaller) ExecutorOf(opts *bind.CallOpts, account common.Address) (IClueTreasuryExecutor, error) {
	var out []interface{}
	err := _ClueTreasury.contract.Call(opts, &out, "executorOf", account)

	if err != nil {
		return *new(IClueTreasuryExecutor), err
	}

	out0 := *abi.ConvertType(out[0], new(IClueTreasuryExecutor)).(*IClueTreasuryExecutor)

	return out0, err

}

// ExecutorOf is a free data retrieval call binding the contract method 0x848676a2.
//
// Solidity: function executorOf(address account) view returns((string,address,bytes32))
func (_ClueTreasury *ClueTreasurySession) ExecutorOf(account common.Address) (IClueTreasuryExecutor, error) {
	return _ClueTreasury.Contract.ExecutorOf(&_ClueTreasury.CallOpts, account)
}

// ExecutorOf is a free data retrieval call binding the contract method 0x848676a2.
//
// Solidity: function executorOf(address account) view returns((string,address,bytes32))
func (_ClueTreasury *ClueTreasuryCallerSession) ExecutorOf(account common.Address) (IClueTreasuryExecutor, error) {
	return _ClueTreasury.Contract.ExecutorOf(&_ClueTreasury.CallOpts, account)
}

// GetRoleAdmin is a free data retrieval call binding the contract method 0x248a9ca3.
//
// Solidity: function getRoleAdmin(bytes32 role) view returns(bytes32)
func (_ClueTreasury *ClueTreasuryCaller) GetRoleAdmin(opts *bind.CallOpts, role [32]byte) ([32]byte, error) {
	var out []interface{}
	err := _ClueTreasury.contract.Call(opts, &out, "getRoleAdmin", role)

	if err != nil {
		return *new([32]byte), err
	}

	out0 := *abi.ConvertType(out[0], new([32]byte)).(*[32]byte)

	return out0, err

}

// GetRoleAdmin is a free data retrieval call binding the contract method 0x248a9ca3.
//
// Solidity: function getRoleAdmin(bytes32 role) view returns(bytes32)
func (_ClueTreasury *ClueTreasurySession) GetRoleAdmin(role [32]byte) ([32]byte, error) {
	return _ClueTreasury.Contract.GetRoleAdmin(&_ClueTreasury.CallOpts, role)
}

// GetRoleAdmin is a free data retrieval call binding the contract method 0x248a9ca3.
//
// Solidity: function getRoleAdmin(bytes32 role) view returns(bytes32)
func (_ClueTreasury *ClueTreasuryCallerSession) GetRoleAdmin(role [32]byte) ([32]byte, error) {
	return _ClueTreasury.Contract.GetRoleAdmin(&_ClueTreasury.CallOpts, role)
}

// GetRoleMember is a free data retrieval call binding the contract method 0x9010d07c.
//
// Solidity: function getRoleMember(bytes32 role, uint256 index) view returns(address)
func (_ClueTreasury *ClueTreasuryCaller) GetRoleMember(opts *bind.CallOpts, role [32]byte, index *big.Int) (common.Address, error) {
	var out []interface{}
	err := _ClueTreasury.contract.Call(opts, &out, "getRoleMember", role, index)

	if err != nil {
		return *new(common.Address), err
	}

	out0 := *abi.ConvertType(out[0], new(common.Address)).(*common.Address)

	return out0, err

}

// GetRoleMember is a free data retrieval call binding the contract method 0x9010d07c.
//
// Solidity: function getRoleMember(bytes32 role, uint256 index) view returns(address)
func (_ClueTreasury *ClueTreasurySession) GetRoleMember(role [32]byte, index *big.Int) (common.Address, error) {
	return _ClueTreasury.Contract.GetRoleMember(&_ClueTreasury.CallOpts, role, index)
}

// GetRoleMember is a free data retrieval call binding the contract method 0x9010d07c.
//
// Solidity: function getRoleMember(bytes32 role, uint256 index) view returns(address)
func (_ClueTreasury *ClueTreasuryCallerSession) GetRoleMember(role [32]byte, index *big.Int) (common.Address, error) {
	return _ClueTreasury.Contract.GetRoleMember(&_ClueTreasury.CallOpts, role, index)
}

// GetRoleMemberCount is a free data retrieval call binding the contract method 0xca15c873.
//
// Solidity: function getRoleMemberCount(bytes32 role) view returns(uint256)
func (_ClueTreasury *ClueTreasuryCaller) GetRoleMemberCount(opts *bind.CallOpts, role [32]byte) (*big.Int, error) {
	var out []interface{}
	err := _ClueTreasury.contract.Call(opts, &out, "getRoleMemberCount", role)

	if err != nil {
		return *new(*big.Int), err
	}

	out0 := *abi.ConvertType(out[0], new(*big.Int)).(**big.Int)

	return out0, err

}

// GetRoleMemberCount is a free data retrieval call binding the contract method 0xca15c873.
//
// Solidity: function getRoleMemberCount(bytes32 role) view returns(uint256)
func (_ClueTreasury *ClueTreasurySession) GetRoleMemberCount(role [32]byte) (*big.Int, error) {
	return _ClueTreasury.Contract.GetRoleMemberCount(&_ClueTreasury.CallOpts, role)
}

// GetRoleMemberCount is a free data retrieval call binding the contract method 0xca15c873.
//
// Solidity: function getRoleMemberCount(bytes32 role) view returns(uint256)
func (_ClueTreasury *ClueTreasuryCallerSession) GetRoleMemberCount(role [32]byte) (*big.Int, error) {
	return _ClueTreasury.Contract.GetRoleMemberCount(&_ClueTreasury.CallOpts, role)
}

// HasRole is a free data retrieval call binding the contract method 0x91d14854.
//
// Solidity: function hasRole(bytes32 role, address account) view returns(bool)
func (_ClueTreasury *ClueTreasuryCaller) HasRole(opts *bind.CallOpts, role [32]byte, account common.Address) (bool, error) {
	var out []interface{}
	err := _ClueTreasury.contract.Call(opts, &out, "hasRole", role, account)

	if err != nil {
		return *new(bool), err
	}

	out0 := *abi.ConvertType(out[0], new(bool)).(*bool)

	return out0, err

}

// HasRole is a free data retrieval call binding the contract method 0x91d14854.
//
// Solidity: function hasRole(bytes32 role, address account) view returns(bool)
func (_ClueTreasury *ClueTreasurySession) HasRole(role [32]byte, account common.Address) (bool, error) {
	return _ClueTreasury.Contract.HasRole(&_ClueTreasury.CallOpts, role, account)
}

// HasRole is a free data retrieval call binding the contract method 0x91d14854.
//
// Solidity: function hasRole(bytes32 role, address account) view returns(bool)
func (_ClueTreasury *ClueTreasuryCallerSession) HasRole(role [32]byte, account common.Address) (bool, error) {
	return _ClueTreasury.Contract.HasRole(&_ClueTreasury.CallOpts, role, account)
}

// IsExecutor is a free data retrieval call binding the contract method 0xdebfda30.
//
// Solidity: function isExecutor(address account) view returns(bool)
func (_ClueTreasury *ClueTreasuryCaller) IsExecutor(opts *bind.CallOpts, account common.Address) (bool, error) {
	var out []interface{}
	err := _ClueTreasury.contract.Call(opts, &out, "isExecutor", account)

	if err != nil {
		return *new(bool), err
	}

	out0 := *abi.ConvertType(out[0], new(bool)).(*bool)

	return out0, err

}

// IsExecutor is a free data retrieval call binding the contract method 0xdebfda30.
//
// Solidity: function isExecutor(address account) view returns(bool)
func (_ClueTreasury *ClueTreasurySession) IsExecutor(account common.Address) (bool, error) {
	return _ClueTreasury.Contract.IsExecutor(&_ClueTreasury.CallOpts, account)
}

// IsExecutor is a free data retrieval call binding the contract method 0xdebfda30.
//
// Solidity: function isExecutor(address account) view returns(bool)
func (_ClueTreasury *ClueTreasuryCallerSession) IsExecutor(account common.Address) (bool, error) {
	return _ClueTreasury.Contract.IsExecutor(&_ClueTreasury.CallOpts, account)
}

// IsNetwork is a free data retrieval call binding the contract method 0xc93d24a0.
//
// Solidity: function isNetwork(string blockchain) view returns(bool)
func (_ClueTreasury *ClueTreasuryCaller) IsNetwork(opts *bind.CallOpts, blockchain string) (bool, error) {
	var out []interface{}
	err := _ClueTreasury.contract.Call(opts, &out, "isNetwork", blockchain)

	if err != nil {
		return *new(bool), err
	}

	out0 := *abi.ConvertType(out[0], new(bool)).(*bool)

	return out0, err

}

// IsNetwork is a free data retrieval call binding the contract method 0xc93d24a0.
//
// Solidity: function isNetwork(string blockchain) view returns(bool)
func (_ClueTreasury *ClueTreasurySession) IsNetwork(blockchain string) (bool, error) {
	return _ClueTreasury.Contract.IsNetwork(&_ClueTreasury.CallOpts, blockchain)
}

// IsNetwork is a free data retrieval call binding the contract method 0xc93d24a0.
//
// Solidity: function isNetwork(string blockchain) view returns(bool)
func (_ClueTreasury *ClueTreasuryCallerSession) IsNetwork(blockchain string) (bool, error) {
	return _ClueTreasury.Contract.IsNetwork(&_ClueTreasury.CallOpts, blockchain)
}

// NetworkOf is a free data retrieval call binding the contract method 0xc104636d.
//
// Solidity: function networkOf(string blockchain) view returns((string,string))
func (_ClueTreasury *ClueTreasuryCaller) NetworkOf(opts *bind.CallOpts, blockchain string) (ClueConstantsNetwork, error) {
	var out []interface{}
	err := _ClueTreasury.contract.Call(opts, &out, "networkOf", blockchain)

	if err != nil {
		return *new(ClueConstantsNetwork), err
	}

	out0 := *abi.ConvertType(out[0], new(ClueConstantsNetwork)).(*ClueConstantsNetwork)

	return out0, err

}

// NetworkOf is a free data retrieval call binding the contract method 0xc104636d.
//
// Solidity: function networkOf(string blockchain) view returns((string,string))
func (_ClueTreasury *ClueTreasurySession) NetworkOf(blockchain string) (ClueConstantsNetwork, error) {
	return _ClueTreasury.Contract.NetworkOf(&_ClueTreasury.CallOpts, blockchain)
}

// NetworkOf is a free data retrieval call binding the contract method 0xc104636d.
//
// Solidity: function networkOf(string blockchain) view returns((string,string))
func (_ClueTreasury *ClueTreasuryCallerSession) NetworkOf(blockchain string) (ClueConstantsNetwork, error) {
	return _ClueTreasury.Contract.NetworkOf(&_ClueTreasury.CallOpts, blockchain)
}

// OnERC721Received is a free data retrieval call binding the contract method 0x150b7a02.
//
// Solidity: function onERC721Received(address , address , uint256 tokenId, bytes ) view returns(bytes4)
func (_ClueTreasury *ClueTreasuryCaller) OnERC721Received(opts *bind.CallOpts, arg0 common.Address, arg1 common.Address, tokenId *big.Int, arg3 []byte) ([4]byte, error) {
	var out []interface{}
	err := _ClueTreasury.contract.Call(opts, &out, "onERC721Received", arg0, arg1, tokenId, arg3)

	if err != nil {
		return *new([4]byte), err
	}

	out0 := *abi.ConvertType(out[0], new([4]byte)).(*[4]byte)

	return out0, err

}

// OnERC721Received is a free data retrieval call binding the contract method 0x150b7a02.
//
// Solidity: function onERC721Received(address , address , uint256 tokenId, bytes ) view returns(bytes4)
func (_ClueTreasury *ClueTreasurySession) OnERC721Received(arg0 common.Address, arg1 common.Address, tokenId *big.Int, arg3 []byte) ([4]byte, error) {
	return _ClueTreasury.Contract.OnERC721Received(&_ClueTreasury.CallOpts, arg0, arg1, tokenId, arg3)
}

// OnERC721Received is a free data retrieval call binding the contract method 0x150b7a02.
//
// Solidity: function onERC721Received(address , address , uint256 tokenId, bytes ) view returns(bytes4)
func (_ClueTreasury *ClueTreasuryCallerSession) OnERC721Received(arg0 common.Address, arg1 common.Address, tokenId *big.Int, arg3 []byte) ([4]byte, error) {
	return _ClueTreasury.Contract.OnERC721Received(&_ClueTreasury.CallOpts, arg0, arg1, tokenId, arg3)
}

// OrganisationAddress is a free data retrieval call binding the contract method 0x4fe5d430.
//
// Solidity: function organisationAddress(uint64 orgId) view returns(address)
func (_ClueTreasury *ClueTreasuryCaller) OrganisationAddress(opts *bind.CallOpts, orgId uint64) (common.Address, error) {
	var out []interface{}
	err := _ClueTreasury.contract.Call(opts, &out, "organisationAddress", orgId)

	if err != nil {
		return *new(common.Address), err
	}

	out0 := *abi.ConvertType(out[0], new(common.Address)).(*common.Address)

	return out0, err

}

// OrganisationAddress is a free data retrieval call binding the contract method 0x4fe5d430.
//
// Solidity: function organisationAddress(uint64 orgId) view returns(address)
func (_ClueTreasury *ClueTreasurySession) OrganisationAddress(orgId uint64) (common.Address, error) {
	return _ClueTreasury.Contract.OrganisationAddress(&_ClueTreasury.CallOpts, orgId)
}

// OrganisationAddress is a free data retrieval call binding the contract method 0x4fe5d430.
//
// Solidity: function organisationAddress(uint64 orgId) view returns(address)
func (_ClueTreasury *ClueTreasuryCallerSession) OrganisationAddress(orgId uint64) (common.Address, error) {
	return _ClueTreasury.Contract.OrganisationAddress(&_ClueTreasury.CallOpts, orgId)
}

// OrganisationCount is a free data retrieval call binding the contract method 0xd52c842f.
//
// Solidity: function organisationCount() view returns(uint64)
func (_ClueTreasury *ClueTreasuryCaller) OrganisationCount(opts *bind.CallOpts) (uint64, error) {
	var out []interface{}
	err := _ClueTreasury.contract.Call(opts, &out, "organisationCount")

	if err != nil {
		return *new(uint64), err
	}

	out0 := *abi.ConvertType(out[0], new(uint64)).(*uint64)

	return out0, err

}

// OrganisationCount is a free data retrieval call binding the contract method 0xd52c842f.
//
// Solidity: function organisationCount() view returns(uint64)
func (_ClueTreasury *ClueTreasurySession) OrganisationCount() (uint64, error) {
	return _ClueTreasury.Contract.OrganisationCount(&_ClueTreasury.CallOpts)
}

// OrganisationCount is a free data retrieval call binding the contract method 0xd52c842f.
//
// Solidity: function organisationCount() view returns(uint64)
func (_ClueTreasury *ClueTreasuryCallerSession) OrganisationCount() (uint64, error) {
	return _ClueTreasury.Contract.OrganisationCount(&_ClueTreasury.CallOpts)
}

// OrganisationId is a free data retrieval call binding the contract method 0xa086d36d.
//
// Solidity: function organisationId(address organisation) view returns(uint64)
func (_ClueTreasury *ClueTreasuryCaller) OrganisationId(opts *bind.CallOpts, organisation common.Address) (uint64, error) {
	var out []interface{}
	err := _ClueTreasury.contract.Call(opts, &out, "organisationId", organisation)

	if err != nil {
		return *new(uint64), err
	}

	out0 := *abi.ConvertType(out[0], new(uint64)).(*uint64)

	return out0, err

}

// OrganisationId is a free data retrieval call binding the contract method 0xa086d36d.
//
// Solidity: function organisationId(address organisation) view returns(uint64)
func (_ClueTreasury *ClueTreasurySession) OrganisationId(organisation common.Address) (uint64, error) {
	return _ClueTreasury.Contract.OrganisationId(&_ClueTreasury.CallOpts, organisation)
}

// OrganisationId is a free data retrieval call binding the contract method 0xa086d36d.
//
// Solidity: function organisationId(address organisation) view returns(uint64)
func (_ClueTreasury *ClueTreasuryCallerSession) OrganisationId(organisation common.Address) (uint64, error) {
	return _ClueTreasury.Contract.OrganisationId(&_ClueTreasury.CallOpts, organisation)
}

// OrganisationOf is a free data retrieval call binding the contract method 0x8f9e05f8.
//
// Solidity: function organisationOf(uint64 orgId) view returns((uint64,string,address,uint8))
func (_ClueTreasury *ClueTreasuryCaller) OrganisationOf(opts *bind.CallOpts, orgId uint64) (IClueTreasuryOrganisation, error) {
	var out []interface{}
	err := _ClueTreasury.contract.Call(opts, &out, "organisationOf", orgId)

	if err != nil {
		return *new(IClueTreasuryOrganisation), err
	}

	out0 := *abi.ConvertType(out[0], new(IClueTreasuryOrganisation)).(*IClueTreasuryOrganisation)

	return out0, err

}

// OrganisationOf is a free data retrieval call binding the contract method 0x8f9e05f8.
//
// Solidity: function organisationOf(uint64 orgId) view returns((uint64,string,address,uint8))
func (_ClueTreasury *ClueTreasurySession) OrganisationOf(orgId uint64) (IClueTreasuryOrganisation, error) {
	return _ClueTreasury.Contract.OrganisationOf(&_ClueTreasury.CallOpts, orgId)
}

// OrganisationOf is a free data retrieval call binding the contract method 0x8f9e05f8.
//
// Solidity: function organisationOf(uint64 orgId) view returns((uint64,string,address,uint8))
func (_ClueTreasury *ClueTreasuryCallerSession) OrganisationOf(orgId uint64) (IClueTreasuryOrganisation, error) {
	return _ClueTreasury.Contract.OrganisationOf(&_ClueTreasury.CallOpts, orgId)
}

// OrganisationVaultCodes is a free data retrieval call binding the contract method 0x43968aa0.
//
// Solidity: function organisationVaultCodes(uint64 orgId) view returns(uint32[])
func (_ClueTreasury *ClueTreasuryCaller) OrganisationVaultCodes(opts *bind.CallOpts, orgId uint64) ([]uint32, error) {
	var out []interface{}
	err := _ClueTreasury.contract.Call(opts, &out, "organisationVaultCodes", orgId)

	if err != nil {
		return *new([]uint32), err
	}

	out0 := *abi.ConvertType(out[0], new([]uint32)).(*[]uint32)

	return out0, err

}

// OrganisationVaultCodes is a free data retrieval call binding the contract method 0x43968aa0.
//
// Solidity: function organisationVaultCodes(uint64 orgId) view returns(uint32[])
func (_ClueTreasury *ClueTreasurySession) OrganisationVaultCodes(orgId uint64) ([]uint32, error) {
	return _ClueTreasury.Contract.OrganisationVaultCodes(&_ClueTreasury.CallOpts, orgId)
}

// OrganisationVaultCodes is a free data retrieval call binding the contract method 0x43968aa0.
//
// Solidity: function organisationVaultCodes(uint64 orgId) view returns(uint32[])
func (_ClueTreasury *ClueTreasuryCallerSession) OrganisationVaultCodes(orgId uint64) ([]uint32, error) {
	return _ClueTreasury.Contract.OrganisationVaultCodes(&_ClueTreasury.CallOpts, orgId)
}

// RouteStaticCodes is a free data retrieval call binding the contract method 0xf33ae79d.
//
// Solidity: function routeStaticCodes(uint32 code) view returns(uint32[])
func (_ClueTreasury *ClueTreasuryCaller) RouteStaticCodes(opts *bind.CallOpts, code uint32) ([]uint32, error) {
	var out []interface{}
	err := _ClueTreasury.contract.Call(opts, &out, "routeStaticCodes", code)

	if err != nil {
		return *new([]uint32), err
	}

	out0 := *abi.ConvertType(out[0], new([]uint32)).(*[]uint32)

	return out0, err

}

// RouteStaticCodes is a free data retrieval call binding the contract method 0xf33ae79d.
//
// Solidity: function routeStaticCodes(uint32 code) view returns(uint32[])
func (_ClueTreasury *ClueTreasurySession) RouteStaticCodes(code uint32) ([]uint32, error) {
	return _ClueTreasury.Contract.RouteStaticCodes(&_ClueTreasury.CallOpts, code)
}

// RouteStaticCodes is a free data retrieval call binding the contract method 0xf33ae79d.
//
// Solidity: function routeStaticCodes(uint32 code) view returns(uint32[])
func (_ClueTreasury *ClueTreasuryCallerSession) RouteStaticCodes(code uint32) ([]uint32, error) {
	return _ClueTreasury.Contract.RouteStaticCodes(&_ClueTreasury.CallOpts, code)
}

// RouteStaticCount is a free data retrieval call binding the contract method 0xcbe574ca.
//
// Solidity: function routeStaticCount(uint32 code) view returns(uint256)
func (_ClueTreasury *ClueTreasuryCaller) RouteStaticCount(opts *bind.CallOpts, code uint32) (*big.Int, error) {
	var out []interface{}
	err := _ClueTreasury.contract.Call(opts, &out, "routeStaticCount", code)

	if err != nil {
		return *new(*big.Int), err
	}

	out0 := *abi.ConvertType(out[0], new(*big.Int)).(**big.Int)

	return out0, err

}

// RouteStaticCount is a free data retrieval call binding the contract method 0xcbe574ca.
//
// Solidity: function routeStaticCount(uint32 code) view returns(uint256)
func (_ClueTreasury *ClueTreasurySession) RouteStaticCount(code uint32) (*big.Int, error) {
	return _ClueTreasury.Contract.RouteStaticCount(&_ClueTreasury.CallOpts, code)
}

// RouteStaticCount is a free data retrieval call binding the contract method 0xcbe574ca.
//
// Solidity: function routeStaticCount(uint32 code) view returns(uint256)
func (_ClueTreasury *ClueTreasuryCallerSession) RouteStaticCount(code uint32) (*big.Int, error) {
	return _ClueTreasury.Contract.RouteStaticCount(&_ClueTreasury.CallOpts, code)
}

// StaticRoute is a free data retrieval call binding the contract method 0x316d015b.
//
// Solidity: function staticRoute(uint32 staticCode) view returns(uint32 routeCode)
func (_ClueTreasury *ClueTreasuryCaller) StaticRoute(opts *bind.CallOpts, staticCode uint32) (uint32, error) {
	var out []interface{}
	err := _ClueTreasury.contract.Call(opts, &out, "staticRoute", staticCode)

	if err != nil {
		return *new(uint32), err
	}

	out0 := *abi.ConvertType(out[0], new(uint32)).(*uint32)

	return out0, err

}

// StaticRoute is a free data retrieval call binding the contract method 0x316d015b.
//
// Solidity: function staticRoute(uint32 staticCode) view returns(uint32 routeCode)
func (_ClueTreasury *ClueTreasurySession) StaticRoute(staticCode uint32) (uint32, error) {
	return _ClueTreasury.Contract.StaticRoute(&_ClueTreasury.CallOpts, staticCode)
}

// StaticRoute is a free data retrieval call binding the contract method 0x316d015b.
//
// Solidity: function staticRoute(uint32 staticCode) view returns(uint32 routeCode)
func (_ClueTreasury *ClueTreasuryCallerSession) StaticRoute(staticCode uint32) (uint32, error) {
	return _ClueTreasury.Contract.StaticRoute(&_ClueTreasury.CallOpts, staticCode)
}

// SupportsInterface is a free data retrieval call binding the contract method 0x01ffc9a7.
//
// Solidity: function supportsInterface(bytes4 id) view returns(bool)
func (_ClueTreasury *ClueTreasuryCaller) SupportsInterface(opts *bind.CallOpts, id [4]byte) (bool, error) {
	var out []interface{}
	err := _ClueTreasury.contract.Call(opts, &out, "supportsInterface", id)

	if err != nil {
		return *new(bool), err
	}

	out0 := *abi.ConvertType(out[0], new(bool)).(*bool)

	return out0, err

}

// SupportsInterface is a free data retrieval call binding the contract method 0x01ffc9a7.
//
// Solidity: function supportsInterface(bytes4 id) view returns(bool)
func (_ClueTreasury *ClueTreasurySession) SupportsInterface(id [4]byte) (bool, error) {
	return _ClueTreasury.Contract.SupportsInterface(&_ClueTreasury.CallOpts, id)
}

// SupportsInterface is a free data retrieval call binding the contract method 0x01ffc9a7.
//
// Solidity: function supportsInterface(bytes4 id) view returns(bool)
func (_ClueTreasury *ClueTreasuryCallerSession) SupportsInterface(id [4]byte) (bool, error) {
	return _ClueTreasury.Contract.SupportsInterface(&_ClueTreasury.CallOpts, id)
}

// ActivateCode is a paid mutator transaction binding the contract method 0xd99930f2.
//
// Solidity: function activateCode(uint32 code) returns()
func (_ClueTreasury *ClueTreasuryTransactor) ActivateCode(opts *bind.TransactOpts, code uint32) (*types.Transaction, error) {
	return _ClueTreasury.contract.Transact(opts, "activateCode", code)
}

// ActivateCode is a paid mutator transaction binding the contract method 0xd99930f2.
//
// Solidity: function activateCode(uint32 code) returns()
func (_ClueTreasury *ClueTreasurySession) ActivateCode(code uint32) (*types.Transaction, error) {
	return _ClueTreasury.Contract.ActivateCode(&_ClueTreasury.TransactOpts, code)
}

// ActivateCode is a paid mutator transaction binding the contract method 0xd99930f2.
//
// Solidity: function activateCode(uint32 code) returns()
func (_ClueTreasury *ClueTreasuryTransactorSession) ActivateCode(code uint32) (*types.Transaction, error) {
	return _ClueTreasury.Contract.ActivateCode(&_ClueTreasury.TransactOpts, code)
}

// AddNetwork is a paid mutator transaction binding the contract method 0x12fefeb8.
//
// Solidity: function addNetwork(string blockchain, string shortName) returns()
func (_ClueTreasury *ClueTreasuryTransactor) AddNetwork(opts *bind.TransactOpts, blockchain string, shortName string) (*types.Transaction, error) {
	return _ClueTreasury.contract.Transact(opts, "addNetwork", blockchain, shortName)
}

// AddNetwork is a paid mutator transaction binding the contract method 0x12fefeb8.
//
// Solidity: function addNetwork(string blockchain, string shortName) returns()
func (_ClueTreasury *ClueTreasurySession) AddNetwork(blockchain string, shortName string) (*types.Transaction, error) {
	return _ClueTreasury.Contract.AddNetwork(&_ClueTreasury.TransactOpts, blockchain, shortName)
}

// AddNetwork is a paid mutator transaction binding the contract method 0x12fefeb8.
//
// Solidity: function addNetwork(string blockchain, string shortName) returns()
func (_ClueTreasury *ClueTreasuryTransactorSession) AddNetwork(blockchain string, shortName string) (*types.Transaction, error) {
	return _ClueTreasury.Contract.AddNetwork(&_ClueTreasury.TransactOpts, blockchain, shortName)
}

// ApproveExecutor is a paid mutator transaction binding the contract method 0x042155b1.
//
// Solidity: function approveExecutor((string,address,bytes32) executor_) returns()
func (_ClueTreasury *ClueTreasuryTransactor) ApproveExecutor(opts *bind.TransactOpts, executor_ IClueTreasuryExecutor) (*types.Transaction, error) {
	return _ClueTreasury.contract.Transact(opts, "approveExecutor", executor_)
}

// ApproveExecutor is a paid mutator transaction binding the contract method 0x042155b1.
//
// Solidity: function approveExecutor((string,address,bytes32) executor_) returns()
func (_ClueTreasury *ClueTreasurySession) ApproveExecutor(executor_ IClueTreasuryExecutor) (*types.Transaction, error) {
	return _ClueTreasury.Contract.ApproveExecutor(&_ClueTreasury.TransactOpts, executor_)
}

// ApproveExecutor is a paid mutator transaction binding the contract method 0x042155b1.
//
// Solidity: function approveExecutor((string,address,bytes32) executor_) returns()
func (_ClueTreasury *ClueTreasuryTransactorSession) ApproveExecutor(executor_ IClueTreasuryExecutor) (*types.Transaction, error) {
	return _ClueTreasury.Contract.ApproveExecutor(&_ClueTreasury.TransactOpts, executor_)
}

// ArchiveCode is a paid mutator transaction binding the contract method 0xdf8117d8.
//
// Solidity: function archiveCode(uint32 code) returns()
func (_ClueTreasury *ClueTreasuryTransactor) ArchiveCode(opts *bind.TransactOpts, code uint32) (*types.Transaction, error) {
	return _ClueTreasury.contract.Transact(opts, "archiveCode", code)
}

// ArchiveCode is a paid mutator transaction binding the contract method 0xdf8117d8.
//
// Solidity: function archiveCode(uint32 code) returns()
func (_ClueTreasury *ClueTreasurySession) ArchiveCode(code uint32) (*types.Transaction, error) {
	return _ClueTreasury.Contract.ArchiveCode(&_ClueTreasury.TransactOpts, code)
}

// ArchiveCode is a paid mutator transaction binding the contract method 0xdf8117d8.
//
// Solidity: function archiveCode(uint32 code) returns()
func (_ClueTreasury *ClueTreasuryTransactorSession) ArchiveCode(code uint32) (*types.Transaction, error) {
	return _ClueTreasury.Contract.ArchiveCode(&_ClueTreasury.TransactOpts, code)
}

// GrantRole is a paid mutator transaction binding the contract method 0x2f2ff15d.
//
// Solidity: function grantRole(bytes32 role, address account) returns()
func (_ClueTreasury *ClueTreasuryTransactor) GrantRole(opts *bind.TransactOpts, role [32]byte, account common.Address) (*types.Transaction, error) {
	return _ClueTreasury.contract.Transact(opts, "grantRole", role, account)
}

// GrantRole is a paid mutator transaction binding the contract method 0x2f2ff15d.
//
// Solidity: function grantRole(bytes32 role, address account) returns()
func (_ClueTreasury *ClueTreasurySession) GrantRole(role [32]byte, account common.Address) (*types.Transaction, error) {
	return _ClueTreasury.Contract.GrantRole(&_ClueTreasury.TransactOpts, role, account)
}

// GrantRole is a paid mutator transaction binding the contract method 0x2f2ff15d.
//
// Solidity: function grantRole(bytes32 role, address account) returns()
func (_ClueTreasury *ClueTreasuryTransactorSession) GrantRole(role [32]byte, account common.Address) (*types.Transaction, error) {
	return _ClueTreasury.Contract.GrantRole(&_ClueTreasury.TransactOpts, role, account)
}

// LinkStaticCodes is a paid mutator transaction binding the contract method 0x317ac40b.
//
// Solidity: function linkStaticCodes(uint32 routeCode, uint32[] staticCodes) returns(uint64 orgId)
func (_ClueTreasury *ClueTreasuryTransactor) LinkStaticCodes(opts *bind.TransactOpts, routeCode uint32, staticCodes []uint32) (*types.Transaction, error) {
	return _ClueTreasury.contract.Transact(opts, "linkStaticCodes", routeCode, staticCodes)
}

// LinkStaticCodes is a paid mutator transaction binding the contract method 0x317ac40b.
//
// Solidity: function linkStaticCodes(uint32 routeCode, uint32[] staticCodes) returns(uint64 orgId)
func (_ClueTreasury *ClueTreasurySession) LinkStaticCodes(routeCode uint32, staticCodes []uint32) (*types.Transaction, error) {
	return _ClueTreasury.Contract.LinkStaticCodes(&_ClueTreasury.TransactOpts, routeCode, staticCodes)
}

// LinkStaticCodes is a paid mutator transaction binding the contract method 0x317ac40b.
//
// Solidity: function linkStaticCodes(uint32 routeCode, uint32[] staticCodes) returns(uint64 orgId)
func (_ClueTreasury *ClueTreasuryTransactorSession) LinkStaticCodes(routeCode uint32, staticCodes []uint32) (*types.Transaction, error) {
	return _ClueTreasury.Contract.LinkStaticCodes(&_ClueTreasury.TransactOpts, routeCode, staticCodes)
}

// Mint is a paid mutator transaction binding the contract method 0xd35e29d7.
//
// Solidity: function mint(address to, uint32 code) returns()
func (_ClueTreasury *ClueTreasuryTransactor) Mint(opts *bind.TransactOpts, to common.Address, code uint32) (*types.Transaction, error) {
	return _ClueTreasury.contract.Transact(opts, "mint", to, code)
}

// Mint is a paid mutator transaction binding the contract method 0xd35e29d7.
//
// Solidity: function mint(address to, uint32 code) returns()
func (_ClueTreasury *ClueTreasurySession) Mint(to common.Address, code uint32) (*types.Transaction, error) {
	return _ClueTreasury.Contract.Mint(&_ClueTreasury.TransactOpts, to, code)
}

// Mint is a paid mutator transaction binding the contract method 0xd35e29d7.
//
// Solidity: function mint(address to, uint32 code) returns()
func (_ClueTreasury *ClueTreasuryTransactorSession) Mint(to common.Address, code uint32) (*types.Transaction, error) {
	return _ClueTreasury.Contract.Mint(&_ClueTreasury.TransactOpts, to, code)
}

// MintBatch is a paid mutator transaction binding the contract method 0xe733054f.
//
// Solidity: function mintBatch(address to, uint32[] codes) returns()
func (_ClueTreasury *ClueTreasuryTransactor) MintBatch(opts *bind.TransactOpts, to common.Address, codes []uint32) (*types.Transaction, error) {
	return _ClueTreasury.contract.Transact(opts, "mintBatch", to, codes)
}

// MintBatch is a paid mutator transaction binding the contract method 0xe733054f.
//
// Solidity: function mintBatch(address to, uint32[] codes) returns()
func (_ClueTreasury *ClueTreasurySession) MintBatch(to common.Address, codes []uint32) (*types.Transaction, error) {
	return _ClueTreasury.Contract.MintBatch(&_ClueTreasury.TransactOpts, to, codes)
}

// MintBatch is a paid mutator transaction binding the contract method 0xe733054f.
//
// Solidity: function mintBatch(address to, uint32[] codes) returns()
func (_ClueTreasury *ClueTreasuryTransactorSession) MintBatch(to common.Address, codes []uint32) (*types.Transaction, error) {
	return _ClueTreasury.Contract.MintBatch(&_ClueTreasury.TransactOpts, to, codes)
}

// RegisterRouteCode is a paid mutator transaction binding the contract method 0x9fdf639f.
//
// Solidity: function registerRouteCode(uint32 code, bytes32 routeChecksum, uint32[] staticCodes, string[] staticNetworks, bytes32[] staticChecksums) returns(uint64 orgId)
func (_ClueTreasury *ClueTreasuryTransactor) RegisterRouteCode(opts *bind.TransactOpts, code uint32, routeChecksum [32]byte, staticCodes []uint32, staticNetworks []string, staticChecksums [][32]byte) (*types.Transaction, error) {
	return _ClueTreasury.contract.Transact(opts, "registerRouteCode", code, routeChecksum, staticCodes, staticNetworks, staticChecksums)
}

// RegisterRouteCode is a paid mutator transaction binding the contract method 0x9fdf639f.
//
// Solidity: function registerRouteCode(uint32 code, bytes32 routeChecksum, uint32[] staticCodes, string[] staticNetworks, bytes32[] staticChecksums) returns(uint64 orgId)
func (_ClueTreasury *ClueTreasurySession) RegisterRouteCode(code uint32, routeChecksum [32]byte, staticCodes []uint32, staticNetworks []string, staticChecksums [][32]byte) (*types.Transaction, error) {
	return _ClueTreasury.Contract.RegisterRouteCode(&_ClueTreasury.TransactOpts, code, routeChecksum, staticCodes, staticNetworks, staticChecksums)
}

// RegisterRouteCode is a paid mutator transaction binding the contract method 0x9fdf639f.
//
// Solidity: function registerRouteCode(uint32 code, bytes32 routeChecksum, uint32[] staticCodes, string[] staticNetworks, bytes32[] staticChecksums) returns(uint64 orgId)
func (_ClueTreasury *ClueTreasuryTransactorSession) RegisterRouteCode(code uint32, routeChecksum [32]byte, staticCodes []uint32, staticNetworks []string, staticChecksums [][32]byte) (*types.Transaction, error) {
	return _ClueTreasury.Contract.RegisterRouteCode(&_ClueTreasury.TransactOpts, code, routeChecksum, staticCodes, staticNetworks, staticChecksums)
}

// RegisterStaticCode is a paid mutator transaction binding the contract method 0xb04ec463.
//
// Solidity: function registerStaticCode(uint32 code, bytes32 checksum, string network) returns(uint64 orgId)
func (_ClueTreasury *ClueTreasuryTransactor) RegisterStaticCode(opts *bind.TransactOpts, code uint32, checksum [32]byte, network string) (*types.Transaction, error) {
	return _ClueTreasury.contract.Transact(opts, "registerStaticCode", code, checksum, network)
}

// RegisterStaticCode is a paid mutator transaction binding the contract method 0xb04ec463.
//
// Solidity: function registerStaticCode(uint32 code, bytes32 checksum, string network) returns(uint64 orgId)
func (_ClueTreasury *ClueTreasurySession) RegisterStaticCode(code uint32, checksum [32]byte, network string) (*types.Transaction, error) {
	return _ClueTreasury.Contract.RegisterStaticCode(&_ClueTreasury.TransactOpts, code, checksum, network)
}

// RegisterStaticCode is a paid mutator transaction binding the contract method 0xb04ec463.
//
// Solidity: function registerStaticCode(uint32 code, bytes32 checksum, string network) returns(uint64 orgId)
func (_ClueTreasury *ClueTreasuryTransactorSession) RegisterStaticCode(code uint32, checksum [32]byte, network string) (*types.Transaction, error) {
	return _ClueTreasury.Contract.RegisterStaticCode(&_ClueTreasury.TransactOpts, code, checksum, network)
}

// RegisterStaticCodes is a paid mutator transaction binding the contract method 0x8f3df2f8.
//
// Solidity: function registerStaticCodes(uint32[] codes, string[] networks, bytes32[] checksums) returns(uint64 orgId)
func (_ClueTreasury *ClueTreasuryTransactor) RegisterStaticCodes(opts *bind.TransactOpts, codes []uint32, networks []string, checksums [][32]byte) (*types.Transaction, error) {
	return _ClueTreasury.contract.Transact(opts, "registerStaticCodes", codes, networks, checksums)
}

// RegisterStaticCodes is a paid mutator transaction binding the contract method 0x8f3df2f8.
//
// Solidity: function registerStaticCodes(uint32[] codes, string[] networks, bytes32[] checksums) returns(uint64 orgId)
func (_ClueTreasury *ClueTreasurySession) RegisterStaticCodes(codes []uint32, networks []string, checksums [][32]byte) (*types.Transaction, error) {
	return _ClueTreasury.Contract.RegisterStaticCodes(&_ClueTreasury.TransactOpts, codes, networks, checksums)
}

// RegisterStaticCodes is a paid mutator transaction binding the contract method 0x8f3df2f8.
//
// Solidity: function registerStaticCodes(uint32[] codes, string[] networks, bytes32[] checksums) returns(uint64 orgId)
func (_ClueTreasury *ClueTreasuryTransactorSession) RegisterStaticCodes(codes []uint32, networks []string, checksums [][32]byte) (*types.Transaction, error) {
	return _ClueTreasury.Contract.RegisterStaticCodes(&_ClueTreasury.TransactOpts, codes, networks, checksums)
}

// RenounceRole is a paid mutator transaction binding the contract method 0x36568abe.
//
// Solidity: function renounceRole(bytes32 role, address callerConfirmation) returns()
func (_ClueTreasury *ClueTreasuryTransactor) RenounceRole(opts *bind.TransactOpts, role [32]byte, callerConfirmation common.Address) (*types.Transaction, error) {
	return _ClueTreasury.contract.Transact(opts, "renounceRole", role, callerConfirmation)
}

// RenounceRole is a paid mutator transaction binding the contract method 0x36568abe.
//
// Solidity: function renounceRole(bytes32 role, address callerConfirmation) returns()
func (_ClueTreasury *ClueTreasurySession) RenounceRole(role [32]byte, callerConfirmation common.Address) (*types.Transaction, error) {
	return _ClueTreasury.Contract.RenounceRole(&_ClueTreasury.TransactOpts, role, callerConfirmation)
}

// RenounceRole is a paid mutator transaction binding the contract method 0x36568abe.
//
// Solidity: function renounceRole(bytes32 role, address callerConfirmation) returns()
func (_ClueTreasury *ClueTreasuryTransactorSession) RenounceRole(role [32]byte, callerConfirmation common.Address) (*types.Transaction, error) {
	return _ClueTreasury.Contract.RenounceRole(&_ClueTreasury.TransactOpts, role, callerConfirmation)
}

// RevokeExecutor is a paid mutator transaction binding the contract method 0xd5101251.
//
// Solidity: function revokeExecutor(address account) returns()
func (_ClueTreasury *ClueTreasuryTransactor) RevokeExecutor(opts *bind.TransactOpts, account common.Address) (*types.Transaction, error) {
	return _ClueTreasury.contract.Transact(opts, "revokeExecutor", account)
}

// RevokeExecutor is a paid mutator transaction binding the contract method 0xd5101251.
//
// Solidity: function revokeExecutor(address account) returns()
func (_ClueTreasury *ClueTreasurySession) RevokeExecutor(account common.Address) (*types.Transaction, error) {
	return _ClueTreasury.Contract.RevokeExecutor(&_ClueTreasury.TransactOpts, account)
}

// RevokeExecutor is a paid mutator transaction binding the contract method 0xd5101251.
//
// Solidity: function revokeExecutor(address account) returns()
func (_ClueTreasury *ClueTreasuryTransactorSession) RevokeExecutor(account common.Address) (*types.Transaction, error) {
	return _ClueTreasury.Contract.RevokeExecutor(&_ClueTreasury.TransactOpts, account)
}

// RevokeRole is a paid mutator transaction binding the contract method 0xd547741f.
//
// Solidity: function revokeRole(bytes32 role, address account) returns()
func (_ClueTreasury *ClueTreasuryTransactor) RevokeRole(opts *bind.TransactOpts, role [32]byte, account common.Address) (*types.Transaction, error) {
	return _ClueTreasury.contract.Transact(opts, "revokeRole", role, account)
}

// RevokeRole is a paid mutator transaction binding the contract method 0xd547741f.
//
// Solidity: function revokeRole(bytes32 role, address account) returns()
func (_ClueTreasury *ClueTreasurySession) RevokeRole(role [32]byte, account common.Address) (*types.Transaction, error) {
	return _ClueTreasury.Contract.RevokeRole(&_ClueTreasury.TransactOpts, role, account)
}

// RevokeRole is a paid mutator transaction binding the contract method 0xd547741f.
//
// Solidity: function revokeRole(bytes32 role, address account) returns()
func (_ClueTreasury *ClueTreasuryTransactorSession) RevokeRole(role [32]byte, account common.Address) (*types.Transaction, error) {
	return _ClueTreasury.Contract.RevokeRole(&_ClueTreasury.TransactOpts, role, account)
}

// SetOrganisationVerificationLevel is a paid mutator transaction binding the contract method 0x1c0f0b6b.
//
// Solidity: function setOrganisationVerificationLevel(uint64 orgId, uint8 verificationLevel) returns()
func (_ClueTreasury *ClueTreasuryTransactor) SetOrganisationVerificationLevel(opts *bind.TransactOpts, orgId uint64, verificationLevel uint8) (*types.Transaction, error) {
	return _ClueTreasury.contract.Transact(opts, "setOrganisationVerificationLevel", orgId, verificationLevel)
}

// SetOrganisationVerificationLevel is a paid mutator transaction binding the contract method 0x1c0f0b6b.
//
// Solidity: function setOrganisationVerificationLevel(uint64 orgId, uint8 verificationLevel) returns()
func (_ClueTreasury *ClueTreasurySession) SetOrganisationVerificationLevel(orgId uint64, verificationLevel uint8) (*types.Transaction, error) {
	return _ClueTreasury.Contract.SetOrganisationVerificationLevel(&_ClueTreasury.TransactOpts, orgId, verificationLevel)
}

// SetOrganisationVerificationLevel is a paid mutator transaction binding the contract method 0x1c0f0b6b.
//
// Solidity: function setOrganisationVerificationLevel(uint64 orgId, uint8 verificationLevel) returns()
func (_ClueTreasury *ClueTreasuryTransactorSession) SetOrganisationVerificationLevel(orgId uint64, verificationLevel uint8) (*types.Transaction, error) {
	return _ClueTreasury.Contract.SetOrganisationVerificationLevel(&_ClueTreasury.TransactOpts, orgId, verificationLevel)
}

// UnlinkStaticCodes is a paid mutator transaction binding the contract method 0x22e18c9b.
//
// Solidity: function unlinkStaticCodes(uint32 routeCode, uint32[] staticCodes) returns(uint64 orgId)
func (_ClueTreasury *ClueTreasuryTransactor) UnlinkStaticCodes(opts *bind.TransactOpts, routeCode uint32, staticCodes []uint32) (*types.Transaction, error) {
	return _ClueTreasury.contract.Transact(opts, "unlinkStaticCodes", routeCode, staticCodes)
}

// UnlinkStaticCodes is a paid mutator transaction binding the contract method 0x22e18c9b.
//
// Solidity: function unlinkStaticCodes(uint32 routeCode, uint32[] staticCodes) returns(uint64 orgId)
func (_ClueTreasury *ClueTreasurySession) UnlinkStaticCodes(routeCode uint32, staticCodes []uint32) (*types.Transaction, error) {
	return _ClueTreasury.Contract.UnlinkStaticCodes(&_ClueTreasury.TransactOpts, routeCode, staticCodes)
}

// UnlinkStaticCodes is a paid mutator transaction binding the contract method 0x22e18c9b.
//
// Solidity: function unlinkStaticCodes(uint32 routeCode, uint32[] staticCodes) returns(uint64 orgId)
func (_ClueTreasury *ClueTreasuryTransactorSession) UnlinkStaticCodes(routeCode uint32, staticCodes []uint32) (*types.Transaction, error) {
	return _ClueTreasury.Contract.UnlinkStaticCodes(&_ClueTreasury.TransactOpts, routeCode, staticCodes)
}

// VaultCodeAndRegister is a paid mutator transaction binding the contract method 0xc48b95ce.
//
// Solidity: function vaultCodeAndRegister(uint32 code, address organisation) returns(uint64 orgId)
func (_ClueTreasury *ClueTreasuryTransactor) VaultCodeAndRegister(opts *bind.TransactOpts, code uint32, organisation common.Address) (*types.Transaction, error) {
	return _ClueTreasury.contract.Transact(opts, "vaultCodeAndRegister", code, organisation)
}

// VaultCodeAndRegister is a paid mutator transaction binding the contract method 0xc48b95ce.
//
// Solidity: function vaultCodeAndRegister(uint32 code, address organisation) returns(uint64 orgId)
func (_ClueTreasury *ClueTreasurySession) VaultCodeAndRegister(code uint32, organisation common.Address) (*types.Transaction, error) {
	return _ClueTreasury.Contract.VaultCodeAndRegister(&_ClueTreasury.TransactOpts, code, organisation)
}

// VaultCodeAndRegister is a paid mutator transaction binding the contract method 0xc48b95ce.
//
// Solidity: function vaultCodeAndRegister(uint32 code, address organisation) returns(uint64 orgId)
func (_ClueTreasury *ClueTreasuryTransactorSession) VaultCodeAndRegister(code uint32, organisation common.Address) (*types.Transaction, error) {
	return _ClueTreasury.Contract.VaultCodeAndRegister(&_ClueTreasury.TransactOpts, code, organisation)
}

// WithdrawCode is a paid mutator transaction binding the contract method 0x393a82ef.
//
// Solidity: function withdrawCode(uint32 code) returns()
func (_ClueTreasury *ClueTreasuryTransactor) WithdrawCode(opts *bind.TransactOpts, code uint32) (*types.Transaction, error) {
	return _ClueTreasury.contract.Transact(opts, "withdrawCode", code)
}

// WithdrawCode is a paid mutator transaction binding the contract method 0x393a82ef.
//
// Solidity: function withdrawCode(uint32 code) returns()
func (_ClueTreasury *ClueTreasurySession) WithdrawCode(code uint32) (*types.Transaction, error) {
	return _ClueTreasury.Contract.WithdrawCode(&_ClueTreasury.TransactOpts, code)
}

// WithdrawCode is a paid mutator transaction binding the contract method 0x393a82ef.
//
// Solidity: function withdrawCode(uint32 code) returns()
func (_ClueTreasury *ClueTreasuryTransactorSession) WithdrawCode(code uint32) (*types.Transaction, error) {
	return _ClueTreasury.Contract.WithdrawCode(&_ClueTreasury.TransactOpts, code)
}

// ClueTreasuryCodeRegisteredIterator is returned from FilterCodeRegistered and is used to iterate over the raw logs and unpacked data for CodeRegistered events raised by the ClueTreasury contract.
type ClueTreasuryCodeRegisteredIterator struct {
	Event *ClueTreasuryCodeRegistered // Event containing the contract specifics and raw log

	contract *bind.BoundContract // Generic contract to use for unpacking event data
	event    string              // Event name to use for unpacking event data

	logs chan types.Log        // Log channel receiving the found contract events
	sub  ethereum.Subscription // Subscription for errors, completion and termination
	done bool                  // Whether the subscription completed delivering logs
	fail error                 // Occurred error to stop iteration
}

// Next advances the iterator to the subsequent event, returning whether there
// are any more events found. In case of a retrieval or parsing error, false is
// returned and Error() can be queried for the exact failure.
func (it *ClueTreasuryCodeRegisteredIterator) Next() bool {
	// If the iterator failed, stop iterating
	if it.fail != nil {
		return false
	}
	// If the iterator completed, deliver directly whatever's available
	if it.done {
		select {
		case log := <-it.logs:
			it.Event = new(ClueTreasuryCodeRegistered)
			if err := it.contract.UnpackLog(it.Event, it.event, log); err != nil {
				it.fail = err
				return false
			}
			it.Event.Raw = log
			return true

		default:
			return false
		}
	}
	// Iterator still in progress, wait for either a data or an error event
	select {
	case log := <-it.logs:
		it.Event = new(ClueTreasuryCodeRegistered)
		if err := it.contract.UnpackLog(it.Event, it.event, log); err != nil {
			it.fail = err
			return false
		}
		it.Event.Raw = log
		return true

	case err := <-it.sub.Err():
		it.done = true
		it.fail = err
		return it.Next()
	}
}

// Error returns any retrieval or parsing error occurred during filtering.
func (it *ClueTreasuryCodeRegisteredIterator) Error() error {
	return it.fail
}

// Close terminates the iteration process, releasing any pending underlying
// resources.
func (it *ClueTreasuryCodeRegisteredIterator) Close() error {
	it.sub.Unsubscribe()
	return nil
}

// ClueTreasuryCodeRegistered represents a CodeRegistered event raised by the ClueTreasury contract.
type ClueTreasuryCodeRegistered struct {
	Code         uint32
	OrgId        uint64
	Organisation common.Address
	CodeType     uint8
	Sender       common.Address
	Raw          types.Log // Blockchain specific contextual infos
}

// FilterCodeRegistered is a free log retrieval operation binding the contract event 0xff1f289f0e7892e81da535db1123fc2ae9bce8ce4b5398a36d1690eabcb75dbd.
//
// Solidity: event CodeRegistered(uint32 indexed code, uint64 indexed orgId, address indexed organisation, uint8 codeType, address sender)
func (_ClueTreasury *ClueTreasuryFilterer) FilterCodeRegistered(opts *bind.FilterOpts, code []uint32, orgId []uint64, organisation []common.Address) (*ClueTreasuryCodeRegisteredIterator, error) {

	var codeRule []interface{}
	for _, codeItem := range code {
		codeRule = append(codeRule, codeItem)
	}
	var orgIdRule []interface{}
	for _, orgIdItem := range orgId {
		orgIdRule = append(orgIdRule, orgIdItem)
	}
	var organisationRule []interface{}
	for _, organisationItem := range organisation {
		organisationRule = append(organisationRule, organisationItem)
	}

	logs, sub, err := _ClueTreasury.contract.FilterLogs(opts, "CodeRegistered", codeRule, orgIdRule, organisationRule)
	if err != nil {
		return nil, err
	}
	return &ClueTreasuryCodeRegisteredIterator{contract: _ClueTreasury.contract, event: "CodeRegistered", logs: logs, sub: sub}, nil
}

// WatchCodeRegistered is a free log subscription operation binding the contract event 0xff1f289f0e7892e81da535db1123fc2ae9bce8ce4b5398a36d1690eabcb75dbd.
//
// Solidity: event CodeRegistered(uint32 indexed code, uint64 indexed orgId, address indexed organisation, uint8 codeType, address sender)
func (_ClueTreasury *ClueTreasuryFilterer) WatchCodeRegistered(opts *bind.WatchOpts, sink chan<- *ClueTreasuryCodeRegistered, code []uint32, orgId []uint64, organisation []common.Address) (event.Subscription, error) {

	var codeRule []interface{}
	for _, codeItem := range code {
		codeRule = append(codeRule, codeItem)
	}
	var orgIdRule []interface{}
	for _, orgIdItem := range orgId {
		orgIdRule = append(orgIdRule, orgIdItem)
	}
	var organisationRule []interface{}
	for _, organisationItem := range organisation {
		organisationRule = append(organisationRule, organisationItem)
	}

	logs, sub, err := _ClueTreasury.contract.WatchLogs(opts, "CodeRegistered", codeRule, orgIdRule, organisationRule)
	if err != nil {
		return nil, err
	}
	return event.NewSubscription(func(quit <-chan struct{}) error {
		defer sub.Unsubscribe()
		for {
			select {
			case log := <-logs:
				// New log arrived, parse the event and forward to the user
				event := new(ClueTreasuryCodeRegistered)
				if err := _ClueTreasury.contract.UnpackLog(event, "CodeRegistered", log); err != nil {
					return err
				}
				event.Raw = log

				select {
				case sink <- event:
				case err := <-sub.Err():
					return err
				case <-quit:
					return nil
				}
			case err := <-sub.Err():
				return err
			case <-quit:
				return nil
			}
		}
	}), nil
}

// ParseCodeRegistered is a log parse operation binding the contract event 0xff1f289f0e7892e81da535db1123fc2ae9bce8ce4b5398a36d1690eabcb75dbd.
//
// Solidity: event CodeRegistered(uint32 indexed code, uint64 indexed orgId, address indexed organisation, uint8 codeType, address sender)
func (_ClueTreasury *ClueTreasuryFilterer) ParseCodeRegistered(log types.Log) (*ClueTreasuryCodeRegistered, error) {
	event := new(ClueTreasuryCodeRegistered)
	if err := _ClueTreasury.contract.UnpackLog(event, "CodeRegistered", log); err != nil {
		return nil, err
	}
	event.Raw = log
	return event, nil
}

// ClueTreasuryCodeReleasedIterator is returned from FilterCodeReleased and is used to iterate over the raw logs and unpacked data for CodeReleased events raised by the ClueTreasury contract.
type ClueTreasuryCodeReleasedIterator struct {
	Event *ClueTreasuryCodeReleased // Event containing the contract specifics and raw log

	contract *bind.BoundContract // Generic contract to use for unpacking event data
	event    string              // Event name to use for unpacking event data

	logs chan types.Log        // Log channel receiving the found contract events
	sub  ethereum.Subscription // Subscription for errors, completion and termination
	done bool                  // Whether the subscription completed delivering logs
	fail error                 // Occurred error to stop iteration
}

// Next advances the iterator to the subsequent event, returning whether there
// are any more events found. In case of a retrieval or parsing error, false is
// returned and Error() can be queried for the exact failure.
func (it *ClueTreasuryCodeReleasedIterator) Next() bool {
	// If the iterator failed, stop iterating
	if it.fail != nil {
		return false
	}
	// If the iterator completed, deliver directly whatever's available
	if it.done {
		select {
		case log := <-it.logs:
			it.Event = new(ClueTreasuryCodeReleased)
			if err := it.contract.UnpackLog(it.Event, it.event, log); err != nil {
				it.fail = err
				return false
			}
			it.Event.Raw = log
			return true

		default:
			return false
		}
	}
	// Iterator still in progress, wait for either a data or an error event
	select {
	case log := <-it.logs:
		it.Event = new(ClueTreasuryCodeReleased)
		if err := it.contract.UnpackLog(it.Event, it.event, log); err != nil {
			it.fail = err
			return false
		}
		it.Event.Raw = log
		return true

	case err := <-it.sub.Err():
		it.done = true
		it.fail = err
		return it.Next()
	}
}

// Error returns any retrieval or parsing error occurred during filtering.
func (it *ClueTreasuryCodeReleasedIterator) Error() error {
	return it.fail
}

// Close terminates the iteration process, releasing any pending underlying
// resources.
func (it *ClueTreasuryCodeReleasedIterator) Close() error {
	it.sub.Unsubscribe()
	return nil
}

// ClueTreasuryCodeReleased represents a CodeReleased event raised by the ClueTreasury contract.
type ClueTreasuryCodeReleased struct {
	Code     uint32
	OrgId    uint64
	Receiver common.Address
	Raw      types.Log // Blockchain specific contextual infos
}

// FilterCodeReleased is a free log retrieval operation binding the contract event 0xfa56434d860ca230f5b10990865d9857eaf93fb598fbdf5cd266334355a63e43.
//
// Solidity: event CodeReleased(uint32 indexed code, uint64 indexed orgId, address indexed receiver)
func (_ClueTreasury *ClueTreasuryFilterer) FilterCodeReleased(opts *bind.FilterOpts, code []uint32, orgId []uint64, receiver []common.Address) (*ClueTreasuryCodeReleasedIterator, error) {

	var codeRule []interface{}
	for _, codeItem := range code {
		codeRule = append(codeRule, codeItem)
	}
	var orgIdRule []interface{}
	for _, orgIdItem := range orgId {
		orgIdRule = append(orgIdRule, orgIdItem)
	}
	var receiverRule []interface{}
	for _, receiverItem := range receiver {
		receiverRule = append(receiverRule, receiverItem)
	}

	logs, sub, err := _ClueTreasury.contract.FilterLogs(opts, "CodeReleased", codeRule, orgIdRule, receiverRule)
	if err != nil {
		return nil, err
	}
	return &ClueTreasuryCodeReleasedIterator{contract: _ClueTreasury.contract, event: "CodeReleased", logs: logs, sub: sub}, nil
}

// WatchCodeReleased is a free log subscription operation binding the contract event 0xfa56434d860ca230f5b10990865d9857eaf93fb598fbdf5cd266334355a63e43.
//
// Solidity: event CodeReleased(uint32 indexed code, uint64 indexed orgId, address indexed receiver)
func (_ClueTreasury *ClueTreasuryFilterer) WatchCodeReleased(opts *bind.WatchOpts, sink chan<- *ClueTreasuryCodeReleased, code []uint32, orgId []uint64, receiver []common.Address) (event.Subscription, error) {

	var codeRule []interface{}
	for _, codeItem := range code {
		codeRule = append(codeRule, codeItem)
	}
	var orgIdRule []interface{}
	for _, orgIdItem := range orgId {
		orgIdRule = append(orgIdRule, orgIdItem)
	}
	var receiverRule []interface{}
	for _, receiverItem := range receiver {
		receiverRule = append(receiverRule, receiverItem)
	}

	logs, sub, err := _ClueTreasury.contract.WatchLogs(opts, "CodeReleased", codeRule, orgIdRule, receiverRule)
	if err != nil {
		return nil, err
	}
	return event.NewSubscription(func(quit <-chan struct{}) error {
		defer sub.Unsubscribe()
		for {
			select {
			case log := <-logs:
				// New log arrived, parse the event and forward to the user
				event := new(ClueTreasuryCodeReleased)
				if err := _ClueTreasury.contract.UnpackLog(event, "CodeReleased", log); err != nil {
					return err
				}
				event.Raw = log

				select {
				case sink <- event:
				case err := <-sub.Err():
					return err
				case <-quit:
					return nil
				}
			case err := <-sub.Err():
				return err
			case <-quit:
				return nil
			}
		}
	}), nil
}

// ParseCodeReleased is a log parse operation binding the contract event 0xfa56434d860ca230f5b10990865d9857eaf93fb598fbdf5cd266334355a63e43.
//
// Solidity: event CodeReleased(uint32 indexed code, uint64 indexed orgId, address indexed receiver)
func (_ClueTreasury *ClueTreasuryFilterer) ParseCodeReleased(log types.Log) (*ClueTreasuryCodeReleased, error) {
	event := new(ClueTreasuryCodeReleased)
	if err := _ClueTreasury.contract.UnpackLog(event, "CodeReleased", log); err != nil {
		return nil, err
	}
	event.Raw = log
	return event, nil
}

// ClueTreasuryCodeStatusSetIterator is returned from FilterCodeStatusSet and is used to iterate over the raw logs and unpacked data for CodeStatusSet events raised by the ClueTreasury contract.
type ClueTreasuryCodeStatusSetIterator struct {
	Event *ClueTreasuryCodeStatusSet // Event containing the contract specifics and raw log

	contract *bind.BoundContract // Generic contract to use for unpacking event data
	event    string              // Event name to use for unpacking event data

	logs chan types.Log        // Log channel receiving the found contract events
	sub  ethereum.Subscription // Subscription for errors, completion and termination
	done bool                  // Whether the subscription completed delivering logs
	fail error                 // Occurred error to stop iteration
}

// Next advances the iterator to the subsequent event, returning whether there
// are any more events found. In case of a retrieval or parsing error, false is
// returned and Error() can be queried for the exact failure.
func (it *ClueTreasuryCodeStatusSetIterator) Next() bool {
	// If the iterator failed, stop iterating
	if it.fail != nil {
		return false
	}
	// If the iterator completed, deliver directly whatever's available
	if it.done {
		select {
		case log := <-it.logs:
			it.Event = new(ClueTreasuryCodeStatusSet)
			if err := it.contract.UnpackLog(it.Event, it.event, log); err != nil {
				it.fail = err
				return false
			}
			it.Event.Raw = log
			return true

		default:
			return false
		}
	}
	// Iterator still in progress, wait for either a data or an error event
	select {
	case log := <-it.logs:
		it.Event = new(ClueTreasuryCodeStatusSet)
		if err := it.contract.UnpackLog(it.Event, it.event, log); err != nil {
			it.fail = err
			return false
		}
		it.Event.Raw = log
		return true

	case err := <-it.sub.Err():
		it.done = true
		it.fail = err
		return it.Next()
	}
}

// Error returns any retrieval or parsing error occurred during filtering.
func (it *ClueTreasuryCodeStatusSetIterator) Error() error {
	return it.fail
}

// Close terminates the iteration process, releasing any pending underlying
// resources.
func (it *ClueTreasuryCodeStatusSetIterator) Close() error {
	it.sub.Unsubscribe()
	return nil
}

// ClueTreasuryCodeStatusSet represents a CodeStatusSet event raised by the ClueTreasury contract.
type ClueTreasuryCodeStatusSet struct {
	Code      uint32
	NewStatus uint8
	Raw       types.Log // Blockchain specific contextual infos
}

// FilterCodeStatusSet is a free log retrieval operation binding the contract event 0x0632b7fb573a4c200d7d040bcd746144e776feea5d07336d1a3a1402b229057a.
//
// Solidity: event CodeStatusSet(uint32 indexed code, uint8 newStatus)
func (_ClueTreasury *ClueTreasuryFilterer) FilterCodeStatusSet(opts *bind.FilterOpts, code []uint32) (*ClueTreasuryCodeStatusSetIterator, error) {

	var codeRule []interface{}
	for _, codeItem := range code {
		codeRule = append(codeRule, codeItem)
	}

	logs, sub, err := _ClueTreasury.contract.FilterLogs(opts, "CodeStatusSet", codeRule)
	if err != nil {
		return nil, err
	}
	return &ClueTreasuryCodeStatusSetIterator{contract: _ClueTreasury.contract, event: "CodeStatusSet", logs: logs, sub: sub}, nil
}

// WatchCodeStatusSet is a free log subscription operation binding the contract event 0x0632b7fb573a4c200d7d040bcd746144e776feea5d07336d1a3a1402b229057a.
//
// Solidity: event CodeStatusSet(uint32 indexed code, uint8 newStatus)
func (_ClueTreasury *ClueTreasuryFilterer) WatchCodeStatusSet(opts *bind.WatchOpts, sink chan<- *ClueTreasuryCodeStatusSet, code []uint32) (event.Subscription, error) {

	var codeRule []interface{}
	for _, codeItem := range code {
		codeRule = append(codeRule, codeItem)
	}

	logs, sub, err := _ClueTreasury.contract.WatchLogs(opts, "CodeStatusSet", codeRule)
	if err != nil {
		return nil, err
	}
	return event.NewSubscription(func(quit <-chan struct{}) error {
		defer sub.Unsubscribe()
		for {
			select {
			case log := <-logs:
				// New log arrived, parse the event and forward to the user
				event := new(ClueTreasuryCodeStatusSet)
				if err := _ClueTreasury.contract.UnpackLog(event, "CodeStatusSet", log); err != nil {
					return err
				}
				event.Raw = log

				select {
				case sink <- event:
				case err := <-sub.Err():
					return err
				case <-quit:
					return nil
				}
			case err := <-sub.Err():
				return err
			case <-quit:
				return nil
			}
		}
	}), nil
}

// ParseCodeStatusSet is a log parse operation binding the contract event 0x0632b7fb573a4c200d7d040bcd746144e776feea5d07336d1a3a1402b229057a.
//
// Solidity: event CodeStatusSet(uint32 indexed code, uint8 newStatus)
func (_ClueTreasury *ClueTreasuryFilterer) ParseCodeStatusSet(log types.Log) (*ClueTreasuryCodeStatusSet, error) {
	event := new(ClueTreasuryCodeStatusSet)
	if err := _ClueTreasury.contract.UnpackLog(event, "CodeStatusSet", log); err != nil {
		return nil, err
	}
	event.Raw = log
	return event, nil
}

// ClueTreasuryCodeVaultedIterator is returned from FilterCodeVaulted and is used to iterate over the raw logs and unpacked data for CodeVaulted events raised by the ClueTreasury contract.
type ClueTreasuryCodeVaultedIterator struct {
	Event *ClueTreasuryCodeVaulted // Event containing the contract specifics and raw log

	contract *bind.BoundContract // Generic contract to use for unpacking event data
	event    string              // Event name to use for unpacking event data

	logs chan types.Log        // Log channel receiving the found contract events
	sub  ethereum.Subscription // Subscription for errors, completion and termination
	done bool                  // Whether the subscription completed delivering logs
	fail error                 // Occurred error to stop iteration
}

// Next advances the iterator to the subsequent event, returning whether there
// are any more events found. In case of a retrieval or parsing error, false is
// returned and Error() can be queried for the exact failure.
func (it *ClueTreasuryCodeVaultedIterator) Next() bool {
	// If the iterator failed, stop iterating
	if it.fail != nil {
		return false
	}
	// If the iterator completed, deliver directly whatever's available
	if it.done {
		select {
		case log := <-it.logs:
			it.Event = new(ClueTreasuryCodeVaulted)
			if err := it.contract.UnpackLog(it.Event, it.event, log); err != nil {
				it.fail = err
				return false
			}
			it.Event.Raw = log
			return true

		default:
			return false
		}
	}
	// Iterator still in progress, wait for either a data or an error event
	select {
	case log := <-it.logs:
		it.Event = new(ClueTreasuryCodeVaulted)
		if err := it.contract.UnpackLog(it.Event, it.event, log); err != nil {
			it.fail = err
			return false
		}
		it.Event.Raw = log
		return true

	case err := <-it.sub.Err():
		it.done = true
		it.fail = err
		return it.Next()
	}
}

// Error returns any retrieval or parsing error occurred during filtering.
func (it *ClueTreasuryCodeVaultedIterator) Error() error {
	return it.fail
}

// Close terminates the iteration process, releasing any pending underlying
// resources.
func (it *ClueTreasuryCodeVaultedIterator) Close() error {
	it.sub.Unsubscribe()
	return nil
}

// ClueTreasuryCodeVaulted represents a CodeVaulted event raised by the ClueTreasury contract.
type ClueTreasuryCodeVaulted struct {
	Code         uint32
	OrgId        uint64
	Organisation common.Address
	Sender       common.Address
	Raw          types.Log // Blockchain specific contextual infos
}

// FilterCodeVaulted is a free log retrieval operation binding the contract event 0x34e6d4294292dde99b5d82a49afada72c70b81868740f9ed618be4c1884676ef.
//
// Solidity: event CodeVaulted(uint32 indexed code, uint64 indexed orgId, address indexed organisation, address sender)
func (_ClueTreasury *ClueTreasuryFilterer) FilterCodeVaulted(opts *bind.FilterOpts, code []uint32, orgId []uint64, organisation []common.Address) (*ClueTreasuryCodeVaultedIterator, error) {

	var codeRule []interface{}
	for _, codeItem := range code {
		codeRule = append(codeRule, codeItem)
	}
	var orgIdRule []interface{}
	for _, orgIdItem := range orgId {
		orgIdRule = append(orgIdRule, orgIdItem)
	}
	var organisationRule []interface{}
	for _, organisationItem := range organisation {
		organisationRule = append(organisationRule, organisationItem)
	}

	logs, sub, err := _ClueTreasury.contract.FilterLogs(opts, "CodeVaulted", codeRule, orgIdRule, organisationRule)
	if err != nil {
		return nil, err
	}
	return &ClueTreasuryCodeVaultedIterator{contract: _ClueTreasury.contract, event: "CodeVaulted", logs: logs, sub: sub}, nil
}

// WatchCodeVaulted is a free log subscription operation binding the contract event 0x34e6d4294292dde99b5d82a49afada72c70b81868740f9ed618be4c1884676ef.
//
// Solidity: event CodeVaulted(uint32 indexed code, uint64 indexed orgId, address indexed organisation, address sender)
func (_ClueTreasury *ClueTreasuryFilterer) WatchCodeVaulted(opts *bind.WatchOpts, sink chan<- *ClueTreasuryCodeVaulted, code []uint32, orgId []uint64, organisation []common.Address) (event.Subscription, error) {

	var codeRule []interface{}
	for _, codeItem := range code {
		codeRule = append(codeRule, codeItem)
	}
	var orgIdRule []interface{}
	for _, orgIdItem := range orgId {
		orgIdRule = append(orgIdRule, orgIdItem)
	}
	var organisationRule []interface{}
	for _, organisationItem := range organisation {
		organisationRule = append(organisationRule, organisationItem)
	}

	logs, sub, err := _ClueTreasury.contract.WatchLogs(opts, "CodeVaulted", codeRule, orgIdRule, organisationRule)
	if err != nil {
		return nil, err
	}
	return event.NewSubscription(func(quit <-chan struct{}) error {
		defer sub.Unsubscribe()
		for {
			select {
			case log := <-logs:
				// New log arrived, parse the event and forward to the user
				event := new(ClueTreasuryCodeVaulted)
				if err := _ClueTreasury.contract.UnpackLog(event, "CodeVaulted", log); err != nil {
					return err
				}
				event.Raw = log

				select {
				case sink <- event:
				case err := <-sub.Err():
					return err
				case <-quit:
					return nil
				}
			case err := <-sub.Err():
				return err
			case <-quit:
				return nil
			}
		}
	}), nil
}

// ParseCodeVaulted is a log parse operation binding the contract event 0x34e6d4294292dde99b5d82a49afada72c70b81868740f9ed618be4c1884676ef.
//
// Solidity: event CodeVaulted(uint32 indexed code, uint64 indexed orgId, address indexed organisation, address sender)
func (_ClueTreasury *ClueTreasuryFilterer) ParseCodeVaulted(log types.Log) (*ClueTreasuryCodeVaulted, error) {
	event := new(ClueTreasuryCodeVaulted)
	if err := _ClueTreasury.contract.UnpackLog(event, "CodeVaulted", log); err != nil {
		return nil, err
	}
	event.Raw = log
	return event, nil
}

// ClueTreasuryExecutorApprovedIterator is returned from FilterExecutorApproved and is used to iterate over the raw logs and unpacked data for ExecutorApproved events raised by the ClueTreasury contract.
type ClueTreasuryExecutorApprovedIterator struct {
	Event *ClueTreasuryExecutorApproved // Event containing the contract specifics and raw log

	contract *bind.BoundContract // Generic contract to use for unpacking event data
	event    string              // Event name to use for unpacking event data

	logs chan types.Log        // Log channel receiving the found contract events
	sub  ethereum.Subscription // Subscription for errors, completion and termination
	done bool                  // Whether the subscription completed delivering logs
	fail error                 // Occurred error to stop iteration
}

// Next advances the iterator to the subsequent event, returning whether there
// are any more events found. In case of a retrieval or parsing error, false is
// returned and Error() can be queried for the exact failure.
func (it *ClueTreasuryExecutorApprovedIterator) Next() bool {
	// If the iterator failed, stop iterating
	if it.fail != nil {
		return false
	}
	// If the iterator completed, deliver directly whatever's available
	if it.done {
		select {
		case log := <-it.logs:
			it.Event = new(ClueTreasuryExecutorApproved)
			if err := it.contract.UnpackLog(it.Event, it.event, log); err != nil {
				it.fail = err
				return false
			}
			it.Event.Raw = log
			return true

		default:
			return false
		}
	}
	// Iterator still in progress, wait for either a data or an error event
	select {
	case log := <-it.logs:
		it.Event = new(ClueTreasuryExecutorApproved)
		if err := it.contract.UnpackLog(it.Event, it.event, log); err != nil {
			it.fail = err
			return false
		}
		it.Event.Raw = log
		return true

	case err := <-it.sub.Err():
		it.done = true
		it.fail = err
		return it.Next()
	}
}

// Error returns any retrieval or parsing error occurred during filtering.
func (it *ClueTreasuryExecutorApprovedIterator) Error() error {
	return it.fail
}

// Close terminates the iteration process, releasing any pending underlying
// resources.
func (it *ClueTreasuryExecutorApprovedIterator) Close() error {
	it.sub.Unsubscribe()
	return nil
}

// ClueTreasuryExecutorApproved represents a ExecutorApproved event raised by the ClueTreasury contract.
type ClueTreasuryExecutorApproved struct {
	Account    common.Address
	Name       string
	Ed25519Key [32]byte
	Sender     common.Address
	Raw        types.Log // Blockchain specific contextual infos
}

// FilterExecutorApproved is a free log retrieval operation binding the contract event 0x097cdf439f8d831d04bd688858dc2c317cb26f23ab334f6bf728e754b8473cd6.
//
// Solidity: event ExecutorApproved(address indexed account, string name, bytes32 indexed ed25519Key, address indexed sender)
func (_ClueTreasury *ClueTreasuryFilterer) FilterExecutorApproved(opts *bind.FilterOpts, account []common.Address, ed25519Key [][32]byte, sender []common.Address) (*ClueTreasuryExecutorApprovedIterator, error) {

	var accountRule []interface{}
	for _, accountItem := range account {
		accountRule = append(accountRule, accountItem)
	}

	var ed25519KeyRule []interface{}
	for _, ed25519KeyItem := range ed25519Key {
		ed25519KeyRule = append(ed25519KeyRule, ed25519KeyItem)
	}
	var senderRule []interface{}
	for _, senderItem := range sender {
		senderRule = append(senderRule, senderItem)
	}

	logs, sub, err := _ClueTreasury.contract.FilterLogs(opts, "ExecutorApproved", accountRule, ed25519KeyRule, senderRule)
	if err != nil {
		return nil, err
	}
	return &ClueTreasuryExecutorApprovedIterator{contract: _ClueTreasury.contract, event: "ExecutorApproved", logs: logs, sub: sub}, nil
}

// WatchExecutorApproved is a free log subscription operation binding the contract event 0x097cdf439f8d831d04bd688858dc2c317cb26f23ab334f6bf728e754b8473cd6.
//
// Solidity: event ExecutorApproved(address indexed account, string name, bytes32 indexed ed25519Key, address indexed sender)
func (_ClueTreasury *ClueTreasuryFilterer) WatchExecutorApproved(opts *bind.WatchOpts, sink chan<- *ClueTreasuryExecutorApproved, account []common.Address, ed25519Key [][32]byte, sender []common.Address) (event.Subscription, error) {

	var accountRule []interface{}
	for _, accountItem := range account {
		accountRule = append(accountRule, accountItem)
	}

	var ed25519KeyRule []interface{}
	for _, ed25519KeyItem := range ed25519Key {
		ed25519KeyRule = append(ed25519KeyRule, ed25519KeyItem)
	}
	var senderRule []interface{}
	for _, senderItem := range sender {
		senderRule = append(senderRule, senderItem)
	}

	logs, sub, err := _ClueTreasury.contract.WatchLogs(opts, "ExecutorApproved", accountRule, ed25519KeyRule, senderRule)
	if err != nil {
		return nil, err
	}
	return event.NewSubscription(func(quit <-chan struct{}) error {
		defer sub.Unsubscribe()
		for {
			select {
			case log := <-logs:
				// New log arrived, parse the event and forward to the user
				event := new(ClueTreasuryExecutorApproved)
				if err := _ClueTreasury.contract.UnpackLog(event, "ExecutorApproved", log); err != nil {
					return err
				}
				event.Raw = log

				select {
				case sink <- event:
				case err := <-sub.Err():
					return err
				case <-quit:
					return nil
				}
			case err := <-sub.Err():
				return err
			case <-quit:
				return nil
			}
		}
	}), nil
}

// ParseExecutorApproved is a log parse operation binding the contract event 0x097cdf439f8d831d04bd688858dc2c317cb26f23ab334f6bf728e754b8473cd6.
//
// Solidity: event ExecutorApproved(address indexed account, string name, bytes32 indexed ed25519Key, address indexed sender)
func (_ClueTreasury *ClueTreasuryFilterer) ParseExecutorApproved(log types.Log) (*ClueTreasuryExecutorApproved, error) {
	event := new(ClueTreasuryExecutorApproved)
	if err := _ClueTreasury.contract.UnpackLog(event, "ExecutorApproved", log); err != nil {
		return nil, err
	}
	event.Raw = log
	return event, nil
}

// ClueTreasuryExecutorRevokedIterator is returned from FilterExecutorRevoked and is used to iterate over the raw logs and unpacked data for ExecutorRevoked events raised by the ClueTreasury contract.
type ClueTreasuryExecutorRevokedIterator struct {
	Event *ClueTreasuryExecutorRevoked // Event containing the contract specifics and raw log

	contract *bind.BoundContract // Generic contract to use for unpacking event data
	event    string              // Event name to use for unpacking event data

	logs chan types.Log        // Log channel receiving the found contract events
	sub  ethereum.Subscription // Subscription for errors, completion and termination
	done bool                  // Whether the subscription completed delivering logs
	fail error                 // Occurred error to stop iteration
}

// Next advances the iterator to the subsequent event, returning whether there
// are any more events found. In case of a retrieval or parsing error, false is
// returned and Error() can be queried for the exact failure.
func (it *ClueTreasuryExecutorRevokedIterator) Next() bool {
	// If the iterator failed, stop iterating
	if it.fail != nil {
		return false
	}
	// If the iterator completed, deliver directly whatever's available
	if it.done {
		select {
		case log := <-it.logs:
			it.Event = new(ClueTreasuryExecutorRevoked)
			if err := it.contract.UnpackLog(it.Event, it.event, log); err != nil {
				it.fail = err
				return false
			}
			it.Event.Raw = log
			return true

		default:
			return false
		}
	}
	// Iterator still in progress, wait for either a data or an error event
	select {
	case log := <-it.logs:
		it.Event = new(ClueTreasuryExecutorRevoked)
		if err := it.contract.UnpackLog(it.Event, it.event, log); err != nil {
			it.fail = err
			return false
		}
		it.Event.Raw = log
		return true

	case err := <-it.sub.Err():
		it.done = true
		it.fail = err
		return it.Next()
	}
}

// Error returns any retrieval or parsing error occurred during filtering.
func (it *ClueTreasuryExecutorRevokedIterator) Error() error {
	return it.fail
}

// Close terminates the iteration process, releasing any pending underlying
// resources.
func (it *ClueTreasuryExecutorRevokedIterator) Close() error {
	it.sub.Unsubscribe()
	return nil
}

// ClueTreasuryExecutorRevoked represents a ExecutorRevoked event raised by the ClueTreasury contract.
type ClueTreasuryExecutorRevoked struct {
	Account common.Address
	Sender  common.Address
	Raw     types.Log // Blockchain specific contextual infos
}

// FilterExecutorRevoked is a free log retrieval operation binding the contract event 0x7575ca93f396e55f3340b3093036ba963f2bddbd35a745f5a4ffed7d4b976f19.
//
// Solidity: event ExecutorRevoked(address indexed account, address indexed sender)
func (_ClueTreasury *ClueTreasuryFilterer) FilterExecutorRevoked(opts *bind.FilterOpts, account []common.Address, sender []common.Address) (*ClueTreasuryExecutorRevokedIterator, error) {

	var accountRule []interface{}
	for _, accountItem := range account {
		accountRule = append(accountRule, accountItem)
	}
	var senderRule []interface{}
	for _, senderItem := range sender {
		senderRule = append(senderRule, senderItem)
	}

	logs, sub, err := _ClueTreasury.contract.FilterLogs(opts, "ExecutorRevoked", accountRule, senderRule)
	if err != nil {
		return nil, err
	}
	return &ClueTreasuryExecutorRevokedIterator{contract: _ClueTreasury.contract, event: "ExecutorRevoked", logs: logs, sub: sub}, nil
}

// WatchExecutorRevoked is a free log subscription operation binding the contract event 0x7575ca93f396e55f3340b3093036ba963f2bddbd35a745f5a4ffed7d4b976f19.
//
// Solidity: event ExecutorRevoked(address indexed account, address indexed sender)
func (_ClueTreasury *ClueTreasuryFilterer) WatchExecutorRevoked(opts *bind.WatchOpts, sink chan<- *ClueTreasuryExecutorRevoked, account []common.Address, sender []common.Address) (event.Subscription, error) {

	var accountRule []interface{}
	for _, accountItem := range account {
		accountRule = append(accountRule, accountItem)
	}
	var senderRule []interface{}
	for _, senderItem := range sender {
		senderRule = append(senderRule, senderItem)
	}

	logs, sub, err := _ClueTreasury.contract.WatchLogs(opts, "ExecutorRevoked", accountRule, senderRule)
	if err != nil {
		return nil, err
	}
	return event.NewSubscription(func(quit <-chan struct{}) error {
		defer sub.Unsubscribe()
		for {
			select {
			case log := <-logs:
				// New log arrived, parse the event and forward to the user
				event := new(ClueTreasuryExecutorRevoked)
				if err := _ClueTreasury.contract.UnpackLog(event, "ExecutorRevoked", log); err != nil {
					return err
				}
				event.Raw = log

				select {
				case sink <- event:
				case err := <-sub.Err():
					return err
				case <-quit:
					return nil
				}
			case err := <-sub.Err():
				return err
			case <-quit:
				return nil
			}
		}
	}), nil
}

// ParseExecutorRevoked is a log parse operation binding the contract event 0x7575ca93f396e55f3340b3093036ba963f2bddbd35a745f5a4ffed7d4b976f19.
//
// Solidity: event ExecutorRevoked(address indexed account, address indexed sender)
func (_ClueTreasury *ClueTreasuryFilterer) ParseExecutorRevoked(log types.Log) (*ClueTreasuryExecutorRevoked, error) {
	event := new(ClueTreasuryExecutorRevoked)
	if err := _ClueTreasury.contract.UnpackLog(event, "ExecutorRevoked", log); err != nil {
		return nil, err
	}
	event.Raw = log
	return event, nil
}

// ClueTreasuryNetworkAddedIterator is returned from FilterNetworkAdded and is used to iterate over the raw logs and unpacked data for NetworkAdded events raised by the ClueTreasury contract.
type ClueTreasuryNetworkAddedIterator struct {
	Event *ClueTreasuryNetworkAdded // Event containing the contract specifics and raw log

	contract *bind.BoundContract // Generic contract to use for unpacking event data
	event    string              // Event name to use for unpacking event data

	logs chan types.Log        // Log channel receiving the found contract events
	sub  ethereum.Subscription // Subscription for errors, completion and termination
	done bool                  // Whether the subscription completed delivering logs
	fail error                 // Occurred error to stop iteration
}

// Next advances the iterator to the subsequent event, returning whether there
// are any more events found. In case of a retrieval or parsing error, false is
// returned and Error() can be queried for the exact failure.
func (it *ClueTreasuryNetworkAddedIterator) Next() bool {
	// If the iterator failed, stop iterating
	if it.fail != nil {
		return false
	}
	// If the iterator completed, deliver directly whatever's available
	if it.done {
		select {
		case log := <-it.logs:
			it.Event = new(ClueTreasuryNetworkAdded)
			if err := it.contract.UnpackLog(it.Event, it.event, log); err != nil {
				it.fail = err
				return false
			}
			it.Event.Raw = log
			return true

		default:
			return false
		}
	}
	// Iterator still in progress, wait for either a data or an error event
	select {
	case log := <-it.logs:
		it.Event = new(ClueTreasuryNetworkAdded)
		if err := it.contract.UnpackLog(it.Event, it.event, log); err != nil {
			it.fail = err
			return false
		}
		it.Event.Raw = log
		return true

	case err := <-it.sub.Err():
		it.done = true
		it.fail = err
		return it.Next()
	}
}

// Error returns any retrieval or parsing error occurred during filtering.
func (it *ClueTreasuryNetworkAddedIterator) Error() error {
	return it.fail
}

// Close terminates the iteration process, releasing any pending underlying
// resources.
func (it *ClueTreasuryNetworkAddedIterator) Close() error {
	it.sub.Unsubscribe()
	return nil
}

// ClueTreasuryNetworkAdded represents a NetworkAdded event raised by the ClueTreasury contract.
type ClueTreasuryNetworkAdded struct {
	Blockchain string
	ShortName  string
	Sender     common.Address
	Raw        types.Log // Blockchain specific contextual infos
}

// FilterNetworkAdded is a free log retrieval operation binding the contract event 0xcd26cf13f682bfb1c1349c1ef6d91a1c560b0f1e471add6d423ffe58ac786a3f.
//
// Solidity: event NetworkAdded(string blockchain, string shortName, address sender)
func (_ClueTreasury *ClueTreasuryFilterer) FilterNetworkAdded(opts *bind.FilterOpts) (*ClueTreasuryNetworkAddedIterator, error) {

	logs, sub, err := _ClueTreasury.contract.FilterLogs(opts, "NetworkAdded")
	if err != nil {
		return nil, err
	}
	return &ClueTreasuryNetworkAddedIterator{contract: _ClueTreasury.contract, event: "NetworkAdded", logs: logs, sub: sub}, nil
}

// WatchNetworkAdded is a free log subscription operation binding the contract event 0xcd26cf13f682bfb1c1349c1ef6d91a1c560b0f1e471add6d423ffe58ac786a3f.
//
// Solidity: event NetworkAdded(string blockchain, string shortName, address sender)
func (_ClueTreasury *ClueTreasuryFilterer) WatchNetworkAdded(opts *bind.WatchOpts, sink chan<- *ClueTreasuryNetworkAdded) (event.Subscription, error) {

	logs, sub, err := _ClueTreasury.contract.WatchLogs(opts, "NetworkAdded")
	if err != nil {
		return nil, err
	}
	return event.NewSubscription(func(quit <-chan struct{}) error {
		defer sub.Unsubscribe()
		for {
			select {
			case log := <-logs:
				// New log arrived, parse the event and forward to the user
				event := new(ClueTreasuryNetworkAdded)
				if err := _ClueTreasury.contract.UnpackLog(event, "NetworkAdded", log); err != nil {
					return err
				}
				event.Raw = log

				select {
				case sink <- event:
				case err := <-sub.Err():
					return err
				case <-quit:
					return nil
				}
			case err := <-sub.Err():
				return err
			case <-quit:
				return nil
			}
		}
	}), nil
}

// ParseNetworkAdded is a log parse operation binding the contract event 0xcd26cf13f682bfb1c1349c1ef6d91a1c560b0f1e471add6d423ffe58ac786a3f.
//
// Solidity: event NetworkAdded(string blockchain, string shortName, address sender)
func (_ClueTreasury *ClueTreasuryFilterer) ParseNetworkAdded(log types.Log) (*ClueTreasuryNetworkAdded, error) {
	event := new(ClueTreasuryNetworkAdded)
	if err := _ClueTreasury.contract.UnpackLog(event, "NetworkAdded", log); err != nil {
		return nil, err
	}
	event.Raw = log
	return event, nil
}

// ClueTreasuryOrganisationRegisteredIterator is returned from FilterOrganisationRegistered and is used to iterate over the raw logs and unpacked data for OrganisationRegistered events raised by the ClueTreasury contract.
type ClueTreasuryOrganisationRegisteredIterator struct {
	Event *ClueTreasuryOrganisationRegistered // Event containing the contract specifics and raw log

	contract *bind.BoundContract // Generic contract to use for unpacking event data
	event    string              // Event name to use for unpacking event data

	logs chan types.Log        // Log channel receiving the found contract events
	sub  ethereum.Subscription // Subscription for errors, completion and termination
	done bool                  // Whether the subscription completed delivering logs
	fail error                 // Occurred error to stop iteration
}

// Next advances the iterator to the subsequent event, returning whether there
// are any more events found. In case of a retrieval or parsing error, false is
// returned and Error() can be queried for the exact failure.
func (it *ClueTreasuryOrganisationRegisteredIterator) Next() bool {
	// If the iterator failed, stop iterating
	if it.fail != nil {
		return false
	}
	// If the iterator completed, deliver directly whatever's available
	if it.done {
		select {
		case log := <-it.logs:
			it.Event = new(ClueTreasuryOrganisationRegistered)
			if err := it.contract.UnpackLog(it.Event, it.event, log); err != nil {
				it.fail = err
				return false
			}
			it.Event.Raw = log
			return true

		default:
			return false
		}
	}
	// Iterator still in progress, wait for either a data or an error event
	select {
	case log := <-it.logs:
		it.Event = new(ClueTreasuryOrganisationRegistered)
		if err := it.contract.UnpackLog(it.Event, it.event, log); err != nil {
			it.fail = err
			return false
		}
		it.Event.Raw = log
		return true

	case err := <-it.sub.Err():
		it.done = true
		it.fail = err
		return it.Next()
	}
}

// Error returns any retrieval or parsing error occurred during filtering.
func (it *ClueTreasuryOrganisationRegisteredIterator) Error() error {
	return it.fail
}

// Close terminates the iteration process, releasing any pending underlying
// resources.
func (it *ClueTreasuryOrganisationRegisteredIterator) Close() error {
	it.sub.Unsubscribe()
	return nil
}

// ClueTreasuryOrganisationRegistered represents a OrganisationRegistered event raised by the ClueTreasury contract.
type ClueTreasuryOrganisationRegistered struct {
	OrgId        uint64
	Organisation common.Address
	Sender       common.Address
	Raw          types.Log // Blockchain specific contextual infos
}

// FilterOrganisationRegistered is a free log retrieval operation binding the contract event 0xe22eb106577a7c663529e87e0512f31e3ba58336f9f504c5376d05489bcd4d6f.
//
// Solidity: event OrganisationRegistered(uint64 indexed orgId, address indexed organisation, address indexed sender)
func (_ClueTreasury *ClueTreasuryFilterer) FilterOrganisationRegistered(opts *bind.FilterOpts, orgId []uint64, organisation []common.Address, sender []common.Address) (*ClueTreasuryOrganisationRegisteredIterator, error) {

	var orgIdRule []interface{}
	for _, orgIdItem := range orgId {
		orgIdRule = append(orgIdRule, orgIdItem)
	}
	var organisationRule []interface{}
	for _, organisationItem := range organisation {
		organisationRule = append(organisationRule, organisationItem)
	}
	var senderRule []interface{}
	for _, senderItem := range sender {
		senderRule = append(senderRule, senderItem)
	}

	logs, sub, err := _ClueTreasury.contract.FilterLogs(opts, "OrganisationRegistered", orgIdRule, organisationRule, senderRule)
	if err != nil {
		return nil, err
	}
	return &ClueTreasuryOrganisationRegisteredIterator{contract: _ClueTreasury.contract, event: "OrganisationRegistered", logs: logs, sub: sub}, nil
}

// WatchOrganisationRegistered is a free log subscription operation binding the contract event 0xe22eb106577a7c663529e87e0512f31e3ba58336f9f504c5376d05489bcd4d6f.
//
// Solidity: event OrganisationRegistered(uint64 indexed orgId, address indexed organisation, address indexed sender)
func (_ClueTreasury *ClueTreasuryFilterer) WatchOrganisationRegistered(opts *bind.WatchOpts, sink chan<- *ClueTreasuryOrganisationRegistered, orgId []uint64, organisation []common.Address, sender []common.Address) (event.Subscription, error) {

	var orgIdRule []interface{}
	for _, orgIdItem := range orgId {
		orgIdRule = append(orgIdRule, orgIdItem)
	}
	var organisationRule []interface{}
	for _, organisationItem := range organisation {
		organisationRule = append(organisationRule, organisationItem)
	}
	var senderRule []interface{}
	for _, senderItem := range sender {
		senderRule = append(senderRule, senderItem)
	}

	logs, sub, err := _ClueTreasury.contract.WatchLogs(opts, "OrganisationRegistered", orgIdRule, organisationRule, senderRule)
	if err != nil {
		return nil, err
	}
	return event.NewSubscription(func(quit <-chan struct{}) error {
		defer sub.Unsubscribe()
		for {
			select {
			case log := <-logs:
				// New log arrived, parse the event and forward to the user
				event := new(ClueTreasuryOrganisationRegistered)
				if err := _ClueTreasury.contract.UnpackLog(event, "OrganisationRegistered", log); err != nil {
					return err
				}
				event.Raw = log

				select {
				case sink <- event:
				case err := <-sub.Err():
					return err
				case <-quit:
					return nil
				}
			case err := <-sub.Err():
				return err
			case <-quit:
				return nil
			}
		}
	}), nil
}

// ParseOrganisationRegistered is a log parse operation binding the contract event 0xe22eb106577a7c663529e87e0512f31e3ba58336f9f504c5376d05489bcd4d6f.
//
// Solidity: event OrganisationRegistered(uint64 indexed orgId, address indexed organisation, address indexed sender)
func (_ClueTreasury *ClueTreasuryFilterer) ParseOrganisationRegistered(log types.Log) (*ClueTreasuryOrganisationRegistered, error) {
	event := new(ClueTreasuryOrganisationRegistered)
	if err := _ClueTreasury.contract.UnpackLog(event, "OrganisationRegistered", log); err != nil {
		return nil, err
	}
	event.Raw = log
	return event, nil
}

// ClueTreasuryOrganisationVerificationLevelSetIterator is returned from FilterOrganisationVerificationLevelSet and is used to iterate over the raw logs and unpacked data for OrganisationVerificationLevelSet events raised by the ClueTreasury contract.
type ClueTreasuryOrganisationVerificationLevelSetIterator struct {
	Event *ClueTreasuryOrganisationVerificationLevelSet // Event containing the contract specifics and raw log

	contract *bind.BoundContract // Generic contract to use for unpacking event data
	event    string              // Event name to use for unpacking event data

	logs chan types.Log        // Log channel receiving the found contract events
	sub  ethereum.Subscription // Subscription for errors, completion and termination
	done bool                  // Whether the subscription completed delivering logs
	fail error                 // Occurred error to stop iteration
}

// Next advances the iterator to the subsequent event, returning whether there
// are any more events found. In case of a retrieval or parsing error, false is
// returned and Error() can be queried for the exact failure.
func (it *ClueTreasuryOrganisationVerificationLevelSetIterator) Next() bool {
	// If the iterator failed, stop iterating
	if it.fail != nil {
		return false
	}
	// If the iterator completed, deliver directly whatever's available
	if it.done {
		select {
		case log := <-it.logs:
			it.Event = new(ClueTreasuryOrganisationVerificationLevelSet)
			if err := it.contract.UnpackLog(it.Event, it.event, log); err != nil {
				it.fail = err
				return false
			}
			it.Event.Raw = log
			return true

		default:
			return false
		}
	}
	// Iterator still in progress, wait for either a data or an error event
	select {
	case log := <-it.logs:
		it.Event = new(ClueTreasuryOrganisationVerificationLevelSet)
		if err := it.contract.UnpackLog(it.Event, it.event, log); err != nil {
			it.fail = err
			return false
		}
		it.Event.Raw = log
		return true

	case err := <-it.sub.Err():
		it.done = true
		it.fail = err
		return it.Next()
	}
}

// Error returns any retrieval or parsing error occurred during filtering.
func (it *ClueTreasuryOrganisationVerificationLevelSetIterator) Error() error {
	return it.fail
}

// Close terminates the iteration process, releasing any pending underlying
// resources.
func (it *ClueTreasuryOrganisationVerificationLevelSetIterator) Close() error {
	it.sub.Unsubscribe()
	return nil
}

// ClueTreasuryOrganisationVerificationLevelSet represents a OrganisationVerificationLevelSet event raised by the ClueTreasury contract.
type ClueTreasuryOrganisationVerificationLevelSet struct {
	OrgId             uint64
	VerificationLevel uint8
	Sender            common.Address
	Raw               types.Log // Blockchain specific contextual infos
}

// FilterOrganisationVerificationLevelSet is a free log retrieval operation binding the contract event 0x159082828c407e210329ae2db273c8835a233a934a030e2a2d27d839b0b7538d.
//
// Solidity: event OrganisationVerificationLevelSet(uint64 indexed orgId, uint8 verificationLevel, address indexed sender)
func (_ClueTreasury *ClueTreasuryFilterer) FilterOrganisationVerificationLevelSet(opts *bind.FilterOpts, orgId []uint64, sender []common.Address) (*ClueTreasuryOrganisationVerificationLevelSetIterator, error) {

	var orgIdRule []interface{}
	for _, orgIdItem := range orgId {
		orgIdRule = append(orgIdRule, orgIdItem)
	}

	var senderRule []interface{}
	for _, senderItem := range sender {
		senderRule = append(senderRule, senderItem)
	}

	logs, sub, err := _ClueTreasury.contract.FilterLogs(opts, "OrganisationVerificationLevelSet", orgIdRule, senderRule)
	if err != nil {
		return nil, err
	}
	return &ClueTreasuryOrganisationVerificationLevelSetIterator{contract: _ClueTreasury.contract, event: "OrganisationVerificationLevelSet", logs: logs, sub: sub}, nil
}

// WatchOrganisationVerificationLevelSet is a free log subscription operation binding the contract event 0x159082828c407e210329ae2db273c8835a233a934a030e2a2d27d839b0b7538d.
//
// Solidity: event OrganisationVerificationLevelSet(uint64 indexed orgId, uint8 verificationLevel, address indexed sender)
func (_ClueTreasury *ClueTreasuryFilterer) WatchOrganisationVerificationLevelSet(opts *bind.WatchOpts, sink chan<- *ClueTreasuryOrganisationVerificationLevelSet, orgId []uint64, sender []common.Address) (event.Subscription, error) {

	var orgIdRule []interface{}
	for _, orgIdItem := range orgId {
		orgIdRule = append(orgIdRule, orgIdItem)
	}

	var senderRule []interface{}
	for _, senderItem := range sender {
		senderRule = append(senderRule, senderItem)
	}

	logs, sub, err := _ClueTreasury.contract.WatchLogs(opts, "OrganisationVerificationLevelSet", orgIdRule, senderRule)
	if err != nil {
		return nil, err
	}
	return event.NewSubscription(func(quit <-chan struct{}) error {
		defer sub.Unsubscribe()
		for {
			select {
			case log := <-logs:
				// New log arrived, parse the event and forward to the user
				event := new(ClueTreasuryOrganisationVerificationLevelSet)
				if err := _ClueTreasury.contract.UnpackLog(event, "OrganisationVerificationLevelSet", log); err != nil {
					return err
				}
				event.Raw = log

				select {
				case sink <- event:
				case err := <-sub.Err():
					return err
				case <-quit:
					return nil
				}
			case err := <-sub.Err():
				return err
			case <-quit:
				return nil
			}
		}
	}), nil
}

// ParseOrganisationVerificationLevelSet is a log parse operation binding the contract event 0x159082828c407e210329ae2db273c8835a233a934a030e2a2d27d839b0b7538d.
//
// Solidity: event OrganisationVerificationLevelSet(uint64 indexed orgId, uint8 verificationLevel, address indexed sender)
func (_ClueTreasury *ClueTreasuryFilterer) ParseOrganisationVerificationLevelSet(log types.Log) (*ClueTreasuryOrganisationVerificationLevelSet, error) {
	event := new(ClueTreasuryOrganisationVerificationLevelSet)
	if err := _ClueTreasury.contract.UnpackLog(event, "OrganisationVerificationLevelSet", log); err != nil {
		return nil, err
	}
	event.Raw = log
	return event, nil
}

// ClueTreasuryRegisterStaticCodesLinkedIterator is returned from FilterRegisterStaticCodesLinked and is used to iterate over the raw logs and unpacked data for RegisterStaticCodesLinked events raised by the ClueTreasury contract.
type ClueTreasuryRegisterStaticCodesLinkedIterator struct {
	Event *ClueTreasuryRegisterStaticCodesLinked // Event containing the contract specifics and raw log

	contract *bind.BoundContract // Generic contract to use for unpacking event data
	event    string              // Event name to use for unpacking event data

	logs chan types.Log        // Log channel receiving the found contract events
	sub  ethereum.Subscription // Subscription for errors, completion and termination
	done bool                  // Whether the subscription completed delivering logs
	fail error                 // Occurred error to stop iteration
}

// Next advances the iterator to the subsequent event, returning whether there
// are any more events found. In case of a retrieval or parsing error, false is
// returned and Error() can be queried for the exact failure.
func (it *ClueTreasuryRegisterStaticCodesLinkedIterator) Next() bool {
	// If the iterator failed, stop iterating
	if it.fail != nil {
		return false
	}
	// If the iterator completed, deliver directly whatever's available
	if it.done {
		select {
		case log := <-it.logs:
			it.Event = new(ClueTreasuryRegisterStaticCodesLinked)
			if err := it.contract.UnpackLog(it.Event, it.event, log); err != nil {
				it.fail = err
				return false
			}
			it.Event.Raw = log
			return true

		default:
			return false
		}
	}
	// Iterator still in progress, wait for either a data or an error event
	select {
	case log := <-it.logs:
		it.Event = new(ClueTreasuryRegisterStaticCodesLinked)
		if err := it.contract.UnpackLog(it.Event, it.event, log); err != nil {
			it.fail = err
			return false
		}
		it.Event.Raw = log
		return true

	case err := <-it.sub.Err():
		it.done = true
		it.fail = err
		return it.Next()
	}
}

// Error returns any retrieval or parsing error occurred during filtering.
func (it *ClueTreasuryRegisterStaticCodesLinkedIterator) Error() error {
	return it.fail
}

// Close terminates the iteration process, releasing any pending underlying
// resources.
func (it *ClueTreasuryRegisterStaticCodesLinkedIterator) Close() error {
	it.sub.Unsubscribe()
	return nil
}

// ClueTreasuryRegisterStaticCodesLinked represents a RegisterStaticCodesLinked event raised by the ClueTreasury contract.
type ClueTreasuryRegisterStaticCodesLinked struct {
	RouteCode    uint32
	Code         []uint32
	OrgId        uint64
	Organisation common.Address
	Sender       common.Address
	Raw          types.Log // Blockchain specific contextual infos
}

// FilterRegisterStaticCodesLinked is a free log retrieval operation binding the contract event 0x6aa949812794f9f889bf427dbb4863137504d5f668b8d07a4739e27732a91f52.
//
// Solidity: event RegisterStaticCodesLinked(uint32 indexed routeCode, uint32[] code, uint64 indexed orgId, address indexed organisation, address sender)
func (_ClueTreasury *ClueTreasuryFilterer) FilterRegisterStaticCodesLinked(opts *bind.FilterOpts, routeCode []uint32, orgId []uint64, organisation []common.Address) (*ClueTreasuryRegisterStaticCodesLinkedIterator, error) {

	var routeCodeRule []interface{}
	for _, routeCodeItem := range routeCode {
		routeCodeRule = append(routeCodeRule, routeCodeItem)
	}

	var orgIdRule []interface{}
	for _, orgIdItem := range orgId {
		orgIdRule = append(orgIdRule, orgIdItem)
	}
	var organisationRule []interface{}
	for _, organisationItem := range organisation {
		organisationRule = append(organisationRule, organisationItem)
	}

	logs, sub, err := _ClueTreasury.contract.FilterLogs(opts, "RegisterStaticCodesLinked", routeCodeRule, orgIdRule, organisationRule)
	if err != nil {
		return nil, err
	}
	return &ClueTreasuryRegisterStaticCodesLinkedIterator{contract: _ClueTreasury.contract, event: "RegisterStaticCodesLinked", logs: logs, sub: sub}, nil
}

// WatchRegisterStaticCodesLinked is a free log subscription operation binding the contract event 0x6aa949812794f9f889bf427dbb4863137504d5f668b8d07a4739e27732a91f52.
//
// Solidity: event RegisterStaticCodesLinked(uint32 indexed routeCode, uint32[] code, uint64 indexed orgId, address indexed organisation, address sender)
func (_ClueTreasury *ClueTreasuryFilterer) WatchRegisterStaticCodesLinked(opts *bind.WatchOpts, sink chan<- *ClueTreasuryRegisterStaticCodesLinked, routeCode []uint32, orgId []uint64, organisation []common.Address) (event.Subscription, error) {

	var routeCodeRule []interface{}
	for _, routeCodeItem := range routeCode {
		routeCodeRule = append(routeCodeRule, routeCodeItem)
	}

	var orgIdRule []interface{}
	for _, orgIdItem := range orgId {
		orgIdRule = append(orgIdRule, orgIdItem)
	}
	var organisationRule []interface{}
	for _, organisationItem := range organisation {
		organisationRule = append(organisationRule, organisationItem)
	}

	logs, sub, err := _ClueTreasury.contract.WatchLogs(opts, "RegisterStaticCodesLinked", routeCodeRule, orgIdRule, organisationRule)
	if err != nil {
		return nil, err
	}
	return event.NewSubscription(func(quit <-chan struct{}) error {
		defer sub.Unsubscribe()
		for {
			select {
			case log := <-logs:
				// New log arrived, parse the event and forward to the user
				event := new(ClueTreasuryRegisterStaticCodesLinked)
				if err := _ClueTreasury.contract.UnpackLog(event, "RegisterStaticCodesLinked", log); err != nil {
					return err
				}
				event.Raw = log

				select {
				case sink <- event:
				case err := <-sub.Err():
					return err
				case <-quit:
					return nil
				}
			case err := <-sub.Err():
				return err
			case <-quit:
				return nil
			}
		}
	}), nil
}

// ParseRegisterStaticCodesLinked is a log parse operation binding the contract event 0x6aa949812794f9f889bf427dbb4863137504d5f668b8d07a4739e27732a91f52.
//
// Solidity: event RegisterStaticCodesLinked(uint32 indexed routeCode, uint32[] code, uint64 indexed orgId, address indexed organisation, address sender)
func (_ClueTreasury *ClueTreasuryFilterer) ParseRegisterStaticCodesLinked(log types.Log) (*ClueTreasuryRegisterStaticCodesLinked, error) {
	event := new(ClueTreasuryRegisterStaticCodesLinked)
	if err := _ClueTreasury.contract.UnpackLog(event, "RegisterStaticCodesLinked", log); err != nil {
		return nil, err
	}
	event.Raw = log
	return event, nil
}

// ClueTreasuryRoleAdminChangedIterator is returned from FilterRoleAdminChanged and is used to iterate over the raw logs and unpacked data for RoleAdminChanged events raised by the ClueTreasury contract.
type ClueTreasuryRoleAdminChangedIterator struct {
	Event *ClueTreasuryRoleAdminChanged // Event containing the contract specifics and raw log

	contract *bind.BoundContract // Generic contract to use for unpacking event data
	event    string              // Event name to use for unpacking event data

	logs chan types.Log        // Log channel receiving the found contract events
	sub  ethereum.Subscription // Subscription for errors, completion and termination
	done bool                  // Whether the subscription completed delivering logs
	fail error                 // Occurred error to stop iteration
}

// Next advances the iterator to the subsequent event, returning whether there
// are any more events found. In case of a retrieval or parsing error, false is
// returned and Error() can be queried for the exact failure.
func (it *ClueTreasuryRoleAdminChangedIterator) Next() bool {
	// If the iterator failed, stop iterating
	if it.fail != nil {
		return false
	}
	// If the iterator completed, deliver directly whatever's available
	if it.done {
		select {
		case log := <-it.logs:
			it.Event = new(ClueTreasuryRoleAdminChanged)
			if err := it.contract.UnpackLog(it.Event, it.event, log); err != nil {
				it.fail = err
				return false
			}
			it.Event.Raw = log
			return true

		default:
			return false
		}
	}
	// Iterator still in progress, wait for either a data or an error event
	select {
	case log := <-it.logs:
		it.Event = new(ClueTreasuryRoleAdminChanged)
		if err := it.contract.UnpackLog(it.Event, it.event, log); err != nil {
			it.fail = err
			return false
		}
		it.Event.Raw = log
		return true

	case err := <-it.sub.Err():
		it.done = true
		it.fail = err
		return it.Next()
	}
}

// Error returns any retrieval or parsing error occurred during filtering.
func (it *ClueTreasuryRoleAdminChangedIterator) Error() error {
	return it.fail
}

// Close terminates the iteration process, releasing any pending underlying
// resources.
func (it *ClueTreasuryRoleAdminChangedIterator) Close() error {
	it.sub.Unsubscribe()
	return nil
}

// ClueTreasuryRoleAdminChanged represents a RoleAdminChanged event raised by the ClueTreasury contract.
type ClueTreasuryRoleAdminChanged struct {
	Role              [32]byte
	PreviousAdminRole [32]byte
	NewAdminRole      [32]byte
	Raw               types.Log // Blockchain specific contextual infos
}

// FilterRoleAdminChanged is a free log retrieval operation binding the contract event 0xbd79b86ffe0ab8e8776151514217cd7cacd52c909f66475c3af44e129f0b00ff.
//
// Solidity: event RoleAdminChanged(bytes32 indexed role, bytes32 indexed previousAdminRole, bytes32 indexed newAdminRole)
func (_ClueTreasury *ClueTreasuryFilterer) FilterRoleAdminChanged(opts *bind.FilterOpts, role [][32]byte, previousAdminRole [][32]byte, newAdminRole [][32]byte) (*ClueTreasuryRoleAdminChangedIterator, error) {

	var roleRule []interface{}
	for _, roleItem := range role {
		roleRule = append(roleRule, roleItem)
	}
	var previousAdminRoleRule []interface{}
	for _, previousAdminRoleItem := range previousAdminRole {
		previousAdminRoleRule = append(previousAdminRoleRule, previousAdminRoleItem)
	}
	var newAdminRoleRule []interface{}
	for _, newAdminRoleItem := range newAdminRole {
		newAdminRoleRule = append(newAdminRoleRule, newAdminRoleItem)
	}

	logs, sub, err := _ClueTreasury.contract.FilterLogs(opts, "RoleAdminChanged", roleRule, previousAdminRoleRule, newAdminRoleRule)
	if err != nil {
		return nil, err
	}
	return &ClueTreasuryRoleAdminChangedIterator{contract: _ClueTreasury.contract, event: "RoleAdminChanged", logs: logs, sub: sub}, nil
}

// WatchRoleAdminChanged is a free log subscription operation binding the contract event 0xbd79b86ffe0ab8e8776151514217cd7cacd52c909f66475c3af44e129f0b00ff.
//
// Solidity: event RoleAdminChanged(bytes32 indexed role, bytes32 indexed previousAdminRole, bytes32 indexed newAdminRole)
func (_ClueTreasury *ClueTreasuryFilterer) WatchRoleAdminChanged(opts *bind.WatchOpts, sink chan<- *ClueTreasuryRoleAdminChanged, role [][32]byte, previousAdminRole [][32]byte, newAdminRole [][32]byte) (event.Subscription, error) {

	var roleRule []interface{}
	for _, roleItem := range role {
		roleRule = append(roleRule, roleItem)
	}
	var previousAdminRoleRule []interface{}
	for _, previousAdminRoleItem := range previousAdminRole {
		previousAdminRoleRule = append(previousAdminRoleRule, previousAdminRoleItem)
	}
	var newAdminRoleRule []interface{}
	for _, newAdminRoleItem := range newAdminRole {
		newAdminRoleRule = append(newAdminRoleRule, newAdminRoleItem)
	}

	logs, sub, err := _ClueTreasury.contract.WatchLogs(opts, "RoleAdminChanged", roleRule, previousAdminRoleRule, newAdminRoleRule)
	if err != nil {
		return nil, err
	}
	return event.NewSubscription(func(quit <-chan struct{}) error {
		defer sub.Unsubscribe()
		for {
			select {
			case log := <-logs:
				// New log arrived, parse the event and forward to the user
				event := new(ClueTreasuryRoleAdminChanged)
				if err := _ClueTreasury.contract.UnpackLog(event, "RoleAdminChanged", log); err != nil {
					return err
				}
				event.Raw = log

				select {
				case sink <- event:
				case err := <-sub.Err():
					return err
				case <-quit:
					return nil
				}
			case err := <-sub.Err():
				return err
			case <-quit:
				return nil
			}
		}
	}), nil
}

// ParseRoleAdminChanged is a log parse operation binding the contract event 0xbd79b86ffe0ab8e8776151514217cd7cacd52c909f66475c3af44e129f0b00ff.
//
// Solidity: event RoleAdminChanged(bytes32 indexed role, bytes32 indexed previousAdminRole, bytes32 indexed newAdminRole)
func (_ClueTreasury *ClueTreasuryFilterer) ParseRoleAdminChanged(log types.Log) (*ClueTreasuryRoleAdminChanged, error) {
	event := new(ClueTreasuryRoleAdminChanged)
	if err := _ClueTreasury.contract.UnpackLog(event, "RoleAdminChanged", log); err != nil {
		return nil, err
	}
	event.Raw = log
	return event, nil
}

// ClueTreasuryRoleGrantedIterator is returned from FilterRoleGranted and is used to iterate over the raw logs and unpacked data for RoleGranted events raised by the ClueTreasury contract.
type ClueTreasuryRoleGrantedIterator struct {
	Event *ClueTreasuryRoleGranted // Event containing the contract specifics and raw log

	contract *bind.BoundContract // Generic contract to use for unpacking event data
	event    string              // Event name to use for unpacking event data

	logs chan types.Log        // Log channel receiving the found contract events
	sub  ethereum.Subscription // Subscription for errors, completion and termination
	done bool                  // Whether the subscription completed delivering logs
	fail error                 // Occurred error to stop iteration
}

// Next advances the iterator to the subsequent event, returning whether there
// are any more events found. In case of a retrieval or parsing error, false is
// returned and Error() can be queried for the exact failure.
func (it *ClueTreasuryRoleGrantedIterator) Next() bool {
	// If the iterator failed, stop iterating
	if it.fail != nil {
		return false
	}
	// If the iterator completed, deliver directly whatever's available
	if it.done {
		select {
		case log := <-it.logs:
			it.Event = new(ClueTreasuryRoleGranted)
			if err := it.contract.UnpackLog(it.Event, it.event, log); err != nil {
				it.fail = err
				return false
			}
			it.Event.Raw = log
			return true

		default:
			return false
		}
	}
	// Iterator still in progress, wait for either a data or an error event
	select {
	case log := <-it.logs:
		it.Event = new(ClueTreasuryRoleGranted)
		if err := it.contract.UnpackLog(it.Event, it.event, log); err != nil {
			it.fail = err
			return false
		}
		it.Event.Raw = log
		return true

	case err := <-it.sub.Err():
		it.done = true
		it.fail = err
		return it.Next()
	}
}

// Error returns any retrieval or parsing error occurred during filtering.
func (it *ClueTreasuryRoleGrantedIterator) Error() error {
	return it.fail
}

// Close terminates the iteration process, releasing any pending underlying
// resources.
func (it *ClueTreasuryRoleGrantedIterator) Close() error {
	it.sub.Unsubscribe()
	return nil
}

// ClueTreasuryRoleGranted represents a RoleGranted event raised by the ClueTreasury contract.
type ClueTreasuryRoleGranted struct {
	Role    [32]byte
	Account common.Address
	Sender  common.Address
	Raw     types.Log // Blockchain specific contextual infos
}

// FilterRoleGranted is a free log retrieval operation binding the contract event 0x2f8788117e7eff1d82e926ec794901d17c78024a50270940304540a733656f0d.
//
// Solidity: event RoleGranted(bytes32 indexed role, address indexed account, address indexed sender)
func (_ClueTreasury *ClueTreasuryFilterer) FilterRoleGranted(opts *bind.FilterOpts, role [][32]byte, account []common.Address, sender []common.Address) (*ClueTreasuryRoleGrantedIterator, error) {

	var roleRule []interface{}
	for _, roleItem := range role {
		roleRule = append(roleRule, roleItem)
	}
	var accountRule []interface{}
	for _, accountItem := range account {
		accountRule = append(accountRule, accountItem)
	}
	var senderRule []interface{}
	for _, senderItem := range sender {
		senderRule = append(senderRule, senderItem)
	}

	logs, sub, err := _ClueTreasury.contract.FilterLogs(opts, "RoleGranted", roleRule, accountRule, senderRule)
	if err != nil {
		return nil, err
	}
	return &ClueTreasuryRoleGrantedIterator{contract: _ClueTreasury.contract, event: "RoleGranted", logs: logs, sub: sub}, nil
}

// WatchRoleGranted is a free log subscription operation binding the contract event 0x2f8788117e7eff1d82e926ec794901d17c78024a50270940304540a733656f0d.
//
// Solidity: event RoleGranted(bytes32 indexed role, address indexed account, address indexed sender)
func (_ClueTreasury *ClueTreasuryFilterer) WatchRoleGranted(opts *bind.WatchOpts, sink chan<- *ClueTreasuryRoleGranted, role [][32]byte, account []common.Address, sender []common.Address) (event.Subscription, error) {

	var roleRule []interface{}
	for _, roleItem := range role {
		roleRule = append(roleRule, roleItem)
	}
	var accountRule []interface{}
	for _, accountItem := range account {
		accountRule = append(accountRule, accountItem)
	}
	var senderRule []interface{}
	for _, senderItem := range sender {
		senderRule = append(senderRule, senderItem)
	}

	logs, sub, err := _ClueTreasury.contract.WatchLogs(opts, "RoleGranted", roleRule, accountRule, senderRule)
	if err != nil {
		return nil, err
	}
	return event.NewSubscription(func(quit <-chan struct{}) error {
		defer sub.Unsubscribe()
		for {
			select {
			case log := <-logs:
				// New log arrived, parse the event and forward to the user
				event := new(ClueTreasuryRoleGranted)
				if err := _ClueTreasury.contract.UnpackLog(event, "RoleGranted", log); err != nil {
					return err
				}
				event.Raw = log

				select {
				case sink <- event:
				case err := <-sub.Err():
					return err
				case <-quit:
					return nil
				}
			case err := <-sub.Err():
				return err
			case <-quit:
				return nil
			}
		}
	}), nil
}

// ParseRoleGranted is a log parse operation binding the contract event 0x2f8788117e7eff1d82e926ec794901d17c78024a50270940304540a733656f0d.
//
// Solidity: event RoleGranted(bytes32 indexed role, address indexed account, address indexed sender)
func (_ClueTreasury *ClueTreasuryFilterer) ParseRoleGranted(log types.Log) (*ClueTreasuryRoleGranted, error) {
	event := new(ClueTreasuryRoleGranted)
	if err := _ClueTreasury.contract.UnpackLog(event, "RoleGranted", log); err != nil {
		return nil, err
	}
	event.Raw = log
	return event, nil
}

// ClueTreasuryRoleRevokedIterator is returned from FilterRoleRevoked and is used to iterate over the raw logs and unpacked data for RoleRevoked events raised by the ClueTreasury contract.
type ClueTreasuryRoleRevokedIterator struct {
	Event *ClueTreasuryRoleRevoked // Event containing the contract specifics and raw log

	contract *bind.BoundContract // Generic contract to use for unpacking event data
	event    string              // Event name to use for unpacking event data

	logs chan types.Log        // Log channel receiving the found contract events
	sub  ethereum.Subscription // Subscription for errors, completion and termination
	done bool                  // Whether the subscription completed delivering logs
	fail error                 // Occurred error to stop iteration
}

// Next advances the iterator to the subsequent event, returning whether there
// are any more events found. In case of a retrieval or parsing error, false is
// returned and Error() can be queried for the exact failure.
func (it *ClueTreasuryRoleRevokedIterator) Next() bool {
	// If the iterator failed, stop iterating
	if it.fail != nil {
		return false
	}
	// If the iterator completed, deliver directly whatever's available
	if it.done {
		select {
		case log := <-it.logs:
			it.Event = new(ClueTreasuryRoleRevoked)
			if err := it.contract.UnpackLog(it.Event, it.event, log); err != nil {
				it.fail = err
				return false
			}
			it.Event.Raw = log
			return true

		default:
			return false
		}
	}
	// Iterator still in progress, wait for either a data or an error event
	select {
	case log := <-it.logs:
		it.Event = new(ClueTreasuryRoleRevoked)
		if err := it.contract.UnpackLog(it.Event, it.event, log); err != nil {
			it.fail = err
			return false
		}
		it.Event.Raw = log
		return true

	case err := <-it.sub.Err():
		it.done = true
		it.fail = err
		return it.Next()
	}
}

// Error returns any retrieval or parsing error occurred during filtering.
func (it *ClueTreasuryRoleRevokedIterator) Error() error {
	return it.fail
}

// Close terminates the iteration process, releasing any pending underlying
// resources.
func (it *ClueTreasuryRoleRevokedIterator) Close() error {
	it.sub.Unsubscribe()
	return nil
}

// ClueTreasuryRoleRevoked represents a RoleRevoked event raised by the ClueTreasury contract.
type ClueTreasuryRoleRevoked struct {
	Role    [32]byte
	Account common.Address
	Sender  common.Address
	Raw     types.Log // Blockchain specific contextual infos
}

// FilterRoleRevoked is a free log retrieval operation binding the contract event 0xf6391f5c32d9c69d2a47ea670b442974b53935d1edc7fd64eb21e047a839171b.
//
// Solidity: event RoleRevoked(bytes32 indexed role, address indexed account, address indexed sender)
func (_ClueTreasury *ClueTreasuryFilterer) FilterRoleRevoked(opts *bind.FilterOpts, role [][32]byte, account []common.Address, sender []common.Address) (*ClueTreasuryRoleRevokedIterator, error) {

	var roleRule []interface{}
	for _, roleItem := range role {
		roleRule = append(roleRule, roleItem)
	}
	var accountRule []interface{}
	for _, accountItem := range account {
		accountRule = append(accountRule, accountItem)
	}
	var senderRule []interface{}
	for _, senderItem := range sender {
		senderRule = append(senderRule, senderItem)
	}

	logs, sub, err := _ClueTreasury.contract.FilterLogs(opts, "RoleRevoked", roleRule, accountRule, senderRule)
	if err != nil {
		return nil, err
	}
	return &ClueTreasuryRoleRevokedIterator{contract: _ClueTreasury.contract, event: "RoleRevoked", logs: logs, sub: sub}, nil
}

// WatchRoleRevoked is a free log subscription operation binding the contract event 0xf6391f5c32d9c69d2a47ea670b442974b53935d1edc7fd64eb21e047a839171b.
//
// Solidity: event RoleRevoked(bytes32 indexed role, address indexed account, address indexed sender)
func (_ClueTreasury *ClueTreasuryFilterer) WatchRoleRevoked(opts *bind.WatchOpts, sink chan<- *ClueTreasuryRoleRevoked, role [][32]byte, account []common.Address, sender []common.Address) (event.Subscription, error) {

	var roleRule []interface{}
	for _, roleItem := range role {
		roleRule = append(roleRule, roleItem)
	}
	var accountRule []interface{}
	for _, accountItem := range account {
		accountRule = append(accountRule, accountItem)
	}
	var senderRule []interface{}
	for _, senderItem := range sender {
		senderRule = append(senderRule, senderItem)
	}

	logs, sub, err := _ClueTreasury.contract.WatchLogs(opts, "RoleRevoked", roleRule, accountRule, senderRule)
	if err != nil {
		return nil, err
	}
	return event.NewSubscription(func(quit <-chan struct{}) error {
		defer sub.Unsubscribe()
		for {
			select {
			case log := <-logs:
				// New log arrived, parse the event and forward to the user
				event := new(ClueTreasuryRoleRevoked)
				if err := _ClueTreasury.contract.UnpackLog(event, "RoleRevoked", log); err != nil {
					return err
				}
				event.Raw = log

				select {
				case sink <- event:
				case err := <-sub.Err():
					return err
				case <-quit:
					return nil
				}
			case err := <-sub.Err():
				return err
			case <-quit:
				return nil
			}
		}
	}), nil
}

// ParseRoleRevoked is a log parse operation binding the contract event 0xf6391f5c32d9c69d2a47ea670b442974b53935d1edc7fd64eb21e047a839171b.
//
// Solidity: event RoleRevoked(bytes32 indexed role, address indexed account, address indexed sender)
func (_ClueTreasury *ClueTreasuryFilterer) ParseRoleRevoked(log types.Log) (*ClueTreasuryRoleRevoked, error) {
	event := new(ClueTreasuryRoleRevoked)
	if err := _ClueTreasury.contract.UnpackLog(event, "RoleRevoked", log); err != nil {
		return nil, err
	}
	event.Raw = log
	return event, nil
}

// ClueTreasuryRouteCodeRegisteredIterator is returned from FilterRouteCodeRegistered and is used to iterate over the raw logs and unpacked data for RouteCodeRegistered events raised by the ClueTreasury contract.
type ClueTreasuryRouteCodeRegisteredIterator struct {
	Event *ClueTreasuryRouteCodeRegistered // Event containing the contract specifics and raw log

	contract *bind.BoundContract // Generic contract to use for unpacking event data
	event    string              // Event name to use for unpacking event data

	logs chan types.Log        // Log channel receiving the found contract events
	sub  ethereum.Subscription // Subscription for errors, completion and termination
	done bool                  // Whether the subscription completed delivering logs
	fail error                 // Occurred error to stop iteration
}

// Next advances the iterator to the subsequent event, returning whether there
// are any more events found. In case of a retrieval or parsing error, false is
// returned and Error() can be queried for the exact failure.
func (it *ClueTreasuryRouteCodeRegisteredIterator) Next() bool {
	// If the iterator failed, stop iterating
	if it.fail != nil {
		return false
	}
	// If the iterator completed, deliver directly whatever's available
	if it.done {
		select {
		case log := <-it.logs:
			it.Event = new(ClueTreasuryRouteCodeRegistered)
			if err := it.contract.UnpackLog(it.Event, it.event, log); err != nil {
				it.fail = err
				return false
			}
			it.Event.Raw = log
			return true

		default:
			return false
		}
	}
	// Iterator still in progress, wait for either a data or an error event
	select {
	case log := <-it.logs:
		it.Event = new(ClueTreasuryRouteCodeRegistered)
		if err := it.contract.UnpackLog(it.Event, it.event, log); err != nil {
			it.fail = err
			return false
		}
		it.Event.Raw = log
		return true

	case err := <-it.sub.Err():
		it.done = true
		it.fail = err
		return it.Next()
	}
}

// Error returns any retrieval or parsing error occurred during filtering.
func (it *ClueTreasuryRouteCodeRegisteredIterator) Error() error {
	return it.fail
}

// Close terminates the iteration process, releasing any pending underlying
// resources.
func (it *ClueTreasuryRouteCodeRegisteredIterator) Close() error {
	it.sub.Unsubscribe()
	return nil
}

// ClueTreasuryRouteCodeRegistered represents a RouteCodeRegistered event raised by the ClueTreasury contract.
type ClueTreasuryRouteCodeRegistered struct {
	Code         uint32
	OrgId        uint64
	Organisation common.Address
	Sender       common.Address
	Raw          types.Log // Blockchain specific contextual infos
}

// FilterRouteCodeRegistered is a free log retrieval operation binding the contract event 0x1c883582a5a835be8371c1c7c7826ce7d41c53a24d47d99bd81f2fb11d3a9dd7.
//
// Solidity: event RouteCodeRegistered(uint32 indexed code, uint64 indexed orgId, address indexed organisation, address sender)
func (_ClueTreasury *ClueTreasuryFilterer) FilterRouteCodeRegistered(opts *bind.FilterOpts, code []uint32, orgId []uint64, organisation []common.Address) (*ClueTreasuryRouteCodeRegisteredIterator, error) {

	var codeRule []interface{}
	for _, codeItem := range code {
		codeRule = append(codeRule, codeItem)
	}
	var orgIdRule []interface{}
	for _, orgIdItem := range orgId {
		orgIdRule = append(orgIdRule, orgIdItem)
	}
	var organisationRule []interface{}
	for _, organisationItem := range organisation {
		organisationRule = append(organisationRule, organisationItem)
	}

	logs, sub, err := _ClueTreasury.contract.FilterLogs(opts, "RouteCodeRegistered", codeRule, orgIdRule, organisationRule)
	if err != nil {
		return nil, err
	}
	return &ClueTreasuryRouteCodeRegisteredIterator{contract: _ClueTreasury.contract, event: "RouteCodeRegistered", logs: logs, sub: sub}, nil
}

// WatchRouteCodeRegistered is a free log subscription operation binding the contract event 0x1c883582a5a835be8371c1c7c7826ce7d41c53a24d47d99bd81f2fb11d3a9dd7.
//
// Solidity: event RouteCodeRegistered(uint32 indexed code, uint64 indexed orgId, address indexed organisation, address sender)
func (_ClueTreasury *ClueTreasuryFilterer) WatchRouteCodeRegistered(opts *bind.WatchOpts, sink chan<- *ClueTreasuryRouteCodeRegistered, code []uint32, orgId []uint64, organisation []common.Address) (event.Subscription, error) {

	var codeRule []interface{}
	for _, codeItem := range code {
		codeRule = append(codeRule, codeItem)
	}
	var orgIdRule []interface{}
	for _, orgIdItem := range orgId {
		orgIdRule = append(orgIdRule, orgIdItem)
	}
	var organisationRule []interface{}
	for _, organisationItem := range organisation {
		organisationRule = append(organisationRule, organisationItem)
	}

	logs, sub, err := _ClueTreasury.contract.WatchLogs(opts, "RouteCodeRegistered", codeRule, orgIdRule, organisationRule)
	if err != nil {
		return nil, err
	}
	return event.NewSubscription(func(quit <-chan struct{}) error {
		defer sub.Unsubscribe()
		for {
			select {
			case log := <-logs:
				// New log arrived, parse the event and forward to the user
				event := new(ClueTreasuryRouteCodeRegistered)
				if err := _ClueTreasury.contract.UnpackLog(event, "RouteCodeRegistered", log); err != nil {
					return err
				}
				event.Raw = log

				select {
				case sink <- event:
				case err := <-sub.Err():
					return err
				case <-quit:
					return nil
				}
			case err := <-sub.Err():
				return err
			case <-quit:
				return nil
			}
		}
	}), nil
}

// ParseRouteCodeRegistered is a log parse operation binding the contract event 0x1c883582a5a835be8371c1c7c7826ce7d41c53a24d47d99bd81f2fb11d3a9dd7.
//
// Solidity: event RouteCodeRegistered(uint32 indexed code, uint64 indexed orgId, address indexed organisation, address sender)
func (_ClueTreasury *ClueTreasuryFilterer) ParseRouteCodeRegistered(log types.Log) (*ClueTreasuryRouteCodeRegistered, error) {
	event := new(ClueTreasuryRouteCodeRegistered)
	if err := _ClueTreasury.contract.UnpackLog(event, "RouteCodeRegistered", log); err != nil {
		return nil, err
	}
	event.Raw = log
	return event, nil
}

// ClueTreasuryStaticCodesLinkedIterator is returned from FilterStaticCodesLinked and is used to iterate over the raw logs and unpacked data for StaticCodesLinked events raised by the ClueTreasury contract.
type ClueTreasuryStaticCodesLinkedIterator struct {
	Event *ClueTreasuryStaticCodesLinked // Event containing the contract specifics and raw log

	contract *bind.BoundContract // Generic contract to use for unpacking event data
	event    string              // Event name to use for unpacking event data

	logs chan types.Log        // Log channel receiving the found contract events
	sub  ethereum.Subscription // Subscription for errors, completion and termination
	done bool                  // Whether the subscription completed delivering logs
	fail error                 // Occurred error to stop iteration
}

// Next advances the iterator to the subsequent event, returning whether there
// are any more events found. In case of a retrieval or parsing error, false is
// returned and Error() can be queried for the exact failure.
func (it *ClueTreasuryStaticCodesLinkedIterator) Next() bool {
	// If the iterator failed, stop iterating
	if it.fail != nil {
		return false
	}
	// If the iterator completed, deliver directly whatever's available
	if it.done {
		select {
		case log := <-it.logs:
			it.Event = new(ClueTreasuryStaticCodesLinked)
			if err := it.contract.UnpackLog(it.Event, it.event, log); err != nil {
				it.fail = err
				return false
			}
			it.Event.Raw = log
			return true

		default:
			return false
		}
	}
	// Iterator still in progress, wait for either a data or an error event
	select {
	case log := <-it.logs:
		it.Event = new(ClueTreasuryStaticCodesLinked)
		if err := it.contract.UnpackLog(it.Event, it.event, log); err != nil {
			it.fail = err
			return false
		}
		it.Event.Raw = log
		return true

	case err := <-it.sub.Err():
		it.done = true
		it.fail = err
		return it.Next()
	}
}

// Error returns any retrieval or parsing error occurred during filtering.
func (it *ClueTreasuryStaticCodesLinkedIterator) Error() error {
	return it.fail
}

// Close terminates the iteration process, releasing any pending underlying
// resources.
func (it *ClueTreasuryStaticCodesLinkedIterator) Close() error {
	it.sub.Unsubscribe()
	return nil
}

// ClueTreasuryStaticCodesLinked represents a StaticCodesLinked event raised by the ClueTreasury contract.
type ClueTreasuryStaticCodesLinked struct {
	RouteCode    uint32
	Code         []uint32
	OrgId        uint64
	Organisation common.Address
	Sender       common.Address
	Raw          types.Log // Blockchain specific contextual infos
}

// FilterStaticCodesLinked is a free log retrieval operation binding the contract event 0xdf6b8fce35ee3f8d7816d4718109e08dbd851af8913c66ced2e6441b4fccb6e9.
//
// Solidity: event StaticCodesLinked(uint32 indexed routeCode, uint32[] code, uint64 indexed orgId, address indexed organisation, address sender)
func (_ClueTreasury *ClueTreasuryFilterer) FilterStaticCodesLinked(opts *bind.FilterOpts, routeCode []uint32, orgId []uint64, organisation []common.Address) (*ClueTreasuryStaticCodesLinkedIterator, error) {

	var routeCodeRule []interface{}
	for _, routeCodeItem := range routeCode {
		routeCodeRule = append(routeCodeRule, routeCodeItem)
	}

	var orgIdRule []interface{}
	for _, orgIdItem := range orgId {
		orgIdRule = append(orgIdRule, orgIdItem)
	}
	var organisationRule []interface{}
	for _, organisationItem := range organisation {
		organisationRule = append(organisationRule, organisationItem)
	}

	logs, sub, err := _ClueTreasury.contract.FilterLogs(opts, "StaticCodesLinked", routeCodeRule, orgIdRule, organisationRule)
	if err != nil {
		return nil, err
	}
	return &ClueTreasuryStaticCodesLinkedIterator{contract: _ClueTreasury.contract, event: "StaticCodesLinked", logs: logs, sub: sub}, nil
}

// WatchStaticCodesLinked is a free log subscription operation binding the contract event 0xdf6b8fce35ee3f8d7816d4718109e08dbd851af8913c66ced2e6441b4fccb6e9.
//
// Solidity: event StaticCodesLinked(uint32 indexed routeCode, uint32[] code, uint64 indexed orgId, address indexed organisation, address sender)
func (_ClueTreasury *ClueTreasuryFilterer) WatchStaticCodesLinked(opts *bind.WatchOpts, sink chan<- *ClueTreasuryStaticCodesLinked, routeCode []uint32, orgId []uint64, organisation []common.Address) (event.Subscription, error) {

	var routeCodeRule []interface{}
	for _, routeCodeItem := range routeCode {
		routeCodeRule = append(routeCodeRule, routeCodeItem)
	}

	var orgIdRule []interface{}
	for _, orgIdItem := range orgId {
		orgIdRule = append(orgIdRule, orgIdItem)
	}
	var organisationRule []interface{}
	for _, organisationItem := range organisation {
		organisationRule = append(organisationRule, organisationItem)
	}

	logs, sub, err := _ClueTreasury.contract.WatchLogs(opts, "StaticCodesLinked", routeCodeRule, orgIdRule, organisationRule)
	if err != nil {
		return nil, err
	}
	return event.NewSubscription(func(quit <-chan struct{}) error {
		defer sub.Unsubscribe()
		for {
			select {
			case log := <-logs:
				// New log arrived, parse the event and forward to the user
				event := new(ClueTreasuryStaticCodesLinked)
				if err := _ClueTreasury.contract.UnpackLog(event, "StaticCodesLinked", log); err != nil {
					return err
				}
				event.Raw = log

				select {
				case sink <- event:
				case err := <-sub.Err():
					return err
				case <-quit:
					return nil
				}
			case err := <-sub.Err():
				return err
			case <-quit:
				return nil
			}
		}
	}), nil
}

// ParseStaticCodesLinked is a log parse operation binding the contract event 0xdf6b8fce35ee3f8d7816d4718109e08dbd851af8913c66ced2e6441b4fccb6e9.
//
// Solidity: event StaticCodesLinked(uint32 indexed routeCode, uint32[] code, uint64 indexed orgId, address indexed organisation, address sender)
func (_ClueTreasury *ClueTreasuryFilterer) ParseStaticCodesLinked(log types.Log) (*ClueTreasuryStaticCodesLinked, error) {
	event := new(ClueTreasuryStaticCodesLinked)
	if err := _ClueTreasury.contract.UnpackLog(event, "StaticCodesLinked", log); err != nil {
		return nil, err
	}
	event.Raw = log
	return event, nil
}

// ClueTreasuryStaticCodesRegisteredIterator is returned from FilterStaticCodesRegistered and is used to iterate over the raw logs and unpacked data for StaticCodesRegistered events raised by the ClueTreasury contract.
type ClueTreasuryStaticCodesRegisteredIterator struct {
	Event *ClueTreasuryStaticCodesRegistered // Event containing the contract specifics and raw log

	contract *bind.BoundContract // Generic contract to use for unpacking event data
	event    string              // Event name to use for unpacking event data

	logs chan types.Log        // Log channel receiving the found contract events
	sub  ethereum.Subscription // Subscription for errors, completion and termination
	done bool                  // Whether the subscription completed delivering logs
	fail error                 // Occurred error to stop iteration
}

// Next advances the iterator to the subsequent event, returning whether there
// are any more events found. In case of a retrieval or parsing error, false is
// returned and Error() can be queried for the exact failure.
func (it *ClueTreasuryStaticCodesRegisteredIterator) Next() bool {
	// If the iterator failed, stop iterating
	if it.fail != nil {
		return false
	}
	// If the iterator completed, deliver directly whatever's available
	if it.done {
		select {
		case log := <-it.logs:
			it.Event = new(ClueTreasuryStaticCodesRegistered)
			if err := it.contract.UnpackLog(it.Event, it.event, log); err != nil {
				it.fail = err
				return false
			}
			it.Event.Raw = log
			return true

		default:
			return false
		}
	}
	// Iterator still in progress, wait for either a data or an error event
	select {
	case log := <-it.logs:
		it.Event = new(ClueTreasuryStaticCodesRegistered)
		if err := it.contract.UnpackLog(it.Event, it.event, log); err != nil {
			it.fail = err
			return false
		}
		it.Event.Raw = log
		return true

	case err := <-it.sub.Err():
		it.done = true
		it.fail = err
		return it.Next()
	}
}

// Error returns any retrieval or parsing error occurred during filtering.
func (it *ClueTreasuryStaticCodesRegisteredIterator) Error() error {
	return it.fail
}

// Close terminates the iteration process, releasing any pending underlying
// resources.
func (it *ClueTreasuryStaticCodesRegisteredIterator) Close() error {
	it.sub.Unsubscribe()
	return nil
}

// ClueTreasuryStaticCodesRegistered represents a StaticCodesRegistered event raised by the ClueTreasury contract.
type ClueTreasuryStaticCodesRegistered struct {
	OrgId        uint64
	Organisation common.Address
	Codes        []uint32
	Sender       common.Address
	Raw          types.Log // Blockchain specific contextual infos
}

// FilterStaticCodesRegistered is a free log retrieval operation binding the contract event 0xeabf21237cbb173cac0ad1153c7ef1a57500090ff05218be07c13465d164beea.
//
// Solidity: event StaticCodesRegistered(uint64 indexed orgId, address indexed organisation, uint32[] codes, address sender)
func (_ClueTreasury *ClueTreasuryFilterer) FilterStaticCodesRegistered(opts *bind.FilterOpts, orgId []uint64, organisation []common.Address) (*ClueTreasuryStaticCodesRegisteredIterator, error) {

	var orgIdRule []interface{}
	for _, orgIdItem := range orgId {
		orgIdRule = append(orgIdRule, orgIdItem)
	}
	var organisationRule []interface{}
	for _, organisationItem := range organisation {
		organisationRule = append(organisationRule, organisationItem)
	}

	logs, sub, err := _ClueTreasury.contract.FilterLogs(opts, "StaticCodesRegistered", orgIdRule, organisationRule)
	if err != nil {
		return nil, err
	}
	return &ClueTreasuryStaticCodesRegisteredIterator{contract: _ClueTreasury.contract, event: "StaticCodesRegistered", logs: logs, sub: sub}, nil
}

// WatchStaticCodesRegistered is a free log subscription operation binding the contract event 0xeabf21237cbb173cac0ad1153c7ef1a57500090ff05218be07c13465d164beea.
//
// Solidity: event StaticCodesRegistered(uint64 indexed orgId, address indexed organisation, uint32[] codes, address sender)
func (_ClueTreasury *ClueTreasuryFilterer) WatchStaticCodesRegistered(opts *bind.WatchOpts, sink chan<- *ClueTreasuryStaticCodesRegistered, orgId []uint64, organisation []common.Address) (event.Subscription, error) {

	var orgIdRule []interface{}
	for _, orgIdItem := range orgId {
		orgIdRule = append(orgIdRule, orgIdItem)
	}
	var organisationRule []interface{}
	for _, organisationItem := range organisation {
		organisationRule = append(organisationRule, organisationItem)
	}

	logs, sub, err := _ClueTreasury.contract.WatchLogs(opts, "StaticCodesRegistered", orgIdRule, organisationRule)
	if err != nil {
		return nil, err
	}
	return event.NewSubscription(func(quit <-chan struct{}) error {
		defer sub.Unsubscribe()
		for {
			select {
			case log := <-logs:
				// New log arrived, parse the event and forward to the user
				event := new(ClueTreasuryStaticCodesRegistered)
				if err := _ClueTreasury.contract.UnpackLog(event, "StaticCodesRegistered", log); err != nil {
					return err
				}
				event.Raw = log

				select {
				case sink <- event:
				case err := <-sub.Err():
					return err
				case <-quit:
					return nil
				}
			case err := <-sub.Err():
				return err
			case <-quit:
				return nil
			}
		}
	}), nil
}

// ParseStaticCodesRegistered is a log parse operation binding the contract event 0xeabf21237cbb173cac0ad1153c7ef1a57500090ff05218be07c13465d164beea.
//
// Solidity: event StaticCodesRegistered(uint64 indexed orgId, address indexed organisation, uint32[] codes, address sender)
func (_ClueTreasury *ClueTreasuryFilterer) ParseStaticCodesRegistered(log types.Log) (*ClueTreasuryStaticCodesRegistered, error) {
	event := new(ClueTreasuryStaticCodesRegistered)
	if err := _ClueTreasury.contract.UnpackLog(event, "StaticCodesRegistered", log); err != nil {
		return nil, err
	}
	event.Raw = log
	return event, nil
}

// ClueTreasuryStaticCodesUnlinkedIterator is returned from FilterStaticCodesUnlinked and is used to iterate over the raw logs and unpacked data for StaticCodesUnlinked events raised by the ClueTreasury contract.
type ClueTreasuryStaticCodesUnlinkedIterator struct {
	Event *ClueTreasuryStaticCodesUnlinked // Event containing the contract specifics and raw log

	contract *bind.BoundContract // Generic contract to use for unpacking event data
	event    string              // Event name to use for unpacking event data

	logs chan types.Log        // Log channel receiving the found contract events
	sub  ethereum.Subscription // Subscription for errors, completion and termination
	done bool                  // Whether the subscription completed delivering logs
	fail error                 // Occurred error to stop iteration
}

// Next advances the iterator to the subsequent event, returning whether there
// are any more events found. In case of a retrieval or parsing error, false is
// returned and Error() can be queried for the exact failure.
func (it *ClueTreasuryStaticCodesUnlinkedIterator) Next() bool {
	// If the iterator failed, stop iterating
	if it.fail != nil {
		return false
	}
	// If the iterator completed, deliver directly whatever's available
	if it.done {
		select {
		case log := <-it.logs:
			it.Event = new(ClueTreasuryStaticCodesUnlinked)
			if err := it.contract.UnpackLog(it.Event, it.event, log); err != nil {
				it.fail = err
				return false
			}
			it.Event.Raw = log
			return true

		default:
			return false
		}
	}
	// Iterator still in progress, wait for either a data or an error event
	select {
	case log := <-it.logs:
		it.Event = new(ClueTreasuryStaticCodesUnlinked)
		if err := it.contract.UnpackLog(it.Event, it.event, log); err != nil {
			it.fail = err
			return false
		}
		it.Event.Raw = log
		return true

	case err := <-it.sub.Err():
		it.done = true
		it.fail = err
		return it.Next()
	}
}

// Error returns any retrieval or parsing error occurred during filtering.
func (it *ClueTreasuryStaticCodesUnlinkedIterator) Error() error {
	return it.fail
}

// Close terminates the iteration process, releasing any pending underlying
// resources.
func (it *ClueTreasuryStaticCodesUnlinkedIterator) Close() error {
	it.sub.Unsubscribe()
	return nil
}

// ClueTreasuryStaticCodesUnlinked represents a StaticCodesUnlinked event raised by the ClueTreasury contract.
type ClueTreasuryStaticCodesUnlinked struct {
	RouteCode    uint32
	Code         []uint32
	OrgId        uint64
	Organisation common.Address
	Sender       common.Address
	Raw          types.Log // Blockchain specific contextual infos
}

// FilterStaticCodesUnlinked is a free log retrieval operation binding the contract event 0x47a1870e87a77f0461a97259141847727026ad82b205f65ee519247fb8b84591.
//
// Solidity: event StaticCodesUnlinked(uint32 indexed routeCode, uint32[] code, uint64 indexed orgId, address indexed organisation, address sender)
func (_ClueTreasury *ClueTreasuryFilterer) FilterStaticCodesUnlinked(opts *bind.FilterOpts, routeCode []uint32, orgId []uint64, organisation []common.Address) (*ClueTreasuryStaticCodesUnlinkedIterator, error) {

	var routeCodeRule []interface{}
	for _, routeCodeItem := range routeCode {
		routeCodeRule = append(routeCodeRule, routeCodeItem)
	}

	var orgIdRule []interface{}
	for _, orgIdItem := range orgId {
		orgIdRule = append(orgIdRule, orgIdItem)
	}
	var organisationRule []interface{}
	for _, organisationItem := range organisation {
		organisationRule = append(organisationRule, organisationItem)
	}

	logs, sub, err := _ClueTreasury.contract.FilterLogs(opts, "StaticCodesUnlinked", routeCodeRule, orgIdRule, organisationRule)
	if err != nil {
		return nil, err
	}
	return &ClueTreasuryStaticCodesUnlinkedIterator{contract: _ClueTreasury.contract, event: "StaticCodesUnlinked", logs: logs, sub: sub}, nil
}

// WatchStaticCodesUnlinked is a free log subscription operation binding the contract event 0x47a1870e87a77f0461a97259141847727026ad82b205f65ee519247fb8b84591.
//
// Solidity: event StaticCodesUnlinked(uint32 indexed routeCode, uint32[] code, uint64 indexed orgId, address indexed organisation, address sender)
func (_ClueTreasury *ClueTreasuryFilterer) WatchStaticCodesUnlinked(opts *bind.WatchOpts, sink chan<- *ClueTreasuryStaticCodesUnlinked, routeCode []uint32, orgId []uint64, organisation []common.Address) (event.Subscription, error) {

	var routeCodeRule []interface{}
	for _, routeCodeItem := range routeCode {
		routeCodeRule = append(routeCodeRule, routeCodeItem)
	}

	var orgIdRule []interface{}
	for _, orgIdItem := range orgId {
		orgIdRule = append(orgIdRule, orgIdItem)
	}
	var organisationRule []interface{}
	for _, organisationItem := range organisation {
		organisationRule = append(organisationRule, organisationItem)
	}

	logs, sub, err := _ClueTreasury.contract.WatchLogs(opts, "StaticCodesUnlinked", routeCodeRule, orgIdRule, organisationRule)
	if err != nil {
		return nil, err
	}
	return event.NewSubscription(func(quit <-chan struct{}) error {
		defer sub.Unsubscribe()
		for {
			select {
			case log := <-logs:
				// New log arrived, parse the event and forward to the user
				event := new(ClueTreasuryStaticCodesUnlinked)
				if err := _ClueTreasury.contract.UnpackLog(event, "StaticCodesUnlinked", log); err != nil {
					return err
				}
				event.Raw = log

				select {
				case sink <- event:
				case err := <-sub.Err():
					return err
				case <-quit:
					return nil
				}
			case err := <-sub.Err():
				return err
			case <-quit:
				return nil
			}
		}
	}), nil
}

// ParseStaticCodesUnlinked is a log parse operation binding the contract event 0x47a1870e87a77f0461a97259141847727026ad82b205f65ee519247fb8b84591.
//
// Solidity: event StaticCodesUnlinked(uint32 indexed routeCode, uint32[] code, uint64 indexed orgId, address indexed organisation, address sender)
func (_ClueTreasury *ClueTreasuryFilterer) ParseStaticCodesUnlinked(log types.Log) (*ClueTreasuryStaticCodesUnlinked, error) {
	event := new(ClueTreasuryStaticCodesUnlinked)
	if err := _ClueTreasury.contract.UnpackLog(event, "StaticCodesUnlinked", log); err != nil {
		return nil, err
	}
	event.Raw = log
	return event, nil
}
