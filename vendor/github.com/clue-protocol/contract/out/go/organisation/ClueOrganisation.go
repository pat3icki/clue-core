// Code generated - DO NOT EDIT.
// This file is a generated binding and any manual changes will be lost.

package organisation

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

// IClueOrganisationOrganisation is an auto generated low-level Go binding around an user-defined struct.
type IClueOrganisationOrganisation struct {
	Name             string
	Status           uint8
	Website          string
	EmailHash        [32]byte
	VerificationFlag uint32
}

// IClueOrganisationRoute is an auto generated low-level Go binding around an user-defined struct.
type IClueOrganisationRoute struct {
	Code uint32
	Name string
}

// IClueOrganisationStatic is an auto generated low-level Go binding around an user-defined struct.
type IClueOrganisationStatic struct {
	Code    uint32
	Name    string
	Network string
}

// ClueOrganisationMetaData contains all meta data concerning the ClueOrganisation contract.
var ClueOrganisationMetaData = &bind.MetaData{
	ABI: "[{\"inputs\":[{\"internalType\":\"address\",\"name\":\"initialOwner\",\"type\":\"address\"},{\"internalType\":\"contractIClueTreasury\",\"name\":\"treasury\",\"type\":\"address\"},{\"internalType\":\"string\",\"name\":\"name\",\"type\":\"string\"},{\"internalType\":\"string\",\"name\":\"website\",\"type\":\"string\"},{\"internalType\":\"bytes32\",\"name\":\"emailHash\",\"type\":\"bytes32\"},{\"internalType\":\"bytes32\",\"name\":\"signer\",\"type\":\"bytes32\"}],\"stateMutability\":\"nonpayable\",\"type\":\"constructor\"},{\"inputs\":[],\"name\":\"AccessControlBadConfirmation\",\"type\":\"error\"},{\"inputs\":[{\"internalType\":\"address\",\"name\":\"account\",\"type\":\"address\"},{\"internalType\":\"bytes32\",\"name\":\"neededRole\",\"type\":\"bytes32\"}],\"name\":\"AccessControlUnauthorizedAccount\",\"type\":\"error\"},{\"inputs\":[{\"internalType\":\"uint256\",\"name\":\"count\",\"type\":\"uint256\"},{\"internalType\":\"uint256\",\"name\":\"max\",\"type\":\"uint256\"}],\"name\":\"BatchTooLarge\",\"type\":\"error\"},{\"inputs\":[{\"internalType\":\"address\",\"name\":\"account\",\"type\":\"address\"}],\"name\":\"CannotRemoveLastArchiveController\",\"type\":\"error\"},{\"inputs\":[{\"internalType\":\"address\",\"name\":\"account\",\"type\":\"address\"}],\"name\":\"CannotRemoveLastOrgAdmin\",\"type\":\"error\"},{\"inputs\":[{\"internalType\":\"uint32\",\"name\":\"code\",\"type\":\"uint32\"}],\"name\":\"CodeAlreadyRegistered\",\"type\":\"error\"},{\"inputs\":[{\"internalType\":\"uint32\",\"name\":\"code\",\"type\":\"uint32\"}],\"name\":\"CodeNotRegistered\",\"type\":\"error\"},{\"inputs\":[{\"internalType\":\"uint32\",\"name\":\"code\",\"type\":\"uint32\"}],\"name\":\"CodeNotVaulted\",\"type\":\"error\"},{\"inputs\":[{\"internalType\":\"uint32\",\"name\":\"code\",\"type\":\"uint32\"}],\"name\":\"DuplicateCodeInBatch\",\"type\":\"error\"},{\"inputs\":[],\"name\":\"EmptyCodeList\",\"type\":\"error\"},{\"inputs\":[],\"name\":\"InvalidCode\",\"type\":\"error\"},{\"inputs\":[],\"name\":\"InvalidOrganisationOwner\",\"type\":\"error\"},{\"inputs\":[],\"name\":\"InvalidSigner\",\"type\":\"error\"},{\"inputs\":[{\"internalType\":\"bytes32\",\"name\":\"signer\",\"type\":\"bytes32\"}],\"name\":\"InvalidSignerKey\",\"type\":\"error\"},{\"inputs\":[],\"name\":\"InvalidTreasury\",\"type\":\"error\"},{\"inputs\":[],\"name\":\"InvalidUploadHash\",\"type\":\"error\"},{\"inputs\":[{\"internalType\":\"uint32\",\"name\":\"code\",\"type\":\"uint32\"},{\"internalType\":\"uint32\",\"name\":\"expected\",\"type\":\"uint32\"},{\"internalType\":\"uint32\",\"name\":\"got\",\"type\":\"uint32\"}],\"name\":\"InvalidUploadVersion\",\"type\":\"error\"},{\"inputs\":[{\"internalType\":\"enumIClueOrganisation.OrgStatus\",\"name\":\"status\",\"type\":\"uint8\"}],\"name\":\"OrganisationNotActive\",\"type\":\"error\"},{\"inputs\":[{\"internalType\":\"enumIClueOrganisation.OrgStatus\",\"name\":\"status\",\"type\":\"uint8\"}],\"name\":\"OrganisationNotArchived\",\"type\":\"error\"},{\"inputs\":[{\"internalType\":\"uint32\",\"name\":\"code\",\"type\":\"uint32\"}],\"name\":\"RouteCodeAlreadyRegistered\",\"type\":\"error\"},{\"inputs\":[{\"internalType\":\"uint32\",\"name\":\"code\",\"type\":\"uint32\"}],\"name\":\"RouteLinkedToItself\",\"type\":\"error\"},{\"inputs\":[{\"internalType\":\"uint32\",\"name\":\"routeCode\",\"type\":\"uint32\"},{\"internalType\":\"uint32\",\"name\":\"staticCode\",\"type\":\"uint32\"},{\"internalType\":\"string\",\"name\":\"network\",\"type\":\"string\"}],\"name\":\"RouteNetworkAlreadyLinked\",\"type\":\"error\"},{\"inputs\":[{\"internalType\":\"bytes32\",\"name\":\"signer\",\"type\":\"bytes32\"}],\"name\":\"SignerAlreadyAdded\",\"type\":\"error\"},{\"inputs\":[{\"internalType\":\"uint256\",\"name\":\"index\",\"type\":\"uint256\"}],\"name\":\"SignerIndexOutOfBounds\",\"type\":\"error\"},{\"inputs\":[{\"internalType\":\"bytes32\",\"name\":\"signer\",\"type\":\"bytes32\"}],\"name\":\"SignerNotFound\",\"type\":\"error\"},{\"inputs\":[{\"internalType\":\"uint32\",\"name\":\"code\",\"type\":\"uint32\"}],\"name\":\"StaticCodeAlreadyRegistered\",\"type\":\"error\"},{\"inputs\":[{\"internalType\":\"uint32\",\"name\":\"code\",\"type\":\"uint32\"},{\"internalType\":\"uint32\",\"name\":\"version\",\"type\":\"uint32\"}],\"name\":\"UploadAlreadyHashed\",\"type\":\"error\"},{\"anonymous\":false,\"inputs\":[{\"indexed\":true,\"internalType\":\"uint32\",\"name\":\"code\",\"type\":\"uint32\"},{\"indexed\":true,\"internalType\":\"uint32\",\"name\":\"version\",\"type\":\"uint32\"},{\"indexed\":false,\"internalType\":\"bytes32\",\"name\":\"hash\",\"type\":\"bytes32\"},{\"indexed\":true,\"internalType\":\"address\",\"name\":\"sender\",\"type\":\"address\"}],\"name\":\"CodeUploadHashed\",\"type\":\"event\"},{\"anonymous\":false,\"inputs\":[{\"indexed\":true,\"internalType\":\"address\",\"name\":\"organisation\",\"type\":\"address\"},{\"indexed\":true,\"internalType\":\"address\",\"name\":\"creator\",\"type\":\"address\"},{\"indexed\":false,\"internalType\":\"string\",\"name\":\"name\",\"type\":\"string\"},{\"indexed\":false,\"internalType\":\"string\",\"name\":\"website\",\"type\":\"string\"},{\"indexed\":false,\"internalType\":\"bytes32\",\"name\":\"emailHash\",\"type\":\"bytes32\"},{\"indexed\":false,\"internalType\":\"bytes32\",\"name\":\"signer\",\"type\":\"bytes32\"}],\"name\":\"OrganisationCreated\",\"type\":\"event\"},{\"anonymous\":false,\"inputs\":[{\"indexed\":true,\"internalType\":\"address\",\"name\":\"organisation\",\"type\":\"address\"},{\"indexed\":false,\"internalType\":\"enumIClueOrganisation.OrgStatus\",\"name\":\"status\",\"type\":\"uint8\"},{\"indexed\":true,\"internalType\":\"address\",\"name\":\"sender\",\"type\":\"address\"}],\"name\":\"OrganisationStatusSet\",\"type\":\"event\"},{\"anonymous\":false,\"inputs\":[{\"indexed\":true,\"internalType\":\"address\",\"name\":\"organisation\",\"type\":\"address\"},{\"indexed\":false,\"internalType\":\"string\",\"name\":\"name\",\"type\":\"string\"},{\"indexed\":false,\"internalType\":\"string\",\"name\":\"website\",\"type\":\"string\"},{\"indexed\":false,\"internalType\":\"bytes32\",\"name\":\"emailHash\",\"type\":\"bytes32\"},{\"indexed\":true,\"internalType\":\"address\",\"name\":\"sender\",\"type\":\"address\"}],\"name\":\"OrganisationUpdated\",\"type\":\"event\"},{\"anonymous\":false,\"inputs\":[{\"indexed\":true,\"internalType\":\"address\",\"name\":\"organisation\",\"type\":\"address\"},{\"indexed\":false,\"internalType\":\"uint32\",\"name\":\"flag\",\"type\":\"uint32\"},{\"indexed\":true,\"internalType\":\"address\",\"name\":\"sender\",\"type\":\"address\"}],\"name\":\"OrganisationVerificationFlagSet\",\"type\":\"event\"},{\"anonymous\":false,\"inputs\":[{\"indexed\":true,\"internalType\":\"bytes32\",\"name\":\"role\",\"type\":\"bytes32\"},{\"indexed\":true,\"internalType\":\"bytes32\",\"name\":\"previousAdminRole\",\"type\":\"bytes32\"},{\"indexed\":true,\"internalType\":\"bytes32\",\"name\":\"newAdminRole\",\"type\":\"bytes32\"}],\"name\":\"RoleAdminChanged\",\"type\":\"event\"},{\"anonymous\":false,\"inputs\":[{\"indexed\":true,\"internalType\":\"bytes32\",\"name\":\"role\",\"type\":\"bytes32\"},{\"indexed\":true,\"internalType\":\"address\",\"name\":\"account\",\"type\":\"address\"},{\"indexed\":true,\"internalType\":\"address\",\"name\":\"sender\",\"type\":\"address\"}],\"name\":\"RoleGranted\",\"type\":\"event\"},{\"anonymous\":false,\"inputs\":[{\"indexed\":true,\"internalType\":\"bytes32\",\"name\":\"role\",\"type\":\"bytes32\"},{\"indexed\":true,\"internalType\":\"address\",\"name\":\"account\",\"type\":\"address\"},{\"indexed\":true,\"internalType\":\"address\",\"name\":\"sender\",\"type\":\"address\"}],\"name\":\"RoleRevoked\",\"type\":\"event\"},{\"anonymous\":false,\"inputs\":[{\"indexed\":true,\"internalType\":\"uint32\",\"name\":\"code\",\"type\":\"uint32\"},{\"indexed\":false,\"internalType\":\"string\",\"name\":\"name\",\"type\":\"string\"},{\"indexed\":false,\"internalType\":\"bytes32\",\"name\":\"checksum\",\"type\":\"bytes32\"},{\"indexed\":true,\"internalType\":\"address\",\"name\":\"sender\",\"type\":\"address\"}],\"name\":\"RouteCodeRegistered\",\"type\":\"event\"},{\"anonymous\":false,\"inputs\":[{\"indexed\":true,\"internalType\":\"address\",\"name\":\"organisation\",\"type\":\"address\"},{\"indexed\":false,\"internalType\":\"string\",\"name\":\"uri\",\"type\":\"string\"},{\"indexed\":true,\"internalType\":\"address\",\"name\":\"sender\",\"type\":\"address\"}],\"name\":\"SentinelRegistryURISet\",\"type\":\"event\"},{\"anonymous\":false,\"inputs\":[{\"indexed\":true,\"internalType\":\"bytes32\",\"name\":\"signer\",\"type\":\"bytes32\"},{\"indexed\":true,\"internalType\":\"address\",\"name\":\"sender\",\"type\":\"address\"}],\"name\":\"SignerAdded\",\"type\":\"event\"},{\"anonymous\":false,\"inputs\":[{\"indexed\":true,\"internalType\":\"bytes32\",\"name\":\"signer\",\"type\":\"bytes32\"},{\"indexed\":true,\"internalType\":\"address\",\"name\":\"sender\",\"type\":\"address\"}],\"name\":\"SignerBreached\",\"type\":\"event\"},{\"anonymous\":false,\"inputs\":[{\"indexed\":true,\"internalType\":\"uint32\",\"name\":\"code\",\"type\":\"uint32\"},{\"indexed\":false,\"internalType\":\"string\",\"name\":\"name\",\"type\":\"string\"},{\"indexed\":false,\"internalType\":\"string\",\"name\":\"network\",\"type\":\"string\"},{\"indexed\":false,\"internalType\":\"bytes32\",\"name\":\"checksum\",\"type\":\"bytes32\"},{\"indexed\":true,\"internalType\":\"address\",\"name\":\"sender\",\"type\":\"address\"}],\"name\":\"StaticCodeRegistered\",\"type\":\"event\"},{\"anonymous\":false,\"inputs\":[{\"indexed\":true,\"internalType\":\"uint32\",\"name\":\"routeCode\",\"type\":\"uint32\"},{\"indexed\":false,\"internalType\":\"uint32[]\",\"name\":\"code\",\"type\":\"uint32[]\"},{\"indexed\":true,\"internalType\":\"address\",\"name\":\"sender\",\"type\":\"address\"}],\"name\":\"StaticCodesLinked\",\"type\":\"event\"},{\"anonymous\":false,\"inputs\":[{\"indexed\":true,\"internalType\":\"uint32\",\"name\":\"routeCode\",\"type\":\"uint32\"},{\"indexed\":false,\"internalType\":\"uint32[]\",\"name\":\"code\",\"type\":\"uint32[]\"},{\"indexed\":true,\"internalType\":\"address\",\"name\":\"sender\",\"type\":\"address\"}],\"name\":\"StaticCodesUnlinked\",\"type\":\"event\"},{\"inputs\":[],\"name\":\"DEFAULT_ADMIN_ROLE\",\"outputs\":[{\"internalType\":\"bytes32\",\"name\":\"\",\"type\":\"bytes32\"}],\"stateMutability\":\"view\",\"type\":\"function\"},{\"inputs\":[{\"internalType\":\"bytes32\",\"name\":\"signer\",\"type\":\"bytes32\"}],\"name\":\"addSigner\",\"outputs\":[],\"stateMutability\":\"nonpayable\",\"type\":\"function\"},{\"inputs\":[{\"internalType\":\"uint32\",\"name\":\"code\",\"type\":\"uint32\"}],\"name\":\"archiveCode\",\"outputs\":[],\"stateMutability\":\"nonpayable\",\"type\":\"function\"},{\"inputs\":[],\"name\":\"archiveOrganisation\",\"outputs\":[],\"stateMutability\":\"nonpayable\",\"type\":\"function\"},{\"inputs\":[{\"internalType\":\"bytes32\",\"name\":\"role\",\"type\":\"bytes32\"}],\"name\":\"getRoleAdmin\",\"outputs\":[{\"internalType\":\"bytes32\",\"name\":\"\",\"type\":\"bytes32\"}],\"stateMutability\":\"view\",\"type\":\"function\"},{\"inputs\":[{\"internalType\":\"bytes32\",\"name\":\"role\",\"type\":\"bytes32\"},{\"internalType\":\"uint256\",\"name\":\"index\",\"type\":\"uint256\"}],\"name\":\"getRoleMember\",\"outputs\":[{\"internalType\":\"address\",\"name\":\"\",\"type\":\"address\"}],\"stateMutability\":\"view\",\"type\":\"function\"},{\"inputs\":[{\"internalType\":\"bytes32\",\"name\":\"role\",\"type\":\"bytes32\"}],\"name\":\"getRoleMemberCount\",\"outputs\":[{\"internalType\":\"uint256\",\"name\":\"\",\"type\":\"uint256\"}],\"stateMutability\":\"view\",\"type\":\"function\"},{\"inputs\":[{\"internalType\":\"bytes32\",\"name\":\"role\",\"type\":\"bytes32\"},{\"internalType\":\"address\",\"name\":\"account\",\"type\":\"address\"}],\"name\":\"grantRole\",\"outputs\":[],\"stateMutability\":\"nonpayable\",\"type\":\"function\"},{\"inputs\":[{\"internalType\":\"bytes32\",\"name\":\"role\",\"type\":\"bytes32\"},{\"internalType\":\"address\",\"name\":\"account\",\"type\":\"address\"}],\"name\":\"hasRole\",\"outputs\":[{\"internalType\":\"bool\",\"name\":\"\",\"type\":\"bool\"}],\"stateMutability\":\"view\",\"type\":\"function\"},{\"inputs\":[{\"internalType\":\"uint32\",\"name\":\"code\",\"type\":\"uint32\"},{\"internalType\":\"uint32\",\"name\":\"version\",\"type\":\"uint32\"}],\"name\":\"hashedUploadOf\",\"outputs\":[{\"internalType\":\"bytes32\",\"name\":\"\",\"type\":\"bytes32\"}],\"stateMutability\":\"view\",\"type\":\"function\"},{\"inputs\":[{\"internalType\":\"uint32\",\"name\":\"routeCode\",\"type\":\"uint32\"},{\"internalType\":\"uint32[]\",\"name\":\"staticCodes\",\"type\":\"uint32[]\"}],\"name\":\"linkStaticCodes\",\"outputs\":[],\"stateMutability\":\"nonpayable\",\"type\":\"function\"},{\"inputs\":[{\"internalType\":\"bytes32\",\"name\":\"signer\",\"type\":\"bytes32\"}],\"name\":\"markSignerBreached\",\"outputs\":[],\"stateMutability\":\"nonpayable\",\"type\":\"function\"},{\"inputs\":[],\"name\":\"organisation\",\"outputs\":[{\"components\":[{\"internalType\":\"string\",\"name\":\"name\",\"type\":\"string\"},{\"internalType\":\"enumIClueOrganisation.OrgStatus\",\"name\":\"status\",\"type\":\"uint8\"},{\"internalType\":\"string\",\"name\":\"website\",\"type\":\"string\"},{\"internalType\":\"bytes32\",\"name\":\"emailHash\",\"type\":\"bytes32\"},{\"internalType\":\"uint32\",\"name\":\"verificationFlag\",\"type\":\"uint32\"}],\"internalType\":\"structIClueOrganisation.Organisation\",\"name\":\"\",\"type\":\"tuple\"}],\"stateMutability\":\"view\",\"type\":\"function\"},{\"inputs\":[{\"components\":[{\"internalType\":\"uint32\",\"name\":\"Code\",\"type\":\"uint32\"},{\"internalType\":\"string\",\"name\":\"Name\",\"type\":\"string\"}],\"internalType\":\"structIClueOrganisation.Route\",\"name\":\"details\",\"type\":\"tuple\"},{\"components\":[{\"internalType\":\"uint32\",\"name\":\"Code\",\"type\":\"uint32\"},{\"internalType\":\"string\",\"name\":\"Name\",\"type\":\"string\"},{\"internalType\":\"string\",\"name\":\"Network\",\"type\":\"string\"}],\"internalType\":\"structIClueOrganisation.Static[]\",\"name\":\"statics\",\"type\":\"tuple[]\"}],\"name\":\"registerRouteCode\",\"outputs\":[],\"stateMutability\":\"nonpayable\",\"type\":\"function\"},{\"inputs\":[{\"components\":[{\"internalType\":\"uint32\",\"name\":\"Code\",\"type\":\"uint32\"},{\"internalType\":\"string\",\"name\":\"Name\",\"type\":\"string\"},{\"internalType\":\"string\",\"name\":\"Network\",\"type\":\"string\"}],\"internalType\":\"structIClueOrganisation.Static\",\"name\":\"details\",\"type\":\"tuple\"}],\"name\":\"registerStaticCode\",\"outputs\":[],\"stateMutability\":\"nonpayable\",\"type\":\"function\"},{\"inputs\":[{\"components\":[{\"internalType\":\"uint32\",\"name\":\"Code\",\"type\":\"uint32\"},{\"internalType\":\"string\",\"name\":\"Name\",\"type\":\"string\"},{\"internalType\":\"string\",\"name\":\"Network\",\"type\":\"string\"}],\"internalType\":\"structIClueOrganisation.Static[]\",\"name\":\"statics\",\"type\":\"tuple[]\"}],\"name\":\"registerStaticCodes\",\"outputs\":[],\"stateMutability\":\"nonpayable\",\"type\":\"function\"},{\"inputs\":[{\"internalType\":\"bytes32\",\"name\":\"role\",\"type\":\"bytes32\"},{\"internalType\":\"address\",\"name\":\"callerConfirmation\",\"type\":\"address\"}],\"name\":\"renounceRole\",\"outputs\":[],\"stateMutability\":\"nonpayable\",\"type\":\"function\"},{\"inputs\":[{\"internalType\":\"bytes32\",\"name\":\"role\",\"type\":\"bytes32\"},{\"internalType\":\"address\",\"name\":\"account\",\"type\":\"address\"}],\"name\":\"revokeRole\",\"outputs\":[],\"stateMutability\":\"nonpayable\",\"type\":\"function\"},{\"inputs\":[{\"internalType\":\"uint32\",\"name\":\"code\",\"type\":\"uint32\"}],\"name\":\"routeOf\",\"outputs\":[{\"components\":[{\"internalType\":\"uint32\",\"name\":\"Code\",\"type\":\"uint32\"},{\"internalType\":\"string\",\"name\":\"Name\",\"type\":\"string\"}],\"internalType\":\"structIClueOrganisation.Route\",\"name\":\"\",\"type\":\"tuple\"}],\"stateMutability\":\"view\",\"type\":\"function\"},{\"inputs\":[],\"name\":\"sentinelRegistryURI\",\"outputs\":[{\"internalType\":\"string\",\"name\":\"\",\"type\":\"string\"}],\"stateMutability\":\"view\",\"type\":\"function\"},{\"inputs\":[{\"internalType\":\"uint32\",\"name\":\"code\",\"type\":\"uint32\"},{\"internalType\":\"uint32\",\"name\":\"version\",\"type\":\"uint32\"},{\"internalType\":\"bytes32\",\"name\":\"hash\",\"type\":\"bytes32\"}],\"name\":\"setHashedUpload\",\"outputs\":[],\"stateMutability\":\"nonpayable\",\"type\":\"function\"},{\"inputs\":[{\"internalType\":\"uint32\",\"name\":\"flag\",\"type\":\"uint32\"}],\"name\":\"setOrganisationVerificationFlag\",\"outputs\":[],\"stateMutability\":\"nonpayable\",\"type\":\"function\"},{\"inputs\":[{\"internalType\":\"string\",\"name\":\"uri\",\"type\":\"string\"}],\"name\":\"setSentinelRegistryURI\",\"outputs\":[],\"stateMutability\":\"nonpayable\",\"type\":\"function\"},{\"inputs\":[{\"internalType\":\"uint256\",\"name\":\"index\",\"type\":\"uint256\"}],\"name\":\"signerAt\",\"outputs\":[{\"internalType\":\"bytes32\",\"name\":\"\",\"type\":\"bytes32\"}],\"stateMutability\":\"view\",\"type\":\"function\"},{\"inputs\":[],\"name\":\"signerCount\",\"outputs\":[{\"internalType\":\"uint256\",\"name\":\"\",\"type\":\"uint256\"}],\"stateMutability\":\"view\",\"type\":\"function\"},{\"inputs\":[{\"internalType\":\"bytes32\",\"name\":\"signer\",\"type\":\"bytes32\"}],\"name\":\"signerExists\",\"outputs\":[{\"internalType\":\"enumIClueSigners.SignerStatus\",\"name\":\"\",\"type\":\"uint8\"}],\"stateMutability\":\"view\",\"type\":\"function\"},{\"inputs\":[],\"name\":\"signersOf\",\"outputs\":[{\"internalType\":\"bytes32[]\",\"name\":\"\",\"type\":\"bytes32[]\"}],\"stateMutability\":\"view\",\"type\":\"function\"},{\"inputs\":[{\"internalType\":\"uint256\",\"name\":\"offset\",\"type\":\"uint256\"},{\"internalType\":\"uint256\",\"name\":\"limit\",\"type\":\"uint256\"}],\"name\":\"signersPage\",\"outputs\":[{\"internalType\":\"bytes32[]\",\"name\":\"page\",\"type\":\"bytes32[]\"}],\"stateMutability\":\"view\",\"type\":\"function\"},{\"inputs\":[{\"internalType\":\"uint32\",\"name\":\"code\",\"type\":\"uint32\"}],\"name\":\"staticCodeOf\",\"outputs\":[{\"components\":[{\"internalType\":\"uint32\",\"name\":\"Code\",\"type\":\"uint32\"},{\"internalType\":\"string\",\"name\":\"Name\",\"type\":\"string\"},{\"internalType\":\"string\",\"name\":\"Network\",\"type\":\"string\"}],\"internalType\":\"structIClueOrganisation.Static\",\"name\":\"\",\"type\":\"tuple\"}],\"stateMutability\":\"view\",\"type\":\"function\"},{\"inputs\":[{\"internalType\":\"bytes4\",\"name\":\"id\",\"type\":\"bytes4\"}],\"name\":\"supportsInterface\",\"outputs\":[{\"internalType\":\"bool\",\"name\":\"\",\"type\":\"bool\"}],\"stateMutability\":\"view\",\"type\":\"function\"},{\"inputs\":[],\"name\":\"unarchiveOrganisation\",\"outputs\":[],\"stateMutability\":\"nonpayable\",\"type\":\"function\"},{\"inputs\":[{\"internalType\":\"uint32\",\"name\":\"routeCode\",\"type\":\"uint32\"},{\"internalType\":\"uint32[]\",\"name\":\"staticCodes\",\"type\":\"uint32[]\"}],\"name\":\"unlinkStaticCodes\",\"outputs\":[],\"stateMutability\":\"nonpayable\",\"type\":\"function\"},{\"inputs\":[{\"internalType\":\"string\",\"name\":\"website\",\"type\":\"string\"},{\"internalType\":\"bytes32\",\"name\":\"emailHash\",\"type\":\"bytes32\"}],\"name\":\"updateOrganisation\",\"outputs\":[],\"stateMutability\":\"nonpayable\",\"type\":\"function\"},{\"inputs\":[{\"internalType\":\"uint32\",\"name\":\"code\",\"type\":\"uint32\"},{\"internalType\":\"uint32\",\"name\":\"version\",\"type\":\"uint32\"},{\"internalType\":\"bytes32\",\"name\":\"hash\",\"type\":\"bytes32\"}],\"name\":\"verifyUpload\",\"outputs\":[{\"internalType\":\"bool\",\"name\":\"\",\"type\":\"bool\"}],\"stateMutability\":\"view\",\"type\":\"function\"}]",
	Bin: "0x604060a0815234620006e4576200435490813803806200001f81620006e9565b938439820160c083820312620006e45782516001600160a01b039384821692909190838203620006e4576020830151958616808703620006e457838601516001600160401b038111620006e457826200007a91860162000734565b606085015190926001600160401b038211620006e4576200009d91860162000734565b9260809760a089870151960151928715620006d35715620006c2578215620006b1578852865160a081016001600160401b03811182821017620003b3578852838152600160208201528088018590526060810186905260008982015283516001600160401b038111620003b357600454600181811c91168015620006a6575b60208210146200057357601f811162000640575b50806020601f8211600114620005b657600091620005aa575b508160011b916000199060031b1c1916176004555b60208101516003811015620005945760ff8019600554169116176005558781015190815160018060401b038111620003b35760065492600184811c9416801562000589575b6020851014620005735783601f8d95116200050b575b50602090601f83116001146200047e57918063ffffffff94926200024997969460009262000472575b50508160011b916000199060031b1c1916176006555b606081015160075501511663ffffffff1960085416176008556200021c81620007b2565b62000453575b6200022d8162000832565b62000425575b6200023e81620008c3565b620003f7576200094e565b620003c9575b6000600080516020620042f4833981519152808252816020528160018982200181815491557fbd79b86ffe0ab8e8776151514217cd7cacd52c909f66475c3af44e129f0b00ff92838380a481600080516020620042d483398151915280825260018a832001908282549255838380a4600080516020620043348339815191528083526001898420019183835493558380a460025468010000000000000000811015620003b35760018101806002558110156200039d577ffb921126e71a0b91ff2990a2dd491fb668d052851950b90edbc17ae2d489aa2793826200035c926002600052602060002001556200034d8851948a86528a8601906200078b565b9084820360208601526200078b565b938683015260608201528030930390a35161384c918262000a6883395181818161034e01528181610dfe01528181611cdb01528181611f7a01526131d50152f35b634e487b7160e01b600052603260045260246000fd5b634e487b7160e01b600052604160045260246000fd5b600080516020620043348339815191526000526001602052620003f08587600020620009da565b506200024f565b600080516020620042d483398151915260005260016020526200041e8789600020620009da565b506200094e565b600080516020620042f483398151915260005260016020526200044c8789600020620009da565b5062000233565b6000805260016020526200046b8789600020620009da565b5062000222565b015190503880620001e2565b600660009081526000805160206200431483398151915296959493929190601f198416905b818110620004ef575096600192849263ffffffff979695620002499a10620004d5575b505050811b01600655620001f8565b015160001960f88460031b161c19169055388080620004c6565b8383015189556001909801978f965060209384019301620004a3565b6006600052929350909160008051602062004314833981519152601f840160051c8101916020851062000568575b90601f8e96959493920160051c01905b818110620005585750620001b9565b600081558d955060010162000549565b909150819062000539565b634e487b7160e01b600052602260045260246000fd5b93607f1693620001a3565b634e487b7160e01b600052602160045260246000fd5b90508501513862000149565b6004600090815292507f8a35acfbc15ff81a39ae7d344fd709f28e8600b4aa8c65c6b64bfe7fe36bd19b905b601f198316841062000627576001935082601f198116106200060d575b5050811b016004556200015e565b87015160001960f88460031b161c191690553880620005ff565b87810151825560209384019360019092019101620005e2565b60046000527f8a35acfbc15ff81a39ae7d344fd709f28e8600b4aa8c65c6b64bfe7fe36bd19b601f830160051c8101602084106200069e575b601f830160051c820181106200069157505062000130565b6000815560010162000679565b508062000679565b90607f16906200011c565b8751632057875960e21b8152600490fd5b87516302979eb960e31b8152600490fd5b885163226573d360e21b8152600490fd5b600080fd5b6040519190601f01601f191682016001600160401b03811183821017620003b357604052565b60005b838110620007235750506000910152565b818101518382015260200162000712565b81601f82011215620006e45780516001600160401b038111620003b35762000766601f8201601f1916602001620006e9565b9281845260208284010111620006e4576200078891602080850191016200070f565b90565b90602091620007a6815180928185528580860191016200070f565b601f01601f1916010190565b6001600160a01b031660008181527fad3228b676f7d3cd4284a5443f17f1962b36e491b30a40b2405849e597ba5fb5602052604081205490919060ff166200082e57818052816020526040822081835260205260408220600160ff198254161790553391600080516020620042b48339815191528180a4600190565b5090565b6001600160a01b031660008181527f158bc8bfb8399f5bd40e56dc9d1e7fb1f50999d4cc633df36678b8b7e1de8a9a6020526040812054909190600080516020620042f48339815191529060ff16620008be57808352826020526040832082845260205260408320600160ff19825416179055600080516020620042b4833981519152339380a4600190565b505090565b6001600160a01b031660008181527ec508fdca453fc2eac33e5488220a715e9e3f0b560079f31b29bea4e995a7fa6020526040812054909190600080516020620042d48339815191529060ff16620008be57808352826020526040832082845260205260408320600160ff19825416179055600080516020620042b4833981519152339380a4600190565b6001600160a01b031660008181527fd16e8b4227c4f83219f7aebf9a1981c293c8d832d85fe6a5665d0322ec9b23166020526040812054909190600080516020620043348339815191529060ff16620008be57808352826020526040832082845260205260408320600160ff19825416179055600080516020620042b4833981519152339380a4600190565b9190600183016000908282528060205260408220541560001462000a61578454946801000000000000000086101562000a4d576001860180825586101562000a3957836040949596828552602085200155549382526020522055600190565b634e487b7160e01b83526032600452602483fd5b634e487b7160e01b83526041600452602483fd5b5092505056fe6080604052600436101561001257600080fd5b6000803560e01c8062125c331461240d57806301ffc9a71461236a5780630517c0f0146121b45780630841de90146120e45780630a49cbe91461201d57806322e18c9b14611eeb578063248a9ca314611ebf57806328a744bb14611e6c5780632f2ff15d14611e04578063317ac40b14611c4c57806336568abe14611c12578063438b12d114611a8b578063667c614c14611a6657806376b6d84f1461164057806378e9310d1461155f5780637ca548c6146115385780639010d07c146114f257806391d14854146114b7578063a092c45e14610b42578063a217fddf14610b26578063a8cae62c14610ad6578063aabf234514610aa6578063b607cbd4146109e0578063bc6038291461096f578063bf2adab11461078e578063c46b8248146106c0578063ca15c87314610696578063cfb9133a1461049d578063d547741f14610468578063d7bfc42c146103e4578063df8117d814610321578063e0dcf3be1461028e578063e9b20de2146101ed5763fa3e6da41461019257600080fd5b346101ea5760203660031901126101ea576004356101af336134d6565b6002548110156101d2576101c4602091613092565b90546040519160031b1c8152f35b6024906040519063b868a1a760e01b82526004820152fd5b80fd5b50346101ea5760208060031936011261028a576102866001604061020f612992565b94606085835161021e81612b2e565b838152015263ffffffff8096168152600c855220926102606040519461024386612b2e565b8681541686526102596040518095819301612f36565b0383612b49565b8084019182526040519485948286525116908401525160408084015260608301906129b6565b0390f35b5080fd5b50346101ea57806003193601126101ea576102a8336134d6565b604051600280548083529083526020808301937f405787fa12a823e0f2b7631cc41b3ba8828b3321ca811111fa75cd3aa3bb5ace92915b82821061030a57610286856102f681890382612b49565b604051918291602083526020830190612a7c565b8354865294850194600193840193909101906102df565b50346101ea5760203660031901126101ea5761033b612992565b6103436130fb565b61034c33613559565b7f00000000000000000000000000000000000000000000000000000000000000006001600160a01b0316908290823b1561028a57602463ffffffff91836040519586948593631bf022fb60e31b85521660048401525af180156103d9576103b1575080f35b6001600160401b0381116103c55760405280f35b634e487b7160e01b82526041600452602482fd5b6040513d84823e3d90fd5b50346101ea5760203660031901126101ea5760043561040233613559565b61040b8161349a565b1561045057808252600360205260408220805460ff1916600117905533907f3dc9557ab241d2052c731eb090d43879fe210afdfd194164c505a9222bc4c1898380a380f35b60249060405190630134adbb60e31b82526004820152fd5b50346101ea5761049961047a36612a36565b90808452836020526104946001604086200154339061359c565b613352565b5080f35b50346101ea5760403660031901126101ea576001600160401b039060043582811161028a576104d0903690600401612965565b9092602435906104de6130fb565b6104e733613559565b8211610682576104f8600654612c78565b601f811161061f575b508293601f8311600114610596578284956105599394959161058b575b508460011b906000198660031b1c1916176006555b82600755604051936060855261054b60608601612ea4565b918583036020870152612ce3565b9060408301527f9b72a3c00de304b7ce04efcc4d8e2469379337175f6a83a4093a4eb85c89e49333928030930390a380f35b90508101353861051e565b60068452601f198316947ff652222313e28459528d920b65115c16c04f3efc82aaedc97be59f3f377c0d3f908560205b8882106106075750508461055994959697106105ed575b5050600184811b01600655610533565b820135600019600387901b60f8161c1916905538806105dd565b806001849582949588013581550194019201906105c6565b600684527ff652222313e28459528d920b65115c16c04f3efc82aaedc97be59f3f377c0d3f601f840160051c81019160208510610678575b601f0160051c01905b81811061066d5750610501565b848155600101610660565b9091508190610657565b634e487b7160e01b83526041600452602483fd5b50346101ea5760203660031901126101ea5760406020916004358152600183522054604051908152f35b50346101ea5760203660031901126101ea576004356106de33613559565b6106e66130fb565b8015610776576106f58161349a565b61075e57600254600160401b8110156106825761073361071c826001859401600255613092565b819391549060031b91821b91600019901b19161790565b905533907f0d2f1f69730ee578b776ca98162a7387a23caaeb85961f3d487387a62756070e8380a380f35b60249060405190633329378760e01b82526004820152fd5b60249060405190632bb45c6160e11b82526004820152fd5b50346101ea5761079d36612ab0565b916107a66130fb565b7fe96936c5a4ccb559e93af90724d9deaac580b12f4b2c2a3e3f7e64e7abf7393080855260209085825260408620338752825260ff60408720541615610951575063ffffffff80921691821561093f57828652600b825280604087205416158061092d575b61091457841561090257828652600a8252600181604088205416018181116108ee5781169316928084036108ca57508185526009815260408520838652815260408520546108ac577fa297b9ea3172de112fb8133cb9ea82511087d3cb4c85bd3dba60707f89a3dfc590828652600a8152604086208463ffffffff19825416179055600981526040862084875281528460408720556040519485523394a480f35b5060449160405191632785fe3f60e11b835260048301526024820152fd5b60649391506040519263329bde8b60e11b8452600484015260248301526044820152fd5b634e487b7160e01b87526011600452602487fd5b60405163458917fd60e01b8152600490fd5b60405163891fa42d60e01b815260048101849052602490fd5b50600c8252806040872054161561080b565b604051633303523160e11b8152600490fd5b6044906040519063e2517d3f60e01b82523360048301526024820152fd5b50346101ea5760203660031901126101ea5763ffffffff61098e612992565b6109966130fb565b61099f33613559565b168063ffffffff19600854161760085560405190815233907f50e15e53157b02f3e503236e647b721c49065717784e9ba370145509bf3c966260203092a380f35b50346101ea57806003193601126101ea57604051908082600d5491610a0483612c78565b9283835260209460019186600182169182600014610a84575050600114610a48575b5050610a3492500383612b49565b6102866040519282849384528301906129b6565b90859250600d82528282205b858310610a6c575050610a3493508201013880610a26565b80548389018501528794508693909201918101610a54565b9250935050610a3494915060ff191682840152151560051b8201013880610a26565b50346101ea5760203660031901126101ea576020610ac56004356130c5565b60405190610ad281612a5c565b8152f35b50346101ea576020906040610aea36612ab0565b939163ffffffff8091168352600986528383209116825284522054908115159182610b1c575b50506040519015158152f35b1490503880610b10565b50346101ea57806003193601126101ea57602090604051908152f35b50346101ea5760403660031901126101ea576001600160401b03600435116101ea576040600435360360031901126101ea576024356001600160401b03811161028a57610b93903690600401612930565b610b9b6130fb565b610ba4336134d6565b610bb2600435600401612c35565b9063ffffffff82161561093f57610bc8826131ab565b63ffffffff82168452600c60205263ffffffff6040852054166114995763ffffffff82168452600b60205263ffffffff60408520541661147b576032811161145c57610c1581808561312e565b610c1e81612b81565b92610c2882612bb3565b90610c3283612b81565b92865b818110610f3f5750505063ffffffff83168552600c6020526040852063ffffffff610c64600435600401612c35565b1663ffffffff19825416178155610c85602460043501600435600401612c46565b906001600160401b038211610f2b57610ca16001840154612c78565b601f8111610ee7575b50879088601f8411600114610e69579360018463ffffffff9895610de79560209b9995610df99992610e5e575b5050600019600383901b1c191690821b179101555b610dd56040518881019089825288610d086004356004016129a5565b166040820152610d4881610d3a610d29602460043501600435600401612cb2565b604060608501526080840191612ce3565b03601f198101835282612b49565b51902098610d77610d63602460043501600435600401612c46565b919060405192604084526040840191612ce3565b8b8b8301527fe905c49c7a621db7020de7ea9a5055066f24102c64ea4ea01a018fb2b66819c53392808c8c16930390a3604051998a988998639fdf639f60e01b8a52166004890152602488015260a0604488015260a4870190612e0d565b85810360031901606487015290612e47565b83810360031901608485015290612a7c565b0381857f00000000000000000000000000000000000000000000000000000000000000006001600160a01b03165af180156103d957610e36575080f35b6104999060203d602011610e57575b610e4f8183612b49565b810190612dee565b503d610e45565b013590503880610cd7565b506001840189526020892091895b601f1985168110610ecf57509360018085610de79560209b9995610df99963ffffffff9c99601f19811610610eb5575b505050811b01910155610cec565b0135600019600384901b60f8161c19169055388080610ea7565b90926020600181928686013581550194019101610e77565b60018401895260208920601f840160051c810160208510610f24575b601f830160051c82018110610f19575050610caa565b8a8155600101610f03565b5080610f03565b634e487b7160e01b88526041600452602488fd5b610f4a818385612bfd565b63ffffffff610f5882612c35565b161561093f57610f6f610f6a82612c35565b6131ab565b63ffffffff871663ffffffff610f8483612c35565b161461143e5763ffffffff610f9882612c35565b168952600c60205263ffffffff60408a2054166114185763ffffffff610fbd82612c35565b168952600b60205263ffffffff60408a2054166113f257885b828110611349575063ffffffff610fec82612c35565b168952600b6020526040892063ffffffff61100683612c35565b1663ffffffff198254161781556110206020830183612c46565b906001600160401b03821161126c57819061103e6001850154612c78565b601f81116112f7575b508c90601f831160011461128b578d92611280575b50508160011b916000199060031b1c19161760018201555b6110816040830183612c46565b906001600160401b03821161126c5761109d6002840154612c78565b601f8111611222575b508b908c601f84116001146111af576001969594936002939092836111a4575b5050600019600383901b1c191690861b179101555b6110e481612c35565b63ffffffff6110f3848c612d65565b9116905261110e6111076040830183612c46565b3691612d79565b6111188388612d65565b526111238287612d65565b50604051602081019061113a81610d3a8585612d04565b5190209081611149848a612d65565b526000805160206137f783398151915261116282612c35565b9261118361119b6111766020860186612c46565b9290956040810190612c46565b60409491945194859463ffffffff339a169886612dbf565b0390a301610c35565b0135905038806110c6565b50600284018d5260208d20918d5b601f198516811061120a57509260029260019796959492889383601f198116106111f0575b505050811b019101556110db565b0135600019600384901b60f8161c191690553880806111e2565b909260206001819286860135815501940191016111bd565b600284018d5260208d20601f840160051c810160208510611265575b8e905b601f840160051c83018110611258575050506110a6565b6001918155018e90611241565b508061123e565b634e487b7160e01b8c52604160045260248cfd5b01359050388061105c565b600185018e5260208e208e9450915b601f19841685106112df576001945083601f198116106112c5575b505050811b016001820155611074565b0135600019600384901b60f8161c191690553880806112b5565b8181013583556020948501946001909301920161129a565b909150600184018d5260208d20601f840160051c810160208510611342575b84939291908f5b601f840160051c8301821061133457505050611047565b81558594506001018f61131d565b5080611316565b61136a61110761136083878998969c979d99612bfd565b6040810190612c46565b6020815191012061138161110760408b018b612c46565b602081519101201461139c5760010197919690929397610fd6565b63ffffffff836113ee8a836113be6113b383612c35565b926040810190612c46565b91909260405196879663170a65df60e11b8852166004870152166024850152606060448501526064840191612ce3565b0390fd5b6113fd602491612c35565b63ffffffff60405191632882452360e01b8352166004820152fd5b611423602491612c35565b63ffffffff60405191631fbaa3d160e01b8352166004820152fd5b6040516315c3d2af60e21b815263ffffffff88166004820152602490fd5b6044906040519063bb1cb70b60e01b8252600482015260326024820152fd5b604051632882452360e01b815263ffffffff83166004820152602490fd5b604051631fbaa3d160e01b815263ffffffff83166004820152602490fd5b50346101ea5760ff60406020926114cd36612a36565b9082528185528282206001600160a01b03909116825284522054604051911615158152f35b50346101ea5760403660031901126101ea5761151f602091600435815260018352604060243591206130ad565b905460405160039290921b1c6001600160a01b03168152f35b50346101ea57806003193601126101ea57611552336134d6565b6020600254604051908152f35b50346101ea5760403660031901126101ea576004359060248035611582336134d6565b60025480851161162757848103908111611613578082101561160b5750905b6115aa82612b81565b92805b8381106115ca576040516020808252819061028690820188612a7c565b8086018087116115f857906115e0600192613092565b90549060031b1c6115f18288612d65565b52016115ad565b5050634e487b7160e01b81526011600452fd5b9050906115a1565b634e487b7160e01b84526011600452602484fd5b60405163b868a1a760e01b815260048101869052602490fd5b50346101ea5760031960203682011261028a576001600160401b03908160043511611a62576060906004353603011261028a5761167b6130fb565b611684336134d6565b611692600435600401612c35565b9063ffffffff908183161561093f576116aa836131ab565b8183168452600b60205281604085205416611a48578183168452600c60205281604085205416611a2e578183168452600b6020526040842090826116f2600435600401612c35565b1663ffffffff19835416178255611713602460043501600435600401612c46565b90828211611a1a57819061172a6001860154612c78565b601f81116119c7575b508790601f831160011461195b578892611950575b50508160011b916000199060031b1c19161760018301555b611774604460043501600435600401612c46565b91821161193c576117886002840154612c78565b601f81116118f4575b508590601f83116001146118865791806002926020969594899261187b575b50508160011b916000199060031b1c1916179101555b604051828101906117e081610d3a60043560040185612d04565b519020926117f8602460043501600435600401612c46565b906000805160206137f783398151915261181c604460043501600435600401612c46565b906118338960405193849333988b8b169886612dbf565b0390a3610df961184d604460043501600435600401612c46565b604051968795869563b04ec46360e01b87521660048601526024850152606060448501526064840191612ce3565b0135905038806117b0565b6002840187526020872091601f198416885b8181106118dc57509260019285926020989796600296106118c2575b505050811b019101556117c6565b0135600019600384901b60f8161c191690553880806118b4565b91936020600181928787013581550195019201611898565b60028401875260208720601f840160051c81019160208510611932575b601f0160051c01905b8181106119275750611791565b87815560010161191a565b9091508190611911565b634e487b7160e01b86526041600452602486fd5b013590503880611748565b60018601895260208920899450915b601f19841685106119af576001945083601f19811610611995575b505050811b016001830155611760565b0135600019600384901b60f8161c19169055388080611985565b8181013583556020948501946001909301920161196a565b90915060018501885260208820601f840160051c81019160208510611a10575b90601f859493920160051c01905b818110611a025750611733565b8981558493506001016119f5565b90915081906119e7565b634e487b7160e01b87526041600452602487fd5b604051631fbaa3d160e01b81528284166004820152602490fd5b604051632882452360e01b81528284166004820152602490fd5b8280fd5b50346101ea57806003193601126101ea57611a8033613559565b611a8861303c565b80f35b50346101ea57806003193601126101ea5760405190611aa982612b13565b60608252806080602093828582015260606040820152826060820152015260405190611ad482612b13565b604051611aeb81611ae481612ea4565b0382612b49565b825260ff600554169083830191611b0181612a5c565b82526040519080600654611b1481612c78565b80855291600191808316908115611bf15750600114611bb7575b50505093611b408260a0960383612b49565b60408401918252611ba5600754936060860194855263ffffffff93611b8385600854169460808901958652604051998a99828b5251918a015260c08901906129b6565b9151611b8e81612a5c565b604088015251868203601f190160608801526129b6565b92516080850152511660a08301520390f35b969250600687528287205b828810611bde57505050611b40828260a0978201019296611b2e565b8054858901850152968301968101611bc2565b60ff1916868a0152505050151560051b820185019050611b408260a0611b2e565b50346101ea57611c2136612a36565b336001600160a01b03821603611c3a5761049991613352565b60405163334bd91960e11b8152600490fd5b50346101ea57611c5b366129f6565b611c669291926130fb565b611c6f336134d6565b8015611df2576032811161145c57611c888180856132f4565b63ffffffff9283831692838652602094600c86528060408820541615611dd9578284928792895b858110611d78575050611cd6604051968793849363317ac40b60e01b85526004850161301f565b0381897f00000000000000000000000000000000000000000000000000000000000000006001600160a01b03165af1928315611d6d577feebeab3925f09eac306f7b8d9b087762c8c677ab1625c8fcc9cc59b2f6f7715793611d50575b50611d4a6040519283928784523397840191612fdc565b0390a380f35b611d6690863d8811610e5757610e4f8183612b49565b5038611d33565b6040513d88823e3d90fd5b9281945083611d91929396611d8c92612fcc565b612c35565b168852600b87528160408920541615611db257600101849287928592611caf565b90611dc3611d8c6024938787612fcc565b60405163891fa42d60e01b815291166004820152fd5b60405163891fa42d60e01b815260048101869052602490fd5b60405163ad6d482f60e01b8152600490fd5b50346101ea57611e1336612a36565b611e1b6130fb565b81835282602052611e346001604085200154339061359c565b611e3e81836135cd565b611e46578280f35b908252600160205260408220611e65916001600160a01b0316906136c0565b5038808280f35b50346101ea5760403660031901126101ea57611e86612992565b6024359063ffffffff90818316809303611ebb5791602093916040931682526009845282822090825283522054604051908152f35b8380fd5b50346101ea5760203660031901126101ea57600160406020926004358152808452200154604051908152f35b50346101ea57611efa366129f6565b611f059291926130fb565b611f0e336134d6565b8015611df2576032811161145c57611f278180856132f4565b63ffffffff9283831692838652602094600c86528060408820541615611dd9578284928792895b858110611fe8575050611f7560405196879384936322e18c9b60e01b85526004850161301f565b0381897f00000000000000000000000000000000000000000000000000000000000000006001600160a01b03165af1928315611d6d577f0f34b5953f694fc2cfef1a9d94237a03e497a676e14bdee9eee1a6676b085a7293611d505750611d4a6040519283928784523397840191612fdc565b9281945083611ffc929396611d8c92612fcc565b168852600b87528160408920541615611db257600101849287928592611f4e565b50346101ea57806003193601126101ea577f9b9e9fdd3e5214852b0c88d0408a8ee24aacdaa9e77374c4a43858cd647b787d808252816020526040822033835260205260ff60408320541615610951575060055460ff811661207e81612a5c565b600281036120c4575060019060ff1916176005556040516001815233907f68f987872d8da1b5f85161f5dabadb9babe1df6dca289f5d9d2fcf717f155b4560203092a380f35b604051631c5939e160e01b81526024916120dd81612a5c565b6004820152fd5b50346101ea5760208060031936011261028a5761028660026121a16040612109612992565b95606082805161211881612ae2565b8381528289820152015263ffffffff8097168152600b8652206040519461213e86612ae2565b868254168652612179604051926121638461215c8160018501612f36565b0385612b49565b82880193845261215c6040518097819301612f36565b60408601938452604051968796828852511690860152516060604086015260808501906129b6565b9051838203601f190160608501526129b6565b50346101ea5760208060031936011261028a576001600160401b0390600435828111611ebb576121e8903690600401612965565b926121f16130fb565b6121fa33613559565b83116123565761220b600d54612c78565b601f8111612312575b508284601f82116001146122855791611d4a917f95ce5f57125f9407f8b8e5ba62c61876cc53907a9a5a4a274f1aaed29d94207c93879161227a575b508560011b906000198760031b1c191617600d555b60405191829185835233963096840191612ce3565b905081013538612250565b600d8652838620915084601f198116875b868282106122f957505091611d4a93917f95ce5f57125f9407f8b8e5ba62c61876cc53907a9a5a4a274f1aaed29d94207c9593106122df575b5050600185811b01600d55612265565b820135600019600388901b60f8161c1916905538806122cf565b8685013586556001909501949384019388935001612296565b600d8552828520601f850160051c81019184861061234c575b601f0160051c01905b8181106123415750612214565b858155600101612334565b909150819061232b565b634e487b7160e01b84526041600452602484fd5b50346101ea5760203660031901126101ea5760043563ffffffff60e01b811680910361028a57602090632bef2c7d60e01b81149081156123fc575b81156123b7575b506040519015158152f35b635a05180f60e01b8114915081156123d1575b50826123ac565b637965db0b60e01b8114915081156123eb575b50826123ca565b6301ffc9a760e01b149050826123e4565b630a7c582f60e41b811491506123a5565b50346101ea5760203660031901126101ea576004356001600160401b03811161028a5761243e903690600401612930565b6124466130fb565b61244f336134d6565b8015611df2576032811161145c5761246881808461312e565b61247181612b81565b9061247b81612bb3565b9261248582612b81565b91855b8181106124e657505050602091610df96124c2926124d460405196879586956311e7be5f60e31b8752606060048801526064870190612e0d565b85810360031901602487015290612e47565b83810360031901604485015290612a7c565b6124f1818385612bfd565b6124fa81612c35565b9063ffffffff8083161561093f57612511836131ab565b8083168a52600b806020528160408c205416612916578184168b52600c6020528160408c2054166128fc578184168b5260205260408a208161255284612c35565b1663ffffffff1982541617815561256c6020840184612c46565b906001600160401b03821161281f578c829161258b6001860154612c78565b601f81116128aa575b5081601f841160011461283e5792612833575b50508160011b916000199060031b1c19161760018201555b6125cc6040840184612c46565b906001600160401b03821161281f578a838b938f9998979695938f9460026125f5910154612c78565b601f81116127a1575b508a601f83116001146126e7576126c2966126a18c8a9860019f6111078f988f909b6000805160206137f78339815191529f9b60028e6126d39f612691976126a79e8b9e926126dc575b5050600182901b916000199060031b1c1916179101555b61268686604051602081019061267981610d3a8885612d04565b5190209d8e9d1692612d65565b526040810190612c46565b61269b8383612d65565b52612d65565b50612d65565b526126b56020870187612c46565b9490966040810190612c46565b90604051958695339a169886612dbf565b0390a301612488565b013590503880612648565b9192939a60028501835260208320925b601f198516811061277157506126c2966126a18c8a9860019f60018f988f90926000805160206137f78339815191529f9b9c6002611107946126d39f612691976126a79e8b9e83601f19811610612757575b505050811b0191015561265f565b0135600019600384901b60f8161c19169055388080612749565b9396509450929596979899506020600181928686013581550194019101928d9998979695928f94928e96936126f7565b935093509350939495969760209060028601815220601f840160051c810160208510612818575b938f999897969591938f94938f948f975b601f830160051c820181106127ef5750506125fe565b929650939798999a9b9094506001929650815501938f999897969591938f94938f948f976127d9565b50806127c8565b634e487b7160e01b8d52604160045260248dfd5b0135905038806125a7565b60018601815260208120909450915b601f1984168510612892576001945083601f19811610612878575b505050811b0160018201556125bf565b0135600019600384901b60f8161c19169055388080612868565b8181013583556020948501946001909301920161284d565b9091925060018501835260208320601f850160051c8101602086106128f5575b9085949392915b601f830160051c820181106128e7575050612594565b8481558695506001016128d1565b50806128ca565b604051631fbaa3d160e01b81528285166004820152602490fd5b604051632882452360e01b81528285166004820152602490fd5b9181601f84011215612960578235916001600160401b038311612960576020808501948460051b01011161296057565b600080fd5b9181601f84011215612960578235916001600160401b038311612960576020838186019501011161296057565b6004359063ffffffff8216820361296057565b359063ffffffff8216820361296057565b919082519283825260005b8481106129e2575050826000602080949584010152601f8019910116010190565b6020818301810151848301820152016129c1565b9060406003198301126129605760043563ffffffff811681036129605791602435906001600160401b03821161296057612a3291600401612930565b9091565b604090600319011261296057600435906024356001600160a01b03811681036129605790565b60031115612a6657565b634e487b7160e01b600052602160045260246000fd5b90815180825260208080930193019160005b828110612a9c575050505090565b835185529381019392810192600101612a8e565b60609060031901126129605763ffffffff90600435828116810361296057916024359081168103612960579060443590565b606081019081106001600160401b03821117612afd57604052565b634e487b7160e01b600052604160045260246000fd5b60a081019081106001600160401b03821117612afd57604052565b604081019081106001600160401b03821117612afd57604052565b90601f801991011681019081106001600160401b03821117612afd57604052565b6001600160401b038111612afd5760051b60200190565b90612b8b82612b6a565b612b986040519182612b49565b8281528092612ba9601f1991612b6a565b0190602036910137565b90612bbd82612b6a565b612bca6040519182612b49565b8281528092612bdb601f1991612b6a565b019060005b828110612bec57505050565b806060602080938501015201612be0565b9190811015612c1f5760051b81013590605e1981360301821215612960570190565b634e487b7160e01b600052603260045260246000fd5b3563ffffffff811681036129605790565b903590601e198136030182121561296057018035906001600160401b0382116129605760200191813603831361296057565b90600182811c92168015612ca8575b6020831014612c9257565b634e487b7160e01b600052602260045260246000fd5b91607f1691612c87565b9035601e19823603018112156129605701602081359101916001600160401b03821161296057813603831361296057565b908060209392818452848401376000828201840152601f01601f1916010190565b90612d62916020815263ffffffff612d1b836129a5565b166020820152612d50612d45612d346020850185612cb2565b606060408601526080850191612ce3565b926040810190612cb2565b916060601f1982860301910152612ce3565b90565b8051821015612c1f5760209160051b010190565b9291926001600160401b038211612afd5760405191612da2601f8201601f191660200184612b49565b829481845281830111612960578281602093846000960137010152565b959493612ddb60409492612de99460608a5260608a0191612ce3565b918783036020890152612ce3565b930152565b9081602091031261296057516001600160401b03811681036129605790565b90815180825260208080930193019160005b828110612e2d575050505090565b835163ffffffff1685529381019392810192600101612e1f565b90808251908181526020809101926020808460051b8301019501936000915b848310612e765750505050505090565b9091929394958480612e94600193601f198682030187528a516129b6565b9801930193019194939290612e66565b60045460009291612eb482612c78565b90818152602092600190600181169081600014612f195750600114612eda575b50505050565b929394509060046000528360002092846000945b838610612f05575050505001019038808080612ed4565b805485870183015294019385908201612eee565b60ff191685840152505090151560051b0101915038808080612ed4565b805460009392612f4582612c78565b91828252602093600191600181169081600014612fad5750600114612f6c575b5050505050565b90939495506000929192528360002092846000945b838610612f9957505050500101903880808080612f65565b805485870183015294019385908201612f81565b60ff19168685015250505090151560051b010191503880808080612f65565b9190811015612c1f5760051b0190565b91908082526020809201929160005b828110612ff9575050505090565b90919293828060019263ffffffff613010896129a5565b16815201950193929101612feb565b60409063ffffffff612d6295931681528160208201520191612fdc565b600554600260ff821661304e81612a5c565b1461308f5760029060ff1916176005556040516002815233907f68f987872d8da1b5f85161f5dabadb9babe1df6dca289f5d9d2fcf717f155b4560203092a3565b50565b600254811015612c1f57600260005260206000200190600090565b8054821015612c1f5760005260206000200190600090565b6130ce8161349a565b156130f557600052600360205260ff604060002054166000146130f057600290565b600190565b50600090565b60ff6005541661310a81612a5c565b600181036131155750565b6040516391b7a97360e01b81526024916120dd81612a5c565b919060009060005b838110613144575050505050565b63ffffffff80613158611d8c84868a612bfd565b1690811561093f57845b83811061317457505050600101613136565b8282613184611d8c84898d612bfd565b161461319257600101613162565b60405163b115867b60e01b815260048101849052602490fd5b6040516373a0169560e11b815263ffffffff909116600480830182905260249290919060208185817f00000000000000000000000000000000000000000000000000000000000000006001600160a01b03165afa9081156132e8576000916132ad575b5060058110158061328c576002821480156132a0575b81811561327d575b50613268576132545760010361324157505050565b60405163418c05d760e11b815291820152fd5b83602184634e487b7160e01b600052526000fd5b505060405163091fa4d160e01b815291820152fd5b905061328c578382148161322c565b84602185634e487b7160e01b600052526000fd5b5050600060038214613224565b6020813d6020116132e0575b816132c660209383612b49565b8101031261028a57519060058210156101ea57503861320e565b3d91506132b9565b6040513d6000823e3d90fd5b9190916000805b838110613309575050505050565b613317611d8c828786612fcc565b63ffffffff90811690835b838110613334575050506001016132fb565b8282613344611d8c848c8b612fcc565b161461319257600101613322565b801580613470575b80613457575b613436577f9b9e9fdd3e5214852b0c88d0408a8ee24aacdaa9e77374c4a43858cd647b787d81148061340c575b806133f3575b6133d2576133a1828261364b565b91826133ac57505090565b6000918252600160205260409091206133ce916001600160a01b03169061371a565b5090565b604051638b89546560e01b81526001600160a01b0383166004820152602490fd5b5080600052600160205260016040600020541115613393565b506000818152602081815260408083206001600160a01b038616845290915290205460ff1661338d565b604051631d764a5960e21b81526001600160a01b0383166004820152602490fd5b5080600052600160205260016040600020541115613360565b506000818152602081815260408083206001600160a01b038616845290915290205460ff1661335a565b6002549060005b8281106134b057505050600090565b816134ba82613092565b90549060031b1c146134ce576001016134a1565b505050600190565b6001600160a01b031660008181527f158bc8bfb8399f5bd40e56dc9d1e7fb1f50999d4cc633df36678b8b7e1de8a9a60205260409020547f9715bba38d6b2b521dc14f3778a63487aefa916e5adf27d24b395e9e13d7dabc9060ff161561353b575050565b604492506040519163e2517d3f60e01b835260048301526024820152fd5b6001600160a01b031660008181527fad3228b676f7d3cd4284a5443f17f1962b36e491b30a40b2405849e597ba5fb5602052604081205460ff161561353b575050565b80600052600060205260406000209160018060a01b0316918260005260205260ff604060002054161561353b575050565b9060009180835282602052604083209160018060a01b03169182845260205260ff6040842054161560001461364657808352826020526040832082845260205260408320600160ff198254161790557f2f8788117e7eff1d82e926ec794901d17c78024a50270940304540a733656f0d339380a4600190565b505090565b9060009180835282602052604083209160018060a01b03169182845260205260ff6040842054166000146136465780835282602052604083208284526020526040832060ff1981541690557ff6391f5c32d9c69d2a47ea670b442974b53935d1edc7fd64eb21e047a839171b339380a4600190565b9190600183016000908282528060205260408220541560001461371457845494600160401b861015610682578361370461071c886001604098999a018555846130ad565b9055549382526020522055600190565b50925050565b906001820190600092818452826020526040842054908115156000146137ef57600019918083018181116108ee578254908482019182116137db578181036137a6575b505050805480156137925782019161377583836130ad565b909182549160031b1b191690555582526020526040812055600190565b634e487b7160e01b86526031600452602486fd5b6137c66137b661071c93866130ad565b90549060031b1c928392866130ad565b9055865284602052604086205538808061375d565b634e487b7160e01b88526011600452602488fd5b505050509056fef085998ad3c47c70279b715d569078fd7c919ddf31fe4f8f54deddb22f412440a2646970667358221220bcd4a5bf488e131169ec8d0a7b27b1fef5088aa43aa4d7169a084d5c00eb4e1764736f6c634300081800332f8788117e7eff1d82e926ec794901d17c78024a50270940304540a733656f0de96936c5a4ccb559e93af90724d9deaac580b12f4b2c2a3e3f7e64e7abf739309715bba38d6b2b521dc14f3778a63487aefa916e5adf27d24b395e9e13d7dabcf652222313e28459528d920b65115c16c04f3efc82aaedc97be59f3f377c0d3f9b9e9fdd3e5214852b0c88d0408a8ee24aacdaa9e77374c4a43858cd647b787d",
}

// ClueOrganisationABI is the input ABI used to generate the binding from.
// Deprecated: Use ClueOrganisationMetaData.ABI instead.
var ClueOrganisationABI = ClueOrganisationMetaData.ABI

// ClueOrganisationBin is the compiled bytecode used for deploying new contracts.
// Deprecated: Use ClueOrganisationMetaData.Bin instead.
var ClueOrganisationBin = ClueOrganisationMetaData.Bin

// DeployClueOrganisation deploys a new Ethereum contract, binding an instance of ClueOrganisation to it.
func DeployClueOrganisation(auth *bind.TransactOpts, backend bind.ContractBackend, initialOwner common.Address, treasury common.Address, name string, website string, emailHash [32]byte, signer [32]byte) (common.Address, *types.Transaction, *ClueOrganisation, error) {
	parsed, err := ClueOrganisationMetaData.GetAbi()
	if err != nil {
		return common.Address{}, nil, nil, err
	}
	if parsed == nil {
		return common.Address{}, nil, nil, errors.New("GetABI returned nil")
	}

	address, tx, contract, err := bind.DeployContract(auth, *parsed, common.FromHex(ClueOrganisationBin), backend, initialOwner, treasury, name, website, emailHash, signer)
	if err != nil {
		return common.Address{}, nil, nil, err
	}
	return address, tx, &ClueOrganisation{ClueOrganisationCaller: ClueOrganisationCaller{contract: contract}, ClueOrganisationTransactor: ClueOrganisationTransactor{contract: contract}, ClueOrganisationFilterer: ClueOrganisationFilterer{contract: contract}}, nil
}

// ClueOrganisation is an auto generated Go binding around an Ethereum contract.
type ClueOrganisation struct {
	ClueOrganisationCaller     // Read-only binding to the contract
	ClueOrganisationTransactor // Write-only binding to the contract
	ClueOrganisationFilterer   // Log filterer for contract events
}

// ClueOrganisationCaller is an auto generated read-only Go binding around an Ethereum contract.
type ClueOrganisationCaller struct {
	contract *bind.BoundContract // Generic contract wrapper for the low level calls
}

// ClueOrganisationTransactor is an auto generated write-only Go binding around an Ethereum contract.
type ClueOrganisationTransactor struct {
	contract *bind.BoundContract // Generic contract wrapper for the low level calls
}

// ClueOrganisationFilterer is an auto generated log filtering Go binding around an Ethereum contract events.
type ClueOrganisationFilterer struct {
	contract *bind.BoundContract // Generic contract wrapper for the low level calls
}

// ClueOrganisationSession is an auto generated Go binding around an Ethereum contract,
// with pre-set call and transact options.
type ClueOrganisationSession struct {
	Contract     *ClueOrganisation // Generic contract binding to set the session for
	CallOpts     bind.CallOpts     // Call options to use throughout this session
	TransactOpts bind.TransactOpts // Transaction auth options to use throughout this session
}

// ClueOrganisationCallerSession is an auto generated read-only Go binding around an Ethereum contract,
// with pre-set call options.
type ClueOrganisationCallerSession struct {
	Contract *ClueOrganisationCaller // Generic contract caller binding to set the session for
	CallOpts bind.CallOpts           // Call options to use throughout this session
}

// ClueOrganisationTransactorSession is an auto generated write-only Go binding around an Ethereum contract,
// with pre-set transact options.
type ClueOrganisationTransactorSession struct {
	Contract     *ClueOrganisationTransactor // Generic contract transactor binding to set the session for
	TransactOpts bind.TransactOpts           // Transaction auth options to use throughout this session
}

// ClueOrganisationRaw is an auto generated low-level Go binding around an Ethereum contract.
type ClueOrganisationRaw struct {
	Contract *ClueOrganisation // Generic contract binding to access the raw methods on
}

// ClueOrganisationCallerRaw is an auto generated low-level read-only Go binding around an Ethereum contract.
type ClueOrganisationCallerRaw struct {
	Contract *ClueOrganisationCaller // Generic read-only contract binding to access the raw methods on
}

// ClueOrganisationTransactorRaw is an auto generated low-level write-only Go binding around an Ethereum contract.
type ClueOrganisationTransactorRaw struct {
	Contract *ClueOrganisationTransactor // Generic write-only contract binding to access the raw methods on
}

// NewClueOrganisation creates a new instance of ClueOrganisation, bound to a specific deployed contract.
func NewClueOrganisation(address common.Address, backend bind.ContractBackend) (*ClueOrganisation, error) {
	contract, err := bindClueOrganisation(address, backend, backend, backend)
	if err != nil {
		return nil, err
	}
	return &ClueOrganisation{ClueOrganisationCaller: ClueOrganisationCaller{contract: contract}, ClueOrganisationTransactor: ClueOrganisationTransactor{contract: contract}, ClueOrganisationFilterer: ClueOrganisationFilterer{contract: contract}}, nil
}

// NewClueOrganisationCaller creates a new read-only instance of ClueOrganisation, bound to a specific deployed contract.
func NewClueOrganisationCaller(address common.Address, caller bind.ContractCaller) (*ClueOrganisationCaller, error) {
	contract, err := bindClueOrganisation(address, caller, nil, nil)
	if err != nil {
		return nil, err
	}
	return &ClueOrganisationCaller{contract: contract}, nil
}

// NewClueOrganisationTransactor creates a new write-only instance of ClueOrganisation, bound to a specific deployed contract.
func NewClueOrganisationTransactor(address common.Address, transactor bind.ContractTransactor) (*ClueOrganisationTransactor, error) {
	contract, err := bindClueOrganisation(address, nil, transactor, nil)
	if err != nil {
		return nil, err
	}
	return &ClueOrganisationTransactor{contract: contract}, nil
}

// NewClueOrganisationFilterer creates a new log filterer instance of ClueOrganisation, bound to a specific deployed contract.
func NewClueOrganisationFilterer(address common.Address, filterer bind.ContractFilterer) (*ClueOrganisationFilterer, error) {
	contract, err := bindClueOrganisation(address, nil, nil, filterer)
	if err != nil {
		return nil, err
	}
	return &ClueOrganisationFilterer{contract: contract}, nil
}

// bindClueOrganisation binds a generic wrapper to an already deployed contract.
func bindClueOrganisation(address common.Address, caller bind.ContractCaller, transactor bind.ContractTransactor, filterer bind.ContractFilterer) (*bind.BoundContract, error) {
	parsed, err := ClueOrganisationMetaData.GetAbi()
	if err != nil {
		return nil, err
	}
	return bind.NewBoundContract(address, *parsed, caller, transactor, filterer), nil
}

// Call invokes the (constant) contract method with params as input values and
// sets the output to result. The result type might be a single field for simple
// returns, a slice of interfaces for anonymous returns and a struct for named
// returns.
func (_ClueOrganisation *ClueOrganisationRaw) Call(opts *bind.CallOpts, result *[]interface{}, method string, params ...interface{}) error {
	return _ClueOrganisation.Contract.ClueOrganisationCaller.contract.Call(opts, result, method, params...)
}

// Transfer initiates a plain transaction to move funds to the contract, calling
// its default method if one is available.
func (_ClueOrganisation *ClueOrganisationRaw) Transfer(opts *bind.TransactOpts) (*types.Transaction, error) {
	return _ClueOrganisation.Contract.ClueOrganisationTransactor.contract.Transfer(opts)
}

// Transact invokes the (paid) contract method with params as input values.
func (_ClueOrganisation *ClueOrganisationRaw) Transact(opts *bind.TransactOpts, method string, params ...interface{}) (*types.Transaction, error) {
	return _ClueOrganisation.Contract.ClueOrganisationTransactor.contract.Transact(opts, method, params...)
}

// Call invokes the (constant) contract method with params as input values and
// sets the output to result. The result type might be a single field for simple
// returns, a slice of interfaces for anonymous returns and a struct for named
// returns.
func (_ClueOrganisation *ClueOrganisationCallerRaw) Call(opts *bind.CallOpts, result *[]interface{}, method string, params ...interface{}) error {
	return _ClueOrganisation.Contract.contract.Call(opts, result, method, params...)
}

// Transfer initiates a plain transaction to move funds to the contract, calling
// its default method if one is available.
func (_ClueOrganisation *ClueOrganisationTransactorRaw) Transfer(opts *bind.TransactOpts) (*types.Transaction, error) {
	return _ClueOrganisation.Contract.contract.Transfer(opts)
}

// Transact invokes the (paid) contract method with params as input values.
func (_ClueOrganisation *ClueOrganisationTransactorRaw) Transact(opts *bind.TransactOpts, method string, params ...interface{}) (*types.Transaction, error) {
	return _ClueOrganisation.Contract.contract.Transact(opts, method, params...)
}

// DEFAULTADMINROLE is a free data retrieval call binding the contract method 0xa217fddf.
//
// Solidity: function DEFAULT_ADMIN_ROLE() view returns(bytes32)
func (_ClueOrganisation *ClueOrganisationCaller) DEFAULTADMINROLE(opts *bind.CallOpts) ([32]byte, error) {
	var out []interface{}
	err := _ClueOrganisation.contract.Call(opts, &out, "DEFAULT_ADMIN_ROLE")

	if err != nil {
		return *new([32]byte), err
	}

	out0 := *abi.ConvertType(out[0], new([32]byte)).(*[32]byte)

	return out0, err

}

// DEFAULTADMINROLE is a free data retrieval call binding the contract method 0xa217fddf.
//
// Solidity: function DEFAULT_ADMIN_ROLE() view returns(bytes32)
func (_ClueOrganisation *ClueOrganisationSession) DEFAULTADMINROLE() ([32]byte, error) {
	return _ClueOrganisation.Contract.DEFAULTADMINROLE(&_ClueOrganisation.CallOpts)
}

// DEFAULTADMINROLE is a free data retrieval call binding the contract method 0xa217fddf.
//
// Solidity: function DEFAULT_ADMIN_ROLE() view returns(bytes32)
func (_ClueOrganisation *ClueOrganisationCallerSession) DEFAULTADMINROLE() ([32]byte, error) {
	return _ClueOrganisation.Contract.DEFAULTADMINROLE(&_ClueOrganisation.CallOpts)
}

// GetRoleAdmin is a free data retrieval call binding the contract method 0x248a9ca3.
//
// Solidity: function getRoleAdmin(bytes32 role) view returns(bytes32)
func (_ClueOrganisation *ClueOrganisationCaller) GetRoleAdmin(opts *bind.CallOpts, role [32]byte) ([32]byte, error) {
	var out []interface{}
	err := _ClueOrganisation.contract.Call(opts, &out, "getRoleAdmin", role)

	if err != nil {
		return *new([32]byte), err
	}

	out0 := *abi.ConvertType(out[0], new([32]byte)).(*[32]byte)

	return out0, err

}

// GetRoleAdmin is a free data retrieval call binding the contract method 0x248a9ca3.
//
// Solidity: function getRoleAdmin(bytes32 role) view returns(bytes32)
func (_ClueOrganisation *ClueOrganisationSession) GetRoleAdmin(role [32]byte) ([32]byte, error) {
	return _ClueOrganisation.Contract.GetRoleAdmin(&_ClueOrganisation.CallOpts, role)
}

// GetRoleAdmin is a free data retrieval call binding the contract method 0x248a9ca3.
//
// Solidity: function getRoleAdmin(bytes32 role) view returns(bytes32)
func (_ClueOrganisation *ClueOrganisationCallerSession) GetRoleAdmin(role [32]byte) ([32]byte, error) {
	return _ClueOrganisation.Contract.GetRoleAdmin(&_ClueOrganisation.CallOpts, role)
}

// GetRoleMember is a free data retrieval call binding the contract method 0x9010d07c.
//
// Solidity: function getRoleMember(bytes32 role, uint256 index) view returns(address)
func (_ClueOrganisation *ClueOrganisationCaller) GetRoleMember(opts *bind.CallOpts, role [32]byte, index *big.Int) (common.Address, error) {
	var out []interface{}
	err := _ClueOrganisation.contract.Call(opts, &out, "getRoleMember", role, index)

	if err != nil {
		return *new(common.Address), err
	}

	out0 := *abi.ConvertType(out[0], new(common.Address)).(*common.Address)

	return out0, err

}

// GetRoleMember is a free data retrieval call binding the contract method 0x9010d07c.
//
// Solidity: function getRoleMember(bytes32 role, uint256 index) view returns(address)
func (_ClueOrganisation *ClueOrganisationSession) GetRoleMember(role [32]byte, index *big.Int) (common.Address, error) {
	return _ClueOrganisation.Contract.GetRoleMember(&_ClueOrganisation.CallOpts, role, index)
}

// GetRoleMember is a free data retrieval call binding the contract method 0x9010d07c.
//
// Solidity: function getRoleMember(bytes32 role, uint256 index) view returns(address)
func (_ClueOrganisation *ClueOrganisationCallerSession) GetRoleMember(role [32]byte, index *big.Int) (common.Address, error) {
	return _ClueOrganisation.Contract.GetRoleMember(&_ClueOrganisation.CallOpts, role, index)
}

// GetRoleMemberCount is a free data retrieval call binding the contract method 0xca15c873.
//
// Solidity: function getRoleMemberCount(bytes32 role) view returns(uint256)
func (_ClueOrganisation *ClueOrganisationCaller) GetRoleMemberCount(opts *bind.CallOpts, role [32]byte) (*big.Int, error) {
	var out []interface{}
	err := _ClueOrganisation.contract.Call(opts, &out, "getRoleMemberCount", role)

	if err != nil {
		return *new(*big.Int), err
	}

	out0 := *abi.ConvertType(out[0], new(*big.Int)).(**big.Int)

	return out0, err

}

// GetRoleMemberCount is a free data retrieval call binding the contract method 0xca15c873.
//
// Solidity: function getRoleMemberCount(bytes32 role) view returns(uint256)
func (_ClueOrganisation *ClueOrganisationSession) GetRoleMemberCount(role [32]byte) (*big.Int, error) {
	return _ClueOrganisation.Contract.GetRoleMemberCount(&_ClueOrganisation.CallOpts, role)
}

// GetRoleMemberCount is a free data retrieval call binding the contract method 0xca15c873.
//
// Solidity: function getRoleMemberCount(bytes32 role) view returns(uint256)
func (_ClueOrganisation *ClueOrganisationCallerSession) GetRoleMemberCount(role [32]byte) (*big.Int, error) {
	return _ClueOrganisation.Contract.GetRoleMemberCount(&_ClueOrganisation.CallOpts, role)
}

// HasRole is a free data retrieval call binding the contract method 0x91d14854.
//
// Solidity: function hasRole(bytes32 role, address account) view returns(bool)
func (_ClueOrganisation *ClueOrganisationCaller) HasRole(opts *bind.CallOpts, role [32]byte, account common.Address) (bool, error) {
	var out []interface{}
	err := _ClueOrganisation.contract.Call(opts, &out, "hasRole", role, account)

	if err != nil {
		return *new(bool), err
	}

	out0 := *abi.ConvertType(out[0], new(bool)).(*bool)

	return out0, err

}

// HasRole is a free data retrieval call binding the contract method 0x91d14854.
//
// Solidity: function hasRole(bytes32 role, address account) view returns(bool)
func (_ClueOrganisation *ClueOrganisationSession) HasRole(role [32]byte, account common.Address) (bool, error) {
	return _ClueOrganisation.Contract.HasRole(&_ClueOrganisation.CallOpts, role, account)
}

// HasRole is a free data retrieval call binding the contract method 0x91d14854.
//
// Solidity: function hasRole(bytes32 role, address account) view returns(bool)
func (_ClueOrganisation *ClueOrganisationCallerSession) HasRole(role [32]byte, account common.Address) (bool, error) {
	return _ClueOrganisation.Contract.HasRole(&_ClueOrganisation.CallOpts, role, account)
}

// HashedUploadOf is a free data retrieval call binding the contract method 0x28a744bb.
//
// Solidity: function hashedUploadOf(uint32 code, uint32 version) view returns(bytes32)
func (_ClueOrganisation *ClueOrganisationCaller) HashedUploadOf(opts *bind.CallOpts, code uint32, version uint32) ([32]byte, error) {
	var out []interface{}
	err := _ClueOrganisation.contract.Call(opts, &out, "hashedUploadOf", code, version)

	if err != nil {
		return *new([32]byte), err
	}

	out0 := *abi.ConvertType(out[0], new([32]byte)).(*[32]byte)

	return out0, err

}

// HashedUploadOf is a free data retrieval call binding the contract method 0x28a744bb.
//
// Solidity: function hashedUploadOf(uint32 code, uint32 version) view returns(bytes32)
func (_ClueOrganisation *ClueOrganisationSession) HashedUploadOf(code uint32, version uint32) ([32]byte, error) {
	return _ClueOrganisation.Contract.HashedUploadOf(&_ClueOrganisation.CallOpts, code, version)
}

// HashedUploadOf is a free data retrieval call binding the contract method 0x28a744bb.
//
// Solidity: function hashedUploadOf(uint32 code, uint32 version) view returns(bytes32)
func (_ClueOrganisation *ClueOrganisationCallerSession) HashedUploadOf(code uint32, version uint32) ([32]byte, error) {
	return _ClueOrganisation.Contract.HashedUploadOf(&_ClueOrganisation.CallOpts, code, version)
}

// Organisation is a free data retrieval call binding the contract method 0x438b12d1.
//
// Solidity: function organisation() view returns((string,uint8,string,bytes32,uint32))
func (_ClueOrganisation *ClueOrganisationCaller) Organisation(opts *bind.CallOpts) (IClueOrganisationOrganisation, error) {
	var out []interface{}
	err := _ClueOrganisation.contract.Call(opts, &out, "organisation")

	if err != nil {
		return *new(IClueOrganisationOrganisation), err
	}

	out0 := *abi.ConvertType(out[0], new(IClueOrganisationOrganisation)).(*IClueOrganisationOrganisation)

	return out0, err

}

// Organisation is a free data retrieval call binding the contract method 0x438b12d1.
//
// Solidity: function organisation() view returns((string,uint8,string,bytes32,uint32))
func (_ClueOrganisation *ClueOrganisationSession) Organisation() (IClueOrganisationOrganisation, error) {
	return _ClueOrganisation.Contract.Organisation(&_ClueOrganisation.CallOpts)
}

// Organisation is a free data retrieval call binding the contract method 0x438b12d1.
//
// Solidity: function organisation() view returns((string,uint8,string,bytes32,uint32))
func (_ClueOrganisation *ClueOrganisationCallerSession) Organisation() (IClueOrganisationOrganisation, error) {
	return _ClueOrganisation.Contract.Organisation(&_ClueOrganisation.CallOpts)
}

// RouteOf is a free data retrieval call binding the contract method 0xe9b20de2.
//
// Solidity: function routeOf(uint32 code) view returns((uint32,string))
func (_ClueOrganisation *ClueOrganisationCaller) RouteOf(opts *bind.CallOpts, code uint32) (IClueOrganisationRoute, error) {
	var out []interface{}
	err := _ClueOrganisation.contract.Call(opts, &out, "routeOf", code)

	if err != nil {
		return *new(IClueOrganisationRoute), err
	}

	out0 := *abi.ConvertType(out[0], new(IClueOrganisationRoute)).(*IClueOrganisationRoute)

	return out0, err

}

// RouteOf is a free data retrieval call binding the contract method 0xe9b20de2.
//
// Solidity: function routeOf(uint32 code) view returns((uint32,string))
func (_ClueOrganisation *ClueOrganisationSession) RouteOf(code uint32) (IClueOrganisationRoute, error) {
	return _ClueOrganisation.Contract.RouteOf(&_ClueOrganisation.CallOpts, code)
}

// RouteOf is a free data retrieval call binding the contract method 0xe9b20de2.
//
// Solidity: function routeOf(uint32 code) view returns((uint32,string))
func (_ClueOrganisation *ClueOrganisationCallerSession) RouteOf(code uint32) (IClueOrganisationRoute, error) {
	return _ClueOrganisation.Contract.RouteOf(&_ClueOrganisation.CallOpts, code)
}

// SentinelRegistryURI is a free data retrieval call binding the contract method 0xb607cbd4.
//
// Solidity: function sentinelRegistryURI() view returns(string)
func (_ClueOrganisation *ClueOrganisationCaller) SentinelRegistryURI(opts *bind.CallOpts) (string, error) {
	var out []interface{}
	err := _ClueOrganisation.contract.Call(opts, &out, "sentinelRegistryURI")

	if err != nil {
		return *new(string), err
	}

	out0 := *abi.ConvertType(out[0], new(string)).(*string)

	return out0, err

}

// SentinelRegistryURI is a free data retrieval call binding the contract method 0xb607cbd4.
//
// Solidity: function sentinelRegistryURI() view returns(string)
func (_ClueOrganisation *ClueOrganisationSession) SentinelRegistryURI() (string, error) {
	return _ClueOrganisation.Contract.SentinelRegistryURI(&_ClueOrganisation.CallOpts)
}

// SentinelRegistryURI is a free data retrieval call binding the contract method 0xb607cbd4.
//
// Solidity: function sentinelRegistryURI() view returns(string)
func (_ClueOrganisation *ClueOrganisationCallerSession) SentinelRegistryURI() (string, error) {
	return _ClueOrganisation.Contract.SentinelRegistryURI(&_ClueOrganisation.CallOpts)
}

// SignerAt is a free data retrieval call binding the contract method 0xfa3e6da4.
//
// Solidity: function signerAt(uint256 index) view returns(bytes32)
func (_ClueOrganisation *ClueOrganisationCaller) SignerAt(opts *bind.CallOpts, index *big.Int) ([32]byte, error) {
	var out []interface{}
	err := _ClueOrganisation.contract.Call(opts, &out, "signerAt", index)

	if err != nil {
		return *new([32]byte), err
	}

	out0 := *abi.ConvertType(out[0], new([32]byte)).(*[32]byte)

	return out0, err

}

// SignerAt is a free data retrieval call binding the contract method 0xfa3e6da4.
//
// Solidity: function signerAt(uint256 index) view returns(bytes32)
func (_ClueOrganisation *ClueOrganisationSession) SignerAt(index *big.Int) ([32]byte, error) {
	return _ClueOrganisation.Contract.SignerAt(&_ClueOrganisation.CallOpts, index)
}

// SignerAt is a free data retrieval call binding the contract method 0xfa3e6da4.
//
// Solidity: function signerAt(uint256 index) view returns(bytes32)
func (_ClueOrganisation *ClueOrganisationCallerSession) SignerAt(index *big.Int) ([32]byte, error) {
	return _ClueOrganisation.Contract.SignerAt(&_ClueOrganisation.CallOpts, index)
}

// SignerCount is a free data retrieval call binding the contract method 0x7ca548c6.
//
// Solidity: function signerCount() view returns(uint256)
func (_ClueOrganisation *ClueOrganisationCaller) SignerCount(opts *bind.CallOpts) (*big.Int, error) {
	var out []interface{}
	err := _ClueOrganisation.contract.Call(opts, &out, "signerCount")

	if err != nil {
		return *new(*big.Int), err
	}

	out0 := *abi.ConvertType(out[0], new(*big.Int)).(**big.Int)

	return out0, err

}

// SignerCount is a free data retrieval call binding the contract method 0x7ca548c6.
//
// Solidity: function signerCount() view returns(uint256)
func (_ClueOrganisation *ClueOrganisationSession) SignerCount() (*big.Int, error) {
	return _ClueOrganisation.Contract.SignerCount(&_ClueOrganisation.CallOpts)
}

// SignerCount is a free data retrieval call binding the contract method 0x7ca548c6.
//
// Solidity: function signerCount() view returns(uint256)
func (_ClueOrganisation *ClueOrganisationCallerSession) SignerCount() (*big.Int, error) {
	return _ClueOrganisation.Contract.SignerCount(&_ClueOrganisation.CallOpts)
}

// SignerExists is a free data retrieval call binding the contract method 0xaabf2345.
//
// Solidity: function signerExists(bytes32 signer) view returns(uint8)
func (_ClueOrganisation *ClueOrganisationCaller) SignerExists(opts *bind.CallOpts, signer [32]byte) (uint8, error) {
	var out []interface{}
	err := _ClueOrganisation.contract.Call(opts, &out, "signerExists", signer)

	if err != nil {
		return *new(uint8), err
	}

	out0 := *abi.ConvertType(out[0], new(uint8)).(*uint8)

	return out0, err

}

// SignerExists is a free data retrieval call binding the contract method 0xaabf2345.
//
// Solidity: function signerExists(bytes32 signer) view returns(uint8)
func (_ClueOrganisation *ClueOrganisationSession) SignerExists(signer [32]byte) (uint8, error) {
	return _ClueOrganisation.Contract.SignerExists(&_ClueOrganisation.CallOpts, signer)
}

// SignerExists is a free data retrieval call binding the contract method 0xaabf2345.
//
// Solidity: function signerExists(bytes32 signer) view returns(uint8)
func (_ClueOrganisation *ClueOrganisationCallerSession) SignerExists(signer [32]byte) (uint8, error) {
	return _ClueOrganisation.Contract.SignerExists(&_ClueOrganisation.CallOpts, signer)
}

// SignersOf is a free data retrieval call binding the contract method 0xe0dcf3be.
//
// Solidity: function signersOf() view returns(bytes32[])
func (_ClueOrganisation *ClueOrganisationCaller) SignersOf(opts *bind.CallOpts) ([][32]byte, error) {
	var out []interface{}
	err := _ClueOrganisation.contract.Call(opts, &out, "signersOf")

	if err != nil {
		return *new([][32]byte), err
	}

	out0 := *abi.ConvertType(out[0], new([][32]byte)).(*[][32]byte)

	return out0, err

}

// SignersOf is a free data retrieval call binding the contract method 0xe0dcf3be.
//
// Solidity: function signersOf() view returns(bytes32[])
func (_ClueOrganisation *ClueOrganisationSession) SignersOf() ([][32]byte, error) {
	return _ClueOrganisation.Contract.SignersOf(&_ClueOrganisation.CallOpts)
}

// SignersOf is a free data retrieval call binding the contract method 0xe0dcf3be.
//
// Solidity: function signersOf() view returns(bytes32[])
func (_ClueOrganisation *ClueOrganisationCallerSession) SignersOf() ([][32]byte, error) {
	return _ClueOrganisation.Contract.SignersOf(&_ClueOrganisation.CallOpts)
}

// SignersPage is a free data retrieval call binding the contract method 0x78e9310d.
//
// Solidity: function signersPage(uint256 offset, uint256 limit) view returns(bytes32[] page)
func (_ClueOrganisation *ClueOrganisationCaller) SignersPage(opts *bind.CallOpts, offset *big.Int, limit *big.Int) ([][32]byte, error) {
	var out []interface{}
	err := _ClueOrganisation.contract.Call(opts, &out, "signersPage", offset, limit)

	if err != nil {
		return *new([][32]byte), err
	}

	out0 := *abi.ConvertType(out[0], new([][32]byte)).(*[][32]byte)

	return out0, err

}

// SignersPage is a free data retrieval call binding the contract method 0x78e9310d.
//
// Solidity: function signersPage(uint256 offset, uint256 limit) view returns(bytes32[] page)
func (_ClueOrganisation *ClueOrganisationSession) SignersPage(offset *big.Int, limit *big.Int) ([][32]byte, error) {
	return _ClueOrganisation.Contract.SignersPage(&_ClueOrganisation.CallOpts, offset, limit)
}

// SignersPage is a free data retrieval call binding the contract method 0x78e9310d.
//
// Solidity: function signersPage(uint256 offset, uint256 limit) view returns(bytes32[] page)
func (_ClueOrganisation *ClueOrganisationCallerSession) SignersPage(offset *big.Int, limit *big.Int) ([][32]byte, error) {
	return _ClueOrganisation.Contract.SignersPage(&_ClueOrganisation.CallOpts, offset, limit)
}

// StaticCodeOf is a free data retrieval call binding the contract method 0x0841de90.
//
// Solidity: function staticCodeOf(uint32 code) view returns((uint32,string,string))
func (_ClueOrganisation *ClueOrganisationCaller) StaticCodeOf(opts *bind.CallOpts, code uint32) (IClueOrganisationStatic, error) {
	var out []interface{}
	err := _ClueOrganisation.contract.Call(opts, &out, "staticCodeOf", code)

	if err != nil {
		return *new(IClueOrganisationStatic), err
	}

	out0 := *abi.ConvertType(out[0], new(IClueOrganisationStatic)).(*IClueOrganisationStatic)

	return out0, err

}

// StaticCodeOf is a free data retrieval call binding the contract method 0x0841de90.
//
// Solidity: function staticCodeOf(uint32 code) view returns((uint32,string,string))
func (_ClueOrganisation *ClueOrganisationSession) StaticCodeOf(code uint32) (IClueOrganisationStatic, error) {
	return _ClueOrganisation.Contract.StaticCodeOf(&_ClueOrganisation.CallOpts, code)
}

// StaticCodeOf is a free data retrieval call binding the contract method 0x0841de90.
//
// Solidity: function staticCodeOf(uint32 code) view returns((uint32,string,string))
func (_ClueOrganisation *ClueOrganisationCallerSession) StaticCodeOf(code uint32) (IClueOrganisationStatic, error) {
	return _ClueOrganisation.Contract.StaticCodeOf(&_ClueOrganisation.CallOpts, code)
}

// SupportsInterface is a free data retrieval call binding the contract method 0x01ffc9a7.
//
// Solidity: function supportsInterface(bytes4 id) view returns(bool)
func (_ClueOrganisation *ClueOrganisationCaller) SupportsInterface(opts *bind.CallOpts, id [4]byte) (bool, error) {
	var out []interface{}
	err := _ClueOrganisation.contract.Call(opts, &out, "supportsInterface", id)

	if err != nil {
		return *new(bool), err
	}

	out0 := *abi.ConvertType(out[0], new(bool)).(*bool)

	return out0, err

}

// SupportsInterface is a free data retrieval call binding the contract method 0x01ffc9a7.
//
// Solidity: function supportsInterface(bytes4 id) view returns(bool)
func (_ClueOrganisation *ClueOrganisationSession) SupportsInterface(id [4]byte) (bool, error) {
	return _ClueOrganisation.Contract.SupportsInterface(&_ClueOrganisation.CallOpts, id)
}

// SupportsInterface is a free data retrieval call binding the contract method 0x01ffc9a7.
//
// Solidity: function supportsInterface(bytes4 id) view returns(bool)
func (_ClueOrganisation *ClueOrganisationCallerSession) SupportsInterface(id [4]byte) (bool, error) {
	return _ClueOrganisation.Contract.SupportsInterface(&_ClueOrganisation.CallOpts, id)
}

// VerifyUpload is a free data retrieval call binding the contract method 0xa8cae62c.
//
// Solidity: function verifyUpload(uint32 code, uint32 version, bytes32 hash) view returns(bool)
func (_ClueOrganisation *ClueOrganisationCaller) VerifyUpload(opts *bind.CallOpts, code uint32, version uint32, hash [32]byte) (bool, error) {
	var out []interface{}
	err := _ClueOrganisation.contract.Call(opts, &out, "verifyUpload", code, version, hash)

	if err != nil {
		return *new(bool), err
	}

	out0 := *abi.ConvertType(out[0], new(bool)).(*bool)

	return out0, err

}

// VerifyUpload is a free data retrieval call binding the contract method 0xa8cae62c.
//
// Solidity: function verifyUpload(uint32 code, uint32 version, bytes32 hash) view returns(bool)
func (_ClueOrganisation *ClueOrganisationSession) VerifyUpload(code uint32, version uint32, hash [32]byte) (bool, error) {
	return _ClueOrganisation.Contract.VerifyUpload(&_ClueOrganisation.CallOpts, code, version, hash)
}

// VerifyUpload is a free data retrieval call binding the contract method 0xa8cae62c.
//
// Solidity: function verifyUpload(uint32 code, uint32 version, bytes32 hash) view returns(bool)
func (_ClueOrganisation *ClueOrganisationCallerSession) VerifyUpload(code uint32, version uint32, hash [32]byte) (bool, error) {
	return _ClueOrganisation.Contract.VerifyUpload(&_ClueOrganisation.CallOpts, code, version, hash)
}

// AddSigner is a paid mutator transaction binding the contract method 0xc46b8248.
//
// Solidity: function addSigner(bytes32 signer) returns()
func (_ClueOrganisation *ClueOrganisationTransactor) AddSigner(opts *bind.TransactOpts, signer [32]byte) (*types.Transaction, error) {
	return _ClueOrganisation.contract.Transact(opts, "addSigner", signer)
}

// AddSigner is a paid mutator transaction binding the contract method 0xc46b8248.
//
// Solidity: function addSigner(bytes32 signer) returns()
func (_ClueOrganisation *ClueOrganisationSession) AddSigner(signer [32]byte) (*types.Transaction, error) {
	return _ClueOrganisation.Contract.AddSigner(&_ClueOrganisation.TransactOpts, signer)
}

// AddSigner is a paid mutator transaction binding the contract method 0xc46b8248.
//
// Solidity: function addSigner(bytes32 signer) returns()
func (_ClueOrganisation *ClueOrganisationTransactorSession) AddSigner(signer [32]byte) (*types.Transaction, error) {
	return _ClueOrganisation.Contract.AddSigner(&_ClueOrganisation.TransactOpts, signer)
}

// ArchiveCode is a paid mutator transaction binding the contract method 0xdf8117d8.
//
// Solidity: function archiveCode(uint32 code) returns()
func (_ClueOrganisation *ClueOrganisationTransactor) ArchiveCode(opts *bind.TransactOpts, code uint32) (*types.Transaction, error) {
	return _ClueOrganisation.contract.Transact(opts, "archiveCode", code)
}

// ArchiveCode is a paid mutator transaction binding the contract method 0xdf8117d8.
//
// Solidity: function archiveCode(uint32 code) returns()
func (_ClueOrganisation *ClueOrganisationSession) ArchiveCode(code uint32) (*types.Transaction, error) {
	return _ClueOrganisation.Contract.ArchiveCode(&_ClueOrganisation.TransactOpts, code)
}

// ArchiveCode is a paid mutator transaction binding the contract method 0xdf8117d8.
//
// Solidity: function archiveCode(uint32 code) returns()
func (_ClueOrganisation *ClueOrganisationTransactorSession) ArchiveCode(code uint32) (*types.Transaction, error) {
	return _ClueOrganisation.Contract.ArchiveCode(&_ClueOrganisation.TransactOpts, code)
}

// ArchiveOrganisation is a paid mutator transaction binding the contract method 0x667c614c.
//
// Solidity: function archiveOrganisation() returns()
func (_ClueOrganisation *ClueOrganisationTransactor) ArchiveOrganisation(opts *bind.TransactOpts) (*types.Transaction, error) {
	return _ClueOrganisation.contract.Transact(opts, "archiveOrganisation")
}

// ArchiveOrganisation is a paid mutator transaction binding the contract method 0x667c614c.
//
// Solidity: function archiveOrganisation() returns()
func (_ClueOrganisation *ClueOrganisationSession) ArchiveOrganisation() (*types.Transaction, error) {
	return _ClueOrganisation.Contract.ArchiveOrganisation(&_ClueOrganisation.TransactOpts)
}

// ArchiveOrganisation is a paid mutator transaction binding the contract method 0x667c614c.
//
// Solidity: function archiveOrganisation() returns()
func (_ClueOrganisation *ClueOrganisationTransactorSession) ArchiveOrganisation() (*types.Transaction, error) {
	return _ClueOrganisation.Contract.ArchiveOrganisation(&_ClueOrganisation.TransactOpts)
}

// GrantRole is a paid mutator transaction binding the contract method 0x2f2ff15d.
//
// Solidity: function grantRole(bytes32 role, address account) returns()
func (_ClueOrganisation *ClueOrganisationTransactor) GrantRole(opts *bind.TransactOpts, role [32]byte, account common.Address) (*types.Transaction, error) {
	return _ClueOrganisation.contract.Transact(opts, "grantRole", role, account)
}

// GrantRole is a paid mutator transaction binding the contract method 0x2f2ff15d.
//
// Solidity: function grantRole(bytes32 role, address account) returns()
func (_ClueOrganisation *ClueOrganisationSession) GrantRole(role [32]byte, account common.Address) (*types.Transaction, error) {
	return _ClueOrganisation.Contract.GrantRole(&_ClueOrganisation.TransactOpts, role, account)
}

// GrantRole is a paid mutator transaction binding the contract method 0x2f2ff15d.
//
// Solidity: function grantRole(bytes32 role, address account) returns()
func (_ClueOrganisation *ClueOrganisationTransactorSession) GrantRole(role [32]byte, account common.Address) (*types.Transaction, error) {
	return _ClueOrganisation.Contract.GrantRole(&_ClueOrganisation.TransactOpts, role, account)
}

// LinkStaticCodes is a paid mutator transaction binding the contract method 0x317ac40b.
//
// Solidity: function linkStaticCodes(uint32 routeCode, uint32[] staticCodes) returns()
func (_ClueOrganisation *ClueOrganisationTransactor) LinkStaticCodes(opts *bind.TransactOpts, routeCode uint32, staticCodes []uint32) (*types.Transaction, error) {
	return _ClueOrganisation.contract.Transact(opts, "linkStaticCodes", routeCode, staticCodes)
}

// LinkStaticCodes is a paid mutator transaction binding the contract method 0x317ac40b.
//
// Solidity: function linkStaticCodes(uint32 routeCode, uint32[] staticCodes) returns()
func (_ClueOrganisation *ClueOrganisationSession) LinkStaticCodes(routeCode uint32, staticCodes []uint32) (*types.Transaction, error) {
	return _ClueOrganisation.Contract.LinkStaticCodes(&_ClueOrganisation.TransactOpts, routeCode, staticCodes)
}

// LinkStaticCodes is a paid mutator transaction binding the contract method 0x317ac40b.
//
// Solidity: function linkStaticCodes(uint32 routeCode, uint32[] staticCodes) returns()
func (_ClueOrganisation *ClueOrganisationTransactorSession) LinkStaticCodes(routeCode uint32, staticCodes []uint32) (*types.Transaction, error) {
	return _ClueOrganisation.Contract.LinkStaticCodes(&_ClueOrganisation.TransactOpts, routeCode, staticCodes)
}

// MarkSignerBreached is a paid mutator transaction binding the contract method 0xd7bfc42c.
//
// Solidity: function markSignerBreached(bytes32 signer) returns()
func (_ClueOrganisation *ClueOrganisationTransactor) MarkSignerBreached(opts *bind.TransactOpts, signer [32]byte) (*types.Transaction, error) {
	return _ClueOrganisation.contract.Transact(opts, "markSignerBreached", signer)
}

// MarkSignerBreached is a paid mutator transaction binding the contract method 0xd7bfc42c.
//
// Solidity: function markSignerBreached(bytes32 signer) returns()
func (_ClueOrganisation *ClueOrganisationSession) MarkSignerBreached(signer [32]byte) (*types.Transaction, error) {
	return _ClueOrganisation.Contract.MarkSignerBreached(&_ClueOrganisation.TransactOpts, signer)
}

// MarkSignerBreached is a paid mutator transaction binding the contract method 0xd7bfc42c.
//
// Solidity: function markSignerBreached(bytes32 signer) returns()
func (_ClueOrganisation *ClueOrganisationTransactorSession) MarkSignerBreached(signer [32]byte) (*types.Transaction, error) {
	return _ClueOrganisation.Contract.MarkSignerBreached(&_ClueOrganisation.TransactOpts, signer)
}

// RegisterRouteCode is a paid mutator transaction binding the contract method 0xa092c45e.
//
// Solidity: function registerRouteCode((uint32,string) details, (uint32,string,string)[] statics) returns()
func (_ClueOrganisation *ClueOrganisationTransactor) RegisterRouteCode(opts *bind.TransactOpts, details IClueOrganisationRoute, statics []IClueOrganisationStatic) (*types.Transaction, error) {
	return _ClueOrganisation.contract.Transact(opts, "registerRouteCode", details, statics)
}

// RegisterRouteCode is a paid mutator transaction binding the contract method 0xa092c45e.
//
// Solidity: function registerRouteCode((uint32,string) details, (uint32,string,string)[] statics) returns()
func (_ClueOrganisation *ClueOrganisationSession) RegisterRouteCode(details IClueOrganisationRoute, statics []IClueOrganisationStatic) (*types.Transaction, error) {
	return _ClueOrganisation.Contract.RegisterRouteCode(&_ClueOrganisation.TransactOpts, details, statics)
}

// RegisterRouteCode is a paid mutator transaction binding the contract method 0xa092c45e.
//
// Solidity: function registerRouteCode((uint32,string) details, (uint32,string,string)[] statics) returns()
func (_ClueOrganisation *ClueOrganisationTransactorSession) RegisterRouteCode(details IClueOrganisationRoute, statics []IClueOrganisationStatic) (*types.Transaction, error) {
	return _ClueOrganisation.Contract.RegisterRouteCode(&_ClueOrganisation.TransactOpts, details, statics)
}

// RegisterStaticCode is a paid mutator transaction binding the contract method 0x76b6d84f.
//
// Solidity: function registerStaticCode((uint32,string,string) details) returns()
func (_ClueOrganisation *ClueOrganisationTransactor) RegisterStaticCode(opts *bind.TransactOpts, details IClueOrganisationStatic) (*types.Transaction, error) {
	return _ClueOrganisation.contract.Transact(opts, "registerStaticCode", details)
}

// RegisterStaticCode is a paid mutator transaction binding the contract method 0x76b6d84f.
//
// Solidity: function registerStaticCode((uint32,string,string) details) returns()
func (_ClueOrganisation *ClueOrganisationSession) RegisterStaticCode(details IClueOrganisationStatic) (*types.Transaction, error) {
	return _ClueOrganisation.Contract.RegisterStaticCode(&_ClueOrganisation.TransactOpts, details)
}

// RegisterStaticCode is a paid mutator transaction binding the contract method 0x76b6d84f.
//
// Solidity: function registerStaticCode((uint32,string,string) details) returns()
func (_ClueOrganisation *ClueOrganisationTransactorSession) RegisterStaticCode(details IClueOrganisationStatic) (*types.Transaction, error) {
	return _ClueOrganisation.Contract.RegisterStaticCode(&_ClueOrganisation.TransactOpts, details)
}

// RegisterStaticCodes is a paid mutator transaction binding the contract method 0x00125c33.
//
// Solidity: function registerStaticCodes((uint32,string,string)[] statics) returns()
func (_ClueOrganisation *ClueOrganisationTransactor) RegisterStaticCodes(opts *bind.TransactOpts, statics []IClueOrganisationStatic) (*types.Transaction, error) {
	return _ClueOrganisation.contract.Transact(opts, "registerStaticCodes", statics)
}

// RegisterStaticCodes is a paid mutator transaction binding the contract method 0x00125c33.
//
// Solidity: function registerStaticCodes((uint32,string,string)[] statics) returns()
func (_ClueOrganisation *ClueOrganisationSession) RegisterStaticCodes(statics []IClueOrganisationStatic) (*types.Transaction, error) {
	return _ClueOrganisation.Contract.RegisterStaticCodes(&_ClueOrganisation.TransactOpts, statics)
}

// RegisterStaticCodes is a paid mutator transaction binding the contract method 0x00125c33.
//
// Solidity: function registerStaticCodes((uint32,string,string)[] statics) returns()
func (_ClueOrganisation *ClueOrganisationTransactorSession) RegisterStaticCodes(statics []IClueOrganisationStatic) (*types.Transaction, error) {
	return _ClueOrganisation.Contract.RegisterStaticCodes(&_ClueOrganisation.TransactOpts, statics)
}

// RenounceRole is a paid mutator transaction binding the contract method 0x36568abe.
//
// Solidity: function renounceRole(bytes32 role, address callerConfirmation) returns()
func (_ClueOrganisation *ClueOrganisationTransactor) RenounceRole(opts *bind.TransactOpts, role [32]byte, callerConfirmation common.Address) (*types.Transaction, error) {
	return _ClueOrganisation.contract.Transact(opts, "renounceRole", role, callerConfirmation)
}

// RenounceRole is a paid mutator transaction binding the contract method 0x36568abe.
//
// Solidity: function renounceRole(bytes32 role, address callerConfirmation) returns()
func (_ClueOrganisation *ClueOrganisationSession) RenounceRole(role [32]byte, callerConfirmation common.Address) (*types.Transaction, error) {
	return _ClueOrganisation.Contract.RenounceRole(&_ClueOrganisation.TransactOpts, role, callerConfirmation)
}

// RenounceRole is a paid mutator transaction binding the contract method 0x36568abe.
//
// Solidity: function renounceRole(bytes32 role, address callerConfirmation) returns()
func (_ClueOrganisation *ClueOrganisationTransactorSession) RenounceRole(role [32]byte, callerConfirmation common.Address) (*types.Transaction, error) {
	return _ClueOrganisation.Contract.RenounceRole(&_ClueOrganisation.TransactOpts, role, callerConfirmation)
}

// RevokeRole is a paid mutator transaction binding the contract method 0xd547741f.
//
// Solidity: function revokeRole(bytes32 role, address account) returns()
func (_ClueOrganisation *ClueOrganisationTransactor) RevokeRole(opts *bind.TransactOpts, role [32]byte, account common.Address) (*types.Transaction, error) {
	return _ClueOrganisation.contract.Transact(opts, "revokeRole", role, account)
}

// RevokeRole is a paid mutator transaction binding the contract method 0xd547741f.
//
// Solidity: function revokeRole(bytes32 role, address account) returns()
func (_ClueOrganisation *ClueOrganisationSession) RevokeRole(role [32]byte, account common.Address) (*types.Transaction, error) {
	return _ClueOrganisation.Contract.RevokeRole(&_ClueOrganisation.TransactOpts, role, account)
}

// RevokeRole is a paid mutator transaction binding the contract method 0xd547741f.
//
// Solidity: function revokeRole(bytes32 role, address account) returns()
func (_ClueOrganisation *ClueOrganisationTransactorSession) RevokeRole(role [32]byte, account common.Address) (*types.Transaction, error) {
	return _ClueOrganisation.Contract.RevokeRole(&_ClueOrganisation.TransactOpts, role, account)
}

// SetHashedUpload is a paid mutator transaction binding the contract method 0xbf2adab1.
//
// Solidity: function setHashedUpload(uint32 code, uint32 version, bytes32 hash) returns()
func (_ClueOrganisation *ClueOrganisationTransactor) SetHashedUpload(opts *bind.TransactOpts, code uint32, version uint32, hash [32]byte) (*types.Transaction, error) {
	return _ClueOrganisation.contract.Transact(opts, "setHashedUpload", code, version, hash)
}

// SetHashedUpload is a paid mutator transaction binding the contract method 0xbf2adab1.
//
// Solidity: function setHashedUpload(uint32 code, uint32 version, bytes32 hash) returns()
func (_ClueOrganisation *ClueOrganisationSession) SetHashedUpload(code uint32, version uint32, hash [32]byte) (*types.Transaction, error) {
	return _ClueOrganisation.Contract.SetHashedUpload(&_ClueOrganisation.TransactOpts, code, version, hash)
}

// SetHashedUpload is a paid mutator transaction binding the contract method 0xbf2adab1.
//
// Solidity: function setHashedUpload(uint32 code, uint32 version, bytes32 hash) returns()
func (_ClueOrganisation *ClueOrganisationTransactorSession) SetHashedUpload(code uint32, version uint32, hash [32]byte) (*types.Transaction, error) {
	return _ClueOrganisation.Contract.SetHashedUpload(&_ClueOrganisation.TransactOpts, code, version, hash)
}

// SetOrganisationVerificationFlag is a paid mutator transaction binding the contract method 0xbc603829.
//
// Solidity: function setOrganisationVerificationFlag(uint32 flag) returns()
func (_ClueOrganisation *ClueOrganisationTransactor) SetOrganisationVerificationFlag(opts *bind.TransactOpts, flag uint32) (*types.Transaction, error) {
	return _ClueOrganisation.contract.Transact(opts, "setOrganisationVerificationFlag", flag)
}

// SetOrganisationVerificationFlag is a paid mutator transaction binding the contract method 0xbc603829.
//
// Solidity: function setOrganisationVerificationFlag(uint32 flag) returns()
func (_ClueOrganisation *ClueOrganisationSession) SetOrganisationVerificationFlag(flag uint32) (*types.Transaction, error) {
	return _ClueOrganisation.Contract.SetOrganisationVerificationFlag(&_ClueOrganisation.TransactOpts, flag)
}

// SetOrganisationVerificationFlag is a paid mutator transaction binding the contract method 0xbc603829.
//
// Solidity: function setOrganisationVerificationFlag(uint32 flag) returns()
func (_ClueOrganisation *ClueOrganisationTransactorSession) SetOrganisationVerificationFlag(flag uint32) (*types.Transaction, error) {
	return _ClueOrganisation.Contract.SetOrganisationVerificationFlag(&_ClueOrganisation.TransactOpts, flag)
}

// SetSentinelRegistryURI is a paid mutator transaction binding the contract method 0x0517c0f0.
//
// Solidity: function setSentinelRegistryURI(string uri) returns()
func (_ClueOrganisation *ClueOrganisationTransactor) SetSentinelRegistryURI(opts *bind.TransactOpts, uri string) (*types.Transaction, error) {
	return _ClueOrganisation.contract.Transact(opts, "setSentinelRegistryURI", uri)
}

// SetSentinelRegistryURI is a paid mutator transaction binding the contract method 0x0517c0f0.
//
// Solidity: function setSentinelRegistryURI(string uri) returns()
func (_ClueOrganisation *ClueOrganisationSession) SetSentinelRegistryURI(uri string) (*types.Transaction, error) {
	return _ClueOrganisation.Contract.SetSentinelRegistryURI(&_ClueOrganisation.TransactOpts, uri)
}

// SetSentinelRegistryURI is a paid mutator transaction binding the contract method 0x0517c0f0.
//
// Solidity: function setSentinelRegistryURI(string uri) returns()
func (_ClueOrganisation *ClueOrganisationTransactorSession) SetSentinelRegistryURI(uri string) (*types.Transaction, error) {
	return _ClueOrganisation.Contract.SetSentinelRegistryURI(&_ClueOrganisation.TransactOpts, uri)
}

// UnarchiveOrganisation is a paid mutator transaction binding the contract method 0x0a49cbe9.
//
// Solidity: function unarchiveOrganisation() returns()
func (_ClueOrganisation *ClueOrganisationTransactor) UnarchiveOrganisation(opts *bind.TransactOpts) (*types.Transaction, error) {
	return _ClueOrganisation.contract.Transact(opts, "unarchiveOrganisation")
}

// UnarchiveOrganisation is a paid mutator transaction binding the contract method 0x0a49cbe9.
//
// Solidity: function unarchiveOrganisation() returns()
func (_ClueOrganisation *ClueOrganisationSession) UnarchiveOrganisation() (*types.Transaction, error) {
	return _ClueOrganisation.Contract.UnarchiveOrganisation(&_ClueOrganisation.TransactOpts)
}

// UnarchiveOrganisation is a paid mutator transaction binding the contract method 0x0a49cbe9.
//
// Solidity: function unarchiveOrganisation() returns()
func (_ClueOrganisation *ClueOrganisationTransactorSession) UnarchiveOrganisation() (*types.Transaction, error) {
	return _ClueOrganisation.Contract.UnarchiveOrganisation(&_ClueOrganisation.TransactOpts)
}

// UnlinkStaticCodes is a paid mutator transaction binding the contract method 0x22e18c9b.
//
// Solidity: function unlinkStaticCodes(uint32 routeCode, uint32[] staticCodes) returns()
func (_ClueOrganisation *ClueOrganisationTransactor) UnlinkStaticCodes(opts *bind.TransactOpts, routeCode uint32, staticCodes []uint32) (*types.Transaction, error) {
	return _ClueOrganisation.contract.Transact(opts, "unlinkStaticCodes", routeCode, staticCodes)
}

// UnlinkStaticCodes is a paid mutator transaction binding the contract method 0x22e18c9b.
//
// Solidity: function unlinkStaticCodes(uint32 routeCode, uint32[] staticCodes) returns()
func (_ClueOrganisation *ClueOrganisationSession) UnlinkStaticCodes(routeCode uint32, staticCodes []uint32) (*types.Transaction, error) {
	return _ClueOrganisation.Contract.UnlinkStaticCodes(&_ClueOrganisation.TransactOpts, routeCode, staticCodes)
}

// UnlinkStaticCodes is a paid mutator transaction binding the contract method 0x22e18c9b.
//
// Solidity: function unlinkStaticCodes(uint32 routeCode, uint32[] staticCodes) returns()
func (_ClueOrganisation *ClueOrganisationTransactorSession) UnlinkStaticCodes(routeCode uint32, staticCodes []uint32) (*types.Transaction, error) {
	return _ClueOrganisation.Contract.UnlinkStaticCodes(&_ClueOrganisation.TransactOpts, routeCode, staticCodes)
}

// UpdateOrganisation is a paid mutator transaction binding the contract method 0xcfb9133a.
//
// Solidity: function updateOrganisation(string website, bytes32 emailHash) returns()
func (_ClueOrganisation *ClueOrganisationTransactor) UpdateOrganisation(opts *bind.TransactOpts, website string, emailHash [32]byte) (*types.Transaction, error) {
	return _ClueOrganisation.contract.Transact(opts, "updateOrganisation", website, emailHash)
}

// UpdateOrganisation is a paid mutator transaction binding the contract method 0xcfb9133a.
//
// Solidity: function updateOrganisation(string website, bytes32 emailHash) returns()
func (_ClueOrganisation *ClueOrganisationSession) UpdateOrganisation(website string, emailHash [32]byte) (*types.Transaction, error) {
	return _ClueOrganisation.Contract.UpdateOrganisation(&_ClueOrganisation.TransactOpts, website, emailHash)
}

// UpdateOrganisation is a paid mutator transaction binding the contract method 0xcfb9133a.
//
// Solidity: function updateOrganisation(string website, bytes32 emailHash) returns()
func (_ClueOrganisation *ClueOrganisationTransactorSession) UpdateOrganisation(website string, emailHash [32]byte) (*types.Transaction, error) {
	return _ClueOrganisation.Contract.UpdateOrganisation(&_ClueOrganisation.TransactOpts, website, emailHash)
}

// ClueOrganisationCodeUploadHashedIterator is returned from FilterCodeUploadHashed and is used to iterate over the raw logs and unpacked data for CodeUploadHashed events raised by the ClueOrganisation contract.
type ClueOrganisationCodeUploadHashedIterator struct {
	Event *ClueOrganisationCodeUploadHashed // Event containing the contract specifics and raw log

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
func (it *ClueOrganisationCodeUploadHashedIterator) Next() bool {
	// If the iterator failed, stop iterating
	if it.fail != nil {
		return false
	}
	// If the iterator completed, deliver directly whatever's available
	if it.done {
		select {
		case log := <-it.logs:
			it.Event = new(ClueOrganisationCodeUploadHashed)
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
		it.Event = new(ClueOrganisationCodeUploadHashed)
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
func (it *ClueOrganisationCodeUploadHashedIterator) Error() error {
	return it.fail
}

// Close terminates the iteration process, releasing any pending underlying
// resources.
func (it *ClueOrganisationCodeUploadHashedIterator) Close() error {
	it.sub.Unsubscribe()
	return nil
}

// ClueOrganisationCodeUploadHashed represents a CodeUploadHashed event raised by the ClueOrganisation contract.
type ClueOrganisationCodeUploadHashed struct {
	Code    uint32
	Version uint32
	Hash    [32]byte
	Sender  common.Address
	Raw     types.Log // Blockchain specific contextual infos
}

// FilterCodeUploadHashed is a free log retrieval operation binding the contract event 0xa297b9ea3172de112fb8133cb9ea82511087d3cb4c85bd3dba60707f89a3dfc5.
//
// Solidity: event CodeUploadHashed(uint32 indexed code, uint32 indexed version, bytes32 hash, address indexed sender)
func (_ClueOrganisation *ClueOrganisationFilterer) FilterCodeUploadHashed(opts *bind.FilterOpts, code []uint32, version []uint32, sender []common.Address) (*ClueOrganisationCodeUploadHashedIterator, error) {

	var codeRule []interface{}
	for _, codeItem := range code {
		codeRule = append(codeRule, codeItem)
	}
	var versionRule []interface{}
	for _, versionItem := range version {
		versionRule = append(versionRule, versionItem)
	}

	var senderRule []interface{}
	for _, senderItem := range sender {
		senderRule = append(senderRule, senderItem)
	}

	logs, sub, err := _ClueOrganisation.contract.FilterLogs(opts, "CodeUploadHashed", codeRule, versionRule, senderRule)
	if err != nil {
		return nil, err
	}
	return &ClueOrganisationCodeUploadHashedIterator{contract: _ClueOrganisation.contract, event: "CodeUploadHashed", logs: logs, sub: sub}, nil
}

// WatchCodeUploadHashed is a free log subscription operation binding the contract event 0xa297b9ea3172de112fb8133cb9ea82511087d3cb4c85bd3dba60707f89a3dfc5.
//
// Solidity: event CodeUploadHashed(uint32 indexed code, uint32 indexed version, bytes32 hash, address indexed sender)
func (_ClueOrganisation *ClueOrganisationFilterer) WatchCodeUploadHashed(opts *bind.WatchOpts, sink chan<- *ClueOrganisationCodeUploadHashed, code []uint32, version []uint32, sender []common.Address) (event.Subscription, error) {

	var codeRule []interface{}
	for _, codeItem := range code {
		codeRule = append(codeRule, codeItem)
	}
	var versionRule []interface{}
	for _, versionItem := range version {
		versionRule = append(versionRule, versionItem)
	}

	var senderRule []interface{}
	for _, senderItem := range sender {
		senderRule = append(senderRule, senderItem)
	}

	logs, sub, err := _ClueOrganisation.contract.WatchLogs(opts, "CodeUploadHashed", codeRule, versionRule, senderRule)
	if err != nil {
		return nil, err
	}
	return event.NewSubscription(func(quit <-chan struct{}) error {
		defer sub.Unsubscribe()
		for {
			select {
			case log := <-logs:
				// New log arrived, parse the event and forward to the user
				event := new(ClueOrganisationCodeUploadHashed)
				if err := _ClueOrganisation.contract.UnpackLog(event, "CodeUploadHashed", log); err != nil {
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

// ParseCodeUploadHashed is a log parse operation binding the contract event 0xa297b9ea3172de112fb8133cb9ea82511087d3cb4c85bd3dba60707f89a3dfc5.
//
// Solidity: event CodeUploadHashed(uint32 indexed code, uint32 indexed version, bytes32 hash, address indexed sender)
func (_ClueOrganisation *ClueOrganisationFilterer) ParseCodeUploadHashed(log types.Log) (*ClueOrganisationCodeUploadHashed, error) {
	event := new(ClueOrganisationCodeUploadHashed)
	if err := _ClueOrganisation.contract.UnpackLog(event, "CodeUploadHashed", log); err != nil {
		return nil, err
	}
	event.Raw = log
	return event, nil
}

// ClueOrganisationOrganisationCreatedIterator is returned from FilterOrganisationCreated and is used to iterate over the raw logs and unpacked data for OrganisationCreated events raised by the ClueOrganisation contract.
type ClueOrganisationOrganisationCreatedIterator struct {
	Event *ClueOrganisationOrganisationCreated // Event containing the contract specifics and raw log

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
func (it *ClueOrganisationOrganisationCreatedIterator) Next() bool {
	// If the iterator failed, stop iterating
	if it.fail != nil {
		return false
	}
	// If the iterator completed, deliver directly whatever's available
	if it.done {
		select {
		case log := <-it.logs:
			it.Event = new(ClueOrganisationOrganisationCreated)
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
		it.Event = new(ClueOrganisationOrganisationCreated)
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
func (it *ClueOrganisationOrganisationCreatedIterator) Error() error {
	return it.fail
}

// Close terminates the iteration process, releasing any pending underlying
// resources.
func (it *ClueOrganisationOrganisationCreatedIterator) Close() error {
	it.sub.Unsubscribe()
	return nil
}

// ClueOrganisationOrganisationCreated represents a OrganisationCreated event raised by the ClueOrganisation contract.
type ClueOrganisationOrganisationCreated struct {
	Organisation common.Address
	Creator      common.Address
	Name         string
	Website      string
	EmailHash    [32]byte
	Signer       [32]byte
	Raw          types.Log // Blockchain specific contextual infos
}

// FilterOrganisationCreated is a free log retrieval operation binding the contract event 0xfb921126e71a0b91ff2990a2dd491fb668d052851950b90edbc17ae2d489aa27.
//
// Solidity: event OrganisationCreated(address indexed organisation, address indexed creator, string name, string website, bytes32 emailHash, bytes32 signer)
func (_ClueOrganisation *ClueOrganisationFilterer) FilterOrganisationCreated(opts *bind.FilterOpts, organisation []common.Address, creator []common.Address) (*ClueOrganisationOrganisationCreatedIterator, error) {

	var organisationRule []interface{}
	for _, organisationItem := range organisation {
		organisationRule = append(organisationRule, organisationItem)
	}
	var creatorRule []interface{}
	for _, creatorItem := range creator {
		creatorRule = append(creatorRule, creatorItem)
	}

	logs, sub, err := _ClueOrganisation.contract.FilterLogs(opts, "OrganisationCreated", organisationRule, creatorRule)
	if err != nil {
		return nil, err
	}
	return &ClueOrganisationOrganisationCreatedIterator{contract: _ClueOrganisation.contract, event: "OrganisationCreated", logs: logs, sub: sub}, nil
}

// WatchOrganisationCreated is a free log subscription operation binding the contract event 0xfb921126e71a0b91ff2990a2dd491fb668d052851950b90edbc17ae2d489aa27.
//
// Solidity: event OrganisationCreated(address indexed organisation, address indexed creator, string name, string website, bytes32 emailHash, bytes32 signer)
func (_ClueOrganisation *ClueOrganisationFilterer) WatchOrganisationCreated(opts *bind.WatchOpts, sink chan<- *ClueOrganisationOrganisationCreated, organisation []common.Address, creator []common.Address) (event.Subscription, error) {

	var organisationRule []interface{}
	for _, organisationItem := range organisation {
		organisationRule = append(organisationRule, organisationItem)
	}
	var creatorRule []interface{}
	for _, creatorItem := range creator {
		creatorRule = append(creatorRule, creatorItem)
	}

	logs, sub, err := _ClueOrganisation.contract.WatchLogs(opts, "OrganisationCreated", organisationRule, creatorRule)
	if err != nil {
		return nil, err
	}
	return event.NewSubscription(func(quit <-chan struct{}) error {
		defer sub.Unsubscribe()
		for {
			select {
			case log := <-logs:
				// New log arrived, parse the event and forward to the user
				event := new(ClueOrganisationOrganisationCreated)
				if err := _ClueOrganisation.contract.UnpackLog(event, "OrganisationCreated", log); err != nil {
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

// ParseOrganisationCreated is a log parse operation binding the contract event 0xfb921126e71a0b91ff2990a2dd491fb668d052851950b90edbc17ae2d489aa27.
//
// Solidity: event OrganisationCreated(address indexed organisation, address indexed creator, string name, string website, bytes32 emailHash, bytes32 signer)
func (_ClueOrganisation *ClueOrganisationFilterer) ParseOrganisationCreated(log types.Log) (*ClueOrganisationOrganisationCreated, error) {
	event := new(ClueOrganisationOrganisationCreated)
	if err := _ClueOrganisation.contract.UnpackLog(event, "OrganisationCreated", log); err != nil {
		return nil, err
	}
	event.Raw = log
	return event, nil
}

// ClueOrganisationOrganisationStatusSetIterator is returned from FilterOrganisationStatusSet and is used to iterate over the raw logs and unpacked data for OrganisationStatusSet events raised by the ClueOrganisation contract.
type ClueOrganisationOrganisationStatusSetIterator struct {
	Event *ClueOrganisationOrganisationStatusSet // Event containing the contract specifics and raw log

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
func (it *ClueOrganisationOrganisationStatusSetIterator) Next() bool {
	// If the iterator failed, stop iterating
	if it.fail != nil {
		return false
	}
	// If the iterator completed, deliver directly whatever's available
	if it.done {
		select {
		case log := <-it.logs:
			it.Event = new(ClueOrganisationOrganisationStatusSet)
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
		it.Event = new(ClueOrganisationOrganisationStatusSet)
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
func (it *ClueOrganisationOrganisationStatusSetIterator) Error() error {
	return it.fail
}

// Close terminates the iteration process, releasing any pending underlying
// resources.
func (it *ClueOrganisationOrganisationStatusSetIterator) Close() error {
	it.sub.Unsubscribe()
	return nil
}

// ClueOrganisationOrganisationStatusSet represents a OrganisationStatusSet event raised by the ClueOrganisation contract.
type ClueOrganisationOrganisationStatusSet struct {
	Organisation common.Address
	Status       uint8
	Sender       common.Address
	Raw          types.Log // Blockchain specific contextual infos
}

// FilterOrganisationStatusSet is a free log retrieval operation binding the contract event 0x68f987872d8da1b5f85161f5dabadb9babe1df6dca289f5d9d2fcf717f155b45.
//
// Solidity: event OrganisationStatusSet(address indexed organisation, uint8 status, address indexed sender)
func (_ClueOrganisation *ClueOrganisationFilterer) FilterOrganisationStatusSet(opts *bind.FilterOpts, organisation []common.Address, sender []common.Address) (*ClueOrganisationOrganisationStatusSetIterator, error) {

	var organisationRule []interface{}
	for _, organisationItem := range organisation {
		organisationRule = append(organisationRule, organisationItem)
	}

	var senderRule []interface{}
	for _, senderItem := range sender {
		senderRule = append(senderRule, senderItem)
	}

	logs, sub, err := _ClueOrganisation.contract.FilterLogs(opts, "OrganisationStatusSet", organisationRule, senderRule)
	if err != nil {
		return nil, err
	}
	return &ClueOrganisationOrganisationStatusSetIterator{contract: _ClueOrganisation.contract, event: "OrganisationStatusSet", logs: logs, sub: sub}, nil
}

// WatchOrganisationStatusSet is a free log subscription operation binding the contract event 0x68f987872d8da1b5f85161f5dabadb9babe1df6dca289f5d9d2fcf717f155b45.
//
// Solidity: event OrganisationStatusSet(address indexed organisation, uint8 status, address indexed sender)
func (_ClueOrganisation *ClueOrganisationFilterer) WatchOrganisationStatusSet(opts *bind.WatchOpts, sink chan<- *ClueOrganisationOrganisationStatusSet, organisation []common.Address, sender []common.Address) (event.Subscription, error) {

	var organisationRule []interface{}
	for _, organisationItem := range organisation {
		organisationRule = append(organisationRule, organisationItem)
	}

	var senderRule []interface{}
	for _, senderItem := range sender {
		senderRule = append(senderRule, senderItem)
	}

	logs, sub, err := _ClueOrganisation.contract.WatchLogs(opts, "OrganisationStatusSet", organisationRule, senderRule)
	if err != nil {
		return nil, err
	}
	return event.NewSubscription(func(quit <-chan struct{}) error {
		defer sub.Unsubscribe()
		for {
			select {
			case log := <-logs:
				// New log arrived, parse the event and forward to the user
				event := new(ClueOrganisationOrganisationStatusSet)
				if err := _ClueOrganisation.contract.UnpackLog(event, "OrganisationStatusSet", log); err != nil {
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

// ParseOrganisationStatusSet is a log parse operation binding the contract event 0x68f987872d8da1b5f85161f5dabadb9babe1df6dca289f5d9d2fcf717f155b45.
//
// Solidity: event OrganisationStatusSet(address indexed organisation, uint8 status, address indexed sender)
func (_ClueOrganisation *ClueOrganisationFilterer) ParseOrganisationStatusSet(log types.Log) (*ClueOrganisationOrganisationStatusSet, error) {
	event := new(ClueOrganisationOrganisationStatusSet)
	if err := _ClueOrganisation.contract.UnpackLog(event, "OrganisationStatusSet", log); err != nil {
		return nil, err
	}
	event.Raw = log
	return event, nil
}

// ClueOrganisationOrganisationUpdatedIterator is returned from FilterOrganisationUpdated and is used to iterate over the raw logs and unpacked data for OrganisationUpdated events raised by the ClueOrganisation contract.
type ClueOrganisationOrganisationUpdatedIterator struct {
	Event *ClueOrganisationOrganisationUpdated // Event containing the contract specifics and raw log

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
func (it *ClueOrganisationOrganisationUpdatedIterator) Next() bool {
	// If the iterator failed, stop iterating
	if it.fail != nil {
		return false
	}
	// If the iterator completed, deliver directly whatever's available
	if it.done {
		select {
		case log := <-it.logs:
			it.Event = new(ClueOrganisationOrganisationUpdated)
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
		it.Event = new(ClueOrganisationOrganisationUpdated)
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
func (it *ClueOrganisationOrganisationUpdatedIterator) Error() error {
	return it.fail
}

// Close terminates the iteration process, releasing any pending underlying
// resources.
func (it *ClueOrganisationOrganisationUpdatedIterator) Close() error {
	it.sub.Unsubscribe()
	return nil
}

// ClueOrganisationOrganisationUpdated represents a OrganisationUpdated event raised by the ClueOrganisation contract.
type ClueOrganisationOrganisationUpdated struct {
	Organisation common.Address
	Name         string
	Website      string
	EmailHash    [32]byte
	Sender       common.Address
	Raw          types.Log // Blockchain specific contextual infos
}

// FilterOrganisationUpdated is a free log retrieval operation binding the contract event 0x9b72a3c00de304b7ce04efcc4d8e2469379337175f6a83a4093a4eb85c89e493.
//
// Solidity: event OrganisationUpdated(address indexed organisation, string name, string website, bytes32 emailHash, address indexed sender)
func (_ClueOrganisation *ClueOrganisationFilterer) FilterOrganisationUpdated(opts *bind.FilterOpts, organisation []common.Address, sender []common.Address) (*ClueOrganisationOrganisationUpdatedIterator, error) {

	var organisationRule []interface{}
	for _, organisationItem := range organisation {
		organisationRule = append(organisationRule, organisationItem)
	}

	var senderRule []interface{}
	for _, senderItem := range sender {
		senderRule = append(senderRule, senderItem)
	}

	logs, sub, err := _ClueOrganisation.contract.FilterLogs(opts, "OrganisationUpdated", organisationRule, senderRule)
	if err != nil {
		return nil, err
	}
	return &ClueOrganisationOrganisationUpdatedIterator{contract: _ClueOrganisation.contract, event: "OrganisationUpdated", logs: logs, sub: sub}, nil
}

// WatchOrganisationUpdated is a free log subscription operation binding the contract event 0x9b72a3c00de304b7ce04efcc4d8e2469379337175f6a83a4093a4eb85c89e493.
//
// Solidity: event OrganisationUpdated(address indexed organisation, string name, string website, bytes32 emailHash, address indexed sender)
func (_ClueOrganisation *ClueOrganisationFilterer) WatchOrganisationUpdated(opts *bind.WatchOpts, sink chan<- *ClueOrganisationOrganisationUpdated, organisation []common.Address, sender []common.Address) (event.Subscription, error) {

	var organisationRule []interface{}
	for _, organisationItem := range organisation {
		organisationRule = append(organisationRule, organisationItem)
	}

	var senderRule []interface{}
	for _, senderItem := range sender {
		senderRule = append(senderRule, senderItem)
	}

	logs, sub, err := _ClueOrganisation.contract.WatchLogs(opts, "OrganisationUpdated", organisationRule, senderRule)
	if err != nil {
		return nil, err
	}
	return event.NewSubscription(func(quit <-chan struct{}) error {
		defer sub.Unsubscribe()
		for {
			select {
			case log := <-logs:
				// New log arrived, parse the event and forward to the user
				event := new(ClueOrganisationOrganisationUpdated)
				if err := _ClueOrganisation.contract.UnpackLog(event, "OrganisationUpdated", log); err != nil {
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

// ParseOrganisationUpdated is a log parse operation binding the contract event 0x9b72a3c00de304b7ce04efcc4d8e2469379337175f6a83a4093a4eb85c89e493.
//
// Solidity: event OrganisationUpdated(address indexed organisation, string name, string website, bytes32 emailHash, address indexed sender)
func (_ClueOrganisation *ClueOrganisationFilterer) ParseOrganisationUpdated(log types.Log) (*ClueOrganisationOrganisationUpdated, error) {
	event := new(ClueOrganisationOrganisationUpdated)
	if err := _ClueOrganisation.contract.UnpackLog(event, "OrganisationUpdated", log); err != nil {
		return nil, err
	}
	event.Raw = log
	return event, nil
}

// ClueOrganisationOrganisationVerificationFlagSetIterator is returned from FilterOrganisationVerificationFlagSet and is used to iterate over the raw logs and unpacked data for OrganisationVerificationFlagSet events raised by the ClueOrganisation contract.
type ClueOrganisationOrganisationVerificationFlagSetIterator struct {
	Event *ClueOrganisationOrganisationVerificationFlagSet // Event containing the contract specifics and raw log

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
func (it *ClueOrganisationOrganisationVerificationFlagSetIterator) Next() bool {
	// If the iterator failed, stop iterating
	if it.fail != nil {
		return false
	}
	// If the iterator completed, deliver directly whatever's available
	if it.done {
		select {
		case log := <-it.logs:
			it.Event = new(ClueOrganisationOrganisationVerificationFlagSet)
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
		it.Event = new(ClueOrganisationOrganisationVerificationFlagSet)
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
func (it *ClueOrganisationOrganisationVerificationFlagSetIterator) Error() error {
	return it.fail
}

// Close terminates the iteration process, releasing any pending underlying
// resources.
func (it *ClueOrganisationOrganisationVerificationFlagSetIterator) Close() error {
	it.sub.Unsubscribe()
	return nil
}

// ClueOrganisationOrganisationVerificationFlagSet represents a OrganisationVerificationFlagSet event raised by the ClueOrganisation contract.
type ClueOrganisationOrganisationVerificationFlagSet struct {
	Organisation common.Address
	Flag         uint32
	Sender       common.Address
	Raw          types.Log // Blockchain specific contextual infos
}

// FilterOrganisationVerificationFlagSet is a free log retrieval operation binding the contract event 0x50e15e53157b02f3e503236e647b721c49065717784e9ba370145509bf3c9662.
//
// Solidity: event OrganisationVerificationFlagSet(address indexed organisation, uint32 flag, address indexed sender)
func (_ClueOrganisation *ClueOrganisationFilterer) FilterOrganisationVerificationFlagSet(opts *bind.FilterOpts, organisation []common.Address, sender []common.Address) (*ClueOrganisationOrganisationVerificationFlagSetIterator, error) {

	var organisationRule []interface{}
	for _, organisationItem := range organisation {
		organisationRule = append(organisationRule, organisationItem)
	}

	var senderRule []interface{}
	for _, senderItem := range sender {
		senderRule = append(senderRule, senderItem)
	}

	logs, sub, err := _ClueOrganisation.contract.FilterLogs(opts, "OrganisationVerificationFlagSet", organisationRule, senderRule)
	if err != nil {
		return nil, err
	}
	return &ClueOrganisationOrganisationVerificationFlagSetIterator{contract: _ClueOrganisation.contract, event: "OrganisationVerificationFlagSet", logs: logs, sub: sub}, nil
}

// WatchOrganisationVerificationFlagSet is a free log subscription operation binding the contract event 0x50e15e53157b02f3e503236e647b721c49065717784e9ba370145509bf3c9662.
//
// Solidity: event OrganisationVerificationFlagSet(address indexed organisation, uint32 flag, address indexed sender)
func (_ClueOrganisation *ClueOrganisationFilterer) WatchOrganisationVerificationFlagSet(opts *bind.WatchOpts, sink chan<- *ClueOrganisationOrganisationVerificationFlagSet, organisation []common.Address, sender []common.Address) (event.Subscription, error) {

	var organisationRule []interface{}
	for _, organisationItem := range organisation {
		organisationRule = append(organisationRule, organisationItem)
	}

	var senderRule []interface{}
	for _, senderItem := range sender {
		senderRule = append(senderRule, senderItem)
	}

	logs, sub, err := _ClueOrganisation.contract.WatchLogs(opts, "OrganisationVerificationFlagSet", organisationRule, senderRule)
	if err != nil {
		return nil, err
	}
	return event.NewSubscription(func(quit <-chan struct{}) error {
		defer sub.Unsubscribe()
		for {
			select {
			case log := <-logs:
				// New log arrived, parse the event and forward to the user
				event := new(ClueOrganisationOrganisationVerificationFlagSet)
				if err := _ClueOrganisation.contract.UnpackLog(event, "OrganisationVerificationFlagSet", log); err != nil {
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

// ParseOrganisationVerificationFlagSet is a log parse operation binding the contract event 0x50e15e53157b02f3e503236e647b721c49065717784e9ba370145509bf3c9662.
//
// Solidity: event OrganisationVerificationFlagSet(address indexed organisation, uint32 flag, address indexed sender)
func (_ClueOrganisation *ClueOrganisationFilterer) ParseOrganisationVerificationFlagSet(log types.Log) (*ClueOrganisationOrganisationVerificationFlagSet, error) {
	event := new(ClueOrganisationOrganisationVerificationFlagSet)
	if err := _ClueOrganisation.contract.UnpackLog(event, "OrganisationVerificationFlagSet", log); err != nil {
		return nil, err
	}
	event.Raw = log
	return event, nil
}

// ClueOrganisationRoleAdminChangedIterator is returned from FilterRoleAdminChanged and is used to iterate over the raw logs and unpacked data for RoleAdminChanged events raised by the ClueOrganisation contract.
type ClueOrganisationRoleAdminChangedIterator struct {
	Event *ClueOrganisationRoleAdminChanged // Event containing the contract specifics and raw log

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
func (it *ClueOrganisationRoleAdminChangedIterator) Next() bool {
	// If the iterator failed, stop iterating
	if it.fail != nil {
		return false
	}
	// If the iterator completed, deliver directly whatever's available
	if it.done {
		select {
		case log := <-it.logs:
			it.Event = new(ClueOrganisationRoleAdminChanged)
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
		it.Event = new(ClueOrganisationRoleAdminChanged)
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
func (it *ClueOrganisationRoleAdminChangedIterator) Error() error {
	return it.fail
}

// Close terminates the iteration process, releasing any pending underlying
// resources.
func (it *ClueOrganisationRoleAdminChangedIterator) Close() error {
	it.sub.Unsubscribe()
	return nil
}

// ClueOrganisationRoleAdminChanged represents a RoleAdminChanged event raised by the ClueOrganisation contract.
type ClueOrganisationRoleAdminChanged struct {
	Role              [32]byte
	PreviousAdminRole [32]byte
	NewAdminRole      [32]byte
	Raw               types.Log // Blockchain specific contextual infos
}

// FilterRoleAdminChanged is a free log retrieval operation binding the contract event 0xbd79b86ffe0ab8e8776151514217cd7cacd52c909f66475c3af44e129f0b00ff.
//
// Solidity: event RoleAdminChanged(bytes32 indexed role, bytes32 indexed previousAdminRole, bytes32 indexed newAdminRole)
func (_ClueOrganisation *ClueOrganisationFilterer) FilterRoleAdminChanged(opts *bind.FilterOpts, role [][32]byte, previousAdminRole [][32]byte, newAdminRole [][32]byte) (*ClueOrganisationRoleAdminChangedIterator, error) {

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

	logs, sub, err := _ClueOrganisation.contract.FilterLogs(opts, "RoleAdminChanged", roleRule, previousAdminRoleRule, newAdminRoleRule)
	if err != nil {
		return nil, err
	}
	return &ClueOrganisationRoleAdminChangedIterator{contract: _ClueOrganisation.contract, event: "RoleAdminChanged", logs: logs, sub: sub}, nil
}

// WatchRoleAdminChanged is a free log subscription operation binding the contract event 0xbd79b86ffe0ab8e8776151514217cd7cacd52c909f66475c3af44e129f0b00ff.
//
// Solidity: event RoleAdminChanged(bytes32 indexed role, bytes32 indexed previousAdminRole, bytes32 indexed newAdminRole)
func (_ClueOrganisation *ClueOrganisationFilterer) WatchRoleAdminChanged(opts *bind.WatchOpts, sink chan<- *ClueOrganisationRoleAdminChanged, role [][32]byte, previousAdminRole [][32]byte, newAdminRole [][32]byte) (event.Subscription, error) {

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

	logs, sub, err := _ClueOrganisation.contract.WatchLogs(opts, "RoleAdminChanged", roleRule, previousAdminRoleRule, newAdminRoleRule)
	if err != nil {
		return nil, err
	}
	return event.NewSubscription(func(quit <-chan struct{}) error {
		defer sub.Unsubscribe()
		for {
			select {
			case log := <-logs:
				// New log arrived, parse the event and forward to the user
				event := new(ClueOrganisationRoleAdminChanged)
				if err := _ClueOrganisation.contract.UnpackLog(event, "RoleAdminChanged", log); err != nil {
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
func (_ClueOrganisation *ClueOrganisationFilterer) ParseRoleAdminChanged(log types.Log) (*ClueOrganisationRoleAdminChanged, error) {
	event := new(ClueOrganisationRoleAdminChanged)
	if err := _ClueOrganisation.contract.UnpackLog(event, "RoleAdminChanged", log); err != nil {
		return nil, err
	}
	event.Raw = log
	return event, nil
}

// ClueOrganisationRoleGrantedIterator is returned from FilterRoleGranted and is used to iterate over the raw logs and unpacked data for RoleGranted events raised by the ClueOrganisation contract.
type ClueOrganisationRoleGrantedIterator struct {
	Event *ClueOrganisationRoleGranted // Event containing the contract specifics and raw log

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
func (it *ClueOrganisationRoleGrantedIterator) Next() bool {
	// If the iterator failed, stop iterating
	if it.fail != nil {
		return false
	}
	// If the iterator completed, deliver directly whatever's available
	if it.done {
		select {
		case log := <-it.logs:
			it.Event = new(ClueOrganisationRoleGranted)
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
		it.Event = new(ClueOrganisationRoleGranted)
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
func (it *ClueOrganisationRoleGrantedIterator) Error() error {
	return it.fail
}

// Close terminates the iteration process, releasing any pending underlying
// resources.
func (it *ClueOrganisationRoleGrantedIterator) Close() error {
	it.sub.Unsubscribe()
	return nil
}

// ClueOrganisationRoleGranted represents a RoleGranted event raised by the ClueOrganisation contract.
type ClueOrganisationRoleGranted struct {
	Role    [32]byte
	Account common.Address
	Sender  common.Address
	Raw     types.Log // Blockchain specific contextual infos
}

// FilterRoleGranted is a free log retrieval operation binding the contract event 0x2f8788117e7eff1d82e926ec794901d17c78024a50270940304540a733656f0d.
//
// Solidity: event RoleGranted(bytes32 indexed role, address indexed account, address indexed sender)
func (_ClueOrganisation *ClueOrganisationFilterer) FilterRoleGranted(opts *bind.FilterOpts, role [][32]byte, account []common.Address, sender []common.Address) (*ClueOrganisationRoleGrantedIterator, error) {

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

	logs, sub, err := _ClueOrganisation.contract.FilterLogs(opts, "RoleGranted", roleRule, accountRule, senderRule)
	if err != nil {
		return nil, err
	}
	return &ClueOrganisationRoleGrantedIterator{contract: _ClueOrganisation.contract, event: "RoleGranted", logs: logs, sub: sub}, nil
}

// WatchRoleGranted is a free log subscription operation binding the contract event 0x2f8788117e7eff1d82e926ec794901d17c78024a50270940304540a733656f0d.
//
// Solidity: event RoleGranted(bytes32 indexed role, address indexed account, address indexed sender)
func (_ClueOrganisation *ClueOrganisationFilterer) WatchRoleGranted(opts *bind.WatchOpts, sink chan<- *ClueOrganisationRoleGranted, role [][32]byte, account []common.Address, sender []common.Address) (event.Subscription, error) {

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

	logs, sub, err := _ClueOrganisation.contract.WatchLogs(opts, "RoleGranted", roleRule, accountRule, senderRule)
	if err != nil {
		return nil, err
	}
	return event.NewSubscription(func(quit <-chan struct{}) error {
		defer sub.Unsubscribe()
		for {
			select {
			case log := <-logs:
				// New log arrived, parse the event and forward to the user
				event := new(ClueOrganisationRoleGranted)
				if err := _ClueOrganisation.contract.UnpackLog(event, "RoleGranted", log); err != nil {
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
func (_ClueOrganisation *ClueOrganisationFilterer) ParseRoleGranted(log types.Log) (*ClueOrganisationRoleGranted, error) {
	event := new(ClueOrganisationRoleGranted)
	if err := _ClueOrganisation.contract.UnpackLog(event, "RoleGranted", log); err != nil {
		return nil, err
	}
	event.Raw = log
	return event, nil
}

// ClueOrganisationRoleRevokedIterator is returned from FilterRoleRevoked and is used to iterate over the raw logs and unpacked data for RoleRevoked events raised by the ClueOrganisation contract.
type ClueOrganisationRoleRevokedIterator struct {
	Event *ClueOrganisationRoleRevoked // Event containing the contract specifics and raw log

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
func (it *ClueOrganisationRoleRevokedIterator) Next() bool {
	// If the iterator failed, stop iterating
	if it.fail != nil {
		return false
	}
	// If the iterator completed, deliver directly whatever's available
	if it.done {
		select {
		case log := <-it.logs:
			it.Event = new(ClueOrganisationRoleRevoked)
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
		it.Event = new(ClueOrganisationRoleRevoked)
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
func (it *ClueOrganisationRoleRevokedIterator) Error() error {
	return it.fail
}

// Close terminates the iteration process, releasing any pending underlying
// resources.
func (it *ClueOrganisationRoleRevokedIterator) Close() error {
	it.sub.Unsubscribe()
	return nil
}

// ClueOrganisationRoleRevoked represents a RoleRevoked event raised by the ClueOrganisation contract.
type ClueOrganisationRoleRevoked struct {
	Role    [32]byte
	Account common.Address
	Sender  common.Address
	Raw     types.Log // Blockchain specific contextual infos
}

// FilterRoleRevoked is a free log retrieval operation binding the contract event 0xf6391f5c32d9c69d2a47ea670b442974b53935d1edc7fd64eb21e047a839171b.
//
// Solidity: event RoleRevoked(bytes32 indexed role, address indexed account, address indexed sender)
func (_ClueOrganisation *ClueOrganisationFilterer) FilterRoleRevoked(opts *bind.FilterOpts, role [][32]byte, account []common.Address, sender []common.Address) (*ClueOrganisationRoleRevokedIterator, error) {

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

	logs, sub, err := _ClueOrganisation.contract.FilterLogs(opts, "RoleRevoked", roleRule, accountRule, senderRule)
	if err != nil {
		return nil, err
	}
	return &ClueOrganisationRoleRevokedIterator{contract: _ClueOrganisation.contract, event: "RoleRevoked", logs: logs, sub: sub}, nil
}

// WatchRoleRevoked is a free log subscription operation binding the contract event 0xf6391f5c32d9c69d2a47ea670b442974b53935d1edc7fd64eb21e047a839171b.
//
// Solidity: event RoleRevoked(bytes32 indexed role, address indexed account, address indexed sender)
func (_ClueOrganisation *ClueOrganisationFilterer) WatchRoleRevoked(opts *bind.WatchOpts, sink chan<- *ClueOrganisationRoleRevoked, role [][32]byte, account []common.Address, sender []common.Address) (event.Subscription, error) {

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

	logs, sub, err := _ClueOrganisation.contract.WatchLogs(opts, "RoleRevoked", roleRule, accountRule, senderRule)
	if err != nil {
		return nil, err
	}
	return event.NewSubscription(func(quit <-chan struct{}) error {
		defer sub.Unsubscribe()
		for {
			select {
			case log := <-logs:
				// New log arrived, parse the event and forward to the user
				event := new(ClueOrganisationRoleRevoked)
				if err := _ClueOrganisation.contract.UnpackLog(event, "RoleRevoked", log); err != nil {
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
func (_ClueOrganisation *ClueOrganisationFilterer) ParseRoleRevoked(log types.Log) (*ClueOrganisationRoleRevoked, error) {
	event := new(ClueOrganisationRoleRevoked)
	if err := _ClueOrganisation.contract.UnpackLog(event, "RoleRevoked", log); err != nil {
		return nil, err
	}
	event.Raw = log
	return event, nil
}

// ClueOrganisationRouteCodeRegisteredIterator is returned from FilterRouteCodeRegistered and is used to iterate over the raw logs and unpacked data for RouteCodeRegistered events raised by the ClueOrganisation contract.
type ClueOrganisationRouteCodeRegisteredIterator struct {
	Event *ClueOrganisationRouteCodeRegistered // Event containing the contract specifics and raw log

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
func (it *ClueOrganisationRouteCodeRegisteredIterator) Next() bool {
	// If the iterator failed, stop iterating
	if it.fail != nil {
		return false
	}
	// If the iterator completed, deliver directly whatever's available
	if it.done {
		select {
		case log := <-it.logs:
			it.Event = new(ClueOrganisationRouteCodeRegistered)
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
		it.Event = new(ClueOrganisationRouteCodeRegistered)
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
func (it *ClueOrganisationRouteCodeRegisteredIterator) Error() error {
	return it.fail
}

// Close terminates the iteration process, releasing any pending underlying
// resources.
func (it *ClueOrganisationRouteCodeRegisteredIterator) Close() error {
	it.sub.Unsubscribe()
	return nil
}

// ClueOrganisationRouteCodeRegistered represents a RouteCodeRegistered event raised by the ClueOrganisation contract.
type ClueOrganisationRouteCodeRegistered struct {
	Code     uint32
	Name     string
	Checksum [32]byte
	Sender   common.Address
	Raw      types.Log // Blockchain specific contextual infos
}

// FilterRouteCodeRegistered is a free log retrieval operation binding the contract event 0xe905c49c7a621db7020de7ea9a5055066f24102c64ea4ea01a018fb2b66819c5.
//
// Solidity: event RouteCodeRegistered(uint32 indexed code, string name, bytes32 checksum, address indexed sender)
func (_ClueOrganisation *ClueOrganisationFilterer) FilterRouteCodeRegistered(opts *bind.FilterOpts, code []uint32, sender []common.Address) (*ClueOrganisationRouteCodeRegisteredIterator, error) {

	var codeRule []interface{}
	for _, codeItem := range code {
		codeRule = append(codeRule, codeItem)
	}

	var senderRule []interface{}
	for _, senderItem := range sender {
		senderRule = append(senderRule, senderItem)
	}

	logs, sub, err := _ClueOrganisation.contract.FilterLogs(opts, "RouteCodeRegistered", codeRule, senderRule)
	if err != nil {
		return nil, err
	}
	return &ClueOrganisationRouteCodeRegisteredIterator{contract: _ClueOrganisation.contract, event: "RouteCodeRegistered", logs: logs, sub: sub}, nil
}

// WatchRouteCodeRegistered is a free log subscription operation binding the contract event 0xe905c49c7a621db7020de7ea9a5055066f24102c64ea4ea01a018fb2b66819c5.
//
// Solidity: event RouteCodeRegistered(uint32 indexed code, string name, bytes32 checksum, address indexed sender)
func (_ClueOrganisation *ClueOrganisationFilterer) WatchRouteCodeRegistered(opts *bind.WatchOpts, sink chan<- *ClueOrganisationRouteCodeRegistered, code []uint32, sender []common.Address) (event.Subscription, error) {

	var codeRule []interface{}
	for _, codeItem := range code {
		codeRule = append(codeRule, codeItem)
	}

	var senderRule []interface{}
	for _, senderItem := range sender {
		senderRule = append(senderRule, senderItem)
	}

	logs, sub, err := _ClueOrganisation.contract.WatchLogs(opts, "RouteCodeRegistered", codeRule, senderRule)
	if err != nil {
		return nil, err
	}
	return event.NewSubscription(func(quit <-chan struct{}) error {
		defer sub.Unsubscribe()
		for {
			select {
			case log := <-logs:
				// New log arrived, parse the event and forward to the user
				event := new(ClueOrganisationRouteCodeRegistered)
				if err := _ClueOrganisation.contract.UnpackLog(event, "RouteCodeRegistered", log); err != nil {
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

// ParseRouteCodeRegistered is a log parse operation binding the contract event 0xe905c49c7a621db7020de7ea9a5055066f24102c64ea4ea01a018fb2b66819c5.
//
// Solidity: event RouteCodeRegistered(uint32 indexed code, string name, bytes32 checksum, address indexed sender)
func (_ClueOrganisation *ClueOrganisationFilterer) ParseRouteCodeRegistered(log types.Log) (*ClueOrganisationRouteCodeRegistered, error) {
	event := new(ClueOrganisationRouteCodeRegistered)
	if err := _ClueOrganisation.contract.UnpackLog(event, "RouteCodeRegistered", log); err != nil {
		return nil, err
	}
	event.Raw = log
	return event, nil
}

// ClueOrganisationSentinelRegistryURISetIterator is returned from FilterSentinelRegistryURISet and is used to iterate over the raw logs and unpacked data for SentinelRegistryURISet events raised by the ClueOrganisation contract.
type ClueOrganisationSentinelRegistryURISetIterator struct {
	Event *ClueOrganisationSentinelRegistryURISet // Event containing the contract specifics and raw log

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
func (it *ClueOrganisationSentinelRegistryURISetIterator) Next() bool {
	// If the iterator failed, stop iterating
	if it.fail != nil {
		return false
	}
	// If the iterator completed, deliver directly whatever's available
	if it.done {
		select {
		case log := <-it.logs:
			it.Event = new(ClueOrganisationSentinelRegistryURISet)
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
		it.Event = new(ClueOrganisationSentinelRegistryURISet)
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
func (it *ClueOrganisationSentinelRegistryURISetIterator) Error() error {
	return it.fail
}

// Close terminates the iteration process, releasing any pending underlying
// resources.
func (it *ClueOrganisationSentinelRegistryURISetIterator) Close() error {
	it.sub.Unsubscribe()
	return nil
}

// ClueOrganisationSentinelRegistryURISet represents a SentinelRegistryURISet event raised by the ClueOrganisation contract.
type ClueOrganisationSentinelRegistryURISet struct {
	Organisation common.Address
	Uri          string
	Sender       common.Address
	Raw          types.Log // Blockchain specific contextual infos
}

// FilterSentinelRegistryURISet is a free log retrieval operation binding the contract event 0x95ce5f57125f9407f8b8e5ba62c61876cc53907a9a5a4a274f1aaed29d94207c.
//
// Solidity: event SentinelRegistryURISet(address indexed organisation, string uri, address indexed sender)
func (_ClueOrganisation *ClueOrganisationFilterer) FilterSentinelRegistryURISet(opts *bind.FilterOpts, organisation []common.Address, sender []common.Address) (*ClueOrganisationSentinelRegistryURISetIterator, error) {

	var organisationRule []interface{}
	for _, organisationItem := range organisation {
		organisationRule = append(organisationRule, organisationItem)
	}

	var senderRule []interface{}
	for _, senderItem := range sender {
		senderRule = append(senderRule, senderItem)
	}

	logs, sub, err := _ClueOrganisation.contract.FilterLogs(opts, "SentinelRegistryURISet", organisationRule, senderRule)
	if err != nil {
		return nil, err
	}
	return &ClueOrganisationSentinelRegistryURISetIterator{contract: _ClueOrganisation.contract, event: "SentinelRegistryURISet", logs: logs, sub: sub}, nil
}

// WatchSentinelRegistryURISet is a free log subscription operation binding the contract event 0x95ce5f57125f9407f8b8e5ba62c61876cc53907a9a5a4a274f1aaed29d94207c.
//
// Solidity: event SentinelRegistryURISet(address indexed organisation, string uri, address indexed sender)
func (_ClueOrganisation *ClueOrganisationFilterer) WatchSentinelRegistryURISet(opts *bind.WatchOpts, sink chan<- *ClueOrganisationSentinelRegistryURISet, organisation []common.Address, sender []common.Address) (event.Subscription, error) {

	var organisationRule []interface{}
	for _, organisationItem := range organisation {
		organisationRule = append(organisationRule, organisationItem)
	}

	var senderRule []interface{}
	for _, senderItem := range sender {
		senderRule = append(senderRule, senderItem)
	}

	logs, sub, err := _ClueOrganisation.contract.WatchLogs(opts, "SentinelRegistryURISet", organisationRule, senderRule)
	if err != nil {
		return nil, err
	}
	return event.NewSubscription(func(quit <-chan struct{}) error {
		defer sub.Unsubscribe()
		for {
			select {
			case log := <-logs:
				// New log arrived, parse the event and forward to the user
				event := new(ClueOrganisationSentinelRegistryURISet)
				if err := _ClueOrganisation.contract.UnpackLog(event, "SentinelRegistryURISet", log); err != nil {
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

// ParseSentinelRegistryURISet is a log parse operation binding the contract event 0x95ce5f57125f9407f8b8e5ba62c61876cc53907a9a5a4a274f1aaed29d94207c.
//
// Solidity: event SentinelRegistryURISet(address indexed organisation, string uri, address indexed sender)
func (_ClueOrganisation *ClueOrganisationFilterer) ParseSentinelRegistryURISet(log types.Log) (*ClueOrganisationSentinelRegistryURISet, error) {
	event := new(ClueOrganisationSentinelRegistryURISet)
	if err := _ClueOrganisation.contract.UnpackLog(event, "SentinelRegistryURISet", log); err != nil {
		return nil, err
	}
	event.Raw = log
	return event, nil
}

// ClueOrganisationSignerAddedIterator is returned from FilterSignerAdded and is used to iterate over the raw logs and unpacked data for SignerAdded events raised by the ClueOrganisation contract.
type ClueOrganisationSignerAddedIterator struct {
	Event *ClueOrganisationSignerAdded // Event containing the contract specifics and raw log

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
func (it *ClueOrganisationSignerAddedIterator) Next() bool {
	// If the iterator failed, stop iterating
	if it.fail != nil {
		return false
	}
	// If the iterator completed, deliver directly whatever's available
	if it.done {
		select {
		case log := <-it.logs:
			it.Event = new(ClueOrganisationSignerAdded)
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
		it.Event = new(ClueOrganisationSignerAdded)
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
func (it *ClueOrganisationSignerAddedIterator) Error() error {
	return it.fail
}

// Close terminates the iteration process, releasing any pending underlying
// resources.
func (it *ClueOrganisationSignerAddedIterator) Close() error {
	it.sub.Unsubscribe()
	return nil
}

// ClueOrganisationSignerAdded represents a SignerAdded event raised by the ClueOrganisation contract.
type ClueOrganisationSignerAdded struct {
	Signer [32]byte
	Sender common.Address
	Raw    types.Log // Blockchain specific contextual infos
}

// FilterSignerAdded is a free log retrieval operation binding the contract event 0x0d2f1f69730ee578b776ca98162a7387a23caaeb85961f3d487387a62756070e.
//
// Solidity: event SignerAdded(bytes32 indexed signer, address indexed sender)
func (_ClueOrganisation *ClueOrganisationFilterer) FilterSignerAdded(opts *bind.FilterOpts, signer [][32]byte, sender []common.Address) (*ClueOrganisationSignerAddedIterator, error) {

	var signerRule []interface{}
	for _, signerItem := range signer {
		signerRule = append(signerRule, signerItem)
	}
	var senderRule []interface{}
	for _, senderItem := range sender {
		senderRule = append(senderRule, senderItem)
	}

	logs, sub, err := _ClueOrganisation.contract.FilterLogs(opts, "SignerAdded", signerRule, senderRule)
	if err != nil {
		return nil, err
	}
	return &ClueOrganisationSignerAddedIterator{contract: _ClueOrganisation.contract, event: "SignerAdded", logs: logs, sub: sub}, nil
}

// WatchSignerAdded is a free log subscription operation binding the contract event 0x0d2f1f69730ee578b776ca98162a7387a23caaeb85961f3d487387a62756070e.
//
// Solidity: event SignerAdded(bytes32 indexed signer, address indexed sender)
func (_ClueOrganisation *ClueOrganisationFilterer) WatchSignerAdded(opts *bind.WatchOpts, sink chan<- *ClueOrganisationSignerAdded, signer [][32]byte, sender []common.Address) (event.Subscription, error) {

	var signerRule []interface{}
	for _, signerItem := range signer {
		signerRule = append(signerRule, signerItem)
	}
	var senderRule []interface{}
	for _, senderItem := range sender {
		senderRule = append(senderRule, senderItem)
	}

	logs, sub, err := _ClueOrganisation.contract.WatchLogs(opts, "SignerAdded", signerRule, senderRule)
	if err != nil {
		return nil, err
	}
	return event.NewSubscription(func(quit <-chan struct{}) error {
		defer sub.Unsubscribe()
		for {
			select {
			case log := <-logs:
				// New log arrived, parse the event and forward to the user
				event := new(ClueOrganisationSignerAdded)
				if err := _ClueOrganisation.contract.UnpackLog(event, "SignerAdded", log); err != nil {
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

// ParseSignerAdded is a log parse operation binding the contract event 0x0d2f1f69730ee578b776ca98162a7387a23caaeb85961f3d487387a62756070e.
//
// Solidity: event SignerAdded(bytes32 indexed signer, address indexed sender)
func (_ClueOrganisation *ClueOrganisationFilterer) ParseSignerAdded(log types.Log) (*ClueOrganisationSignerAdded, error) {
	event := new(ClueOrganisationSignerAdded)
	if err := _ClueOrganisation.contract.UnpackLog(event, "SignerAdded", log); err != nil {
		return nil, err
	}
	event.Raw = log
	return event, nil
}

// ClueOrganisationSignerBreachedIterator is returned from FilterSignerBreached and is used to iterate over the raw logs and unpacked data for SignerBreached events raised by the ClueOrganisation contract.
type ClueOrganisationSignerBreachedIterator struct {
	Event *ClueOrganisationSignerBreached // Event containing the contract specifics and raw log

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
func (it *ClueOrganisationSignerBreachedIterator) Next() bool {
	// If the iterator failed, stop iterating
	if it.fail != nil {
		return false
	}
	// If the iterator completed, deliver directly whatever's available
	if it.done {
		select {
		case log := <-it.logs:
			it.Event = new(ClueOrganisationSignerBreached)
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
		it.Event = new(ClueOrganisationSignerBreached)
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
func (it *ClueOrganisationSignerBreachedIterator) Error() error {
	return it.fail
}

// Close terminates the iteration process, releasing any pending underlying
// resources.
func (it *ClueOrganisationSignerBreachedIterator) Close() error {
	it.sub.Unsubscribe()
	return nil
}

// ClueOrganisationSignerBreached represents a SignerBreached event raised by the ClueOrganisation contract.
type ClueOrganisationSignerBreached struct {
	Signer [32]byte
	Sender common.Address
	Raw    types.Log // Blockchain specific contextual infos
}

// FilterSignerBreached is a free log retrieval operation binding the contract event 0x3dc9557ab241d2052c731eb090d43879fe210afdfd194164c505a9222bc4c189.
//
// Solidity: event SignerBreached(bytes32 indexed signer, address indexed sender)
func (_ClueOrganisation *ClueOrganisationFilterer) FilterSignerBreached(opts *bind.FilterOpts, signer [][32]byte, sender []common.Address) (*ClueOrganisationSignerBreachedIterator, error) {

	var signerRule []interface{}
	for _, signerItem := range signer {
		signerRule = append(signerRule, signerItem)
	}
	var senderRule []interface{}
	for _, senderItem := range sender {
		senderRule = append(senderRule, senderItem)
	}

	logs, sub, err := _ClueOrganisation.contract.FilterLogs(opts, "SignerBreached", signerRule, senderRule)
	if err != nil {
		return nil, err
	}
	return &ClueOrganisationSignerBreachedIterator{contract: _ClueOrganisation.contract, event: "SignerBreached", logs: logs, sub: sub}, nil
}

// WatchSignerBreached is a free log subscription operation binding the contract event 0x3dc9557ab241d2052c731eb090d43879fe210afdfd194164c505a9222bc4c189.
//
// Solidity: event SignerBreached(bytes32 indexed signer, address indexed sender)
func (_ClueOrganisation *ClueOrganisationFilterer) WatchSignerBreached(opts *bind.WatchOpts, sink chan<- *ClueOrganisationSignerBreached, signer [][32]byte, sender []common.Address) (event.Subscription, error) {

	var signerRule []interface{}
	for _, signerItem := range signer {
		signerRule = append(signerRule, signerItem)
	}
	var senderRule []interface{}
	for _, senderItem := range sender {
		senderRule = append(senderRule, senderItem)
	}

	logs, sub, err := _ClueOrganisation.contract.WatchLogs(opts, "SignerBreached", signerRule, senderRule)
	if err != nil {
		return nil, err
	}
	return event.NewSubscription(func(quit <-chan struct{}) error {
		defer sub.Unsubscribe()
		for {
			select {
			case log := <-logs:
				// New log arrived, parse the event and forward to the user
				event := new(ClueOrganisationSignerBreached)
				if err := _ClueOrganisation.contract.UnpackLog(event, "SignerBreached", log); err != nil {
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

// ParseSignerBreached is a log parse operation binding the contract event 0x3dc9557ab241d2052c731eb090d43879fe210afdfd194164c505a9222bc4c189.
//
// Solidity: event SignerBreached(bytes32 indexed signer, address indexed sender)
func (_ClueOrganisation *ClueOrganisationFilterer) ParseSignerBreached(log types.Log) (*ClueOrganisationSignerBreached, error) {
	event := new(ClueOrganisationSignerBreached)
	if err := _ClueOrganisation.contract.UnpackLog(event, "SignerBreached", log); err != nil {
		return nil, err
	}
	event.Raw = log
	return event, nil
}

// ClueOrganisationStaticCodeRegisteredIterator is returned from FilterStaticCodeRegistered and is used to iterate over the raw logs and unpacked data for StaticCodeRegistered events raised by the ClueOrganisation contract.
type ClueOrganisationStaticCodeRegisteredIterator struct {
	Event *ClueOrganisationStaticCodeRegistered // Event containing the contract specifics and raw log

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
func (it *ClueOrganisationStaticCodeRegisteredIterator) Next() bool {
	// If the iterator failed, stop iterating
	if it.fail != nil {
		return false
	}
	// If the iterator completed, deliver directly whatever's available
	if it.done {
		select {
		case log := <-it.logs:
			it.Event = new(ClueOrganisationStaticCodeRegistered)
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
		it.Event = new(ClueOrganisationStaticCodeRegistered)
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
func (it *ClueOrganisationStaticCodeRegisteredIterator) Error() error {
	return it.fail
}

// Close terminates the iteration process, releasing any pending underlying
// resources.
func (it *ClueOrganisationStaticCodeRegisteredIterator) Close() error {
	it.sub.Unsubscribe()
	return nil
}

// ClueOrganisationStaticCodeRegistered represents a StaticCodeRegistered event raised by the ClueOrganisation contract.
type ClueOrganisationStaticCodeRegistered struct {
	Code     uint32
	Name     string
	Network  string
	Checksum [32]byte
	Sender   common.Address
	Raw      types.Log // Blockchain specific contextual infos
}

// FilterStaticCodeRegistered is a free log retrieval operation binding the contract event 0xf085998ad3c47c70279b715d569078fd7c919ddf31fe4f8f54deddb22f412440.
//
// Solidity: event StaticCodeRegistered(uint32 indexed code, string name, string network, bytes32 checksum, address indexed sender)
func (_ClueOrganisation *ClueOrganisationFilterer) FilterStaticCodeRegistered(opts *bind.FilterOpts, code []uint32, sender []common.Address) (*ClueOrganisationStaticCodeRegisteredIterator, error) {

	var codeRule []interface{}
	for _, codeItem := range code {
		codeRule = append(codeRule, codeItem)
	}

	var senderRule []interface{}
	for _, senderItem := range sender {
		senderRule = append(senderRule, senderItem)
	}

	logs, sub, err := _ClueOrganisation.contract.FilterLogs(opts, "StaticCodeRegistered", codeRule, senderRule)
	if err != nil {
		return nil, err
	}
	return &ClueOrganisationStaticCodeRegisteredIterator{contract: _ClueOrganisation.contract, event: "StaticCodeRegistered", logs: logs, sub: sub}, nil
}

// WatchStaticCodeRegistered is a free log subscription operation binding the contract event 0xf085998ad3c47c70279b715d569078fd7c919ddf31fe4f8f54deddb22f412440.
//
// Solidity: event StaticCodeRegistered(uint32 indexed code, string name, string network, bytes32 checksum, address indexed sender)
func (_ClueOrganisation *ClueOrganisationFilterer) WatchStaticCodeRegistered(opts *bind.WatchOpts, sink chan<- *ClueOrganisationStaticCodeRegistered, code []uint32, sender []common.Address) (event.Subscription, error) {

	var codeRule []interface{}
	for _, codeItem := range code {
		codeRule = append(codeRule, codeItem)
	}

	var senderRule []interface{}
	for _, senderItem := range sender {
		senderRule = append(senderRule, senderItem)
	}

	logs, sub, err := _ClueOrganisation.contract.WatchLogs(opts, "StaticCodeRegistered", codeRule, senderRule)
	if err != nil {
		return nil, err
	}
	return event.NewSubscription(func(quit <-chan struct{}) error {
		defer sub.Unsubscribe()
		for {
			select {
			case log := <-logs:
				// New log arrived, parse the event and forward to the user
				event := new(ClueOrganisationStaticCodeRegistered)
				if err := _ClueOrganisation.contract.UnpackLog(event, "StaticCodeRegistered", log); err != nil {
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

// ParseStaticCodeRegistered is a log parse operation binding the contract event 0xf085998ad3c47c70279b715d569078fd7c919ddf31fe4f8f54deddb22f412440.
//
// Solidity: event StaticCodeRegistered(uint32 indexed code, string name, string network, bytes32 checksum, address indexed sender)
func (_ClueOrganisation *ClueOrganisationFilterer) ParseStaticCodeRegistered(log types.Log) (*ClueOrganisationStaticCodeRegistered, error) {
	event := new(ClueOrganisationStaticCodeRegistered)
	if err := _ClueOrganisation.contract.UnpackLog(event, "StaticCodeRegistered", log); err != nil {
		return nil, err
	}
	event.Raw = log
	return event, nil
}

// ClueOrganisationStaticCodesLinkedIterator is returned from FilterStaticCodesLinked and is used to iterate over the raw logs and unpacked data for StaticCodesLinked events raised by the ClueOrganisation contract.
type ClueOrganisationStaticCodesLinkedIterator struct {
	Event *ClueOrganisationStaticCodesLinked // Event containing the contract specifics and raw log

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
func (it *ClueOrganisationStaticCodesLinkedIterator) Next() bool {
	// If the iterator failed, stop iterating
	if it.fail != nil {
		return false
	}
	// If the iterator completed, deliver directly whatever's available
	if it.done {
		select {
		case log := <-it.logs:
			it.Event = new(ClueOrganisationStaticCodesLinked)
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
		it.Event = new(ClueOrganisationStaticCodesLinked)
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
func (it *ClueOrganisationStaticCodesLinkedIterator) Error() error {
	return it.fail
}

// Close terminates the iteration process, releasing any pending underlying
// resources.
func (it *ClueOrganisationStaticCodesLinkedIterator) Close() error {
	it.sub.Unsubscribe()
	return nil
}

// ClueOrganisationStaticCodesLinked represents a StaticCodesLinked event raised by the ClueOrganisation contract.
type ClueOrganisationStaticCodesLinked struct {
	RouteCode uint32
	Code      []uint32
	Sender    common.Address
	Raw       types.Log // Blockchain specific contextual infos
}

// FilterStaticCodesLinked is a free log retrieval operation binding the contract event 0xeebeab3925f09eac306f7b8d9b087762c8c677ab1625c8fcc9cc59b2f6f77157.
//
// Solidity: event StaticCodesLinked(uint32 indexed routeCode, uint32[] code, address indexed sender)
func (_ClueOrganisation *ClueOrganisationFilterer) FilterStaticCodesLinked(opts *bind.FilterOpts, routeCode []uint32, sender []common.Address) (*ClueOrganisationStaticCodesLinkedIterator, error) {

	var routeCodeRule []interface{}
	for _, routeCodeItem := range routeCode {
		routeCodeRule = append(routeCodeRule, routeCodeItem)
	}

	var senderRule []interface{}
	for _, senderItem := range sender {
		senderRule = append(senderRule, senderItem)
	}

	logs, sub, err := _ClueOrganisation.contract.FilterLogs(opts, "StaticCodesLinked", routeCodeRule, senderRule)
	if err != nil {
		return nil, err
	}
	return &ClueOrganisationStaticCodesLinkedIterator{contract: _ClueOrganisation.contract, event: "StaticCodesLinked", logs: logs, sub: sub}, nil
}

// WatchStaticCodesLinked is a free log subscription operation binding the contract event 0xeebeab3925f09eac306f7b8d9b087762c8c677ab1625c8fcc9cc59b2f6f77157.
//
// Solidity: event StaticCodesLinked(uint32 indexed routeCode, uint32[] code, address indexed sender)
func (_ClueOrganisation *ClueOrganisationFilterer) WatchStaticCodesLinked(opts *bind.WatchOpts, sink chan<- *ClueOrganisationStaticCodesLinked, routeCode []uint32, sender []common.Address) (event.Subscription, error) {

	var routeCodeRule []interface{}
	for _, routeCodeItem := range routeCode {
		routeCodeRule = append(routeCodeRule, routeCodeItem)
	}

	var senderRule []interface{}
	for _, senderItem := range sender {
		senderRule = append(senderRule, senderItem)
	}

	logs, sub, err := _ClueOrganisation.contract.WatchLogs(opts, "StaticCodesLinked", routeCodeRule, senderRule)
	if err != nil {
		return nil, err
	}
	return event.NewSubscription(func(quit <-chan struct{}) error {
		defer sub.Unsubscribe()
		for {
			select {
			case log := <-logs:
				// New log arrived, parse the event and forward to the user
				event := new(ClueOrganisationStaticCodesLinked)
				if err := _ClueOrganisation.contract.UnpackLog(event, "StaticCodesLinked", log); err != nil {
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

// ParseStaticCodesLinked is a log parse operation binding the contract event 0xeebeab3925f09eac306f7b8d9b087762c8c677ab1625c8fcc9cc59b2f6f77157.
//
// Solidity: event StaticCodesLinked(uint32 indexed routeCode, uint32[] code, address indexed sender)
func (_ClueOrganisation *ClueOrganisationFilterer) ParseStaticCodesLinked(log types.Log) (*ClueOrganisationStaticCodesLinked, error) {
	event := new(ClueOrganisationStaticCodesLinked)
	if err := _ClueOrganisation.contract.UnpackLog(event, "StaticCodesLinked", log); err != nil {
		return nil, err
	}
	event.Raw = log
	return event, nil
}

// ClueOrganisationStaticCodesUnlinkedIterator is returned from FilterStaticCodesUnlinked and is used to iterate over the raw logs and unpacked data for StaticCodesUnlinked events raised by the ClueOrganisation contract.
type ClueOrganisationStaticCodesUnlinkedIterator struct {
	Event *ClueOrganisationStaticCodesUnlinked // Event containing the contract specifics and raw log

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
func (it *ClueOrganisationStaticCodesUnlinkedIterator) Next() bool {
	// If the iterator failed, stop iterating
	if it.fail != nil {
		return false
	}
	// If the iterator completed, deliver directly whatever's available
	if it.done {
		select {
		case log := <-it.logs:
			it.Event = new(ClueOrganisationStaticCodesUnlinked)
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
		it.Event = new(ClueOrganisationStaticCodesUnlinked)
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
func (it *ClueOrganisationStaticCodesUnlinkedIterator) Error() error {
	return it.fail
}

// Close terminates the iteration process, releasing any pending underlying
// resources.
func (it *ClueOrganisationStaticCodesUnlinkedIterator) Close() error {
	it.sub.Unsubscribe()
	return nil
}

// ClueOrganisationStaticCodesUnlinked represents a StaticCodesUnlinked event raised by the ClueOrganisation contract.
type ClueOrganisationStaticCodesUnlinked struct {
	RouteCode uint32
	Code      []uint32
	Sender    common.Address
	Raw       types.Log // Blockchain specific contextual infos
}

// FilterStaticCodesUnlinked is a free log retrieval operation binding the contract event 0x0f34b5953f694fc2cfef1a9d94237a03e497a676e14bdee9eee1a6676b085a72.
//
// Solidity: event StaticCodesUnlinked(uint32 indexed routeCode, uint32[] code, address indexed sender)
func (_ClueOrganisation *ClueOrganisationFilterer) FilterStaticCodesUnlinked(opts *bind.FilterOpts, routeCode []uint32, sender []common.Address) (*ClueOrganisationStaticCodesUnlinkedIterator, error) {

	var routeCodeRule []interface{}
	for _, routeCodeItem := range routeCode {
		routeCodeRule = append(routeCodeRule, routeCodeItem)
	}

	var senderRule []interface{}
	for _, senderItem := range sender {
		senderRule = append(senderRule, senderItem)
	}

	logs, sub, err := _ClueOrganisation.contract.FilterLogs(opts, "StaticCodesUnlinked", routeCodeRule, senderRule)
	if err != nil {
		return nil, err
	}
	return &ClueOrganisationStaticCodesUnlinkedIterator{contract: _ClueOrganisation.contract, event: "StaticCodesUnlinked", logs: logs, sub: sub}, nil
}

// WatchStaticCodesUnlinked is a free log subscription operation binding the contract event 0x0f34b5953f694fc2cfef1a9d94237a03e497a676e14bdee9eee1a6676b085a72.
//
// Solidity: event StaticCodesUnlinked(uint32 indexed routeCode, uint32[] code, address indexed sender)
func (_ClueOrganisation *ClueOrganisationFilterer) WatchStaticCodesUnlinked(opts *bind.WatchOpts, sink chan<- *ClueOrganisationStaticCodesUnlinked, routeCode []uint32, sender []common.Address) (event.Subscription, error) {

	var routeCodeRule []interface{}
	for _, routeCodeItem := range routeCode {
		routeCodeRule = append(routeCodeRule, routeCodeItem)
	}

	var senderRule []interface{}
	for _, senderItem := range sender {
		senderRule = append(senderRule, senderItem)
	}

	logs, sub, err := _ClueOrganisation.contract.WatchLogs(opts, "StaticCodesUnlinked", routeCodeRule, senderRule)
	if err != nil {
		return nil, err
	}
	return event.NewSubscription(func(quit <-chan struct{}) error {
		defer sub.Unsubscribe()
		for {
			select {
			case log := <-logs:
				// New log arrived, parse the event and forward to the user
				event := new(ClueOrganisationStaticCodesUnlinked)
				if err := _ClueOrganisation.contract.UnpackLog(event, "StaticCodesUnlinked", log); err != nil {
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

// ParseStaticCodesUnlinked is a log parse operation binding the contract event 0x0f34b5953f694fc2cfef1a9d94237a03e497a676e14bdee9eee1a6676b085a72.
//
// Solidity: event StaticCodesUnlinked(uint32 indexed routeCode, uint32[] code, address indexed sender)
func (_ClueOrganisation *ClueOrganisationFilterer) ParseStaticCodesUnlinked(log types.Log) (*ClueOrganisationStaticCodesUnlinked, error) {
	event := new(ClueOrganisationStaticCodesUnlinked)
	if err := _ClueOrganisation.contract.UnpackLog(event, "StaticCodesUnlinked", log); err != nil {
		return nil, err
	}
	event.Raw = log
	return event, nil
}
