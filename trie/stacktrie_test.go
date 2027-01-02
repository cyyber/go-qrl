// Copyright 2020 The go-ethereum Authors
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

package trie

import (
	"bytes"
	"encoding/binary"
	"math/big"
	"testing"

	"github.com/stretchr/testify/assert"
	"github.com/theQRL/go-qrl/common"
	"github.com/theQRL/go-qrl/core/rawdb"
	"github.com/theQRL/go-qrl/crypto"
)

func TestStackTrieInsertAndHash(t *testing.T) {
	type KeyValueHash struct {
		K string // Hex string for key.
		V string // Value, directly converted to bytes.
		H string // Expected root hash after insert of (K, V) to an existing trie.
	}
	tests := [][]KeyValueHash{
		{ // {0:0, 7:0, f:0}
			{"00", "v_______________________0___0", "66745e570b01d47af7cae6b311b08127935e6f8ac6b69be9e8d193fbac9d4c365904f1160908c7983adc8fe9c3719fd422e94c0f37c5f246fce68c5cebcd93ff"},
			{"70", "v_______________________0___1", "52fca876f1cd26c5531688b0f84879e03479887ab7b357f4748f7105b9f2efd53feca52e01060ec531e41ed11ab1cf43278ea2cfe99e106c847468e0eeeabeff"},
			{"f0", "v_______________________0___2", "98e617734262482068f2683c848afd1a3800785e3bfaae483016bf7c645dc0e4f8c40c28f7b36e3de7128cf7dc5fe1daa484dbc7b307ae0cc93ffa9646c421b1"},
		},
		{ // {1:0cc, e:{1:fc, e:fc}}
			{"10cc", "v_______________________1___0", "45d28d569adfadd6770daf4679a64037831c96d0711e0fbd668ed54de179339890bcea1e94cc7323f8639980f25ab9f7f309b60ed7a1a21f92d5892fd7187723"},
			{"e1fc", "v_______________________1___1", "27b0d5f0f1be25e1c95ea5a5af5a1067dccb644ec3bcd2a32fa6e8670575c5c7ff5b274c858aae546c9a8c55a9f707ae448844adb86fd6161867b51e6aba423a"},
			{"eefc", "v_______________________1___2", "4650d9c00275da9d631a0d3ca4371d916586c51d7d2d5621d520675baed3bd124963c36daab276eb1b447a68c25a97568eaed66dae91bdae782055cddaf036bc"},
		},
		{ // {b:{a:ac, b:ac}, d:acc}
			{"baac", "v_______________________2___0", "5a893be6c22f9a24e1d089ce43b3de856826b200cb7f62346f107a6e5fa248ae78add98e0ac242db24c6f72a7516e2721299a6e111cae2d39187b9b2aab8fd5f"},
			{"bbac", "v_______________________2___1", "a5f3a33cc1dc9478b268772458627de478d6d0063d3f0b9e19989710ca7ae09d9f89aca18ac0cd1a9d7c22dec647a83ced513e6cdc09d2b973d8896bd735e134"},
			{"dacc", "v_______________________2___2", "f4f92a36d86a823bf0698f5a769ce1891917ebc16b79e1032e16b0b877ebecf1f8be25fe253cb0cc9fc4fa55c7db97726e8b1993ec33fc28888a6ec88944ee1e"},
		},
		{ // {0:0cccc, 2:456{0:0, 2:2}
			{"00cccc", "v_______________________3___0", "6324b47717c8fac0eb5af3c03b62b415908062239318da84c1339cce7859cbbf89368b5eee333fca2b92258266c0c97e557275886c08db910c6be753d327f220"},
			{"245600", "v_______________________3___1", "6d6f49e88ed089422fe68d1f064aa792a91ac121b0efe3843f41a104e41bd0169c6cca5429ee6649c54ef586fb2ea14a11d5261b6e621786b40f877ee100ab26"},
			{"245622", "v_______________________3___2", "09446f572550c0eaa8345879d5b942bb7ee49c51f64760e51ee83078880968081c21724dc6ca9f433831526767c4591cbf172119dad8a4ed302780c61b73bdfe"},
		},
		{ // {1:4567{1:1c, 3:3c}, 3:0cccccc}
			{"1456711c", "v_______________________4___0", "b19286c67a4bbd8de55a1b358179a8f757323527669fce4baa8d03d7c6a61be738567383c0437732a20b6ed8eaf0c0e9402b7bb48603b6084389b0fa13043243"},
			{"1456733c", "v_______________________4___1", "2c939537ad9ac09708a417f36481ede57a0f4c66636f01eb0c5f76906be7d0d3f76c39978882255b17c3c2d77ff47da99c2653436c4bb1207238c09d40ebaf05"},
			{"30cccccc", "v_______________________4___2", "b1b1b846d076a8d3d74a09ea583bd81b57cab0e90f5e4ba9b2c9b27ee5f2952fec71ac14d7001c37863a9da8fbb73d1c678aff0fc29ad0bc7a602db67dd41248"},
		},
		{ // 8800{1:f, 2:e, 3:d}
			{"88001f", "v_______________________5___0", "e684db77fab005810f64912e267c6ca19b7080b8588737d20dd633337c1571717ca5682c02a1d9393518146bfa29e9b7ae3090754423abb91d628ef967c15a65"},
			{"88002e", "v_______________________5___1", "0783dc3b2416b271bd5bc33f586fdbffe7901c2414d895b111de04807ef1d9611bc012479c5fa451e677bd2bd2d31f06d680623d78ea035969aa15a388e65312"},
			{"88003d", "v_______________________5___2", "720520d25d1ec37a555d6feb8dfb4db49377982bc84664b37ab759971d0d6ba02a56192b3c4eca29f2a6d8af689fc02885d6d8ce3b52ba28d9478a0a6199ed69"},
		},
		{ // 0{1:fc, 2:ec, 4:dc}
			{"01fc", "v_______________________6___0", "3b4a3896d2fa1984fa5976d5d5d3561bb4448f53b161bca3ddd807947db4715a3091153994665dec332d6091abc72e423af2bd1cab0cbbc991b5587a6c973152"},
			{"02ec", "v_______________________6___1", "fab49a005be0432d20c06e39b34445ce713ae46ab9fcaf2c71bd90087afd55309bdddc9fb1c81dbffb761e187cc66bd28def67a2959367423ea519a90015f505"},
			{"04dc", "v_______________________6___2", "8bdec876ab27337f628fa76a14edbac50ee8500f7076b1a997fa46a5785a0c5b451fceb0af1dc509bc4603a3694df703a7c085e6b2cce8099dbb4701e193c313"},
		},
		{ // f{0:fccc, f:ff{0:f, f:f}}
			{"f0fccc", "v_______________________7___0", "69997ce750d32bbc73bd172c5164dd6325361fee736d9b7e8b79f7086d5681dea1a905a319403813daa12ca4dfac947cf8097b97d2764699bf0e56a3c68ecabd"},
			{"ffff0f", "v_______________________7___1", "ac2f2ea9c97473b1e2006603f9783ca483a7e8c06c7c1d7466ea953e60237ce54a0775e2996722942a98ff54b17085344f8bd3685fe6f7a396f4d6452cc04aa2"},
			{"ffffff", "v_______________________7___2", "e397e97c9b114b5c0fe6702e6b2f574c9858e38cd708ecdf4f476424b78af60e030ed5d8c44d10ec13536af2ae0ba0048d3f295de0065dcd5c696b56e565b8a5"},
		},
		{ // ff{0:f{0:f, f:f}, f:fcc}
			{"ff0f0f", "v_______________________8___0", "7b2799f74972cdf175864a4228695dab35e23f51772f3485ff6431a802a17d0ef48f176d50c730feb90b4f7528720bc8f42388328f3091906ed8cbd4f5464c54"},
			{"ff0fff", "v_______________________8___1", "b7d88f1e86cfb72a5c7391bacaa8364cdeb3b978b97b0de759aab57d1d6e5abd2cd27f9be725f839cc3e7f9d4bee95362fb15616f1194228afd9553e87e32fc2"},
			{"ffffcc", "v_______________________8___2", "3d7db448500dcd6c644ab0b711b302a39a59fff431515e9335c04347ea2e17a0a0ae2485605b95c2484df59480869b12449852b34740f88de4265a0cef66b159"},
		},
		{
			{"123d", "x___________________________0", "e6e3b341adbfa00db8563c446ffffee09949e96d98b7ab03907e815ee276986bf6536855d4b4b62e46140c505fe40d7b724ffc84dbdecade950ac5aa7ecb2443"},
			{"123e", "x___________________________1", "7bc60fd0a50c8aaf1f0c7bbde3ea7574eab00109126b672e4575109a46eb39180012e89991e2a498d9d359078f0f9e88eae6d9a42ad9323e704f9e8a047495c8"},
			{"123f", "x___________________________2", "3e3ba1b77c4762a583ee9c9cdb34053295b29d575af867c691e8af14aaac6e5f1a63ba2eb28d59e1fd922733c8d429b2c400f47ef604908affc34e6ef7c39834"},
		},
		{
			{"123d", "x___________________________0", "e6e3b341adbfa00db8563c446ffffee09949e96d98b7ab03907e815ee276986bf6536855d4b4b62e46140c505fe40d7b724ffc84dbdecade950ac5aa7ecb2443"},
			{"123e", "x___________________________1", "7bc60fd0a50c8aaf1f0c7bbde3ea7574eab00109126b672e4575109a46eb39180012e89991e2a498d9d359078f0f9e88eae6d9a42ad9323e704f9e8a047495c8"},
			{"124a", "x___________________________2", "5c2d09588dd1525a667f795cc0a58b3fcaf119c3d7c507dc3bfdd52ca6de178761ce52f6196cff9957597051b557872af10576a5432acd85bb1d26b214e35fbb"},
		},
		{
			{"123d", "x___________________________0", "e6e3b341adbfa00db8563c446ffffee09949e96d98b7ab03907e815ee276986bf6536855d4b4b62e46140c505fe40d7b724ffc84dbdecade950ac5aa7ecb2443"},
			{"123e", "x___________________________1", "7bc60fd0a50c8aaf1f0c7bbde3ea7574eab00109126b672e4575109a46eb39180012e89991e2a498d9d359078f0f9e88eae6d9a42ad9323e704f9e8a047495c8"},
			{"13aa", "x___________________________2", "38aa3f095c27e6ca18ad8c5d5f397eb02fd02559749f67ab851baba3ef82a3a7abc9a4e4d17e0810b4ae4b689dac8d35147626c2e5af16a785003bdf1d9b0070"},
		},
		{
			{"123d", "x___________________________0", "e6e3b341adbfa00db8563c446ffffee09949e96d98b7ab03907e815ee276986bf6536855d4b4b62e46140c505fe40d7b724ffc84dbdecade950ac5aa7ecb2443"},
			{"123e", "x___________________________1", "7bc60fd0a50c8aaf1f0c7bbde3ea7574eab00109126b672e4575109a46eb39180012e89991e2a498d9d359078f0f9e88eae6d9a42ad9323e704f9e8a047495c8"},
			{"2aaa", "x___________________________2", "e5acd86734b87c239ba11bef7bca95c01c78b9d9962db860cfab4f71bf8765cc4be32a0bb8018974fb90fdbe701dcc2a5934a525b542ca3f9da691f210ce5efd"},
		},
		{
			{"1234da", "x___________________________0", "22a04cdd6c8d8c28fa340e63dc0778b4dec48843838a9a1d780d32b4de82de27c7f5debbe35713a91459f3e1b187588675b46d47a7ccf782da3715012ae8f36f"},
			{"1234ea", "x___________________________1", "e0cb0c0a00907aeb86d30d6e5cd151eaa090238aced95550c76c2da6092ed3d76447bcecf084221b9d6eb6d8694ed725d09c75cf547f9a560f022808cb29abad"},
			{"1234fa", "x___________________________2", "7bc44e2623a12901f39012581af344a80c2469346424984dd86444d86da2d078b3fd6ee1e3f95d7cb3dc052dfb73686009b98d7cd87c80451f9d593711215379"},
		},
		{
			{"1234da", "x___________________________0", "22a04cdd6c8d8c28fa340e63dc0778b4dec48843838a9a1d780d32b4de82de27c7f5debbe35713a91459f3e1b187588675b46d47a7ccf782da3715012ae8f36f"},
			{"1234ea", "x___________________________1", "e0cb0c0a00907aeb86d30d6e5cd151eaa090238aced95550c76c2da6092ed3d76447bcecf084221b9d6eb6d8694ed725d09c75cf547f9a560f022808cb29abad"},
			{"1235aa", "x___________________________2", "404370e67cc013536249baeacc0f05413a4bbc918fb5af271c1a4fdafc59f6864c34c02ef618d4c8a3e460071fd47c730594eceb54897e0cfedf0c2cec85da02"},
		},
		{
			{"1234da", "x___________________________0", "22a04cdd6c8d8c28fa340e63dc0778b4dec48843838a9a1d780d32b4de82de27c7f5debbe35713a91459f3e1b187588675b46d47a7ccf782da3715012ae8f36f"},
			{"1234ea", "x___________________________1", "e0cb0c0a00907aeb86d30d6e5cd151eaa090238aced95550c76c2da6092ed3d76447bcecf084221b9d6eb6d8694ed725d09c75cf547f9a560f022808cb29abad"},
			{"124aaa", "x___________________________2", "3797b4b54962abeaf36720f127a333a1198be70595c8aac28f53c0f39971f982290f40c411ed812a484bfb6de476ee8bb60eb81895a9f64fbb4169cee9ebb90b"},
		},
		{
			{"1234da", "x___________________________0", "22a04cdd6c8d8c28fa340e63dc0778b4dec48843838a9a1d780d32b4de82de27c7f5debbe35713a91459f3e1b187588675b46d47a7ccf782da3715012ae8f36f"},
			{"1234ea", "x___________________________1", "e0cb0c0a00907aeb86d30d6e5cd151eaa090238aced95550c76c2da6092ed3d76447bcecf084221b9d6eb6d8694ed725d09c75cf547f9a560f022808cb29abad"},
			{"13aaaa", "x___________________________2", "5947e8b337f5c1556318d846776dbb7e6fb4b2943c521dd91c48b3e982ac7f6c9be1b378716adc43cada0f23f49cdab5ef7af15b4acd4843e450d8d352bee1a9"},
		},
		{
			{"1234da", "x___________________________0", "22a04cdd6c8d8c28fa340e63dc0778b4dec48843838a9a1d780d32b4de82de27c7f5debbe35713a91459f3e1b187588675b46d47a7ccf782da3715012ae8f36f"},
			{"1234ea", "x___________________________1", "e0cb0c0a00907aeb86d30d6e5cd151eaa090238aced95550c76c2da6092ed3d76447bcecf084221b9d6eb6d8694ed725d09c75cf547f9a560f022808cb29abad"},
			{"2aaaaa", "x___________________________2", "bca0359a39515e40ded7101a211dc58273f226bcd0bc087e30858d3578bc3ec2919aa511d104cd19d4b2cb8854791866e4f614344257d23ce376549f61af8cc1"},
		},
		{
			{"000000", "x___________________________0", "9fdabdf5741ce34fa841c374850ce0441015448631694a1307b454784e2b2aa2335c34a7990cccdcbbe8c17d9968d9c8268984124bf086184ce3dcbc80431322"},
			{"1234da", "x___________________________1", "cdfc1fa8ebee05570f9b4680a7d08cf4d47c96482abc8e21cc657aa6365963818b215ff035a89be66c3e825e29fa49cad302c4db4197763cfd571bca26dff2b7"},
			{"1234ea", "x___________________________2", "68664400e12c63853f8d09b2003fdf7115847ab874fc0f2ed282466b7d70bc0601ee0181252ec5d4dd93606215f36a593e5f7c0ccbd99a9ee7a1031842429f27"},
			{"1234fa", "x___________________________3", "dce6396371229578580e24a4d6d936b430f052bbbbce5856a628b2682abd6713b75d6c52aaf455127853fbac0edc376da40b184e26be47969ea4c6c188b025f7"},
		},
		{
			{"000000", "x___________________________0", "9fdabdf5741ce34fa841c374850ce0441015448631694a1307b454784e2b2aa2335c34a7990cccdcbbe8c17d9968d9c8268984124bf086184ce3dcbc80431322"},
			{"1234da", "x___________________________1", "cdfc1fa8ebee05570f9b4680a7d08cf4d47c96482abc8e21cc657aa6365963818b215ff035a89be66c3e825e29fa49cad302c4db4197763cfd571bca26dff2b7"},
			{"1234ea", "x___________________________2", "68664400e12c63853f8d09b2003fdf7115847ab874fc0f2ed282466b7d70bc0601ee0181252ec5d4dd93606215f36a593e5f7c0ccbd99a9ee7a1031842429f27"},
			{"1235aa", "x___________________________3", "43f859b1170259c65c7a13a2bf45cdda51b2fd4301c654ef5c5dcf8d36d9a57f7a591081827295cbe77d188f83c3bcbc7df793fde50fb118332d107687ca6381"},
		},
		{
			{"000000", "x___________________________0", "9fdabdf5741ce34fa841c374850ce0441015448631694a1307b454784e2b2aa2335c34a7990cccdcbbe8c17d9968d9c8268984124bf086184ce3dcbc80431322"},
			{"1234da", "x___________________________1", "cdfc1fa8ebee05570f9b4680a7d08cf4d47c96482abc8e21cc657aa6365963818b215ff035a89be66c3e825e29fa49cad302c4db4197763cfd571bca26dff2b7"},
			{"1234ea", "x___________________________2", "68664400e12c63853f8d09b2003fdf7115847ab874fc0f2ed282466b7d70bc0601ee0181252ec5d4dd93606215f36a593e5f7c0ccbd99a9ee7a1031842429f27"},
			{"124aaa", "x___________________________3", "7e41bdca42ae2b32305cca96bcc90d9039c3dea61e85e89bb1b7f028c44df9b25e01c39865deca8feece16704a267f1b89604902b8ad580f2c65a8cc9912fec4"},
		},
		{
			{"000000", "x___________________________0", "9fdabdf5741ce34fa841c374850ce0441015448631694a1307b454784e2b2aa2335c34a7990cccdcbbe8c17d9968d9c8268984124bf086184ce3dcbc80431322"},
			{"1234da", "x___________________________1", "cdfc1fa8ebee05570f9b4680a7d08cf4d47c96482abc8e21cc657aa6365963818b215ff035a89be66c3e825e29fa49cad302c4db4197763cfd571bca26dff2b7"},
			{"1234ea", "x___________________________2", "68664400e12c63853f8d09b2003fdf7115847ab874fc0f2ed282466b7d70bc0601ee0181252ec5d4dd93606215f36a593e5f7c0ccbd99a9ee7a1031842429f27"},
			{"13aaaa", "x___________________________3", "03a1a9aa464ab604e312c9fad1ed9ed7d55fd96d8410e59c066507337694acdf4309257918a95c7bcaeb7d176deef47d70eca1b2d8ac0866b47cd75e72e958bc"},
		},
		{
			{"0000", "x___________________________0", "ee0a357449535c6e84c573bc5c052d9a38719ef4ebe137d10708b37f2b6225e9945ac590f6b028451b30d097a298ed3214ceaf431690ae9584c0af3388cfb132"},
			{"123d", "x___________________________1", "585b1fee242b26fe82f10c425515c7d4036f252ddb5dc08dfb9645674826b00c72f7e8eca45d237475d9537c175b96387b49ed34eba8ceba8e4663de43266c94"},
			{"123e", "x___________________________2", "e8719d12cd633dc66ae7550344b17810d86531eb09bcf847eb2c5ac144872116fcffa8cd00c51a87c7aed5a131d128ae60fbba1aaa8f357a6b6c5a75565f9bbb"},
			{"123f", "x___________________________3", "07af69ee58b817e6c0e0a1a417d62390f5c03e362702097d8cc8d434d1b4d979f95d72728a710b0f317d6d3fc3a07442f56d161ec7634e6636ef3b437092bd11"},
		},
		{
			{"0000", "x___________________________0", "ee0a357449535c6e84c573bc5c052d9a38719ef4ebe137d10708b37f2b6225e9945ac590f6b028451b30d097a298ed3214ceaf431690ae9584c0af3388cfb132"},
			{"123d", "x___________________________1", "585b1fee242b26fe82f10c425515c7d4036f252ddb5dc08dfb9645674826b00c72f7e8eca45d237475d9537c175b96387b49ed34eba8ceba8e4663de43266c94"},
			{"123e", "x___________________________2", "e8719d12cd633dc66ae7550344b17810d86531eb09bcf847eb2c5ac144872116fcffa8cd00c51a87c7aed5a131d128ae60fbba1aaa8f357a6b6c5a75565f9bbb"},
			{"124a", "x___________________________3", "bae36712c597e8a8c296d9900e2b28b5e4d8710085de24eaa9556c5f5e10ff750c691ffa3fa55c0d2ff0e6cda8c7fe4e15536c0cd83fa3408ee1e781871cb4bd"},
		},
		{
			{"0000", "x___________________________0", "ee0a357449535c6e84c573bc5c052d9a38719ef4ebe137d10708b37f2b6225e9945ac590f6b028451b30d097a298ed3214ceaf431690ae9584c0af3388cfb132"},
			{"123d", "x___________________________1", "585b1fee242b26fe82f10c425515c7d4036f252ddb5dc08dfb9645674826b00c72f7e8eca45d237475d9537c175b96387b49ed34eba8ceba8e4663de43266c94"},
			{"123e", "x___________________________2", "e8719d12cd633dc66ae7550344b17810d86531eb09bcf847eb2c5ac144872116fcffa8cd00c51a87c7aed5a131d128ae60fbba1aaa8f357a6b6c5a75565f9bbb"},
			{"13aa", "x___________________________3", "0a3ed14866a36ce1a6e0d18bbfdcc0dc76d2aee827ad63eda3c3a727b88dd890911370e1ec484a803f73a20cd18eefa816d589038b1d42a38ce1ed4988ecb1b7"},
		},
		{ // branch node with short values
			{"01", "a", "46e2b2c5d1432d4472d062bfc79186884ddad7a4a510627ffc7dad02f5193ead973e9d3039c9115b344471d3f5029c932b7587beecf313b021e96c1eeda57e81"},
			{"80", "b", "0f0ed5730e5c833e5be66461bc4b875a408daa55f07bb176eb5469114c172f7c60b38195365f1c4a3b5833c7e070e340e5608f11cbfc8191b04d01b762a2464b"},
			{"ee", "c", "1fb76027d4d10cea3fda77420008090893cef16ddf591ee0f09c78a841c468d0344ef3164897c7648a3ed31dd9566b51fa290ecd020c2a72ee61e789e6fb035d"},
			{"ff", "d", "b6469e8d11734b071666787f15d7541e39e5b04af235dfb607823b2ac4686cb35ca9950d4081016664c48e7e7aaf418cb358887ae1604693d4abc40d94be2e33"},
		},
		{ // ext node with short branch node, then becoming long
			{"a0", "a", "cfe4e4c674e45f10bb44a2ebb12ad34b61bc8804c5cb1e21ee7874c5b6c0a7ced885b74223e5f487d7ba75757a9554502b2499f3441b74ab38350c37b4d75e51"},
			{"a1", "b", "2b2de007f7596326ca227de688bf58142c4446eac24771924e3a27997989f6240e59f13b56d864619f369cbf16a88ef7b727870407ced050998be2e685cb74c6"},
			{"a2", "c", "8c11e36684a4b09705d09481027b895a8ce33d0b6b1265339d81b3891f32518908c28728f62d7d746172c6614dfb4353cf387985e48667e4f0e90c1e2872a63e"},
			{"a3", "d", "15c7ed12f0d8a751dc3229e4e0b4dec47e10711253612dbcdb2f143138dae1127aeae717d19975562925ebde407686b1033c9b4c3fa99cfec06b904f78916a78"},
			{"a4", "e", "1da95bb43ed361a6c8e1779cc3d7aab5b71f75dbf2a3a7b035ff10ba3fcf0d63f56cafed6d6280f97e535a035f73b963abd8691bfc871221abb3a315c5d72152"},
			{"a5", "f", "d50a46b9cbfbbd989a418536dfdd5bc268d552762c854707ac80bcc4a5a127255566968dda680192184bfd05c6e6aef1110a4331a8bd210b64e3115723568a56"},
			{"a6", "g", "460273bb9acc58a97e459d78478fb9b9f5e46ed77e14543d1c0c713115947b663c2b361e9b0070d874085d39c3c99dce0604ed41447137bd2776f9ec9dbac62c"},
		},
		{ // branch node with short values, then long ones
			{"a001", "v1", "f1c86f3e71b4c99a323945693230c3dd148be6dd9185dd07eb6acf38d2d4c6ca73b95ea24d001a38fea65359b94d90dce591ee72688872fb0f466afb9debad7e"},
			{"b002", "v2", "ceecd1958084af7eba1a790254b91c6c0074dae0877f0658875a5fccac7452d80847496b6d5b1f565abcc99727d85de0889299abdfbd193c1e9cf1159ee03d9e"},
			{"c003", "v___________________________3", "e1ed30f05790ca53eb97de28b794c88fe44dee10649d7a0de77729e3893feee5a4878b4842f4c44bd0f524140a1511034209d9222cc751ef361e013c3832b405"},
			{"d004", "v___________________________4", "eb832ecb3c9e3aef0f729063a7995bfb6ad7ef6747a6a0a08e47a1c26905cf0b51175db0b6a5727f2f02acf2b6b42e10cdd6e52fca5f74097be3c5518a0786c6"},
		},
		{ // ext node to branch node with short values, then long ones
			{"8002", "v1", "539c031964bbd347781570dbcf50b6336adae57b147e4870c6a804657d7410005f6170dc0d1655bd2fd8fd316f9eb64bbe01894b709b2ee402c717631e88fb7e"},
			{"8004", "v2", "a9b70c3fe3bd39108c98100da7dd620505ac5f131242559be26c75494c290bb7997f7be0e8ff35ff662788e50d40fd3ea49b885849fa664cb7b0da50409883d4"},
			{"8008", "v___________________________3", "05ebb48474627914d5ceafd74601f102c4d0e6cbbf253c35b27e14cfbcfcb0d9cf6e9bcc71f7bdbc755a85955d35e2dc4d5fab62077e2cee7e900909ea0f4ea5"},
			{"800d", "v___________________________4", "7febd7a2b878ec5ab0def4019686572c403255ccc84a1472937943b67cc54495b4f175c7bd703be0c86a7da01c4c50222a86186ed90cfc4a90559d0cf596879b"},
		},
		{ // ext node with a child of size 31 (Y) and branch node with a child of size 31 (X)
			{"000001", "ZZZZZZZZZ", "d74f611560341c35d0ef8c939b4186381cad030189af393535d7b24f605b5ed83f2701725f09d3f32f9b7ac60e4e7571755069a2a5806da6ad628a036fc79102"},
			{"000002", "Y", "963538ca28f6f0a57c4f425aa081037425eff9f46e1f1692be06594343b207e64f0626266daec80d49c861abea74f7e23a6582b177268630579865103a0c8b7e"},
			{"000003", "XXXXXXXXXXXXXXXXXXXXXXXXXXXX", "a138d850a07f8da16ce55fcc05508cb38c75841371644a8498011b853f46e33b482bb8a927499b317d2c1a945410dfae9e5a5f2ce8cecb66cad1f87e012e8f1e"},
		},
	}
	for i, test := range tests {
		// The StackTrie does not allow Insert(), Hash(), Insert(), ...
		// so we will create new trie for every sequence length of inserts.
		for l := 1; l <= len(test); l++ {
			st := NewStackTrie(nil)
			for j := range l {
				kv := &test[j]
				if err := st.Update(common.FromHex(kv.K), []byte(kv.V)); err != nil {
					t.Fatal(err)
				}
			}
			expected := common.HexToHash512(test[l-1].H)
			if h := st.Hash(); h != expected {
				t.Errorf("%d(%d): root hash mismatch: %x, expected %x", i, l, h, expected)
			}
		}
	}
}

func TestSizeBug(t *testing.T) {
	st := NewStackTrie(nil)
	nt := NewEmpty(newTestDatabase(rawdb.NewMemoryDatabase(), rawdb.HashScheme))

	leaf := common.FromHex("290decd9548b62a8d60345a988386fc84ba6bc95484008f6362f93160ef3e563")
	value := common.FromHex("94cf40d0d2b44f2b66e07cace1372ca42b73cf21a3")

	nt.Update(leaf, value)
	st.Update(leaf, value)

	if nt.Hash() != st.Hash() {
		t.Fatalf("error %x != %x", st.Hash(), nt.Hash())
	}
}

func TestEmptyBug(t *testing.T) {
	st := NewStackTrie(nil)
	nt := NewEmpty(newTestDatabase(rawdb.NewMemoryDatabase(), rawdb.HashScheme))

	//leaf := common.FromHex("290decd9548b62a8d60345a988386fc84ba6bc95484008f6362f93160ef3e563")
	//value := common.FromHex("94cf40d0d2b44f2b66e07cace1372ca42b73cf21a3")
	kvs := []struct {
		K string
		V string
	}{
		{K: "405787fa12a823e0f2b7631cc41b3ba8828b3321ca811111fa75cd3aa3bb5ace", V: "9496f4ec2bf9dab484cac6be589e8417d84781be08"},
		{K: "40edb63a35fcf86c08022722aa3287cdd36440d671b4918131b2514795fefa9c", V: "01"},
		{K: "b10e2d527612073b26eecdfd717e6a320cf44b4afac2b0732d9fcbe2b7fa0cf6", V: "947a30f7736e48d6599356464ba4c150d8da0302ff"},
		{K: "c2575a0e9e593c00f959f8c92f12db2869c3395a3b0502d05e2516446f71f85b", V: "02"},
	}

	for _, kv := range kvs {
		nt.Update(common.FromHex(kv.K), common.FromHex(kv.V))
		st.Update(common.FromHex(kv.K), common.FromHex(kv.V))
	}

	if nt.Hash() != st.Hash() {
		t.Fatalf("error %x != %x", st.Hash(), nt.Hash())
	}
}

func TestValLength56(t *testing.T) {
	st := NewStackTrie(nil)
	nt := NewEmpty(newTestDatabase(rawdb.NewMemoryDatabase(), rawdb.HashScheme))

	//leaf := common.FromHex("290decd9548b62a8d60345a988386fc84ba6bc95484008f6362f93160ef3e563")
	//value := common.FromHex("94cf40d0d2b44f2b66e07cace1372ca42b73cf21a3")
	kvs := []struct {
		K string
		V string
	}{
		{K: "405787fa12a823e0f2b7631cc41b3ba8828b3321ca811111fa75cd3aa3bb5ace", V: "1111111111111111111111111111111111111111111111111111111111111111111111111111111111111111111111111111111111111111"},
	}

	for _, kv := range kvs {
		nt.Update(common.FromHex(kv.K), common.FromHex(kv.V))
		st.Update(common.FromHex(kv.K), common.FromHex(kv.V))
	}

	if nt.Hash() != st.Hash() {
		t.Fatalf("error %x != %x", st.Hash(), nt.Hash())
	}
}

// TestUpdateSmallNodes tests a case where the leaves are small (both key and value),
// which causes a lot of node-within-node. This case was found via fuzzing.
func TestUpdateSmallNodes(t *testing.T) {
	st := NewStackTrie(nil)
	nt := NewEmpty(newTestDatabase(rawdb.NewMemoryDatabase(), rawdb.HashScheme))
	kvs := []struct {
		K string
		V string
	}{
		{"63303030", "3041"}, // stacktrie.Update
		{"65", "3000"},       // stacktrie.Update
	}
	for _, kv := range kvs {
		nt.Update(common.FromHex(kv.K), common.FromHex(kv.V))
		st.Update(common.FromHex(kv.K), common.FromHex(kv.V))
	}
	if nt.Hash() != st.Hash() {
		t.Fatalf("error %x != %x", st.Hash(), nt.Hash())
	}
}

// TestUpdateVariableKeys contains a case which stacktrie fails: when keys of different
// sizes are used, and the second one has the same prefix as the first, then the
// stacktrie fails, since it's unable to 'expand' on an already added leaf.
// For all practical purposes, this is fine, since keys are fixed-size length
// in account and storage tries.
//
// The test is marked as 'skipped', and exists just to have the behaviour documented.
// This case was found via fuzzing.
func TestUpdateVariableKeys(t *testing.T) {
	t.SkipNow()
	st := NewStackTrie(nil)
	nt := NewEmpty(newTestDatabase(rawdb.NewMemoryDatabase(), rawdb.HashScheme))
	kvs := []struct {
		K string
		V string
	}{
		{"0x33303534636532393561313031676174", "303030"},
		{"0x3330353463653239356131303167617430", "313131"},
	}
	for _, kv := range kvs {
		nt.Update(common.FromHex(kv.K), common.FromHex(kv.V))
		st.Update(common.FromHex(kv.K), common.FromHex(kv.V))
	}
	if nt.Hash() != st.Hash() {
		t.Fatalf("error %x != %x", st.Hash(), nt.Hash())
	}
}

// TestStacktrieNotModifyValues checks that inserting blobs of data into the
// stacktrie does not mutate the blobs
func TestStacktrieNotModifyValues(t *testing.T) {
	st := NewStackTrie(nil)
	{ // Test a very small trie
		// Give it the value as a slice with large backing alloc,
		// so if the stacktrie tries to append, it won't have to realloc
		value := make([]byte, 1, 100)
		value[0] = 0x2
		want := common.CopyBytes(value)
		st.Update([]byte{0x01}, value)
		st.Hash()
		if have := value; !bytes.Equal(have, want) {
			t.Fatalf("tiny trie: have %#x want %#x", have, want)
		}
		st = NewStackTrie(nil)
	}
	// Test with a larger trie
	keyB := big.NewInt(1)
	keyDelta := big.NewInt(1)
	var vals [][]byte
	getValue := func(i int) []byte {
		if i%2 == 0 { // large
			return crypto.SHA3_512(big.NewInt(int64(i)).Bytes())
		} else { //small
			return big.NewInt(int64(i)).Bytes()
		}
	}
	for i := range 1000 {
		key := common.BigToHash512(keyB)
		value := getValue(i)
		st.Update(key.Bytes(), value)
		vals = append(vals, value)
		keyB = keyB.Add(keyB, keyDelta)
		keyDelta.Add(keyDelta, common.Big1)
	}
	st.Hash()
	for i := range 1000 {
		want := getValue(i)

		have := vals[i]
		if !bytes.Equal(have, want) {
			t.Fatalf("item %d, have %#x want %#x", i, have, want)
		}
	}
}

func TestStackTrieErrors(t *testing.T) {
	s := NewStackTrie(nil)
	// Deletion
	if err := s.Update(nil, nil); err == nil {
		t.Fatal("expected error")
	}
	if err := s.Update(nil, []byte{}); err == nil {
		t.Fatal("expected error")
	}
	if err := s.Update([]byte{0xa}, []byte{}); err == nil {
		t.Fatal("expected error")
	}
	// Non-ascending keys (going backwards or repeating)
	assert.Nil(t, s.Update([]byte{0xaa}, []byte{0xa}))
	assert.NotNil(t, s.Update([]byte{0xaa}, []byte{0xa}), "repeat insert same key")
	assert.NotNil(t, s.Update([]byte{0xaa}, []byte{0xb}), "repeat insert same key")
	assert.Nil(t, s.Update([]byte{0xab}, []byte{0xa}))
	assert.NotNil(t, s.Update([]byte{0x10}, []byte{0xb}), "out of order insert")
	assert.NotNil(t, s.Update([]byte{0xaa}, []byte{0xb}), "repeat insert same key")
}

func BenchmarkInsert100K(b *testing.B) {
	var num = 100_000
	var key = make([]byte, 8)
	var val = make([]byte, 20)
	var hash common.Hash512
	b.ReportAllocs()
	for b.Loop() {
		s := NewStackTrie(nil)
		var k uint64
		for range num {
			binary.BigEndian.PutUint64(key, k)
			if err := s.Update(key, val); err != nil {
				b.Fatal(err)
			}
			k += 1024
		}
		if hash == (common.Hash512{}) {
			hash = s.Hash()
		} else if got := s.Hash(); hash != got {
			b.Fatalf("hash wrong, have %x want %x", got, hash)
		}
	}
}

func TestInsert100K(t *testing.T) {
	var num = 100_000
	var key = make([]byte, 8)
	var val = make([]byte, 20)
	s := NewStackTrie(nil)
	var k uint64
	for range num {
		binary.BigEndian.PutUint64(key, k)
		if err := s.Update(key, val); err != nil {
			t.Fatal(err)
		}
		k += 1024
	}
	want := common.HexToHash512("0x9f494a3a230b826e8bd1ab577c6d777c152f1c63f5a2d1bb94b573a452d7ababaea49d8350cb4fd4b3ad5fc9b0752aac6b3ed7cf8cced89ece7a8e2ce3d7976a")
	if have := s.Hash(); have != want {
		t.Fatalf("hash wrong, have %x want %x", have, want)
	}
}
