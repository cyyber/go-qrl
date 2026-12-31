// Copyright 2018 The go-ethereum Authors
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

package discover

import (
	"fmt"
	"net"
	"slices"
	"sync"
	"testing"

	"github.com/theQRL/go-qrl/crypto/nodekey"
	"github.com/theQRL/go-qrl/p2p/qnode"
	"github.com/theQRL/go-qrl/p2p/qnr"
)

// checkLookupResults verifies that the results of a lookup are the closest nodes to
// the testnet's target.
func checkLookupResults(t *testing.T, tn *preminedTestnet, results []*qnode.Node) {
	t.Helper()
	t.Logf("results:")
	for _, e := range results {
		t.Logf("  ld=%d, %x", qnode.LogDist(tn.target, e.ID()), e.ID().Bytes())
	}
	if hasDuplicates(wrapNodes(results)) {
		t.Errorf("result set contains duplicate entries")
	}
	if !sortedByDistanceTo(tn.target, wrapNodes(results)) {
		t.Errorf("result set not sorted by distance to target")
	}
	wantNodes := tn.closest(len(results))
	if err := checkNodesEqual(results, wantNodes); err != nil {
		t.Error(err)
	}
}

// This is the test network for the Lookup test.
// The nodes were obtained by running lookupTestnet.mine with a random NodeID as target.
var lookupTestnet = &preminedTestnet{
	target: qnode.HexID("ca93ad98dc1d7789adb76beae45c83b825c0b8b707c1346a6cacb8eea073368372ca992bb40041a1ea374eea50a310b6ab16c3850d9e232202a145438c8a2e3c"),
	dists: [hashBits + 1][]*nodekey.PrivateKey{
		507: {
			hexSeedKey("c981a8ced4e2cd928ec2c065dfe42fb5c6e48eb07df3f0d5daab1320967167a12f26d0bfb88b6563241e32756ba21302"),
			hexSeedKey("9fe8b44b1b13268c4e4a13de7dca69aced2835ee2def701197fd06ee02c66825e3452ebb89092922b6de06d2c22f2d08"),
			hexSeedKey("1638149286fa263842df61d5b619cf510d5789a9a27c6a66a3fa5b4615510048f0d407ddaf9ff4445af8c230c34b4425"),
			hexSeedKey("9962787b02211425504e0e3297d8b676c6a58fc4eb8cad95882ed70487e1533ee00afb3d4591eacd1ee1368af68cf399"),
			hexSeedKey("cb37fbc2f903b254ed6f9d398e78310c4dfe262240d6bd0b8162907448637441dbf50a4555399c7624f8582470570d65"),
		},
		508: {
			hexSeedKey("b85c02d16c08155a71bd78ea52b23a0611f7836b56edac91b382bd83dece148cb88af0e0c4ae4865faa4888d221664e5"),
			hexSeedKey("afc92affc48fa849d772128e5a790b1d9c101a6b0c2bbaf042e4e8b66f2ea4308fec0693c7c23a7a5bf97f779cc2da73"),
			hexSeedKey("2066a2108a2eb29e9ff00be465c556d03bb6175822a707ba0da9672f74148f23541ac2ce5c15252652117ced7b7fec3d"),
		},
		509: {
			hexSeedKey("9c672f9d63f3ecf49b3f4956c686a7e0f282f5d450637b8bbad17b78f6ac0ea53092194323691c23f7dd1967bd836b8e"),
			hexSeedKey("5ed515c62bdc68e22613f734ffd3e33e911dc7c117178aafe6dd926ff56259a1aa92f523089396f80c736510de40ed74"),
			hexSeedKey("7b2f6cee0d769d4dfa7d24a483e9a39f95f3f4baa06a7fdf6400c528eda2198c801f8e109f7838183eb2cb7e6d163cf9"),
			hexSeedKey("b76e5addf29d437e56f7aa761d09ad9614bcc5ca5f2900f40f56b0fbd8b11681634412d57c8a8651af29b5ba0ad88f76"),
			hexSeedKey("9ad19a3fca3b0a573b7ecddb2df1080176a6c3953f0413592a418cf9ca878e365a7f03d864628c0c585ca6c902e6a429"),
			hexSeedKey("f64fde169f3b273e5c6de939cbcbae55dd82c7af6885537e70176abaf2691660f7c88ec3a326c506de7504a9195b531e"),
			hexSeedKey("a24490e9c6533d368a6f9e5bc15275e52a98fc157bdae75863c428cfd92f8b1415eaded08e87b1704300ac877ba67479"),
			hexSeedKey("9d66ba4132b7728343eb0a534e19239714276326061e3bb84bef58439cc1639aff4aca2e69ca7be6843335695d6fa6ce"),
		},
		510: {
			hexSeedKey("599e8e57068cc80bcf22af666e02139651d678cdb74475d73ba926606f5c08167c42a94da712fe7ebbb335c9b58e2603"),
			hexSeedKey("c4e531abb600263376a01a2589d4e15dedb5f3dd8a260ed1d551773633b493ce272ad65faf29ee6985f508072c715308"),
			hexSeedKey("cc04fe0b7d61ed14fba749dbc067444b880c12e3f331157915dab78b9e2c80dd2cfde041b2bd916005ff61b2a6a3788a"),
			hexSeedKey("1f08569ded4cc9993a03027c1a7f90c85c281238b8cf35e5e8eccf9b69a56708f5162eb73ee3ac310c716c5615a9fd92"),
			hexSeedKey("e821134e0bce34738ab6c713fafeecc5e5e88d1e7f7ac307e8c8212beafb3256baccf6a0ad67edb019c46434ca390c0e"),
			hexSeedKey("e9cfcf1b711e97c8215fbeab7d430e2448d46be78c691258cf8f775849fe1c8ab711c88415ede38ff2ba408c636b6285"),
			hexSeedKey("41252d99ddcc3d714b05739b9a3d4fd6bca76623b63d17fc59c55ffe7f05b4eadbf63f33e07b53fb119ebf1c61ee07a3"),
			hexSeedKey("cb5b91ae038207b2c4fddbff5fcb08a7152c67ca9e13aac401eca05757e3572f78d9401fef6a5a3019f930a6aac7c244"),
		},
		511: {
			hexSeedKey("505e0b76deba448ca5ffafb404c30edcfe51f70ff5d395114547e7e8c82e3a9fa8d9e0547f749f42c04c66c1e43264cb"),
			hexSeedKey("4747b43981f33a3fe316265dba3eb7ed1d6b3df41994297d6bf68b44d384091b1084676fa3d560a837c11abb6edc74a2"),
			hexSeedKey("d96da87e2507443d0f28b2db087c0dcf5a4d47823a8e20c37ef5f150629daca795730a388eb0fc2629b740ee09c80523"),
			hexSeedKey("9007bafa2a3dcf006e059b26ee764ac2de6a9521ed7d97c880d1caea7d7df123323d934b002c3908a118dd9bc4d63cd4"),
			hexSeedKey("38cc43416bdafc4d0f802f87c610898d6339cdb9b5d5fed462164185067cc9ab4e2b5c649a6f83cb5f6665fde16a794b"),
			hexSeedKey("fb482891d08237b12049ea0e1807b2c98371726cdf590fcfea9b6eb62c8adc05a8ab3f5a4a26b387f6537c20b0bebbe5"),
			hexSeedKey("2d80349a43160c2a4d53882d3d7bafe779217310a35432122946e1052f320a565777c7b28af8c6ed8fe1e1e8fb67cecd"),
			hexSeedKey("0d13b818ce2194d891be0b4403e35d79398ca8fb9898325af81e5977e8300993a99bddb42783d3faf162711d78a481d3"),
		},
		512: {
			hexSeedKey("cdddfab5169b5a042d0c2b9e4dd7c13ca0605a0a483a1c40dfc04ccb148913ab904778a6d8af353d93c7b796ae9d1838"),
			hexSeedKey("b1eec7bc6011293aaef2d9ce277a3d0d3247de43dc498ad8d02e25648a49cfb70a4a60a07699d0118ebb9acfab173c95"),
			hexSeedKey("0ee7b6b6341680f5b29cb41c52fe369617c85da7c4112a6fbf4b21550fb5b4fdfc1a817a7503c1e7ca93e73ed2d06ddc"),
			hexSeedKey("dde273efec929120c564512da37d62af46941908d7229dfe0214acc41d20d73bce2c0d0ae59e6692fd97d5bf7f856182"),
			hexSeedKey("3f3ac977fe5b6f8aa844b8873de403c1c0280dfed1c15b7b3893c23891c142e09a5ae3cdfd5b46a3d724ce50c863f15c"),
			hexSeedKey("13c4554f6159e5e0070b6d5667a6f9cce9fa753b9136a286035e3da6b56744fc2f8054af43a518b9faab5c815563d9db"),
			hexSeedKey("8b16a11180dccdd96be14bac5a4333ece07f2976ee06c1fd7dd746450560353b43d89ce8d2953b4494c9b552a33ae344"),
			hexSeedKey("7ad5e233994f4387a7e69fd903d1bd40290457f499d9b3a6f5f41a56a53abb8c492b913bb5ef585ebb725e6bf0aae319"),
		},
	},
}

type preminedTestnet struct {
	target qnode.ID
	dists  [hashBits + 1][]*nodekey.PrivateKey

	// Signing a record is costly and gives a different signature each time. The nodes
	// are created once, so that every use of the network sees the same records.
	mu      sync.Mutex
	created map[[2]int]*qnode.Node
}

func (tn *preminedTestnet) len() int {
	n := 0
	for _, keys := range tn.dists {
		n += len(keys)
	}
	return n
}

func (tn *preminedTestnet) nodes() []*qnode.Node {
	result := make([]*qnode.Node, 0, tn.len())
	for dist, keys := range tn.dists {
		for index := range keys {
			result = append(result, tn.node(dist, index))
		}
	}
	sortByID(result)
	return result
}

func (tn *preminedTestnet) node(dist, index int) *qnode.Node {
	tn.mu.Lock()
	defer tn.mu.Unlock()

	if n := tn.created[[2]int{dist, index}]; n != nil {
		return n
	}
	key := tn.dists[dist][index]
	rec := new(qnr.Record)
	rec.Set(qnr.IP{127, byte(dist >> 8), byte(dist), byte(index)})
	rec.Set(qnr.UDP(5000))
	qnode.Sign(rec, key)
	n, _ := qnode.New(qnode.ValidSchemes, rec)
	if tn.created == nil {
		tn.created = make(map[[2]int]*qnode.Node)
	}
	tn.created[[2]int{dist, index}] = n
	return n
}

func (tn *preminedTestnet) nodeByAddr(addr *net.UDPAddr) (*qnode.Node, *nodekey.PrivateKey) {
	dist := int(addr.IP[1])<<8 + int(addr.IP[2])
	index := int(addr.IP[3])
	key := tn.dists[dist][index]
	return tn.node(dist, index), key
}

func (tn *preminedTestnet) neighborsAtDistances(base *qnode.Node, distances []uint, elems int) []*qnode.Node {
	var result []*qnode.Node
	for d := range lookupTestnet.dists {
		for i := range lookupTestnet.dists[d] {
			n := lookupTestnet.node(d, i)
			d := qnode.LogDist(base.ID(), n.ID())
			if slices.Contains(distances, uint(d)) {
				result = append(result, n)
				if len(result) >= elems {
					return result
				}
			}
		}
	}
	return result
}

func (tn *preminedTestnet) closest(n int) (nodes []*qnode.Node) {
	for d := range tn.dists {
		for i := range tn.dists[d] {
			nodes = append(nodes, tn.node(d, i))
		}
	}
	slices.SortFunc(nodes, func(a, b *qnode.Node) int {
		return qnode.DistCmp(tn.target, a.ID(), b.ID())
	})
	return nodes[:n]
}

var _ = (*preminedTestnet).mine // avoid linter warning about mine being dead code.

// mine generates a testnet struct literal with nodes at
// various distances to the network's target.
func (tn *preminedTestnet) mine() {
	// Clear existing slices first (useful when re-mining).
	for i := range tn.dists {
		tn.dists[i] = nil
	}
	tn.created = nil

	// The number of nodes wanted at each distance. Finding a node at distance
	// hashBits-n takes 2^(n+1) keys on average.
	want := map[int]int{
		hashBits - 5: 5, hashBits - 4: 3, hashBits - 3: 8,
		hashBits - 2: 8, hashBits - 1: 8, hashBits: 8,
	}
	found, need := 0, 40
	for found < need {
		k := newkey()
		ld := qnode.LogDist(tn.target, qnode.PubkeyToID(k.Public()))
		if len(tn.dists[ld]) < want[ld] {
			tn.dists[ld] = append(tn.dists[ld], k)
			found++
			fmt.Printf("found ID with ld %d (%d/%d)\n", ld, found, need)
		}
	}
	fmt.Printf("&preminedTestnet{\n")
	fmt.Printf("	target: qnode.HexID(\"%x\"),\n", tn.target[:])
	fmt.Printf("	dists: [hashBits + 1][]*nodekey.PrivateKey{\n")
	for ld, ns := range tn.dists {
		if len(ns) == 0 {
			continue
		}
		fmt.Printf("		%d: {\n", ld)
		for _, key := range ns {
			fmt.Printf("			hexSeedKey(\"%x\"),\n", key.Seed())
		}
		fmt.Printf("		},\n")
	}
	fmt.Printf("	},\n")
	fmt.Printf("}\n")
}
