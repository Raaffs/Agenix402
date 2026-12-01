import {
  BrowserProvider,
  Contract,
  Interface,
  hexlify,
  keccak256,
  sha256,
  toUtf8Bytes,
  type Signer,
} from "ethers";
import {
  AGENT_REGISTRY_ABI,
  CONTRACTS,
  MLDSA87_LENGTHS,
  QOREDIANA_TESTNET,
} from "../config/contracts";

export const QORE_PQC_ENDPOINTS = [
  "https://api-testnet.qore.host",
  "https://testcosmos.directory",
] as const;

export interface QorexEvmProvider {
  request: (args: {
    method: string;
    params?: unknown[] | object;
  }) => Promise<unknown>;
  on?: (event: string, listener: (...args: unknown[]) => void) => void;
  removeListener?: (
    event: string,
    listener: (...args: unknown[]) => void,
  ) => void;
}

export interface QorexNativeKey {
  name: string;
  algo: string;
  pubKey: Uint8Array;
  address: Uint8Array;
  bech32Address: string;
  mldsaPubKey?: Uint8Array | string;
  pqcPubKey?: Uint8Array | string;
}

export interface QorexArbitrarySignature {
  pub_key?: { type: string; value: string };
  signature: string;
  mldsaSignature?: string;
  pqcSignature?: string;
}

export interface QorexNativeProvider {
  enable: (chainId: string) => Promise<void>;
  getKey: (chainId: string) => Promise<QorexNativeKey>;
  signArbitrary: (
    chainId: string,
    signer: string,
    data: string | Uint8Array,
  ) => Promise<QorexArbitrarySignature>;
}

export interface QorexInjected {
  evm?: QorexEvmProvider;
  provider?: QorexEvmProvider;
  native?: QorexNativeProvider;
}

declare global {
  interface Window {
    qorex?: QorexInjected;
  }
}

export interface MldsaPubKeyResult {
  address: string;
  byteLength: number;
  sha256: string;
  pubkeyHex: string;
}

export interface SignedRegistrationPayload {
  qorAddress: string;
  mldsaPubKeyHex: string;
  mldsaPubKeySha256: string;
  messageHex: string;
  mldsaSignatureHex: string;
  rawMessage: string;
}

export interface RegisterAgentOptions {
  agentCardURI: string;
  qorAddressOverride?: string;
  riskScore?: bigint | number | string;
  trustScore?: bigint | number | string;
  hashAlgo?: "keccak256" | "sha256";
  mldsaPubKeyHash?: string;
  mldsaSigHash?: string;
  fallbackGasLimit?: bigint;
}

function base64ToBytes(b64: string): Uint8Array {
  const cleaned = b64.trim();
  if (typeof globalThis.atob === "function") {
    const binary = globalThis.atob(cleaned);
    const bytes = new Uint8Array(binary.length);
    for (let i = 0; i < binary.length; i++) {
      bytes[i] = binary.charCodeAt(i);
    }
    return bytes;
  }
  return Uint8Array.from(Buffer.from(cleaned, "base64"));
}

async function sha256Hex(bytes: Uint8Array): Promise<string> {
  if (globalThis.crypto?.subtle) {
    const copy = new Uint8Array(bytes.byteLength);
    copy.set(bytes);
    const digest = await globalThis.crypto.subtle.digest(
      "SHA-256",
      copy.buffer,
    );
    return Array.from(new Uint8Array(digest))
      .map((b) => b.toString(16).padStart(2, "0"))
      .join("");
  }
  const { createHash } = await import("node:crypto");
  return createHash("sha256").update(bytes).digest("hex");
}

function toHexBytes(input: unknown): string {
  if (!input) return "0x";

  if (input instanceof Uint8Array) {
    return hexlify(input);
  }

  if (Array.isArray(input)) {
    return hexlify(Uint8Array.from(input));
  }

  if (typeof input === "object") {
    const obj = input as Record<string, unknown>;
    if (Array.isArray(obj.data)) {
      return hexlify(Uint8Array.from(obj.data as number[]));
    }
    if (obj.bytes) return toHexBytes(obj.bytes);
    if (obj.signature) return toHexBytes(obj.signature);
    if (obj.pubKey) return toHexBytes(obj.pubKey);
    if (obj.mldsaPubKey) return toHexBytes(obj.mldsaPubKey);
    if (obj.mldsaSignature) return toHexBytes(obj.mldsaSignature);
    if (typeof obj.value === "string") return toHexBytes(obj.value);
    return "0x";
  }

  if (typeof input === "string") {
    const trimmed = input.trim();
    if (!trimmed) return "0x";

    if (trimmed.startsWith("0x") || trimmed.startsWith("0X")) {
      const body = trimmed.slice(2);
      if (/^[0-9a-fA-F]*$/.test(body)) {
        return `0x${body.length % 2 === 0 ? body : `0${body}`}`;
      }
      return "0x";
    }

    if (/^[0-9a-fA-F]+$/.test(trimmed) && trimmed.length >= 4) {
      const normalized = trimmed.length % 2 === 0 ? trimmed : `0${trimmed}`;
      return `0x${normalized}`;
    }

    try {
      const bytes = base64ToBytes(trimmed);
      return hexlify(bytes);
    } catch {
      return "0x";
    }
  }

  return "0x";
}

function hexByteLength(hex: string): number {
  const clean =
    hex.startsWith("0x") || hex.startsWith("0X") ? hex.slice(2) : hex;
  return Math.floor(clean.length / 2);
}

function findHexByByteLength(
  obj: unknown,
  expectedBytes: number,
  visited = new Set<unknown>(),
): string | null {
  if (!obj || typeof obj !== "object" || visited.has(obj)) return null;
  visited.add(obj);

  const hex = toHexBytes(obj);
  if (hexByteLength(hex) === expectedBytes) {
    return hex;
  }

  for (const val of Object.values(obj as Record<string, unknown>)) {
    if (
      typeof val === "string" ||
      val instanceof Uint8Array ||
      Array.isArray(val)
    ) {
      const candidate = toHexBytes(val);
      if (hexByteLength(candidate) === expectedBytes) return candidate;
    } else if (val && typeof val === "object") {
      const nested = findHexByByteLength(val, expectedBytes, visited);
      if (nested) return nested;
    }
  }

  return null;
}

function hashHexBytes(hexData: string, algo: "keccak256" | "sha256"): string {
  return algo === "sha256" ? sha256(hexData) : keccak256(hexData);
}

function formatRevertError(err: unknown, iface: Interface): Error {
  const e = err as Record<string, any>;
  const rawData: string | undefined =
    e?.data ?? e?.info?.error?.data ?? e?.error?.data;

  let decodedName: string | undefined;
  if (
    typeof rawData === "string" &&
    rawData.startsWith("0x") &&
    rawData.length > 2
  ) {
    try {
      const parsed = iface.parseError(rawData);
      decodedName = parsed
        ? `${parsed.name}(${parsed.args.join(", ")})`
        : undefined;
    } catch {
      // Raw bytes did not match a declared ABI error
    }
  }

  const details = {
    code: e?.code,
    action: e?.action,
    shortMessage: e?.shortMessage,
    reason: e?.reason,
    decodedError: decodedName,
    rawData: rawData ?? null,
    rpcError: e?.info?.error ?? e?.error ?? null,
  };

  console.error("[AgentRegistry.Register diagnostic]", details);

  return new Error(
    `Register failed (${details.action ?? "unknown action"}): ${
      decodedName ??
      details.shortMessage ??
      details.reason ??
      "missing revert data"
    } | rawData=${String(rawData ?? "null")}`,
  );
}

export function getQorexEvmProvider(): QorexEvmProvider {
  const evm = window.qorex?.evm ?? window.qorex?.provider;
  if (!evm) {
    throw new Error(
      "QoreX Wallet not detected. Please install or unlock the QoreX extension.",
    );
  }
  return evm;
}

export async function connectQorexWallet(): Promise<{
  evmAddress: string;
  provider: BrowserProvider;
}> {
  const evm = getQorexEvmProvider();

  const accounts = (await evm.request({
    method: "eth_requestAccounts",
  })) as string[];
  if (!accounts || accounts.length === 0) {
    throw new Error("No account returned from QoreX Wallet.");
  }

  try {
    await evm.request({
      method: "wallet_switchEthereumChain",
      params: [{ chainId: QOREDIANA_TESTNET.evmChainIdHex }],
    });
  } catch (switchError: any) {
    if (
      switchError?.code === 4902 ||
      String(switchError?.message).includes("Unrecognized chain")
    ) {
      await evm.request({
        method: "wallet_addEthereumChain",
        params: [
          {
            chainId: QOREDIANA_TESTNET.evmChainIdHex,
            chainName: QOREDIANA_TESTNET.chainName,
            rpcUrls: [QOREDIANA_TESTNET.rpcUrl],
            nativeCurrency: QOREDIANA_TESTNET.nativeCurrency,
          },
        ],
      });
    } else {
      throw switchError;
    }
  }

  const provider = new BrowserProvider(evm as any);
  return { evmAddress: accounts[0], provider };
}

export async function getMldsaPubKeyFromChain(
  qorAddress: string,
  endpoints: readonly string[] = QORE_PQC_ENDPOINTS,
  timeoutMs = 10_000,
): Promise<MldsaPubKeyResult> {
  const cleanAddress = qorAddress.trim();
  if (!cleanAddress) {
    throw new Error("A valid qor1... address is required.");
  }

  let lastErr: unknown = null;
  let data: Record<string, any> | null = null;

  for (const baseUrl of endpoints) {
    const normalizedBase = baseUrl.replace(/\/+$/, "");
    const url = `${normalizedBase}/qorechain/pqc/v1/account/${encodeURIComponent(cleanAddress)}`;

    const controller = new AbortController();
    const timer = setTimeout(() => controller.abort(), timeoutMs);

    try {
      const resp = await fetch(url, {
        method: "GET",
        headers: { Accept: "application/json" },
        signal: controller.signal,
      });

      if (!resp.ok) {
        throw new Error(`HTTP ${resp.status} ${resp.statusText} from ${url}`);
      }

      data = (await resp.json()) as Record<string, any>;
      break;
    } catch (err) {
      lastErr = err;
    } finally {
      clearTimeout(timer);
    }
  }

  if (!data) {
    throw new Error(
      `All endpoints failed for ${cleanAddress}. Last error: ${
        lastErr instanceof Error ? lastErr.message : String(lastErr)
      }`,
    );
  }

  const account =
    data.account && typeof data.account === "object" ? data.account : data;
  const b64Key =
    typeof account.public_key === "string" ? account.public_key.trim() : "";

  if (!b64Key) {
    throw new Error(
      `No ML-DSA public key found in response: ${JSON.stringify(data)}`,
    );
  }

  const rawBytes = base64ToBytes(b64Key);
  if (rawBytes.length !== MLDSA87_LENGTHS.pubKeyBytes) {
    throw new Error(
      `Expected ${MLDSA87_LENGTHS.pubKeyBytes}-byte ML-DSA-87 public key, got ${rawBytes.length} bytes.`,
    );
  }

  return {
    address: cleanAddress,
    byteLength: rawBytes.length,
    sha256: await sha256Hex(rawBytes),
    pubkeyHex: hexlify(rawBytes),
  };
}

export async function signAgentRegistrationPayload(
  qorAddressOverride?: string,
): Promise<SignedRegistrationPayload> {
  const native = window.qorex?.native;
  if (!native || typeof native.signArbitrary !== "function") {
    throw new Error(
      "QoreX native PQC provider (window.qorex.native) is required for ML-DSA-87 signing.",
    );
  }

  await native.enable(QOREDIANA_TESTNET.nativeChainId);
  const keyInfo =
    typeof native.getKey === "function"
      ? await native.getKey(QOREDIANA_TESTNET.nativeChainId)
      : undefined;

  const qorAddress = (
    qorAddressOverride ??
    (typeof keyInfo?.bech32Address === "string" ? keyInfo.bech32Address : "")
  ).trim();

  if (!qorAddress) {
    throw new Error(
      "Could not determine qor1... address from QoreX native provider or qorAddressOverride.",
    );
  }

  const rawMessage = `${CONTRACTS.AgentRegistry}:${QOREDIANA_TESTNET.evmChainId}`;
  const messageHex = hexlify(toUtf8Bytes(rawMessage));

  const sigResult = await native.signArbitrary(
    QOREDIANA_TESTNET.nativeChainId,
    qorAddress,
    rawMessage,
  );
  console.log("[QoreX signArbitrary raw result]", sigResult);

  let mldsaPubKeyHex: string | null = null;
  let mldsaPubKeySha256 = "";

  try {
    const chainKey = await getMldsaPubKeyFromChain(qorAddress);
    mldsaPubKeyHex = chainKey.pubkeyHex;
    mldsaPubKeySha256 = chainKey.sha256;
  } catch (chainErr) {
    mldsaPubKeyHex = findHexByByteLength(keyInfo, MLDSA87_LENGTHS.pubKeyBytes);
    if (!mldsaPubKeyHex) {
      throw chainErr;
    }
    const rawKeyBytes = base64ToBytes(
      Buffer.from(mldsaPubKeyHex.slice(2), "hex").toString("base64"),
    );
    mldsaPubKeySha256 = await sha256Hex(rawKeyBytes);
  }

  const mldsaSignatureHex =
    findHexByByteLength(sigResult, MLDSA87_LENGTHS.sigBytes) ??
    toHexBytes(
      sigResult?.mldsaSignature ??
        sigResult?.pqcSignature ??
        sigResult?.signature,
    );
  const pubKeyLen = hexByteLength(mldsaPubKeyHex);
  const sigLen = hexByteLength(mldsaSignatureHex);

  if (pubKeyLen !== MLDSA87_LENGTHS.pubKeyBytes) {
    throw new Error(
      `ML-DSA-87 public key length is ${pubKeyLen} bytes, expected ${MLDSA87_LENGTHS.pubKeyBytes} bytes.`,
    );
  }

  if (sigLen !== MLDSA87_LENGTHS.sigBytes) {
    throw new Error(
      `ML-DSA-87 signature length is ${sigLen} bytes, expected ${MLDSA87_LENGTHS.sigBytes} bytes.`,
    );
  }

  return {
    qorAddress,
    mldsaPubKeyHex,
    mldsaPubKeySha256,
    messageHex,
    mldsaSignatureHex,
    rawMessage,
  };
}

export async function registerAgentEndToEnd(
  signer: Signer,
  signed: SignedRegistrationPayload,
  options: RegisterAgentOptions,
) {
  const iface = new Interface(AGENT_REGISTRY_ABI);
  const registry = new Contract(
    CONTRACTS.AgentRegistry,
    AGENT_REGISTRY_ABI,
    signer,
  );

  const agentAddress = await signer.getAddress();

  const existing = await registry.agents(agentAddress);
  const existingAgentAddr = String(existing.agent ?? existing[0] ?? "");
  if (
    existingAgentAddr &&
    existingAgentAddr.toLowerCase() !==
      "0x0000000000000000000000000000000000000000"
  ) {
    throw new Error(
      `Agent ${agentAddress} is already registered in AgentRegistry.`,
    );
  }

  const algo = options.hashAlgo ?? "keccak256";
  const mldsaPubKeyHash =
    options.mldsaPubKeyHash ?? hashHexBytes(signed.mldsaPubKeyHex, algo);
  const mldsaSigHash =
    options.mldsaSigHash ?? hashHexBytes(signed.mldsaSignatureHex, algo);

  const agentStruct = {
    agent: agentAddress,
    riskScore: BigInt(options.riskScore ?? 0),
    trustScore: BigInt(options.trustScore ?? 100),
    mldsaPubKeyHash,
    mldsaSigHash,
  };

  const args = [
    agentStruct,
    options.agentCardURI,
    signed.mldsaPubKeyHex,
    signed.messageHex,
    signed.mldsaSignatureHex,
  ] as const;

  try {
    await registry.Register.staticCall(...args);
  } catch (staticErr) {
    throw formatRevertError(staticErr, iface);
  }

  try {
    const overrides = options.fallbackGasLimit
      ? { gasLimit: options.fallbackGasLimit }
      : {};
    const tx = await registry.Register(...args, overrides);
    const receipt = await tx.wait();
    return { tx, receipt, signed };
  } catch (sendErr) {
    throw formatRevertError(sendErr, iface);
  }
}

/**
 * Call this directly from your UI button click handler.
 */
export async function handleRegisterAgentClick(params: {
  agentCardURI: string;
  qorAddress?: string;
  riskScore?: number;
  trustScore?: number;
  hashAlgo?: "keccak256" | "sha256";
  fallbackGasLimit?: bigint;
}) {
  const { evmAddress, provider } = await connectQorexWallet();
  const signer = await provider.getSigner(evmAddress);
  const signed = await signAgentRegistrationPayload(params.qorAddress);

  return registerAgentEndToEnd(signer, signed, {
    agentCardURI: params.agentCardURI,
    qorAddressOverride: params.qorAddress,
    riskScore: params.riskScore ?? 0,
    trustScore: params.trustScore ?? 100,
    hashAlgo: params.hashAlgo ?? "keccak256",
    fallbackGasLimit: params.fallbackGasLimit,
  });
}
