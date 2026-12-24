// Copyright 2026 The go-ethereum Authors
// This file is part of the go-ethereum library.
//
// The go-ethereum library is free software: you can redistribute it and/or modify
// it under the terms of the GNU Lesser General Public License as published by
// the Free Software Foundation, either version 3 of the License, or
// (at your option) any later version.
//
// The go-ethereum library is distributed in the hope that it will be useful,
// but WITHOUT ANY WARRANTY; without even the implied warranty of
// MERCHANTABILITY or FITNESS FOR A PARTICULAR PURPOSE. See the
// GNU Lesser General Public License for more details.
//
// You should have received a copy of the GNU Lesser General Public License
// along with the go-ethereum library. If not, see <http://www.gnu.org/licenses/>.

package traceapi

import (
	"errors"
	"fmt"

	"github.com/theQRL/go-qrl/core"
	"github.com/theQRL/go-qrl/rpc"
	"github.com/theQRL/go-qrl/trie"
)

const (
	errCodeInvalidParams           = -32602
	errCodeResourceNotFound        = -32001
	errCodeTxRejected              = -32003
	errCodeClientLimitExceeded     = -38026
	errCodeBaseFeeTooLow           = -38012
	errCodeIntrinsicGas            = -38013
	errCodeInsufficientFunds       = -38014
	errCodeMaxInitCodeSizeExceeded = -38025

	// eth_sendRawTransaction error groups, returned by trace_rawTransaction.
	errCodeRawNonceTooLow       = 1
	errCodeRawNonceTooHigh      = 2
	errCodeRawIntrinsicGas      = 800
	errCodeRawTipAboveFeeCap    = 804
	errCodeRawFeeCapTooLow      = 806
	errCodeRawInsufficientFunds = 809

	// Unavailable history is reported with this code but with the message of
	// its cause.
	errCodePrunedHistory = 4444
)

type rpcError struct {
	code    int
	message string
}

func (e *rpcError) Error() string  { return e.message }
func (e *rpcError) ErrorCode() int { return e.code }

func invalidParams(format string, args ...any) error {
	return &rpcError{errCodeInvalidParams, fmt.Sprintf(format, args...)}
}

func notFound(format string, args ...any) error {
	return &rpcError{errCodeResourceNotFound, fmt.Sprintf(format, args...)}
}

func limitExceeded(format string, args ...any) error {
	return &rpcError{errCodeClientLimitExceeded, fmt.Sprintf(format, args...)}
}

// itemError reports the zero-based index of the failing trace_callMany
// item in error.data.
type itemError struct {
	err   rpc.Error
	index int
}

func (e *itemError) Error() string  { return fmt.Sprintf("call %d: %v", e.index, e.err) }
func (e *itemError) ErrorCode() int { return e.err.ErrorCode() }
func (e *itemError) ErrorData() any { return map[string]int{"index": e.index} }

// callRejection maps a rejected unsigned call to the eth_simulateV1
// validation codes. Nonce and sender-code checks are skipped for unsigned
// calls, as in qrl_call. Call objects invalid regardless of state are rejected
// with -32602 before execution; any other rejection of a well-formed call at
// the selected block is -32003 (Transaction rejected), as for
// trace_rawTransaction.
func callRejection(err error) error {
	code := errCodeTxRejected
	switch {
	case errors.Is(err, core.ErrFeeCapTooLow):
		code = errCodeBaseFeeTooLow
	case errors.Is(err, core.ErrIntrinsicGas):
		code = errCodeIntrinsicGas
	case errors.Is(err, core.ErrInsufficientFunds), errors.Is(err, core.ErrInsufficientFundsForTransfer):
		code = errCodeInsufficientFunds
	case errors.Is(err, core.ErrMaxInitCodeSizeExceeded):
		code = errCodeMaxInitCodeSizeExceeded
	}
	return &rpcError{code, err.Error()}
}

// rawRejection maps a rejected signed transaction to the
// eth_sendRawTransaction error groups, with -32003 for other rejections.
func rawRejection(err error) error {
	code := errCodeTxRejected
	switch {
	case errors.Is(err, core.ErrNonceTooLow):
		code = errCodeRawNonceTooLow
	case errors.Is(err, core.ErrNonceTooHigh):
		code = errCodeRawNonceTooHigh
	case errors.Is(err, core.ErrIntrinsicGas):
		code = errCodeRawIntrinsicGas
	case errors.Is(err, core.ErrTipAboveFeeCap):
		code = errCodeRawTipAboveFeeCap
	case errors.Is(err, core.ErrFeeCapTooLow):
		code = errCodeRawFeeCapTooLow
	case errors.Is(err, core.ErrInsufficientFunds), errors.Is(err, core.ErrInsufficientFundsForTransfer):
		code = errCodeRawInsufficientFunds
	}
	return &rpcError{code, err.Error()}
}

// replayRejection reports a mined transaction that failed validation on replay.
func replayRejection(err error) error { return &rpcError{errCodeTxRejected, err.Error()} }

// stateError reports a trie node missing during execution as unavailable
// history.
func stateError(err error) error {
	var missing *trie.MissingNodeError
	if errors.As(err, &missing) {
		return &rpcError{errCodePrunedHistory, err.Error()}
	}
	return err
}
