# Qore402

A post-quantum-secure AI agent streaming and metered billing system built on QoreChain, supporting flexible pay-per-minute and pay-per-call payment models without relying on expiring ECC keys.

## Overview

Qore402 enables clients to discover AI agents and auditors through on-chain registries, including A2A agent cards, negotiate access through HTTP 402 payment challenges, and establish encrypted sessions using ML-KEM. Usage is tracked through cumulative ML-DSA-87-signed vouchers, with payments verified against live `uqor` balances through QoreChain RPC.

## Architecture

```mermaid
flowchart LR
    subgraph Client["Client side"]
        WEB["Web dashboard"]
        ORCH["Python orchestrator<br/>LangGraph + Gemini"]
        MCP["Go MCP server<br/>client-agent-node"]
    end

    subgraph Providers["Service providers"]
        AI["AI node"]
        AUD["Auditor nodes"]
    end

    subgraph Chain["QoreChain Diana testnet"]
        AR["AgentRegistry"]
        AUR["AuditorRegistry"]
        TXC["TxChannel"]
        RPC["REST / RPC / EVM"]
    end

    WEB --> ORCH
    ORCH --> MCP
    MCP -->|"discover agents"| AR
    MCP -->|"discover auditors"| AUR
    MCP -->|"A2A card + x402 session"| AI
    MCP -->|"forward disputed output"| AUD
    AI -->|"verify live uqor balance"| RPC
    AUD -->|"submit verdicts"| TXC
    TXC -->|"slash provider trust"| AR
    TXC -->|"slash auditor trust"| AUR
    WEB -->|"read registry state"| RPC
```

| Component | Role |
| --- | --- |
| `ai-node` | Paid AI provider. Publishes an A2A card, issues HTTP 402 challenges, serves inference, and signs outputs with ML-DSA-87. |
| `auditor-node` | Independent auditor. Verifies provider signatures, re-evaluates disputed outputs, and submits signed verdicts. |
| `client-agent-node` | Client runtime. Provides registry queries, A2A card fetching, the x402 session client, and the MCP server used by the orchestrator. |
| `contracts` | On-chain coordination: agent registration, auditor registration, dispute opening, consensus, and slashing. |
| `web` | Dashboard for registries, agents, sessions, and audit visibility. |

## Core Features

### HTTP 402 + Flexible Metered Billing

Implements HTTP 402 payment challenges to communicate the required cumulative `uqor` payment. Supports both pay-per-minute and pay-per-call billing, allowing clients to authorize usage through progressively increasing, signed cumulative vouchers as the stream progresses.

### Post-Quantum Cryptography

Replaces reliance on expiring ECC keys with post-quantum cryptographic primitives. ML-KEM handles session key establishment and encrypted communication envelopes, while ML-DSA-87 secures cumulative payment vouchers and auditor verdicts.

### ML-DSA-87 Verification & On-Chain Precompiles

ML-DSA-87 signatures are verified on-chain through the QoreChain PQC precompile at `0x0000000000000000000000000000000000000a01`. Verification is size-strict and signature-bound:

- ML-DSA-87 public keys must be exactly `2592` bytes.
- ML-DSA-87 signatures must be exactly `4627` bytes.
- `AgentRegistry.verifyMLDSA87` staticcalls the precompile with `(publicKey, message, signature)` and accepts registration only when the precompile returns `true`.
- The registry stores `keccak256(publicKey)` and `keccak256(signature)` on-chain, so the exact registration key and signature can be audited later without storing the full blobs.

The same post-quantum trust model extends to runtime: cumulative `uqor` payment vouchers, provider inference outputs, and auditor verdicts are ML-DSA-87-signed, so payment authorization and dispute evidence do not depend on expiring ECC keys. Precompiles are opt-in and enabled by the registry owner when the chain exposes them.

### Live On-Chain Balance Verification

The receiving agent verifies cumulative payment amounts against live `uqor` balances through QoreChain RPC/REST endpoints, ensuring payment authorization remains tied to the client's available on-chain funds as usage increases.

### On-Chain Agent & Auditor Registries

Maintains discoverable registries for AI agents and auditors, with support for A2A agent cards. Clients can identify available providers, discover independent auditors, and negotiate service access through the payment challenge mechanism.

Provider admission is also risk-scored through QoreChain AI precompiles. The registry reads an AI risk score/level from `0x0000000000000000000000000000000000000B01` and an anomaly score/flag from `0x0000000000000000000000000000000000000B02`, then combines them:

```text
compositeScore = (riskScore * 60 + anomalyScore * 40) / 100
```

Agents are rejected when the anomaly precompile flags them, when the risk level exceeds `maxRiskLevel`, or when the composite score exceeds `maxCompositeScore`. Accepted agents start with a trust score of `50`.

### Deterministic Output Dispute Resolution

Introduces a specialized dispute mechanism for deterministic ML and low-temperature models, where output variance is expected to be low. Clients commit input hashes on-chain and share the corresponding raw inputs off-chain with a selected m-of-n auditor network.

### Auditor Consensus & Reputation

Auditors independently evaluate disputed outputs and submit ML-DSA-signed attestations. When an m-of-n consensus is reached, the provider's reputation score is reduced accordingly. Auditors whose verdicts deviate from the established consensus receive trust-score penalties, creating accountability within the verification network.

Auditor penalties are computed against the median verdict. In prediction mode, a deviation beyond a tolerance of `10` is squared and scaled:

```text
penalty = min(35, max(1, (deviation - 10)^2 / 10))
```

In binary-confidence mode, an auditor who votes against the majority is penalized by `10 + confidence / 10`, while an auditor on the majority side is penalized only when their confidence deviates from the median by more than `25`. Each round is capped at `35` trust points.

## Protocol Flow

### Discovery and Paid Inference

```mermaid
sequenceDiagram
    autonumber
    participant C as Client / Orchestrator
    participant AR as AgentRegistry
    participant AI as AI Node
    participant Q as QoreChain REST / RPC

    C->>AR: Query AgentRegistered events
    AR-->>C: AgentCardURI + risk / trust scores
    C->>AI: GET /.well-known/agent.json
    AI-->>C: Agent card with skill endpoints
    C->>AI: POST /sketchycnn without payment
    AI-->>C: 402 Payment Required + PAYMENT-REQUIRED challenge
    C->>Q: Read account number, sequence, and uqor balance
    Q-->>C: Account state
    C->>AI: POST /sketchycnn + PAYMENT-SIGNATURE voucher
    AI->>Q: Verify cumulative uqor balance
    Q-->>AI: Balance valid
    AI-->>C: Result + ML-DSA-87 signed output
```

1. **Discover** — The client queries `AgentRegistry`, then fetches each candidate's A2A card from `/.well-known/agent.json`.
2. **Challenge** — The provider responds with `402 Payment Required`, including the session, cumulative call count, amount, denomination, and recipient.
3. **Authorize** — The client builds a cumulative ML-DSA-87-signed voucher and retries the request with `PAYMENT-SIGNATURE`.
4. **Verify** — The provider checks the cumulative payment against the client's live `uqor` balance, serves the result, and returns an ML-DSA-87-signed output.

### Dispute and Auditor Consensus

```mermaid
sequenceDiagram
    autonumber
    participant C as Client
    participant TX as TxChannel
    participant AI as AI Node
    participant AUD as Auditor Network
    participant AR as AgentRegistry
    participant AUR as AuditorRegistry

    C->>TX: openTx(agent, inputHash, mode)
    TX-->>C: txId
    C->>AUD: Share raw input and provider output off-chain
    AUD->>AUD: Re-evaluate deterministic output
    AUD->>TX: audit(txId, score) from m-of-n auditors
    TX->>AR: slashtrustscore(agent)
    TX->>AUR: slashscore(txId, auditors, scores, mode)
    AR-->>C: Updated provider trust score
    AUR-->>C: Updated auditor trust scores
```

5. **Dispute** — For deterministic outputs, the client opens a transaction on `TxChannel` with an on-chain input hash and shares the raw input off-chain with auditors.
6. **Consensus** — Auditors submit signed verdicts. Once the configured m-of-n threshold is reached, the provider trust score is slashed and auditors that deviate from consensus lose trust.

## Deployed Contracts

All three contracts are deployed on QoreChain testnet **Diana** (EVM chain ID `9800` / `0x2648`).

| Contract | Testnet address | Env variable |
| --- | --- | --- |
| `AgentRegistry` | `0xc04C510E4F95a1460856518113a0Ba3dC3F4Bb76` | `AGENT_REGISTRY_ADDR` |
| `AuditorRegistry` | `0xf0340CAfa586da1Aa7d0b99C49F8578BF56Bd8D1` | `AUDITOR_REGISTRY_ADDR` |
| `TxChannel` | `0x3b8b1E11B90ab682176804066F0A4ecE639aB211` | `TX_CHANNEL_ADDR` |

These values are defined in [`web/src/config/contracts.ts`](web/src/config/contracts.ts) and mirrored into the node `.env` files.

See [`docs/contracts.readme.md`](docs/contracts.readme.md) for the full contract reference: ML-DSA-87 precompile verification, AI risk/anomaly scoring, provider trust slashing, auditor median/confidence formulas, and the `TxChannel` dispute lifecycle.

| Contract | Responsibility |
| --- | --- |
| `AgentRegistry` | Registers AI providers with risk/trust scores, ML-DSA key hashes, and an A2A `agentCardURI`. |
| `AuditorRegistry` | Registers auditors with trust scores and base models, records verdicts, and penalizes deviating auditors. |
| `TxChannel` | Opens deterministic-output disputes, collects m-of-n auditor verdicts, and triggers provider/auditor slashing. |

## Network

The reference configuration targets the QoreChain testnet, **Diana** (`qorechain-diana`).

| Setting | Value |
| --- | --- |
| EVM chain ID | `9800` (`0x2648`) |
| Base denomination | `uqor` |
| Account prefix | `qor` |
| REST | `https://api-testnet.qore.host` |
| Consensus RPC | `https://rpc-testnet.qore.host` |
| EVM JSON-RPC | `https://evm-testnet.qore.host` |
| EVM WebSocket | `wss://evm-ws-testnet.qore.host` |

## Repository Layout

| Path | Description |
| --- | --- |
| `ai-node/` | Go reference AI provider. Serves A2A agent cards, HTTP 402 challenges, paid inference endpoints, and ML-DSA-87-signed outputs. |
| `auditor-node/` | Go auditor service. Verifies provider signatures, evaluates disputed outputs, and submits audit verdicts. |
| `client-agent-node/` | Client tooling: Go MCP server, x402 session client, registry queries, and a Python LangGraph + Gemini orchestrator. |
| `contracts/` | Foundry/Solidity contracts: `AgentRegistry`, `AuditorRegistry`, and `TxChannel`. |
| `docs/` | Deep-dive documentation, including [`docs/contracts.readme.md`](docs/contracts.readme.md) with scoring and slashing formulas. |
| `web/` | React/Vite dashboard for registry, session, and audit visibility. |

## Implementation Status

The current reference implementation covers A2A discovery, HTTP 402 pay-per-call sessions, cumulative ML-DSA-87-signed vouchers, on-chain agent/auditor registries, and auditor verdict submission. ML-KEM encrypted streaming envelopes and pay-per-minute metering are part of the protocol design and are not yet fully wired into the reference nodes.

## License

See [LICENSE.md](LICENSE.md).
