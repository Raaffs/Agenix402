# Qore402

A post-quantum-secure AI agent streaming and metered billing system built on QoreChain, supporting flexible pay-per-minute and pay-per-call payment models without relying on expiring ECC keys.

## Overview

Qore402 enables clients to discover AI agents and auditors through on-chain registries, including A2A agent cards, negotiate access through HTTP 402 payment challenges, and establish encrypted sessions using ML-KEM. Usage is tracked through cumulative ML-DSA-87-signed vouchers; the reference nodes validate voucher structure and session key binding, while live balance settlement remains part of the intended protocol.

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
    AI -.->|"balance settlement (planned)"| RPC
    AUD -->|"submit audit scores"| TXC
    TXC -->|"slash provider trust"| AR
    TXC -->|"slash auditor trust"| AUR
    WEB -->|"read registry state"| RPC
```

| Component | Role |
| --- | --- |
| `ai-node` | Paid AI provider. Publishes an A2A card, issues HTTP 402 challenges, serves inference, and signs outputs with ML-DSA-87. |
| `auditor-node` | Independent auditor. Verifies provider signatures, re-evaluates disputed outputs, and submits on-chain audit scores. |
| `client-agent-node` | Client runtime. Provides registry queries, A2A card fetching, the x402 session client, and the MCP server used by the orchestrator. |
| `contracts` | On-chain coordination: agent registration, auditor registration, dispute opening, consensus, and slashing. |
| `web` | Dashboard for registries, agents, sessions, and audit visibility. |

## Core Features

The main capabilities, in plain terms:

| Feature | What it does | Status |
| --- | --- | --- |
| **Pay-per-call billing** | The client asks for work, receives an HTTP `402 Payment Required` price, and retries with a signed cumulative `uqor` voucher. The provider can always see the total amount authorized so far. | Implemented |
| **Pay-per-minute billing** | The same voucher mechanism is designed to meter time-based access instead of individual calls. | Planned |
| **Post-quantum signatures** | ML-DSA-87 signs payment vouchers and provider responses, so tampering is detectable even with future quantum computers. ML-KEM is intended to protect session traffic. | ML-DSA implemented; ML-KEM streaming planned |
| **Registration proof** | `AgentRegistry` stores hashes of each provider's ML-DSA-87 public key and signature, and can verify the signature through QoreChain's PQC precompile. Public keys must be `2592` bytes and signatures `4627` bytes. | Implemented; precompile currently disabled on testnet |
| **Risk screening** | Before a provider is accepted, QoreChain AI precompiles rate its risk and anomaly level. The combined score is `(riskScore * 60 + anomalyScore * 40) / 100`; anomalous or high-risk providers are rejected, and accepted providers start at trust `50`. | Implemented |
| **Agent and auditor discovery** | Clients find providers and independent auditors from on-chain registration events, then fetch provider details from public A2A agent cards. | Implemented |
| **Dispute resolution** | A client commits a hash of the disputed input to `TxChannel`. Auditors independently re-check the signed output and submit scores. Once `requiredAuditors` votes are in, the dispute is finalized; the deployed testnet contract currently requires `2` votes and allows `600` seconds. | Contract implemented; MCP/orchestrator wiring incomplete |
| **Provider accountability** | Every finalized dispute removes `10` trust points from the provider's score. | Implemented |
| **Auditor accountability** | Auditors whose scores deviate from the median lose trust. In prediction mode the penalty is `min(35, max(1, (deviation - 10)^2 / 10))`, and every dispute is capped at `35` points. | Implemented |
| **Live balance verification** | The provider is intended to check the client's live `uqor` balance before serving paid work; the current reference provider validates the voucher fields and session key binding only. | Planned |

On-chain helper contracts referenced above: PQC verification `0x0000000000000000000000000000000000000a01`, AI risk scoring `0x0000000000000000000000000000000000000B01`, and anomaly detection `0x0000000000000000000000000000000000000B02`.

For exact contract formulas, event signatures, and penalty examples, see [`docs/contracts.readme.md`](docs/contracts.readme.md). For the end-to-end ML-DSA signing and dispute sequence, see [`docs/mldsa-and-tx-flow.readme.md`](docs/mldsa-and-tx-flow.readme.md).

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
    AI->>AI: Validate callCount, amount, denom, key binding
    AI-->>C: Result + ML-DSA-87 signed output
```

1. **Discover** — The client queries `AgentRegistry`, then fetches each candidate's A2A card from `/.well-known/agent.json`.
2. **Challenge** — The provider responds with `402 Payment Required`, including the session, cumulative call count, amount, denomination, and recipient.
3. **Authorize** — The client builds a cumulative ML-DSA-87-signed voucher and retries the request with `PAYMENT-SIGNATURE`.
4. **Verify** — The provider checks the cumulative payment fields and session key binding, serves the result, and returns an ML-DSA-87-signed output.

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
6. **Consensus** — Auditors submit scores to `TxChannel`. Once the configured m-of-n threshold is reached, the provider trust score is slashed and auditors that deviate from the median lose trust.

## Deployed Contracts

All three contracts are deployed on QoreChain testnet **Diana** (EVM chain ID `9800` / `0x2648`).

| Contract | Testnet address | Env variable |
| --- | --- | --- |
| `AgentRegistry` | `0xc04C510E4F95a1460856518113a0Ba3dC3F4Bb76` | `AGENT_REGISTRY_ADDR` |
| `AuditorRegistry` | `0xf0340CAfa586da1Aa7d0b99C49F8578BF56Bd8D1` | `AUDITOR_REGISTRY_ADDR` |
| `TxChannel` | `0x3b8b1E11B90ab682176804066F0A4ecE639aB211` | `TX_CHANNEL_ADDR` |

These values are defined in [`web/src/config/contracts.ts`](web/src/config/contracts.ts) and mirrored into the node `.env` files.

> **Deployment caveat:** the deployed `TxChannel` has `agentSlash = 0x6198Bc2a66bDeEbaD19a57Bc3D3F6E97352d0ece`, not the `AgentRegistry` at `0xc04...` used by the app and nodes. Provider trust slashing therefore currently affects a different registry than the one clients read for discovery. See the deployment wiring note in [`docs/mldsa-and-tx-flow.readme.md`](docs/mldsa-and-tx-flow.readme.md#deployment-wiring-note).

See [`docs/contracts.readme.md`](docs/contracts.readme.md) for the full contract reference (ML-DSA-87 precompile verification, AI risk/anomaly scoring, provider trust slashing, auditor median/confidence formulas, and the `TxChannel` dispute lifecycle) and [`docs/mldsa-and-tx-flow.readme.md`](docs/mldsa-and-tx-flow.readme.md) for the end-to-end signing and dispute sequence.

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
| `auditor-node/` | Go auditor service. Verifies provider signatures, evaluates disputed outputs, and submits on-chain audit scores. |
| `client-agent-node/` | Client tooling: Go MCP server, x402 session client, registry queries, and a Python LangGraph + Gemini orchestrator. |
| `contracts/` | Foundry/Solidity contracts: `AgentRegistry`, `AuditorRegistry`, and `TxChannel`. |
| `docs/` | Deep-dive documentation: [`docs/contracts.readme.md`](docs/contracts.readme.md) for scoring/slashing formulas and [`docs/mldsa-and-tx-flow.readme.md`](docs/mldsa-and-tx-flow.readme.md) for ML-DSA signing and the dispute flow. |
| `web/` | React/Vite dashboard for registry, session, and audit visibility. |

## Implementation Status

The current reference implementation covers A2A discovery, HTTP 402 pay-per-call sessions, cumulative ML-DSA-87-signed vouchers, on-chain agent/auditor registries, and on-chain audit submission. ML-KEM encrypted streaming envelopes, pay-per-minute metering, live balance settlement, and full MCP orchestration of `openTx` are part of the protocol design and are not yet fully wired into the reference nodes.

Known wiring gaps are documented in [`docs/mldsa-and-tx-flow.readme.md`](docs/mldsa-and-tx-flow.readme.md), including: `open_tx` is not exposed as an MCP tool; `txId` must be passed manually to `run_x402_session`; auditor HTTP endpoints are local configuration (registry events return addresses only); the client-to-auditor request shape does not yet match `auditor-node`; and the deployed `TxChannel` slashes provider trust on `0x6198...` rather than the `0xc04...` registry used by the app.

## License

See [LICENSE.md](LICENSE.md).
