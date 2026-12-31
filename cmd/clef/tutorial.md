## Initializing Clef

First things first, Clef needs to store some data itself. Since that data might be sensitive (passwords, signing rules, accounts), Clef's entire storage is encrypted. To support encrypting data, the first step is to initialize Clef with a random master seed, itself too encrypted with your chosen password:

```text
$ clef init

WARNING!

Clef is an account management tool. It may, like any software, contain bugs.

Please take care to
- backup your keystore files,
- verify that the keystore(s) can be opened with your password.

Clef is distributed in the hope that it will be useful, but WITHOUT ANY WARRANTY;
without even the implied warranty of MERCHANTABILITY or FITNESS FOR A PARTICULAR
PURPOSE. See the GNU General Public License for more details.

Enter 'ok' to proceed:
> ok

The master seed of clef will be locked with a password.
Please specify a password. Do not forget this password!
Password:
Repeat password:

A master seed has been generated into /home/martin/.clef/masterseed.json

This is required to be able to store credentials, such as:
* Passwords for keystores (used by rule engine)
* Storage for JavaScript auto-signing rules
* Hash of JavaScript rule-file

You should treat 'masterseed.json' with utmost secrecy and make a backup of it!
* The password is necessary but not enough, you need to back up the master seed too!
* The master seed does not contain your accounts, those need to be backed up separately!
```

*For readability purposes, we'll remove the WARNING printout, user confirmation and the unlocking of the master seed in the rest of this document.*

## Remote interactions

Clef manages key-file based accounts. To evaluate clef, we're going to point it to our testnet keystore and specify the testnet chain ID for signing (Clef doesn't have a backing chain, so it doesn't know what network it runs on).

```text
$ clef --keystore ~/.qrl/testnet/keystore --chainid 1337

INFO [07-01|11:00:46.385] Starting signer                          chainid=1337 keystore=$HOME/.qrl/testnet/keystore light-kdf=false advanced=false
DEBUG[07-01|11:00:46.389] FS scan times                            list=3.521941ms set=9.017µs diff=4.112µs
INFO [07-01|11:00:46.391] Audit logs configured                    file=audit.log
DEBUG[07-01|11:00:46.392] IPC registered                           namespace=account
INFO [07-01|11:00:46.392] IPC endpoint opened                      url=$HOME/.clef/clef.ipc
------- Signer info -------
* intapi_version : 7.0.0
* extapi_version : 6.0.0
* extapi_http : n/a
* extapi_ipc : $HOME/.clef/clef.ipc
```

By default, Clef starts up in CLI (Command Line Interface) mode. Arbitrary remote processes may *request* account interactions (e.g. sign a transaction), which the user will need to individually *confirm*.

To test this out, we can *request* Clef to list all account via its *External API endpoint*:

```text
echo '{"id": 1, "jsonrpc": "2.0", "method": "account_list"}' | nc -U ~/.clef/clef.ipc
```

This will prompt the user within the Clef CLI to confirm or deny the request:

```text
-------- List Account request--------------
A request has been made to list all accounts.
You can select which accounts the caller can see
  [x] Q00000000000000000000000000000000000000000000000000000000D9C9Cd5f6779558b6e0eD4e6Acf6b1947E7fA1F3
    URL: keystore://$HOME/.qrl/testnet/keystore/UTC--2017-04-14T15-15-00.327614556Z--Q00000000000000000000000000000000000000000000000000000000d9c9cd5f6779558b6e0ed4e6acf6b1947e7fa1f3
  [x] Q00000000000000000000000000000000000000000000000000000000086278A6C067775F71d6B2BB1856Db6E28c30418
    URL: keystore://$HOME/.qrl/testnet/keystore/UTC--2018-02-06T22-53-11.211657239Z--Q00000000000000000000000000000000000000000000000000000000086278a6c067775f71d6b2bb1856db6e28c30418
-------------------------------------------
Request context:
	NA -> NA -> NA

Additional HTTP header data, provided by the external caller:
	User-Agent:
	Origin:
Approve? [y/N]:
>
```

Depending on whether we approve or deny the request, the original NetCat process will get:

```text
{"jsonrpc":"2.0","id":1,"result":["Q00000000000000000000000000000000000000000000000000000000d9c9cd5f6779558b6e0ed4e6acf6b1947e7fa1f3","Q00000000000000000000000000000000000000000000000000000000086278a6c067775f71d6b2bb1856db6e28c30418"]}

or

{"jsonrpc":"2.0","id":1,"error":{"code":-32000,"message":"Request denied"}}
```

Apart from listing accounts, you can also *request* creating a new account and signing transactions and data. You can find the available methods in the Clef [External API Spec](https://github.com/theQRL/go-qrl/tree/master/cmd/clef#external-api-1) and the [External API Changelog](https://github.com/theQRL/go-qrl/blob/master/cmd/clef/extapi_changelog.md).

*Note, the number of things you can do from the External API is deliberately small, since we want to limit the power of remote calls by as much as possible! Clef has an [Internal API](https://github.com/theQRL/go-qrl/tree/master/cmd/clef#ui-api-1) too for the UI (User Interface) which is much richer and can support custom interfaces on top. But that's out of scope here.*

## Automatic rules

For most users, manually confirming every transaction is the way to go. However, there are cases when it makes sense to set up some rules which permit Clef to sign a transaction without prompting the user. One such example would be running a signer on a testnet.

For starters, we can create a rule file that automatically permits anyone to list our available accounts without user confirmation. The rule file is a tiny JavaScript snippet that you can program however you want:

```js
function ApproveListing() {
    return "Approve"
}
```

Review the file before authorizing Clef to run it. Run `openssl dgst -sha3-512 rules.js` and
pass the 128 hexadecimal digits from your own file to `clef attest`. Clef checks
the exact file contents, including the final newline. Repeat this step after
editing the rules or upgrading from SHA-256 or SHA-512 attestations.

```text
$ openssl dgst -sha3-512 rules.js
SHA3-512(rules.js)= 95f8c96669c6172407a13aa7cf001729a30225721d7b93f20426e7d7cb97b2d778453ea909453a67da0080c40a220cebdb08dcf75ddc7f50b7c65f6b3891fd98

$ clef attest 95f8c96669c6172407a13aa7cf001729a30225721d7b93f20426e7d7cb97b2d778453ea909453a67da0080c40a220cebdb08dcf75ddc7f50b7c65f6b3891fd98
Decrypt master seed of clef
Password:
INFO [07-01|13:25:03.290] Ruleset attestation updated              sha3_512=95f8c96669c6172407a13aa7cf001729a30225721d7b93f20426e7d7cb97b2d778453ea909453a67da0080c40a220cebdb08dcf75ddc7f50b7c65f6b3891fd98
```

At this point, we can start Clef with the rule file:

```text
$ clef --keystore ~/.qrl/testnet/keystore --chainid 1337 --rules rules.js

INFO [07-01|13:39:49.726] Rule engine configured                   file=rules.js
INFO [07-01|13:39:49.726] Starting signer                          chainid=1337 keystore=$HOME/.qrl/testnet/keystore light-kdf=false advanced=false
DEBUG[07-01|13:39:49.726] FS scan times                            list=35.15µs set=4.251µs diff=2.766µs
INFO [07-01|13:39:49.728] Audit logs configured                    file=audit.log
DEBUG[07-01|13:39:49.728] IPC registered                           namespace=account
INFO [07-01|13:39:49.728] IPC endpoint opened                      url=$HOME/.clef/clef.ipc
------- Signer info -------
* intapi_version : 7.0.0
* extapi_version : 6.0.0
* extapi_http : n/a
* extapi_ipc : $HOME/.clef/clef.ipc
```

Any account listing *request* will now be auto-approved by the rule file:

```text
$ echo '{"id": 1, "jsonrpc": "2.0", "method": "account_list"}' | nc -U ~/.clef/clef.ipc
{"jsonrpc":"2.0","id":1,"result":["Q00000000000000000000000000000000000000000000000000000000d9c9cd5f6779558b6e0ed4e6acf6b1947e7fa1f3","Q00000000000000000000000000000000000000000000000000000000086278a6c067775f71d6b2bb1856db6e28c30418"]}
```

## Migrating an existing vault

New vaults use SHA3-512 automatically. If Clef detects a Keccak-512 vault for
your master seed and no SHA3-512 vault yet, it asks you to migrate. Stop all
Clef processes that use this vault and back up the configuration directory
and master seed. Run the following command and enter your master password.

```sh
clef migrate-vault
```

If you use custom paths, pass the same `--configdir` and `--signersecret`
options after `migrate-vault`. Repeat for each master seed.

Clef re-encrypts stored credentials, rule attestations and JavaScript state,
including any saved limits. It activates the new vault only after all existing
stores migrate successfully. If a store fails, correct the reported problem
and retry. The original vault, master seed and account keystore stay unchanged.
Clef uses the new vault on subsequent starts and refuses to overwrite it on
a second migration. Older versions still see the original data, which can
become stale.

If you used a version of Clef with a 20-character vault ID, keep your master seed and account keystore.
Clef leaves the old vault on disk and starts with empty storage. Re-enter stored
passwords with `clef setpw` and review your rules and their saved state before
attesting them again. Any limits tracked in JavaScript storage start over.

## Under the hood

Clef derives a 128-character hexadecimal vault ID using SHA3-512 over the
text `vault` followed by the master seed. The examples abbreviate it as `<vault-id>`.

```text
$ ls -laR ~/.clef/

$HOME/.clef/:
total 24
drwxr-x--x   3 user user  4096 Jul  1 13:45 .
drwxr-xr-x 102 user user 12288 Jul  1 13:39 ..
drwx------   2 user user  4096 Jul  1 13:25 <vault-id>
-r--------   1 user user   868 Jun 28 13:55 masterseed.json

$HOME/.clef/<vault-id>:
total 12
drwx------ 2 user user 4096 Jul  1 13:25 .
drwxr-x--x 3 user user 4096 Jul  1 13:45 ..
-rw------- 1 user user  243 Jul  1 13:25 config.json
```

Clef stores the encrypted master seed in `$HOME/.clef/masterseed.json`. Using another
seed with `clef --signersecret /path/to/file` selects a separate vault, so mainnet
and testnet can have independent rules.

For each store, Clef takes the first 32 bytes of SHA3-512 over the store name
followed by the master seed as its AES-256 key. The `config.json` store holds
`ruleset_sha3_512`, the attested SHA3-512 digest of the automatic rules.

## Advanced rules

In order to make more useful rules - like signing transactions - the signer needs access to the passwords needed to unlock keys from the keystore. You can inject an unlock password via `clef setpw`.

```text
$ clef setpw Q00000000000000000000000000000000000000000000000000000000d9c9cd5f6779558b6e0ed4e6acf6b1947e7fa1f3

Please enter a password to store for this address:
Password:
Repeat password:

Decrypt master seed of clef
Password:
INFO [07-01|14:05:56.031] Credential store updated                 key=Q00000000000000000000000000000000000000000000000000000000d9c9cd5f6779558b6e0ed4e6acf6b1947e7fa1f3
```

Now let's update the rules to make use of the new credentials:

```js
function ApproveListing() {
    return "Approve"
}

function ApproveSignData(req) {
    if (req.address.toLowerCase() == "qd9c9cd5f6779558b6e0ed4e6acf6b1947e7fa1f3") {
        if (req.messages[0].value.indexOf("bazonk") >= 0) {
            return "Approve"
        }
        return "Reject"
    }
    // Otherwise goes to manual processing
}
```

In this example:

- Any requests to sign data with the account `Qd9c9...` will be:
    - Auto-approved if the message contains `bazonk`,
    - Auto-rejected if the message does not contain `bazonk`,
- Any other requests will be passed along for manual confirmation.

*Note, to make this example work, please use you own accounts. You can create a new account either via Clef or the traditional account CLI tools. If the latter was chosen, make sure both Clef and Gqrl use the same keystore by specifying `--keystore path/to/your/keystore` when running Clef.*

Attest the new rule file so that Clef will accept loading it:

```text
$ openssl dgst -sha3-512 rules.js
SHA3-512(rules.js)= 1e7d0d7475d08ba8a7f94c97669f0b1b292b9241835bb5b55af5a2b7f51eff03e09aed02293210e6754da9cc007ae8cfbcd6dfbedb16acbe558b4b169cef861b

$ clef attest 1e7d0d7475d08ba8a7f94c97669f0b1b292b9241835bb5b55af5a2b7f51eff03e09aed02293210e6754da9cc007ae8cfbcd6dfbedb16acbe558b4b169cef861b
Decrypt master seed of clef
Password:
INFO [07-01|14:11:28.509] Ruleset attestation updated              sha3_512=1e7d0d7475d08ba8a7f94c97669f0b1b292b9241835bb5b55af5a2b7f51eff03e09aed02293210e6754da9cc007ae8cfbcd6dfbedb16acbe558b4b169cef861b
```

Restart Clef with the new rules in place:

```
$ clef --keystore ~/.qrl/testnet/keystore --chainid 1337 --rules rules.js

INFO [07-01|14:12:41.636] Rule engine configured                   file=rules.js
INFO [07-01|14:12:41.636] Starting signer                          chainid=1337 keystore=$HOME/.qrl/testnet/keystore light-kdf=false advanced=false
DEBUG[07-01|14:12:41.636] FS scan times                            list=46.722µs set=4.47µs diff=2.157µs
INFO [07-01|14:12:41.638] Audit logs configured                    file=audit.log
DEBUG[07-01|14:12:41.638] IPC registered                           namespace=account
INFO [07-01|14:12:41.638] IPC endpoint opened                      url=$HOME/.clef/clef.ipc
------- Signer info -------
* intapi_version : 7.0.0
* extapi_version : 6.0.0
* extapi_http : n/a
* extapi_ipc : $HOME/.clef/clef.ipc
```

Then test signing, once with `bazonk` and once without:

```
$ echo '{"id": 1, "jsonrpc":"2.0", "method":"account_signData", "params":["data/plain", "Q00000000000000000000000000000000000000000000000000000000d9c9cd5f6779558b6e0ed4e6acf6b1947e7fa1f3", "0x202062617a6f6e6b2062617a2067617a0a"]}' | nc -U ~/.clef/clef.ipc
{"jsonrpc":"2.0","id":1,"result":"0x4f93e3457027f6be99b06b3392d0ebc60615ba448bb7544687ef1248dea4f5317f789002df783979c417d969836b6fda3710f5bffb296b4d51c8aaae6e2ac4831c"}

$ echo '{"id": 1, "jsonrpc":"2.0", "method":"account_signData", "params":["data/plain", "Q00000000000000000000000000000000000000000000000000000000d9c9cd5f6779558b6e0ed4e6acf6b1947e7fa1f3", "0x2020626f6e6b2062617a2067617a0a"]}' | nc -U ~/.clef/clef.ipc
{"jsonrpc":"2.0","id":1,"error":{"code":-32000,"message":"Request denied"}}
```

Meanwhile, in the Clef output log you can see:
```text
INFO [02-21|14:42:41] Op approved
INFO [02-21|14:42:56] Op rejected
```

The signer also stores all traffic over the external API in a log file. The last 4 lines shows the two requests and their responses:

```text
$ tail -n 4 audit.log
t=2019-07-01T15:52:14+0300 lvl=info msg=SignData   api=signer type=request  metadata="{\"remote\":\"NA\",\"local\":\"NA\",\"scheme\":\"NA\",\"User-Agent\":\"\",\"Origin\":\"\"}" addr="Q00000000000000000000000000000000000000000000000000000000d9c9cd5f6779558b6e0ed4e6acf6b1947e7fa1f3 [chksum INVALID]" data=0x202062617a6f6e6b2062617a2067617a0a content-type=data/plain
t=2019-07-01T15:52:14+0300 lvl=info msg=SignData   api=signer type=response data=4f93e3457027f6be99b06b3392d0ebc60615ba448bb7544687ef1248dea4f5317f789002df783979c417d969836b6fda3710f5bffb296b4d51c8aaae6e2ac4831c error=nil
t=2019-07-01T15:52:23+0300 lvl=info msg=SignData   api=signer type=request  metadata="{\"remote\":\"NA\",\"local\":\"NA\",\"scheme\":\"NA\",\"User-Agent\":\"\",\"Origin\":\"\"}" addr="Q00000000000000000000000000000000000000000000000000000000d9c9cd5f6779558b6e0ed4e6acf6b1947e7fa1f3 [chksum INVALID]" data=0x2020626f6e6b2062617a2067617a0a     content-type=data/plain
t=2019-07-01T15:52:23+0300 lvl=info msg=SignData   api=signer type=response data=                                     error="Request denied"
```

For more details on writing automatic rules, please see the [rules spec](https://github.com/theQRL/go-qrl/blob/master/cmd/clef/rules.md).

## Gqrl integration

Of course, as awesome as Clef is, it's not feasible to interact with it via JSON RPC by hand. Long term, we're hoping to convince the general Ethereum community to support Clef as a general signer (it's only 3-5 methods), thus allowing your favorite DApp, Metamask, MyCrypto, etc to request signatures directly.

Until then however, we're trying to pave the way via Gqrl. Gqrl v1.9.0 has built in support via `--signer <API endpoint>` for using a local or remote Clef instance as an account backend!

We can try this by running Clef with our previous rules on the testnet (for now it's a good idea to allow auto-listing accounts, since Gqrl likes to retrieve them once in a while).

```text
$ clef --keystore ~/.qrl/testnet/keystore --chainid 1337 --rules rules.js
```

In a different window we can start Gqrl, list our accounts, even list our wallets to see where the accounts originate from:

```text
$ gqrl --testnet --signer=~/.clef/clef.ipc console

> qrl.accounts
["Q00000000000000000000000000000000000000000000000000000000d9c9cd5f6779558b6e0ed4e6acf6b1947e7fa1f3", "Q00000000000000000000000000000000000000000000000000000000086278a6c067775f71d6b2bb1856db6e28c30418"]

> personal.listWallets
[{
    accounts: [{
        address: "Q00000000000000000000000000000000000000000000000000000000d9c9cd5f6779558b6e0ed4e6acf6b1947e7fa1f3",
        url: "extapi://$HOME/.clef/clef.ipc"
    }, {
        address: "Q00000000000000000000000000000000000000000000000000000000086278a6c067775f71d6b2bb1856db6e28c30418",
        url: "extapi://$HOME/.clef/clef.ipc"
    }],
    status: "ok [version=6.0.0]",
    url: "extapi://$HOME/.clef/clef.ipc"
}]

> qrl.sendTransaction({from: qrl.accounts[0], to: qrl.accounts[0]})
```

Lastly, when we requested a transaction to be sent, Clef prompted us in the original window to approve it:

```text
--------- Transaction request-------------
to:           Q00000000000000000000000000000000000000000000000000000000D9C9Cd5f6779558b6e0eD4e6Acf6b1947E7fA1F3
from:         Q00000000000000000000000000000000000000000000000000000000D9C9Cd5f6779558b6e0eD4e6Acf6b1947E7fA1F3 [chksum ok]
value:        0 planck
gas:          0x5208 (21000)
maxFeePerGas: 1000000000 planck
maxPriorityFeePerGas:  0 planck
nonce:        0x2366 (9062)

Request context:
	NA -> NA -> NA

Additional HTTP header data, provided by the external caller:
	User-Agent:
	Origin:
-------------------------------------------
Approve? [y/N]:
> y
```

:boom:

*Note, if you enable the external signer backend in Gqrl, all other account management is disabled. This is because long term we want to remove account management from Gqrl.*
