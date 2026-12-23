// Copyright 2020 The go-ethereum Authors
// This file is part of go-ethereum.
//
// go-ethereum is free software: you can redistribute it and/or modify
// it under the terms of the GNU General Public License as published by
// the Free Software Foundation, either version 3 of the License, or
// (at your option) any later version.
//
// go-ethereum is distributed in the hope that it will be useful,
// but WITHOUT ANY WARRANTY; without even the implied warranty of
// MERCHANTABILITY or FITNESS FOR A PARTICULAR PURPOSE. See the
// GNU General Public License for more details.
//
// You should have received a copy of the GNU General Public License
// along with go-ethereum. If not, see <http://www.gnu.org/licenses/>.

package t8ntool

import (
	"bufio"
	"encoding/json"
	"errors"
	"fmt"
	"io"
	"math/big"
	"os"
	"path/filepath"

	"github.com/theQRL/go-qrl/common"
	"github.com/theQRL/go-qrl/common/hexutil"
	"github.com/theQRL/go-qrl/consensus/misc/eip1559"
	"github.com/theQRL/go-qrl/core"
	"github.com/theQRL/go-qrl/core/state"
	"github.com/theQRL/go-qrl/core/types"
	"github.com/theQRL/go-qrl/core/vm"
	"github.com/theQRL/go-qrl/log"
	"github.com/theQRL/go-qrl/params"
	"github.com/theQRL/go-qrl/qrl/tracers/logger"
	"github.com/theQRL/go-qrl/tests"
	"github.com/urfave/cli/v2"
)

const (
	ErrorQRVM             = 2
	ErrorConfig           = 3
	ErrorMissingBlockhash = 4

	ErrorJson = 10
	ErrorIO   = 11
	ErrorRlp  = 12

	stdinSelector = "stdin"
)

type NumberedError struct {
	errorCode int
	err       error
}

func NewError(errorCode int, err error) *NumberedError {
	return &NumberedError{errorCode, err}
}

func (n *NumberedError) Error() string {
	return fmt.Sprintf("ERROR(%d): %v", n.errorCode, n.err.Error())
}

func (n *NumberedError) ExitCode() int {
	return n.errorCode
}

// compile-time conformance test
var (
	_ cli.ExitCoder = (*NumberedError)(nil)
)

type input struct {
	Alloc core.GenesisAlloc `json:"alloc,omitempty"`
	Env   *stEnv            `json:"env,omitempty"`
	Txs   []*txWithKey      `json:"txs,omitempty"`
	TxRlp string            `json:"txsRlp,omitempty"`
}

func Transition(ctx *cli.Context) error {
	var (
		err    error
		tracer vm.QRVMLogger
	)
	var getTracer func(txIndex int, txHash common.Hash512) (vm.QRVMLogger, error)

	baseDir, err := createBasedir(ctx)
	if err != nil {
		return NewError(ErrorIO, fmt.Errorf("failed creating output basedir: %v", err))
	}
	if ctx.Bool(TraceFlag.Name) {
		// Configure the QRVM logger
		logConfig := &logger.Config{
			DisableStack:     ctx.Bool(TraceDisableStackFlag.Name),
			EnableMemory:     ctx.Bool(TraceEnableMemoryFlag.Name),
			EnableReturnData: ctx.Bool(TraceEnableReturnDataFlag.Name),
			Debug:            true,
		}
		var prevFile *os.File
		// This one closes the last file
		defer func() {
			if prevFile != nil {
				prevFile.Close()
			}
		}()
		getTracer = func(txIndex int, txHash common.Hash512) (vm.QRVMLogger, error) {
			if prevFile != nil {
				prevFile.Close()
			}
			traceFile, err := os.Create(filepath.Join(baseDir, fmt.Sprintf("trace-%d-%v.jsonl", txIndex, txHash.String())))
			if err != nil {
				return nil, NewError(ErrorIO, fmt.Errorf("failed creating trace-file: %v", err))
			}
			prevFile = traceFile
			return logger.NewJSONLogger(logConfig, traceFile), nil
		}
	} else {
		getTracer = func(txIndex int, txHash common.Hash512) (tracer vm.QRVMLogger, err error) {
			return nil, nil
		}
	}
	// We need to load three things: alloc, env and transactions. May be either in
	// stdin input or in files.
	// Check if anything needs to be read from stdin
	var (
		prestate Prestate
		txIt     txIterator // txs to apply
		allocStr = ctx.String(InputAllocFlag.Name)

		envStr    = ctx.String(InputEnvFlag.Name)
		txStr     = ctx.String(InputTxsFlag.Name)
		inputData = &input{}
	)
	// Figure out the prestate alloc
	if allocStr == stdinSelector || envStr == stdinSelector || txStr == stdinSelector {
		decoder := json.NewDecoder(os.Stdin)
		if err := decoder.Decode(inputData); err != nil {
			return NewError(ErrorJson, fmt.Errorf("failed unmarshalling stdin: %v", err))
		}
	}
	if allocStr != stdinSelector {
		prestate.AllocPath = allocStr
	} else {
		prestate.Pre = inputData.Alloc
	}

	// Set the block environment
	if envStr != stdinSelector {
		var env stEnv
		if err := readFile(envStr, "env", &env); err != nil {
			return err
		}
		inputData.Env = &env
	}
	prestate.Env = *inputData.Env

	vmConfig := vm.Config{
		Tracer: tracer,
	}
	// Construct the chainconfig
	var chainConfig *params.ChainConfig
	if cConf, extraQips, err := tests.GetChainConfig(ctx.String(ForknameFlag.Name)); err != nil {
		return NewError(ErrorConfig, fmt.Errorf("failed constructing chain configuration: %v", err))
	} else {
		chainConfig = cConf
		vmConfig.ExtraQips = extraQips
	}
	// Set the chain id
	chainConfig.ChainID = big.NewInt(ctx.Int64(ChainIDFlag.Name))

	if txIt, err = loadTransactions(txStr, inputData, chainConfig); err != nil {
		return err
	}
	if err := applyBaseFeeChecks(&prestate.Env, chainConfig); err != nil {
		return err
	}
	if err := applyZondChecks(&prestate.Env, chainConfig); err != nil {
		return err
	}
	if err := applyRandomChecks(&prestate.Env, chainConfig); err != nil {
		return err
	}
	// Run the test and aggregate the result
	s, result, body, err := prestate.Apply(vmConfig, chainConfig, txIt, getTracer)
	if err != nil {
		return err
	}
	// Dump the execution result.
	var (
		collector   Alloc
		allocOutput = ctx.String(OutputAllocFlag.Name)
	)
	switch allocOutput {
	case "", "stdout", "stderr":
		collector = make(Alloc)
		s.DumpToCollector(collector, nil)
	default:
		// Stream directly to the output file to avoid materializing the
		// whole post-state in memory. dispatchOutput is told to skip alloc
		// by clearing the output name.
		if err := writeStreamedAlloc(filepath.Join(baseDir, allocOutput), s); err != nil {
			return err
		}
		allocOutput = ""
	}
	return dispatchOutput(ctx, baseDir, result, collector, allocOutput, body)
}

// writeStreamedAlloc writes the post-state alloc to path one account at a
// time, producing the same JSON shape as saveFile on an Alloc map.
func writeStreamedAlloc(path string, s *state.StateDB) error {
	f, err := os.Create(path)
	if err != nil {
		return NewError(ErrorIO, fmt.Errorf("failed creating alloc output file: %v", err))
	}
	bw := bufio.NewWriter(f)
	sa := newStreamingAlloc(bw)
	s.DumpToCollector(sa, nil)
	if err := sa.Close(); err != nil {
		f.Close()
		return NewError(ErrorIO, fmt.Errorf("failed writing alloc output: %v", err))
	}
	if err := bw.Flush(); err != nil {
		f.Close()
		return NewError(ErrorIO, fmt.Errorf("failed flushing alloc output: %v", err))
	}
	if err := f.Close(); err != nil {
		return NewError(ErrorIO, fmt.Errorf("failed closing alloc output file: %v", err))
	}
	log.Info("Wrote file", "file", path)
	return nil
}

func applyBaseFeeChecks(env *stEnv, chainConfig *params.ChainConfig) error {
	// Sanity check, to not `panic` in state_transition
	if env.BaseFee != nil {
		// Already set, base fee has precedent over parent base fee.
		return nil
	}
	if env.ParentBaseFee == nil || env.Number == 0 {
		return NewError(ErrorConfig, errors.New("missing 'parentBaseFee' in env section"))
	}
	// Sanity check, to not `panic` in CalcBaseFee: it divides by the parent gas
	// target, unless the parent used exactly that much gas.
	if elasticity := chainConfig.ElasticityMultiplier(); env.ParentGasUsed != 0 && env.ParentGasLimit < elasticity {
		return NewError(ErrorConfig, fmt.Errorf("'parentGasUsed' needs a 'parentGasLimit' of at least %d in env section", elasticity))
	}
	env.BaseFee = eip1559.CalcBaseFee(chainConfig, &types.Header{
		Number:   new(big.Int).SetUint64(env.Number - 1),
		BaseFee:  env.ParentBaseFee,
		GasUsed:  env.ParentGasUsed,
		GasLimit: env.ParentGasLimit,
	})
	return nil
}

func applyZondChecks(env *stEnv, chainConfig *params.ChainConfig) error {
	if env.Withdrawals == nil {
		return NewError(ErrorConfig, errors.New("zond config but missing 'withdrawals' in env section"))
	}
	return nil
}

func applyRandomChecks(env *stEnv, chainConfig *params.ChainConfig) error {
	if env.Random == nil {
		return NewError(ErrorConfig, errors.New("currentRandom must be defined in env"))
	}
	return nil
}

type Alloc map[common.Address]core.GenesisAccount

func (g Alloc) OnRoot(common.Hash512) {}

func (g Alloc) OnAccount(addr *common.Address, dumpAccount state.DumpAccount) {
	if addr == nil {
		return
	}
	g[*addr] = dumpAccountToGenesisAccount(dumpAccount)
}

func dumpAccountToGenesisAccount(dumpAccount state.DumpAccount) core.GenesisAccount {
	balance, _ := new(big.Int).SetString(dumpAccount.Balance, 10)
	var storage map[common.StorageKey]common.StorageValue64
	if dumpAccount.Storage != nil {
		storage = make(map[common.StorageKey]common.StorageValue64, len(dumpAccount.Storage))
		for k, v := range dumpAccount.Storage {
			storage[k] = common.HexToStorageValue64(v)
		}
	}
	return core.GenesisAccount{
		Code:    dumpAccount.Code,
		Storage: storage,
		Balance: balance,
		Nonce:   dumpAccount.Nonce,
	}
}

// streamingAlloc is a DumpCollector that writes each account to w as it is
// visited, emitting a single JSON object keyed by address. Close must be
// called to emit the closing brace.
type streamingAlloc struct {
	w        io.Writer
	wroteOne bool
	err      error
}

func newStreamingAlloc(w io.Writer) *streamingAlloc {
	return &streamingAlloc{w: w}
}

func (s *streamingAlloc) write(b []byte) {
	if s.err != nil {
		return
	}
	_, s.err = s.w.Write(b)
}

func (s *streamingAlloc) OnRoot(common.Hash512) {
	s.write([]byte{'{'})
}

func (s *streamingAlloc) OnAccount(addr *common.Address, dumpAccount state.DumpAccount) {
	if s.err != nil || addr == nil {
		return
	}
	keyJSON, err := json.Marshal(*addr)
	if err != nil {
		s.err = err
		return
	}
	valueJSON, err := json.Marshal(dumpAccountToGenesisAccount(dumpAccount))
	if err != nil {
		s.err = err
		return
	}
	if s.wroteOne {
		s.write([]byte{','})
	}
	s.write(keyJSON)
	s.write([]byte{':'})
	s.write(valueJSON)
	s.wroteOne = true
}

func (s *streamingAlloc) Close() error {
	s.write([]byte{'}'})
	return s.err
}

// saveFile marshals the object to the given file
func saveFile(baseDir, filename string, data any) error {
	b, err := json.MarshalIndent(data, "", " ")
	if err != nil {
		return NewError(ErrorJson, fmt.Errorf("failed marshalling output: %v", err))
	}
	location := filepath.Join(baseDir, filename)
	if err = os.WriteFile(location, b, 0644); err != nil {
		return NewError(ErrorIO, fmt.Errorf("failed writing output: %v", err))
	}
	log.Info("Wrote file", "file", location)
	return nil
}

// dispatchOutput writes the output data to either stderr or stdout, or to the specified
// files. An empty allocOutput skips the alloc dispatch, which is used when the
// alloc has already been streamed to disk by the caller.
func dispatchOutput(ctx *cli.Context, baseDir string, result *ExecutionResult, alloc Alloc, allocOutput string, body hexutil.Bytes) error {
	stdOutObject := make(map[string]any)
	stdErrObject := make(map[string]any)
	dispatch := func(baseDir, fName, name string, obj any) error {
		switch fName {
		case "stdout":
			stdOutObject[name] = obj
		case "stderr":
			stdErrObject[name] = obj
		case "":
			// don't save
		default: // save to file
			if err := saveFile(baseDir, fName, obj); err != nil {
				return err
			}
		}
		return nil
	}
	if err := dispatch(baseDir, allocOutput, "alloc", alloc); err != nil {
		return err
	}
	if err := dispatch(baseDir, ctx.String(OutputResultFlag.Name), "result", result); err != nil {
		return err
	}
	if err := dispatch(baseDir, ctx.String(OutputBodyFlag.Name), "body", body); err != nil {
		return err
	}
	if len(stdOutObject) > 0 {
		b, err := json.MarshalIndent(stdOutObject, "", "  ")
		if err != nil {
			return NewError(ErrorJson, fmt.Errorf("failed marshalling output: %v", err))
		}
		os.Stdout.Write(b)
		os.Stdout.WriteString("\n")
	}
	if len(stdErrObject) > 0 {
		b, err := json.MarshalIndent(stdErrObject, "", "  ")
		if err != nil {
			return NewError(ErrorJson, fmt.Errorf("failed marshalling output: %v", err))
		}
		os.Stderr.Write(b)
		os.Stderr.WriteString("\n")
	}
	return nil
}
