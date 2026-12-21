// Copyright 2017 The go-ethereum Authors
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

package params

import (
	"reflect"
	"testing"
	"time"

	"github.com/stretchr/testify/require"
	"github.com/theQRL/go-qrl/common"
)

func TestCheckCompatible(t *testing.T) {
	type test struct {
		stored, new   *ChainConfig
		headBlock     uint64
		headTimestamp uint64
		wantErr       *ConfigCompatError
	}
	tests := []test{
		{stored: AllBeaconProtocolChanges, new: AllBeaconProtocolChanges, headBlock: 0, headTimestamp: 0, wantErr: nil},
		{stored: AllBeaconProtocolChanges, new: AllBeaconProtocolChanges, headBlock: 0, headTimestamp: uint64(time.Now().Unix()), wantErr: nil},
		{stored: AllBeaconProtocolChanges, new: AllBeaconProtocolChanges, headBlock: 100, wantErr: nil},
		{
			stored: &ChainConfig{},
			new:    &ChainConfig{},
			// headBlock: 9,
			wantErr: nil,
		},
		{
			stored: &ChainConfig{ChainID: common.Big1},
			new:    &ChainConfig{ChainID: common.Big32},
			wantErr: &ConfigCompatError{
				What:        "chain ID",
				StoredBlock: common.Big1,
				NewBlock:    common.Big32,
			},
		},
		// NOTE(rgeraldes24): not valid at the moment
		/*
			{
				stored:    AllBeaconProtocolChanges,
				new:       &ChainConfig{},
				headBlock: 3,
				wantErr: &ConfigCompatError{
					What:          "Homestead fork block",
					StoredBlock:   big.NewInt(0),
					NewBlock:      nil,
					RewindToBlock: 0,
				},
			},
			{
				stored:    AllBeaconProtocolChanges,
				new:       &ChainConfig{},
				headBlock: 3,
				wantErr: &ConfigCompatError{
					What:          "Homestead fork block",
					StoredBlock:   big.NewInt(0),
					NewBlock:      big.NewInt(1),
					RewindToBlock: 0,
				},
			},
			{
				stored:    &ChainConfig{},
				new:       &ChainConfig{},
				headBlock: 25,
				wantErr: &ConfigCompatError{
					What:          "EIP150 fork block",
					StoredBlock:   big.NewInt(10),
					NewBlock:      big.NewInt(20),
					RewindToBlock: 9,
				},
			},
			{
				stored:    &ChainConfig{},
				new:       &ChainConfig{},
				headBlock: 40,
				wantErr:   nil,
			},
			{
				stored:    &ChainConfig{},
				new:       &ChainConfig{},
				headBlock: 40,
				wantErr: &ConfigCompatError{
					What:          "Petersburg fork block",
					StoredBlock:   nil,
					NewBlock:      big.NewInt(31),
					RewindToBlock: 30,
				},
			},
			{
				stored:        &ChainConfig{},
				new:           &ChainConfig{},
				headTimestamp: 9,
				wantErr:       nil,
			},
			{
				stored:        &ChainConfig{},
				new:           &ChainConfig{},
				headTimestamp: 25,
				wantErr: &ConfigCompatError{
					What:         "Zond fork timestamp",
					StoredTime:   newUint64(10),
					NewTime:      newUint64(20),
					RewindToTime: 9,
				},
			},
		*/
	}

	for _, test := range tests {
		err := test.stored.CheckCompatible(test.new, test.headBlock, test.headTimestamp)
		if !reflect.DeepEqual(err, test.wantErr) {
			t.Errorf("error mismatch:\nstored: %v\nnew: %v\nheadBlock: %v\nheadTimestamp: %v\nerr: %v\nwant: %v", test.stored, test.new, test.headBlock, test.headTimestamp, err, test.wantErr)
		}
	}
}

func TestTimestampCompatError(t *testing.T) {
	require.Equal(t, new(ConfigCompatError).Error(), "")

	errWhat := "Shanghai fork timestamp"
	zero, earlier, later := uint64(0), uint64(600624000), uint64(1681338455)
	require.Equal(t, (&ConfigCompatError{What: errWhat, NewTime: &later, RewindToTime: 1681338454}).Error(),
		"mismatching Shanghai fork timestamp in database (have timestamp nil, want timestamp 1681338455, rewindto timestamp 1681338454)")

	require.Equal(t, (&ConfigCompatError{What: errWhat, StoredTime: &later, RewindToTime: 1681338454}).Error(),
		"mismatching Shanghai fork timestamp in database (have timestamp 1681338455, want timestamp nil, rewindto timestamp 1681338454)")

	require.Equal(t, (&ConfigCompatError{What: errWhat, StoredTime: &later, NewTime: &earlier, RewindToTime: 600623999}).Error(),
		"mismatching Shanghai fork timestamp in database (have timestamp 1681338455, want timestamp 600624000, rewindto timestamp 600623999)")

	require.Equal(t, (&ConfigCompatError{What: errWhat, StoredTime: &zero, NewTime: &later}).Error(),
		"mismatching Shanghai fork timestamp in database (have timestamp 0, want timestamp 1681338455, rewindto timestamp 0)")
}

func TestMissingChainIDCompatError(t *testing.T) {
	err := new(ChainConfig).CheckCompatible(&ChainConfig{ChainID: common.Big1}, 0, 0)
	require.NotNil(t, err)
	require.Contains(t, err.Error(), "want block 1")
}
