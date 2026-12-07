# Signing, Verification & End-to-End Benchmarks

Go benchmarks measuring cryptographic signing, verification, HTTP handler overhead, and end-to-end x402 session communication between `client-agent-node` and `ai-node` without live chain transfers or agent discovery.

## Environment

- **OS / Arch**: `linux/amd64`
- **CPU**: `13th Gen Intel(R) Core(TM) i5-13420H`
- **Setup**:
  - Client wallet (`common/wallet.AgentWallet`) initialized with a test mnemonic and a mocked REST `httptest.Server` returning `account_number: "1"`, `sequence: "0"`.
  - `ai-node` (`SessionServer`) initialized with a test mnemonic and `HandleSketchyCNN` over `httptest.Server` (no external HuggingFace inference or live QOR transfers).

## Benchmark Suites

- **`client-agent-node/internal/a2a/bench_test.go`**
  - `BenchmarkClientBuildOfflineHybridTx`: `AgentWallet.BuildOfflineHybridTx` (secp256k1 + ML-DSA hybrid tx signing and JSON marshaling).
  - `BenchmarkClientSignHybridTxBase64`: `AgentWallet.SignHybridTxBase64` (hybrid tx signing + base64 encoding).
  - `BenchmarkClientVerifyServerSignature/RawPQCVerify`: `pqc.PQCVerify` on a pre-decoded `ai-node` ML-DSA signature.
  - `BenchmarkClientVerifyServerSignature/DecodeAndPQCVerify`: hex-decoding `ServerPubKey` and `ServerSigHex`, formatting `sessionId:txId:callCount:amount:denom:result:address`, and calling `pqc.PQCVerify`.
  - `BenchmarkClientEndToEndSendCall`: `SessionClient.SendCall` against a local `httptest.Server` performing PQC signing.
- **`ai-node/bench_test.go`**
  - `BenchmarkAINodeSignOutput`: `SessionServer.signOutput` (`pqc.PQCSign` + hex encoding).
  - `BenchmarkAINodeVerifyOutput`: `RawPQCVerify` and `DecodeAndPQCVerify` on `SignedOutput` produced by `SessionServer.signOutput`.
  - `BenchmarkAINodeHandleSketchyCNN`: `SessionServer.HandleSketchyCNN` handling a pre-signed `PAYMENT-SIGNATURE` request and signing the response.
  - `BenchmarkEndToEnd_ClientToAINode`: full HTTP 402 challenge -> client `BuildOfflineHybridTx` -> `SessionServer.HandleSketchyCNN` -> `ai-node` `signOutput` -> client `pqc.PQCVerify` (`ReuseSession` and `FreshSessionPerCall`).

## Results

### `client-agent-node/internal/a2a`

```bash
go test ./client-agent-node/internal/a2a -bench=. -benchmem -run=^$
```

| Benchmark | Iterations | Time (`ns/op`) | Approx (`ms/op`) | Memory (`B/op`) | Allocs (`allocs/op`) |
| --- | ---: | ---: | ---: | ---: | ---: |
| `BenchmarkClientBuildOfflineHybridTx-12` | 5,714 | 208,338 | 0.21 ms | 51,123 | 96 |
| `BenchmarkClientSignHybridTxBase64-12` | 4,272 | 234,688 | 0.23 ms | 106,390 | 98 |
| `BenchmarkClientVerifyServerSignature/RawPQCVerify-12` | 9,907 | 123,950 | 0.12 ms | 57,794 | 4 |
| `BenchmarkClientVerifyServerSignature/DecodeAndPQCVerify-12` | 8,586 | 130,718 | 0.13 ms | 65,687 | 14 |
| `BenchmarkClientEndToEndSendCall-12` | 681 | 1,829,119 | 1.83 ms | 571,729 | 497 |

### `ai-node`

```bash
go test ./ai-node -bench=. -benchmem -run=^$
```

| Benchmark | Iterations | Time (`ns/op`) | Approx (`ms/op`) | Memory (`B/op`) | Allocs (`allocs/op`) |
| --- | ---: | ---: | ---: | ---: | ---: |
| `BenchmarkAINodeSignOutput-12` | 4,008 | 302,041 | 0.30 ms | 35,353 | 16 |
| `BenchmarkAINodeVerifyOutput/RawPQCVerify-12` | 9,744 | 126,228 | 0.13 ms | 57,794 | 4 |
| `BenchmarkAINodeVerifyOutput/DecodeAndPQCVerify-12` | 8,385 | 137,439 | 0.14 ms | 65,685 | 14 |
| `BenchmarkAINodeHandleSketchyCNN-12` | 2,571 | 475,816 | 0.48 ms | 123,852 | 72 |
| `BenchmarkEndToEnd_ClientToAINode/ReuseSession-12` | 643 | 2,031,080 | 2.03 ms | 629,122 | 580 |
| `BenchmarkEndToEnd_ClientToAINode/FreshSessionPerCall-12` | 579 | 2,306,965 | 2.31 ms | 604,844 | 561 |
