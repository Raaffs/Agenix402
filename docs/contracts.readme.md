# Qore402 Contracts

Reference documentation for the on-chain coordination layer:

| Contract | Testnet address | Source |
| --- | --- | --- |
| `AgentRegistry` | `0xc04C510E4F95a1460856518113a0Ba3dC3F4Bb76` | [`contracts/src/AgentRegistry.sol`](../contracts/src/AgentRegistry.sol) |
| `AuditorRegistry` | `0xf0340CAfa586da1Aa7d0b99C49F8578BF56Bd8D1` | [`contracts/src/AuditorRegistry.sol`](../contracts/src/AuditorRegistry.sol) |
| `TxChannel` | `0x3b8b1E11B90ab682176804066F0A4ecE639aB211` | [`contracts/src/txChannel.sol`](../contracts/src/txChannel.sol) |

All three are deployed on QoreChain testnet **Diana** (EVM chain ID `9800` / `0x2648`). Addresses are defined in [`web/src/config/contracts.ts`](../web/src/config/contracts.ts) and mirrored into the node `.env` files as `AGENT_REGISTRY_ADDR`, `AUDITOR_REGISTRY_ADDR`, and `TX_CHANNEL_ADDR`.

## Roles

- `AgentRegistry` admits AI providers, verifies their ML-DSA-87 registration signature, scores their risk via QoreChain AI precompiles, and stores trust scores.
- `AuditorRegistry` registers auditors, records their verdicts for a transaction, and slashes auditors whose verdicts deviate from consensus.
- `TxChannel` opens deterministic-output disputes, collects `m` auditor verdicts within a time window, then triggers provider and auditor slashing.

---

## AgentRegistry

### Registration

A provider registers by calling `Register` with:

```solidity
Register(
  Agent memory agent,              // agent address + hashes
  string calldata agentCardURI,    // A2A discovery URI
  bytes calldata mldsaPubKey,      // 2592 bytes
  bytes calldata message,          // signed registration message
  bytes calldata mldsaSignature    // 4627 bytes
)
```

The function enforces:

1. `agent.agent != address(0)`.
2. `msg.sender == agent.agent` — only the provider can register itself.
3. The provider is not already registered.
4. `mldsaPubKey.length == 2592` (`MLDSA87_PUBKEY_LEN`).
5. `mldsaSignature.length == 4627` (`MLDSA87_SIG_LEN`).
6. If `pqcPrecompileEnabled` is on, `verifyMLDSA87(...)` must return `true`.

On success:

```text
pubKeyHash = keccak256(mldsaPubKey)
sigHash    = keccak256(mldsaSignature)
trustScore = INITIAL_TRUST_SCORE = 50
riskScore  = compositeScore   // or NO_AI_SCORE when AI precompiles are off
```

The pubkey hash and signature hash are stored alongside the agent record and emitted in `AgentRegistered`.

### ML-DSA-87 verification and precompile

`AgentRegistry` does not implement ML-DSA-87 in Solidity. It calls the QoreChain PQC precompile:

```text
PQC_VERIFY_PRECOMPILE = 0x0000000000000000000000000000000000000a01
```

```solidity
function verifyMLDSA87(
    bytes calldata mldsaPubKey,
    bytes calldata message,
    bytes calldata mldsaSignature
) public view returns (bool) {
    (bool ok, bytes memory ret) = PQC_VERIFY_PRECOMPILE.staticcall(
        abi.encodeWithSelector(
            IPQCVerify.verify.selector,
            mldsaPubKey,
            message,
            mldsaSignature
        )
    );
    if (!ok || ret.length < 32) {
        revert PrecompileFailed(PQC_VERIFY_PRECOMPILE);
    }
    return abi.decode(ret, (bool));
}
```

Key properties:

- Fixed sizes are enforced **before** verification: ML-DSA-87 public keys are `2592` bytes and signatures are `4627` bytes.
- A failed precompile call reverts with `PrecompileFailed`; a precompile that returns `false` reverts registration with `InvalidMLDSASignature`.
- Verification is opt-in via `setPQCPrecompileEnabled(bool)`. The owner enables it when the chain exposes the PQC precompile.
- The registry stores only hashes of the public key and signature, not the full blobs.

### AI precompiles: risk score and anomaly score

When `aiPrecompilesEnabled` is on, registration fetches two signals:

| Precompile | Address | Call | Returns |
| --- | --- | --- | --- |
| AI risk | `0x0000000000000000000000000000000000000B01` | `aiRiskScore(abi.encodePacked(account))` | `(score, level)` |
| AI anomaly | `0x0000000000000000000000000000000000000B02` | `aiAnomalyCheck(account, 50)` | `(anomalyScore, flagged)` |

The anomaly call passes `INITIAL_TRUST_SCORE` (`50`) as its amount argument.

The composite risk score is a weighted average of the two signals:

```text
compositeScore =
    (riskScore * riskWeight + anomalyScore * anomalyWeight) / 100
```

Default weights, set in the contract:

```text
riskWeight    = 60
anomalyWeight = 40
```

The owner can change the weights with `setWeights`, but they must sum to exactly `100`; otherwise the call reverts with `InvalidWeights`.

### Admission gates

After computing `compositeScore`, registration rejects the agent when any gate fails:

| Condition | Result |
| --- | --- |
| `flagged == true` | `AgentReject(agent, score, "ai anomaly flagged")` |
| `level > maxRiskLevel` | `AgentReject(agent, score, "risk level exceeded")` |
| `compositeScore > maxCompositeScore` | `AgentReject(agent, score, "composite risk score exceeded")` |

Rejections emit `AgentReject` and return without writing an agent record.

The three constructor parameters are:

```solidity
constructor(
    uint256 _maxRiskLevel,
    uint256 _maxAnomalyScore,
    uint256 _maxCompositeScore
)
```

`maxAnomalyScore` is stored but is not read by the current `Register` path. Enforcement currently uses the `flagged` boolean from the anomaly precompile rather than comparing `anomalyScore` to `maxAnomalyScore`.

When AI precompiles are disabled, `compositeScore` is set to the sentinel:

```text
NO_AI_SCORE = type(uint256).max = 2^256 - 1
```

No AI gates run in that case, and the sentinel is stored as the agent's `riskScore`.

### Provider trust-score slashing

Provider trust is reduced by `TxChannel` when a dispute is finalized:

```solidity
record.trustScore = record.trustScore > 10
    ? record.trustScore - 10
    : 0;
```

So each finalized dispute removes `10` trust points, with a floor of `0`. Starting from `50`, five finalized disputes take a provider to `0`.

---

## AuditorRegistry

### Registration

Any address can register as an auditor with a base model label:

```solidity
registerAuditor(string memory _baseModel)
```

Registration sets:

```text
trustScore = DEFAULT_TRUST_SCORE = 50
active     = true
```

The owner can deactivate or reactivate an auditor with `setAuditorActive`. Only active auditors may submit audits through `TxChannel`.

### Recording verdicts

`TxChannel` calls:

```solidity
slashscore(
    bytes32 txId,
    address[] calldata auditorList,
    uint256[] calldata scores,
    uint8 mode
)
```

`slashscore` is restricted to the configured `txChannel`. It:

1. Requires `n > 0` and `auditorList.length == scores.length`.
2. Accepts only `MODE_PREDICTION` (`0`) or `MODE_BINARY_CONFIDENCE` (`1`).
3. Stores each submission as:
   ```text
   approved   = score >= 50
   confidence = score
   ```
4. Returns without slashing when `n < 2`; consensus needs at least two auditors.

### Median

Both evaluation modes use the median verdict:

```text
n odd : sorted[n / 2]
n even: (sorted[n / 2 - 1] + sorted[n / 2]) / 2
```

Integer division applies, and the implementation sorts with an in-place selection-style loop.

### Mode 0 — prediction

`score` is a numeric prediction. For each auditor:

```text
deviation = |score_i - median|
```

- If `deviation <= PREDICTION_TOLERANCE` (`10`), no penalty.
- Otherwise:
  ```text
  excess  = deviation - 10
  penalty = (BASE_SLASH * excess^2) / (PREDICTION_TOLERANCE^2)
          = (10 * excess^2) / 100
          = excess^2 / 10        // integer division
  ```
- If the integer result is `0`, the penalty is raised to `1`.
- The penalty is capped at `MAX_SLASH_PER_ROUND` (`35`).

Combined formula:

```text
penalty =
    0                                              if deviation <= 10
    min(35, max(1, floor((deviation - 10)^2 / 10))) otherwise
```

Example: median `50`, auditor score `80`:

```text
deviation = 30
excess    = 20
penalty   = 20^2 / 10 = 40 -> capped to 35
trust     = max(0, 50 - 35) = 15
```

Example: median `50`, auditor score `65`:

```text
deviation = 15
excess    = 5
penalty   = 5^2 / 10 = 2
trust     = 50 - 2 = 48
```

### Mode 1 — binary confidence

`score` is a confidence value from `0` to `100`, where `score >= 50` means **yes / approve**.

The majority is computed as:

```text
yesCount    = number of scores >= 50
majorityYes = yesCount * 2 >= n     // ties count as yes
medianConf  = median(all scores)
```

For each auditor:

**Voted against the majority:**

```text
confidence = votedYes ? score : (100 - score)
penalty    = BASE_SLASH + (BASE_SLASH * confidence) / 100
           = 10 + confidence / 10        // integer division
```

**Voted with the majority:**

```text
confidenceDeviation = |score - medianConf|
penalty =
    0                                          if confidenceDeviation <= 25
    (BASE_SLASH * (confidenceDeviation - 25)) / 50
        = (confidenceDeviation - 25) / 5       otherwise
```

Every penalty is capped at `MAX_SLASH_PER_ROUND` (`35`).

Example: majority yes, auditor votes no with `score = 20`:

```text
confidence = 100 - 20 = 80
penalty    = 10 + 80 / 10 = 18
trust      = max(0, oldTrust - 18)
```

Example: majority yes, auditor votes yes with `score = 90`, median `50`:

```text
confidenceDeviation = 40
penalty = (40 - 25) / 5 = 3
trust   = oldTrust - 3
```

### Applying the slash

Penalties are applied against the auditor's current trust score:

```solidity
newScore = penalty >= oldScore ? 0 : oldScore - penalty;
```

Each slash emits `AuditorSlashed(txId, auditor, oldScore, newScore, penalty)`.

### Auditor parameters

| Constant | Value | Meaning |
| --- | --- | --- |
| `DEFAULT_TRUST_SCORE` | `50` | Starting trust for a new auditor |
| `PREDICTION_TOLERANCE` | `10` | Free deviation band in prediction mode |
| `BASE_SLASH` | `10` | Base penalty unit |
| `MAX_SLASH_PER_ROUND` | `35` | Maximum penalty in one dispute |
| `MODE_PREDICTION` | `0` | Numeric prediction consensus |
| `MODE_BINARY_CONFIDENCE` | `1` | Yes/no confidence consensus |

---

## TxChannel

### Opening a dispute

```solidity
openTx(address agent, bytes32 inputHash, uint8 mode) returns (bytes32 txId)
```

The transaction ID binds the client, provider, input hash, mode, chain, channel, and nonce:

```text
txId = keccak256(
    abi.encodePacked(
        msg.sender,
        agent,
        inputHash,
        mode,
        block.chainid,
        address(this),
        ++nonce
    )
)
```

The dispute expires after `WINDOW = 10 minutes`:

```text
expiresAt = block.timestamp + 600
```

### Submitting audits

```solidity
audit(bytes32 txId, uint256 score)
```

Requirements:

- `msg.sender` is an active auditor in `AuditorRegistry`.
- The transaction exists and has not expired or been finalized.
- The auditor has not already audited this transaction.

Each auditor can submit exactly once. When the number of submissions reaches `requiredAuditors` (`m`), the transaction is finalized and:

```text
AgentRegistry.slashtrustscore(agent)                  // -10 provider trust
AuditorRegistry.slashscore(txId, auditors, scores, mode)
emit TxFinalized(txId, agent, mode)
```

`_onTxCompleted` is a virtual hook for additional settlement or reputation logic.

### Reading state

| Function | Returns |
| --- | --- |
| `getTxSummary(txId)` | client, agent, input hash, mode, expiry, finalized flag, audit count |
| `getTxAudits(txId)` | auditor address list and score list |
| `hasAudited(txId, auditor)` | whether an auditor already voted |
| `nonce()` | current transaction nonce |

---

## End-to-end contract flow

```mermaid
sequenceDiagram
    autonumber
    participant P as Provider
    participant AR as AgentRegistry
    participant PQ as PQC precompile 0x...0a01
    participant AI as AI precompiles 0x...0B01 / 0x...0B02
    participant C as Client
    participant TX as TxChannel
    participant AUD as Auditors
    participant AUR as AuditorRegistry

    P->>AR: Register(agent, card, ML-DSA-87 pubkey, message, signature)
    AR->>AR: Check 2592-byte pubkey / 4627-byte signature
    AR->>PQ: verify(pubkey, message, signature)
    PQ-->>AR: true / false
    AR->>AI: aiRiskScore(account) + aiAnomalyCheck(account, 50)
    AI-->>AR: (score, level) + (anomalyScore, flagged)
    AR->>AR: composite = (score*60 + anomaly*40)/100
    AR-->>P: AgentRegistered + trustScore = 50

    C->>TX: openTx(agent, inputHash, mode)
    TX-->>C: txId (expires in 10 minutes)
    C->>AUD: Share raw input and disputed output off-chain
    AUD->>TX: audit(txId, score)
    TX->>TX: Wait for requiredAuditors
    TX->>AR: slashtrustscore(agent)  // -10
    TX->>AUR: slashscore(txId, auditors, scores, mode)
    AUR->>AUR: Median + deviation penalties
    AUR-->>AUD: Updated trust scores
```

## Notes and current behavior

- AI precompiles and PQC verification are both **disabled by default** at deployment and must be enabled by the owner.
- `maxAnomalyScore` is a constructor parameter but is not currently enforced; anomaly admission uses the precompile's `flagged` boolean.
- Provider slashing is a flat `-10` per finalized dispute; auditor slashing is formula-driven per the modes above.
- In binary mode, `approved` stored in `AuditSubmission` is simply `score >= 50`; it is a record of the vote, not a separate consensus outcome.
- The auditor trust score is not currently used to weight votes; each auditor contributes one submission and the median/majority is unweighted.
