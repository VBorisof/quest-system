// Code generated - DO NOT EDIT.
// This file is a generated binding and any manual changes will be lost.

package contracts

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

// QuestSystemMetaData contains all meta data concerning the QuestSystem contract.
var QuestSystemMetaData = &bind.MetaData{
	ABI: "[{\"anonymous\":false,\"inputs\":[{\"indexed\":true,\"internalType\":\"address\",\"name\":\"user\",\"type\":\"address\"},{\"indexed\":false,\"internalType\":\"uint256\",\"name\":\"amount\",\"type\":\"uint256\"},{\"indexed\":false,\"internalType\":\"string\",\"name\":\"questId\",\"type\":\"string\"}],\"name\":\"PointsGranted\",\"type\":\"event\"},{\"inputs\":[{\"internalType\":\"address\",\"name\":\"user\",\"type\":\"address\"},{\"internalType\":\"uint256\",\"name\":\"amount\",\"type\":\"uint256\"},{\"internalType\":\"string\",\"name\":\"questId\",\"type\":\"string\"}],\"name\":\"grantPoints\",\"outputs\":[],\"stateMutability\":\"nonpayable\",\"type\":\"function\"},{\"inputs\":[],\"name\":\"owner\",\"outputs\":[{\"internalType\":\"address\",\"name\":\"\",\"type\":\"address\"}],\"stateMutability\":\"view\",\"type\":\"function\"},{\"inputs\":[{\"internalType\":\"address\",\"name\":\"\",\"type\":\"address\"}],\"name\":\"questPoints\",\"outputs\":[{\"internalType\":\"uint256\",\"name\":\"\",\"type\":\"uint256\"}],\"stateMutability\":\"view\",\"type\":\"function\"}]",
}

// QuestSystemABI is the input ABI used to generate the binding from.
// Deprecated: Use QuestSystemMetaData.ABI instead.
var QuestSystemABI = QuestSystemMetaData.ABI

// QuestSystem is an auto generated Go binding around an Ethereum contract.
type QuestSystem struct {
	QuestSystemCaller     // Read-only binding to the contract
	QuestSystemTransactor // Write-only binding to the contract
	QuestSystemFilterer   // Log filterer for contract events
}

// QuestSystemCaller is an auto generated read-only Go binding around an Ethereum contract.
type QuestSystemCaller struct {
	contract *bind.BoundContract // Generic contract wrapper for the low level calls
}

// QuestSystemTransactor is an auto generated write-only Go binding around an Ethereum contract.
type QuestSystemTransactor struct {
	contract *bind.BoundContract // Generic contract wrapper for the low level calls
}

// QuestSystemFilterer is an auto generated log filtering Go binding around an Ethereum contract events.
type QuestSystemFilterer struct {
	contract *bind.BoundContract // Generic contract wrapper for the low level calls
}

// QuestSystemSession is an auto generated Go binding around an Ethereum contract,
// with pre-set call and transact options.
type QuestSystemSession struct {
	Contract     *QuestSystem      // Generic contract binding to set the session for
	CallOpts     bind.CallOpts     // Call options to use throughout this session
	TransactOpts bind.TransactOpts // Transaction auth options to use throughout this session
}

// QuestSystemCallerSession is an auto generated read-only Go binding around an Ethereum contract,
// with pre-set call options.
type QuestSystemCallerSession struct {
	Contract *QuestSystemCaller // Generic contract caller binding to set the session for
	CallOpts bind.CallOpts      // Call options to use throughout this session
}

// QuestSystemTransactorSession is an auto generated write-only Go binding around an Ethereum contract,
// with pre-set transact options.
type QuestSystemTransactorSession struct {
	Contract     *QuestSystemTransactor // Generic contract transactor binding to set the session for
	TransactOpts bind.TransactOpts      // Transaction auth options to use throughout this session
}

// QuestSystemRaw is an auto generated low-level Go binding around an Ethereum contract.
type QuestSystemRaw struct {
	Contract *QuestSystem // Generic contract binding to access the raw methods on
}

// QuestSystemCallerRaw is an auto generated low-level read-only Go binding around an Ethereum contract.
type QuestSystemCallerRaw struct {
	Contract *QuestSystemCaller // Generic read-only contract binding to access the raw methods on
}

// QuestSystemTransactorRaw is an auto generated low-level write-only Go binding around an Ethereum contract.
type QuestSystemTransactorRaw struct {
	Contract *QuestSystemTransactor // Generic write-only contract binding to access the raw methods on
}

// NewQuestSystem creates a new instance of QuestSystem, bound to a specific deployed contract.
func NewQuestSystem(address common.Address, backend bind.ContractBackend) (*QuestSystem, error) {
	contract, err := bindQuestSystem(address, backend, backend, backend)
	if err != nil {
		return nil, err
	}
	return &QuestSystem{QuestSystemCaller: QuestSystemCaller{contract: contract}, QuestSystemTransactor: QuestSystemTransactor{contract: contract}, QuestSystemFilterer: QuestSystemFilterer{contract: contract}}, nil
}

// NewQuestSystemCaller creates a new read-only instance of QuestSystem, bound to a specific deployed contract.
func NewQuestSystemCaller(address common.Address, caller bind.ContractCaller) (*QuestSystemCaller, error) {
	contract, err := bindQuestSystem(address, caller, nil, nil)
	if err != nil {
		return nil, err
	}
	return &QuestSystemCaller{contract: contract}, nil
}

// NewQuestSystemTransactor creates a new write-only instance of QuestSystem, bound to a specific deployed contract.
func NewQuestSystemTransactor(address common.Address, transactor bind.ContractTransactor) (*QuestSystemTransactor, error) {
	contract, err := bindQuestSystem(address, nil, transactor, nil)
	if err != nil {
		return nil, err
	}
	return &QuestSystemTransactor{contract: contract}, nil
}

// NewQuestSystemFilterer creates a new log filterer instance of QuestSystem, bound to a specific deployed contract.
func NewQuestSystemFilterer(address common.Address, filterer bind.ContractFilterer) (*QuestSystemFilterer, error) {
	contract, err := bindQuestSystem(address, nil, nil, filterer)
	if err != nil {
		return nil, err
	}
	return &QuestSystemFilterer{contract: contract}, nil
}

// bindQuestSystem binds a generic wrapper to an already deployed contract.
func bindQuestSystem(address common.Address, caller bind.ContractCaller, transactor bind.ContractTransactor, filterer bind.ContractFilterer) (*bind.BoundContract, error) {
	parsed, err := QuestSystemMetaData.GetAbi()
	if err != nil {
		return nil, err
	}
	return bind.NewBoundContract(address, *parsed, caller, transactor, filterer), nil
}

// Call invokes the (constant) contract method with params as input values and
// sets the output to result. The result type might be a single field for simple
// returns, a slice of interfaces for anonymous returns and a struct for named
// returns.
func (_QuestSystem *QuestSystemRaw) Call(opts *bind.CallOpts, result *[]interface{}, method string, params ...interface{}) error {
	return _QuestSystem.Contract.QuestSystemCaller.contract.Call(opts, result, method, params...)
}

// Transfer initiates a plain transaction to move funds to the contract, calling
// its default method if one is available.
func (_QuestSystem *QuestSystemRaw) Transfer(opts *bind.TransactOpts) (*types.Transaction, error) {
	return _QuestSystem.Contract.QuestSystemTransactor.contract.Transfer(opts)
}

// Transact invokes the (paid) contract method with params as input values.
func (_QuestSystem *QuestSystemRaw) Transact(opts *bind.TransactOpts, method string, params ...interface{}) (*types.Transaction, error) {
	return _QuestSystem.Contract.QuestSystemTransactor.contract.Transact(opts, method, params...)
}

// Call invokes the (constant) contract method with params as input values and
// sets the output to result. The result type might be a single field for simple
// returns, a slice of interfaces for anonymous returns and a struct for named
// returns.
func (_QuestSystem *QuestSystemCallerRaw) Call(opts *bind.CallOpts, result *[]interface{}, method string, params ...interface{}) error {
	return _QuestSystem.Contract.contract.Call(opts, result, method, params...)
}

// Transfer initiates a plain transaction to move funds to the contract, calling
// its default method if one is available.
func (_QuestSystem *QuestSystemTransactorRaw) Transfer(opts *bind.TransactOpts) (*types.Transaction, error) {
	return _QuestSystem.Contract.contract.Transfer(opts)
}

// Transact invokes the (paid) contract method with params as input values.
func (_QuestSystem *QuestSystemTransactorRaw) Transact(opts *bind.TransactOpts, method string, params ...interface{}) (*types.Transaction, error) {
	return _QuestSystem.Contract.contract.Transact(opts, method, params...)
}

// Owner is a free data retrieval call binding the contract method 0x8da5cb5b.
//
// Solidity: function owner() view returns(address)
func (_QuestSystem *QuestSystemCaller) Owner(opts *bind.CallOpts) (common.Address, error) {
	var out []interface{}
	err := _QuestSystem.contract.Call(opts, &out, "owner")

	if err != nil {
		return *new(common.Address), err
	}

	out0 := *abi.ConvertType(out[0], new(common.Address)).(*common.Address)

	return out0, err

}

// Owner is a free data retrieval call binding the contract method 0x8da5cb5b.
//
// Solidity: function owner() view returns(address)
func (_QuestSystem *QuestSystemSession) Owner() (common.Address, error) {
	return _QuestSystem.Contract.Owner(&_QuestSystem.CallOpts)
}

// Owner is a free data retrieval call binding the contract method 0x8da5cb5b.
//
// Solidity: function owner() view returns(address)
func (_QuestSystem *QuestSystemCallerSession) Owner() (common.Address, error) {
	return _QuestSystem.Contract.Owner(&_QuestSystem.CallOpts)
}

// QuestPoints is a free data retrieval call binding the contract method 0x136aafd5.
//
// Solidity: function questPoints(address ) view returns(uint256)
func (_QuestSystem *QuestSystemCaller) QuestPoints(opts *bind.CallOpts, arg0 common.Address) (*big.Int, error) {
	var out []interface{}
	err := _QuestSystem.contract.Call(opts, &out, "questPoints", arg0)

	if err != nil {
		return *new(*big.Int), err
	}

	out0 := *abi.ConvertType(out[0], new(*big.Int)).(**big.Int)

	return out0, err

}

// QuestPoints is a free data retrieval call binding the contract method 0x136aafd5.
//
// Solidity: function questPoints(address ) view returns(uint256)
func (_QuestSystem *QuestSystemSession) QuestPoints(arg0 common.Address) (*big.Int, error) {
	return _QuestSystem.Contract.QuestPoints(&_QuestSystem.CallOpts, arg0)
}

// QuestPoints is a free data retrieval call binding the contract method 0x136aafd5.
//
// Solidity: function questPoints(address ) view returns(uint256)
func (_QuestSystem *QuestSystemCallerSession) QuestPoints(arg0 common.Address) (*big.Int, error) {
	return _QuestSystem.Contract.QuestPoints(&_QuestSystem.CallOpts, arg0)
}

// GrantPoints is a paid mutator transaction binding the contract method 0xeb46b790.
//
// Solidity: function grantPoints(address user, uint256 amount, string questId) returns()
func (_QuestSystem *QuestSystemTransactor) GrantPoints(opts *bind.TransactOpts, user common.Address, amount *big.Int, questId string) (*types.Transaction, error) {
	return _QuestSystem.contract.Transact(opts, "grantPoints", user, amount, questId)
}

// GrantPoints is a paid mutator transaction binding the contract method 0xeb46b790.
//
// Solidity: function grantPoints(address user, uint256 amount, string questId) returns()
func (_QuestSystem *QuestSystemSession) GrantPoints(user common.Address, amount *big.Int, questId string) (*types.Transaction, error) {
	return _QuestSystem.Contract.GrantPoints(&_QuestSystem.TransactOpts, user, amount, questId)
}

// GrantPoints is a paid mutator transaction binding the contract method 0xeb46b790.
//
// Solidity: function grantPoints(address user, uint256 amount, string questId) returns()
func (_QuestSystem *QuestSystemTransactorSession) GrantPoints(user common.Address, amount *big.Int, questId string) (*types.Transaction, error) {
	return _QuestSystem.Contract.GrantPoints(&_QuestSystem.TransactOpts, user, amount, questId)
}

// QuestSystemPointsGrantedIterator is returned from FilterPointsGranted and is used to iterate over the raw logs and unpacked data for PointsGranted events raised by the QuestSystem contract.
type QuestSystemPointsGrantedIterator struct {
	Event *QuestSystemPointsGranted // Event containing the contract specifics and raw log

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
func (it *QuestSystemPointsGrantedIterator) Next() bool {
	// If the iterator failed, stop iterating
	if it.fail != nil {
		return false
	}
	// If the iterator completed, deliver directly whatever's available
	if it.done {
		select {
		case log := <-it.logs:
			it.Event = new(QuestSystemPointsGranted)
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
		it.Event = new(QuestSystemPointsGranted)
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
func (it *QuestSystemPointsGrantedIterator) Error() error {
	return it.fail
}

// Close terminates the iteration process, releasing any pending underlying
// resources.
func (it *QuestSystemPointsGrantedIterator) Close() error {
	it.sub.Unsubscribe()
	return nil
}

// QuestSystemPointsGranted represents a PointsGranted event raised by the QuestSystem contract.
type QuestSystemPointsGranted struct {
	User    common.Address
	Amount  *big.Int
	QuestId string
	Raw     types.Log // Blockchain specific contextual infos
}

// FilterPointsGranted is a free log retrieval operation binding the contract event 0xe68831b84eef6d80cbc30557d0262cd69d1c91cfe460ae0dde7bb61c8f68b9ec.
//
// Solidity: event PointsGranted(address indexed user, uint256 amount, string questId)
func (_QuestSystem *QuestSystemFilterer) FilterPointsGranted(opts *bind.FilterOpts, user []common.Address) (*QuestSystemPointsGrantedIterator, error) {

	var userRule []interface{}
	for _, userItem := range user {
		userRule = append(userRule, userItem)
	}

	logs, sub, err := _QuestSystem.contract.FilterLogs(opts, "PointsGranted", userRule)
	if err != nil {
		return nil, err
	}
	return &QuestSystemPointsGrantedIterator{contract: _QuestSystem.contract, event: "PointsGranted", logs: logs, sub: sub}, nil
}

// WatchPointsGranted is a free log subscription operation binding the contract event 0xe68831b84eef6d80cbc30557d0262cd69d1c91cfe460ae0dde7bb61c8f68b9ec.
//
// Solidity: event PointsGranted(address indexed user, uint256 amount, string questId)
func (_QuestSystem *QuestSystemFilterer) WatchPointsGranted(opts *bind.WatchOpts, sink chan<- *QuestSystemPointsGranted, user []common.Address) (event.Subscription, error) {

	var userRule []interface{}
	for _, userItem := range user {
		userRule = append(userRule, userItem)
	}

	logs, sub, err := _QuestSystem.contract.WatchLogs(opts, "PointsGranted", userRule)
	if err != nil {
		return nil, err
	}
	return event.NewSubscription(func(quit <-chan struct{}) error {
		defer sub.Unsubscribe()
		for {
			select {
			case log := <-logs:
				// New log arrived, parse the event and forward to the user
				event := new(QuestSystemPointsGranted)
				if err := _QuestSystem.contract.UnpackLog(event, "PointsGranted", log); err != nil {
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

// ParsePointsGranted is a log parse operation binding the contract event 0xe68831b84eef6d80cbc30557d0262cd69d1c91cfe460ae0dde7bb61c8f68b9ec.
//
// Solidity: event PointsGranted(address indexed user, uint256 amount, string questId)
func (_QuestSystem *QuestSystemFilterer) ParsePointsGranted(log types.Log) (*QuestSystemPointsGranted, error) {
	event := new(QuestSystemPointsGranted)
	if err := _QuestSystem.contract.UnpackLog(event, "PointsGranted", log); err != nil {
		return nil, err
	}
	event.Raw = log
	return event, nil
}
