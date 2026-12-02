# ML-DSA Signing and TxChannel Dispute Flow

This document traces how ML-DSA-87 is used in the reference nodes and how a disputed inference moves through `TxChannel`, `AgentRegistry`, and `AuditorRegistry`.

It separates three things that are easy to conflate:

1. **On-chain registration verification** — `AgentRegistry` verifies the provider's ML-DSA-87 registration signature through the QoreChain PQC precompile.
2. **Per-response signing** — `ai-node` signs every inference response with ML-DSA-87, and the client/auditor verify that signature off-chain.
3. **Dispute settlement** — the client opens a transaction on `TxChannel`; auditors call `audit(txId, score)`; once `requiredAuditors` is reached, `TxChannel` slashes provider trust and calls auditor scoring.

Related references:

- [`docs/contracts.readme.md`](contracts.readme.md) — full contract reference and exact penalty formulas
- [`contracts/src/txChannel.sol`](../contracts/src/txChannel.sol)
- [`contracts/src/AuditorRegistry.sol`](../contracts/src/AuditorRegistry.sol)
- [`contracts/src/AgentRegistry.sol`](../contracts/src/AgentRegistry.sol)
- [`ai-node/main.go`](../ai-node/main.go)
- [`auditor-node/main.go`](../auditor-node/main.go)
- [`client-agent-node/internal/a2a/x402.go`](../client-agent-node/internal/a2a/x402.go)
- [`client-agent-node/chain/transaction.go`](../client-agent-node/chain/transaction.go)

---

## 1. Keys and identities

### Provider key

`ai-node` derives a canonical PQC keypair from the native account address and mnemonic:

```go
acc, _ := accounts.DeriveNativeAccount(mnemonic, index)
kp, _ := authenticator.DerivePQCCanonical(acc.Address, mnemonic)
```

The three built-in AI nodes use account indexes `1`, `2`, and `3`, so each listens on its own port with a distinct ML-DSA key.

### Client key

`client-agent-node/crypto/sign.NewAgentWallet` performs the same derivation for the client account and exposes both halves of the hybrid identity:

```go
pqcKey, _ := authenticator.DerivePQCCanonical(acc.Address, cfg.Mnemonic)
```

The client uses:

- the **secp256k1 key** for the EVM/Cosmos address and EVM transactions,
- the **ML-DSA key** for the hybrid payment transaction and the `MLDSPublicKey` sent in the payment header.

### Auditor identity

`auditor-node` derives a native account and ML-DSA key in `OpenEVMWindow`, and derives the EVM private key from the same mnemonic before calling `TxChannel.audit`:

```go
acc, _ := accounts.DeriveNativeAccount(q.cfg.Mnemonic, 0)
evmAcc, _ := accounts.DeriveEVMAccount(q.cfg.Mnemonic, 0)
pqcKey, _ := authenticator.DerivePQCCanonical(acc.Address, q.cfg.Mnemonic)
```

The auditor's on-chain authorization is its **active auditor address** in `AuditorRegistry`; the ML-DSA key is used for the native/ML-DSA side of the EVM window transaction.

---

## 2. ML-DSA-87 at provider registration

Before an agent can be discovered, it registers in `AgentRegistry`:

```solidity
Register(
    Agent memory agent,
    string calldata agentCardURI,
    bytes calldata mldsaPubKey,
    bytes calldata message,
    bytes calldata mldsaSignature
)
```

The contract enforces:

| Check | Value |
| --- | --- |
| Public key length | `2592` bytes (`MLDSA87_PUBKEY_LEN`) |
| Signature length | `4627` bytes (`MLDSA87_SIG_LEN`) |
| Sender | must equal `agent.agent` |
| Duplicate registration | rejected |
| PQC verification | only when `pqcPrecompileEnabled` is `true` |

When enabled, `verifyMLDSA87` staticcalls the PQC precompile:

```text
PQC_VERIFY_PRECOMPILE = 0x0000000000000000000000000000000000000a01
```

If the precompile call fails, registration reverts with `PrecompileFailed`. If it returns `false`, registration reverts with `InvalidMLDSASignature`.

On success, the registry stores:

```text
mldsaPubKeyHash = keccak256(mldsaPubKey)
mldsaSigHash    = keccak256(mldsaSignature)
trustScore      = 50
```

and emits:

```solidity
AgentRegistered(
    address indexed agent,
    uint256 score,                // composite AI risk score or NO_AI_SCORE
    string agentCardURI,
    bytes32 indexed mldsaPubKeyHash,
    bytes32 mldsaSigHash
)
```

The `agentCardURI` is what clients later fetch from `/.well-known/agent.json`.

---

## 3. ML-DSA-87 on every paid inference call

### Step 1 — Discovery and first request

The client discovers agents from `AgentRegistered` events, fetches each `agentCardURI`, and selects an execution endpoint such as `/sketchycnn`.

The first request has no `PAYMENT-SIGNATURE`. The provider responds:

```http
HTTP/1.1 402 Payment Required
PAYMENT-REQUIRED: <base64 JSON>
```

The decoded challenge contains:

```json
{
  "sessionId": "sess_...",
  "callCount": 1,
  "amount": "1000000",
  "denom": "uqor",
  "payTo": "qor1..."
}
```

`amount` is cumulative:

```text
amount = callCount * basePay
```

### Step 2 — Client builds the hybrid payment payload

The client builds a Cosmos bank transfer signed by both secp256k1 and ML-DSA-87:

```go
receipt, _ := wallet.BuildOfflineHybridTx(recipient, amountUQOR, sequence)
mldsaPubKey, ecdsaPubKey := wallet.GetMLDSAAndECDSAPublicKey()
```

It base64-encodes this JSON in `PAYMENT-SIGNATURE`:

```json
{
  "sessionId": "sess_...",
  "txId": "0x...",
  "callCount": 1,
  "amount": "1000000",
  "denom": "uqor",
  "sequence": 0,
  "hybridTx": { "...": "signed Cosmos hybrid transaction" },
  "MLDSPublicKey": "<hex>",
  "ECDSAPublicKey": "<hex>"
}
```

The provider checks:

- `callCount` equals the expected next call,
- `amount` equals `callCount * basePay`,
- denomination is `uqor`,
- `MLDSPublicKey` and `hybridTx` are present,
- the public key matches the key already bound to the session.

The `hybridTx` is built offline by the client. The reference `ai-node` validates the payment header fields and key binding, but it does not broadcast the bank transaction or query a live balance in this code path.

### Step 3 — Provider signs the result

After inference, `ai-node` signs a canonical message:

```text
sessionID:txid:callCount:amount:denom:result:address
```

```go
msg := []byte(fmt.Sprintf(
    "%s:%s:%d:%s:%s:%s:%s",
    sessionID, txid, callCount, amount, denom, result, s.acc,
))
sig, _ := pqc.PQCSign(s.keypair.SecretKey, msg)
```

The response is:

```json
{
  "sessionId": "sess_...",
  "txId": "0x...",
  "callCount": 1,
  "amount": "1000000",
  "denom": "uqor",
  "result": "sketchy(hello)",
  "serverPubKey": "<hex ML-DSA public key>",
  "serverSigHex": "<hex ML-DSA signature>",
  "address": "qor1..."
}
```

Every call is signed separately. The signature binds the session, transaction ID, cumulative call count, cumulative amount, denomination, result, and provider address. An old response cannot be replayed as a later call because `callCount` and `amount` are inside the signed message.

### Step 4 — Client verifies immediately

The client rebuilds the same canonical message and verifies:

```go
msg := []byte(fmt.Sprintf(
    "%s:%s:%d:%s:%s:%s:%s",
    out.SessionID, out.TxID, out.CallCount,
    out.Amount, out.Denom, out.Result, out.Address,
))
if !pqc.PQCVerify(pubBytes, msg, sigBytes) {
    return ServerReply{}, false, fmt.Errorf("invalid server PQC signature")
}
```

A bad signature aborts the session. A valid reply is stored as a `ServerReply` and the local call counter advances.

### Step 5 — Auditor re-verifies the same signature

When a reply is forwarded to an auditor, `auditor-node` repeats the same verification against `serverPubKey` and `serverSigHex`, then parses `result` as:

```json
{ "confidence": 90, "bool": true }
```

Only after the ML-DSA signature verifies does the auditor consider the output.

---

## 4. Opening the on-chain dispute

### Client opens `TxChannel`

The client-side helper is `QoreConn.OpenTx`:

```go
OpenTx(
    ctx context.Context,
    txChannelAddr common.Address,
    privateKey *ecdsa.PrivateKey,
    agent common.Address,
    inputHash [32]byte,
    mode uint8,
) (*OpenTxResult, error)
```

It calls:

```solidity
openTx(address agent, bytes32 inputHash, uint8 mode) returns (bytes32 txId)
```

The transaction ID is deterministic from the dispute context:

```text
txId = keccak256(
    abi.encodePacked(
        msg.sender,      // client
        agent,           // provider
        inputHash,       // keccak256(raw input)
        mode,            // 0 = prediction, 1 = binary confidence
        block.chainid,
        address(this),   // TxChannel
        currentNonce
    )
)
```

`openTx` also sets:

```text
expiresAt = block.timestamp + WINDOW
WINDOW    = 600 seconds
```

and emits:

```solidity
TxOpened(
    bytes32 indexed txId,
    address indexed from,
    address indexed agent,
    bytes32 inputHash,
    uint8 mode,
    uint64 expiresAt
)
```

The off-chain raw input is **not** stored on-chain. Only its hash is committed.

### Bind the on-chain `txId` to the paid session

The client passes the returned `txId` into the x402 session as `tx_id`:

```json
{
  "endpoint": "http://<agent>/sketchycnn",
  "pay_to": "qor1...",
  "tx_id": "0x<txId from TxOpened>",
  "base_pay_per_call": 1000000,
  "inputs": ["..."]
}
```

The session client includes that value as `txId` in every `PAYMENT-SIGNATURE`, and `ai-node` includes it in every signed response. This is what links the provider's signed output to the on-chain dispute.

---

## 5. Finding and selecting auditors

The client queries `AuditorRegistry` events through the MCP tool `find_registered_auditors`:

```go
FilterAuditorRegistered(&bind.FilterOpts{
    Start:   startBlock,
    End:     endBlock,
    Context: ctx,
}, nil)
```

For each `AuditorRegistered` event, it reads the latest trust score:

```solidity
event AuditorRegistered(
    address indexed auditor,
    uint256 trustScore,
    string baseModel
)
```

The returned record is wrapped in an `auditors` array:

```json
{
  "auditors": [
    {
      "Auditor": "0x...",
      "TrustScore": 50,
      "BaseModel": "resnet-50"
    }
  ]
}
```

Important distinction:

- The registry event gives the auditor's **address**, trust score, and base model.
- It does **not** give the auditor's HTTP endpoint.
- The orchestrator therefore maps selected addresses to auditor URLs from a local auditor directory (`AUDITORS_JSON_PATH`, default `auditors.json`) or from URLs supplied to the MCP tool. The repository does not currently ship an `auditors.json`, so this directory must be provided for the forward path.

A practical selection strategy is 4–5 auditors, preferring higher trust scores and different base-model families. However, the number that matters for finalization is the deployed `requiredAuditors` threshold `m`, not the number invited.

### Deployed threshold

The current testnet `TxChannel` reports:

```text
requiredAuditors() = 2
WINDOW()           = 600
```

So on the deployed contract, the **second** valid `audit()` call finalizes the dispute. If five auditors are invited, only the first two successful audits count; later calls revert with `TxAlreadyFinalized`. `requiredAuditors` is immutable and fixed at deployment.

Each auditor may audit a given `txId` only once:

```solidity
mapping(bytes32 => mapping(address => bool)) public hasAudited;
```

Only active auditors are accepted:

```solidity
if (!auditorSlash.isActiveAuditor(msg.sender)) revert NotActiveAuditor(msg.sender);
```

---

## 6. What happens when an auditor calls `audit()`

```solidity
audit(bytes32 txId, uint256 score)
```

Checks:

1. Caller is an active auditor.
2. Transaction exists.
3. Transaction is not finalized.
4. Transaction has not expired.
5. Caller has not already audited this `txId`.

It then records the vote:

```text
hasAudited[txId][auditor] = true
txState.auditors.push(auditor)
txState.scores.push(score)
```

and emits:

```solidity
AuditRecorded(
    bytes32 indexed txId,
    address indexed auditor,
    uint256 score,
    uint256 count
)
```

The `score` meaning depends on `mode`:

| Mode | Constant | Meaning |
| --- | --- | --- |
| `0` | `MODE_PREDICTION` | Numeric prediction; consensus uses the median and a tolerance of `10` |
| `1` | `MODE_BINARY_CONFIDENCE` | Confidence `0..100`; `>= 50` means yes/approve |

### Finalization

When the audit count reaches `requiredAuditors`, `TxChannel` sets `finalized = true` and executes:

```solidity
agentSlash.slashtrustscore(agent);
auditorSlash.slashscore(txId, st.auditors, st.scores, st.mode);
emit TxFinalized(txId, agent, mode);
```

There are two independent effects:

1. **Provider trust is reduced unconditionally** by `AgentRegistry.slashtrustscore`:
   ```solidity
   record.trustScore = record.trustScore > 10
       ? record.trustScore - 10
       : 0;
   ```
   The current contract does not condition this on whether the provider was right; any finalized dispute deducts `10` trust from the provider.

2. **Auditor trust is adjusted** by `AuditorRegistry.slashscore`, based on how far each auditor's verdict is from the median.

The provider's starting trust is `50`, so five finalized disputes take it to `0`.

---

## 7. Auditor consensus and deviation penalties

The on-chain reference is the **median**, not the arithmetic mean:

```text
n odd : sorted[n / 2]
n even: (sorted[n / 2 - 1] + sorted[n / 2]) / 2
```

### Prediction mode (`mode = 0`)

For each auditor:

```text
deviation = |score_i - median|
```

```text
penalty =
    0                                              if deviation <= 10
    min(35, max(1, floor((deviation - 10)^2 / 10))) otherwise
```

### Binary-confidence mode (`mode = 1`)

```text
yesCount    = number of scores >= 50
majorityYes = yesCount * 2 >= n
```

For an auditor who voted against the majority:

```text
confidence = votedYes ? score : (100 - score)
penalty    = 10 + confidence / 10
```

For an auditor who voted with the majority:

```text
confidenceDeviation = |score - median|
penalty =
    0                                          if confidenceDeviation <= 25
    (confidenceDeviation - 25) / 5             otherwise
```

All penalties are capped at `MAX_SLASH_PER_ROUND = 35`, and trust never goes below zero:

```solidity
newScore = penalty >= oldScore ? 0 : oldScore - penalty;
```

Each slash emits:

```solidity
AuditorSlashed(
    bytes32 indexed txId,
    address indexed auditor,
    uint256 oldScore,
    uint256 newScore,
    uint256 penalty
)
```

The complete worked examples are in [`docs/contracts.readme.md`](contracts.readme.md#auditorregistry).

---

## 8. End-to-end sequence

### Paid call and per-call signature

```mermaid
sequenceDiagram
    autonumber
    participant C as Client / Orchestrator
    participant AR as AgentRegistry
    participant AI as AI Node
    participant Q as QoreChain REST / EVM

    C->>AR: Filter AgentRegistered events
    AR-->>C: agent, card URI, trust/risk, ML-DSA hashes
    C->>AI: GET /.well-known/agent.json
    AI-->>C: skill endpoint + metadata
    C->>AI: POST /sketchycnn (no payment)
    AI-->>C: 402 + PAYMENT-REQUIRED challenge
    C->>Q: Read account number + sequence
    Q-->>C: account state
    C->>C: Build hybrid tx (secp256k1 + ML-DSA-87)
    C->>AI: POST /sketchycnn + PAYMENT-SIGNATURE
    AI->>AI: Check callCount, amount, denom, key binding
    AI->>AI: inference
    AI->>AI: Sign session:txId:callCount:amount:denom:result:address
    AI-->>C: result + serverPubKey + serverSigHex
    C->>C: pqc.PQCVerify(...)
    Note over C: Bad signature aborts the session
```

### Dispute and finalization

```mermaid
sequenceDiagram
    autonumber
    participant C as Client
    participant AI as AI Node
    participant TX as TxChannel
    participant AUR as AuditorRegistry
    participant AUD as Auditors
    participant AR as AgentRegistry

    C->>C: inputHash = keccak256(raw input)
    C->>TX: openTx(agent, inputHash, mode)
    TX-->>C: TxOpened(txId, expiresAt = now + 600s)
    C->>AI: run session with tx_id = txId
    AI-->>C: signed result for each call
    C->>AUR: Filter AuditorRegistered events
    AUR-->>C: auditor addresses, trust scores, base models
    C->>AUD: Share raw input + signed output off-chain
    AUD->>AUD: Re-verify provider ML-DSA signature
    AUD->>AUD: Re-evaluate result
    AUD->>TX: audit(txId, score)
    TX-->>AUD: AuditRecorded(txId, auditor, score, count)
    Note over TX: Repeat until count == requiredAuditors (m = 2 on testnet)
    TX->>AR: slashtrustscore(agent)  // -10 trust
    TX->>AUR: slashscore(txId, auditors, scores, mode)
    AUR->>AUR: Median + deviation penalties
    TX-->>C: TxFinalized(txId, agent, mode)
    AUR-->>C: AuditorSlashed events / updated trust scores
```

---

## 9. Events and read functions

### AgentRegistry

| Event / function | Purpose |
| --- | --- |
| `AgentRegistered(agent, score, agentCardURI, mldsaPubKeyHash, mldsaSigHash)` | Provider discovery + registration evidence |
| `AgentReject(agent, riskScore, reason)` | AI precompile admission rejection |
| `getLatestAgentTrustScore(agent)` | Current provider trust |
| `agents(agent)` | Full provider record |

### AuditorRegistry

| Event / function | Purpose |
| --- | --- |
| `AuditorRegistered(auditor, trustScore, baseModel)` | Auditor discovery |
| `AuditorStatusUpdated(auditor, active)` | Activation/deactivation |
| `AuditorSlashed(txId, auditor, oldScore, newScore, penalty)` | Per-dispute penalty |
| `getTrustScore(auditor)` | Current auditor trust |
| `getTxSubmissions(txId)` | Stored votes for a dispute |
| `isActiveAuditor(auditor)` | Whether the auditor may vote |

### TxChannel

| Event / function | Purpose |
| --- | --- |
| `TxOpened(txId, from, agent, inputHash, mode, expiresAt)` | Dispute created |
| `AuditRecorded(txId, auditor, score, count)` | Vote recorded |
| `TxFinalized(txId, agent, mode)` | `m` votes reached; slashing executed |
| `getTxSummary(txId)` | Status, expiry, audit count |
| `getTxAudits(txId)` | Auditor list and score list |
| `hasAudited(txId, auditor)` | Duplicate-vote guard |
| `requiredAuditors()` | Threshold `m` |

---

## 10. Reference implementation status and wiring notes

The contract path above is implemented. The off-chain and deployment wiring is partially implemented:

### Working

- `ai-node` signs every inference response with ML-DSA-87 and returns `serverPubKey`, `serverSigHex`, `address`.
- The client verifies every response signature before accepting it.
- `auditor-node` re-verifies the provider signature over the same canonical message.
- `client-agent-node/chain/transaction.go` implements `QoreConn.OpenTx` and parses `TxOpened`.
- MCP exposes `find_registered_agents`, `fetch_agent_cards`, `run_x402_session`, `find_registered_auditors`, and `forward_server_reply_to_auditor`.
- `auditor-node` calls `TxChannel.audit(txId, score)` when its evaluation differs from the provider result.
- `TxChannel` finalizes at `requiredAuditors` and calls both slashing paths.

### Not fully wired in the current reference path

- **`open_tx` is not an MCP tool.** `QoreConn.OpenTx` exists, but `mcpserver/mcp.go` does not register it and `orchestrator.py` does not call it. To run the on-chain dispute flow through the orchestrator, add an `open_tx` tool or call the helper directly before `run_x402_session`.
- **The `txId` must be passed manually** to `run_x402_session` as `tx_id`. The orchestrator default prompt does not do this.
- **Auditor URLs are local configuration.** On-chain events return auditor addresses, not HTTP endpoints. The orchestrator loads them from `AUDITORS_JSON_PATH` (default `auditors.json`) or needs explicit URLs to forward a reply; the repository does not ship an `auditors.json`.
- **Client → auditor request shape differs from current `auditor-node`.** The client posts a flat `account` + `ServerReply` body; `auditor-node` expects `{ "signedOutput": { ... } }`. The client model also uses the `txId` JSON tag while `auditor-node` uses `txid`. These need aligning before the forward path is wire-compatible.
- **Auditor evaluation is a placeholder.** `auditor-node` currently compares against `dummyEval() = {confidence: 90, bool: true}` and submits that confidence as the audit score.
- **The default per-auditor mnemonic is shared.** If `AUDITOR_1_MNEMONIC`, `AUDITOR_2_MNEMONIC`, and `AUDITOR_3_MNEMONIC` are not set, all three auditor processes derive the same account index `0` and therefore the same on-chain auditor address. Configure distinct mnemonics for independent auditors.
- **Payment settlement is not performed by `ai-node`.** The provider validates the payment header and key binding, but does not broadcast the client's hybrid bank transaction or query live `uqor` balance in the current code.
- **ML-DSA precompile verification is disabled on the deployed testnet registry.** `AgentRegistry(0xc04...).pqcPrecompileEnabled()` is `false`, so registration currently enforces the `2592`/`4627` byte lengths but skips the actual signature check until the owner enables it.

### Deployment wiring note

The testnet `TxChannel` at

```text
0x3b8b1E11B90ab682176804066F0A4ecE639aB211
```

reports:

```text
requiredAuditors = 2
WINDOW           = 600
auditorSlash     = 0xf0340CAfa586da1Aa7d0b99C49F8578BF56Bd8D1
agentSlash       = 0x6198Bc2a66bDeEbaD19a57Bc3D3F6E97352d0ece
```

The `AgentRegistry` address used by the app and `.env` files is:

```text
0xc04C510E4F95a1460856518113a0Ba3dC3F4Bb76
```

Those are not the same contract. On-chain:

```text
AgentRegistry(0xc04...).slashRegistry() = 0x0000000000000000000000000000000000000000
AgentRegistry(0x6198...).slashRegistry() = 0x3b8b1E11B90ab682176804066F0A4ecE639aB211
```

So the deployed `TxChannel` currently calls `slashtrustscore` on `0x6198...`, not on the `0xc04...` registry used for discovery in the web app and `.env` files. For the documented flow to reduce the trust score of the registry the client reads, the `0xc04...` registry's `slashRegistry` must be set to the `TxChannel` address, and `TxChannel` must be deployed or configured with `0xc04...` as its agent registry.

---

## 11. Minimal integration sequence

If you are wiring the full path yourself, the order is:

```text
1. Register provider in AgentRegistry (ML-DSA-87 pubkey + signature).
2. Client discovers agent, fetches A2A card.
3. Client chooses mode (0/1) and computes inputHash = keccak256(rawInput).
4. Client calls TxChannel.openTx(agent, inputHash, mode) -> txId.
5. Client runs run_x402_session with tx_id = hex(txId).
6. Provider returns a separately ML-DSA-87-signed output for every call.
7. Client verifies each signature.
8. If a result is disputed:
   a. Query AuditorRegistered events and select active auditors.
   b. Share raw input + signed output with those auditors off-chain.
   c. Each auditor verifies the provider signature and calls TxChannel.audit(txId, score).
9. When requiredAuditors calls have landed:
   - AgentRegistry provider trust is reduced by 10.
   - AuditorRegistry slashes auditors whose scores deviate from the median.
10. Read TxFinalized, AuditorSlashed, getTxAudits, and updated trust scores.
```
