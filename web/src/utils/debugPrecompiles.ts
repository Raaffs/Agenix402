import {
  Contract,
  Interface,
  hexlify,
  toUtf8Bytes,
  type Signer,
} from "ethers";
import { AGENT_REGISTRY_ABI, CONTRACTS } from "../config/contracts";

export interface PrecompileDebugInput {
  account: string;
  mldsaPubKeyHex: string;
  rawMessage: string;
  mldsaSignatureHex: string;
}

const PRECOMPILES = {
  PQC_VERIFY: "0x0000000000000000000000000000000000000a01",
  AI_RISK: "0x0000000000000000000000000000000000000B01",
  AI_ANOMALY: "0x0000000000000000000000000000000000000B02",
} as const;

function hexLen(hex: string): number {
  const clean = hex.startsWith("0x") || hex.startsWith("0X") ? hex.slice(2) : hex;
  return Math.floor(clean.length / 2);
}

function serializeErr(err: any) {
  return {
    name: err?.name,
    code: err?.code,
    action: err?.action,
    reason: err?.reason,
    shortMessage: err?.shortMessage,
    message: err?.message ?? String(err),
    data: err?.data ?? err?.info?.error?.data ?? err?.error?.data ?? null,
    rpcError: err?.info?.error ?? err?.error ?? null,
  };
}

export async function isolateRegisterFailure(
  signer: Signer,
  input: PrecompileDebugInput,
) {
  const provider = signer.provider;
  const registry = new Contract(
    CONTRACTS.AgentRegistry,
    AGENT_REGISTRY_ABI,
    signer,
  );

  const inputSummary = {
    account: input.account,
    rawMessage: input.rawMessage,
    pubKeyBytes: hexLen(input.mldsaPubKeyHex),
    pubKeyPrefix: input.mldsaPubKeyHex.slice(0, 26),
    sigBytes: hexLen(input.mldsaSignatureHex),
    sigPrefix: input.mldsaSignatureHex.slice(0, 26),
  };

  let aiEnabled: unknown;
  try {
    const fn = registry.getFunction("aiPrecompilesEnabled");
    aiEnabled = await fn.staticCall();
  } catch (e) {
    aiEnabled = { error: serializeErr(e) };
  }

  const results: Record<string, unknown> = {};

  try {
    const fn = registry.getFunction("fetchPrecompileSignals");
    const signals = await fn.staticCall(input.account);
    results.fetchPrecompileSignals = {
      ok: true,
      score: signals.score?.toString(),
      level: signals.level?.toString(),
      anomalyScore: signals.anomalyScore?.toString(),
      flagged: signals.flagged,
    };
  } catch (err) {
    results.fetchPrecompileSignals = {
      ok: false,
      error: serializeErr(err),
    };
  }

  const utf8MessageHex = hexlify(toUtf8Bytes(input.rawMessage));
  try {
    const fn = registry.getFunction("verifyMLDSA87");
    const validUtf8 = await fn.staticCall(
      input.mldsaPubKeyHex,
      utf8MessageHex,
      input.mldsaSignatureHex,
    );
    results.verifyMLDSA87_utf8Bytes = { ok: true, valid: validUtf8 };
  } catch (err) {
    results.verifyMLDSA87_utf8Bytes = {
      ok: false,
      error: serializeErr(err),
    };
  }

  const hexStringAsBytes = hexlify(toUtf8Bytes(utf8MessageHex));
  try {
    const fn = registry.getFunction("verifyMLDSA87");
    const validHexAscii = await fn.staticCall(
      input.mldsaPubKeyHex,
      hexStringAsBytes,
      input.mldsaSignatureHex,
    );
    results.verifyMLDSA87_hexAsciiBytes = { ok: true, valid: validHexAscii };
  } catch (err) {
    results.verifyMLDSA87_hexAsciiBytes = {
      ok: false,
      error: serializeErr(err),
    };
  }

  if (provider) {
    const pqcIface = new Interface([
      "function verify(bytes publicKey, bytes message, bytes signature) view returns (bool)",
    ]);
    try {
      const calldata = pqcIface.encodeFunctionData("verify", [
        input.mldsaPubKeyHex,
        utf8MessageHex,
        input.mldsaSignatureHex,
      ]);
      const rawRet = await provider.call({
        to: PRECOMPILES.PQC_VERIFY,
        data: calldata,
      });
      const decoded = pqcIface.decodeFunctionResult("verify", rawRet);
      results.directPqcVerifyCall = {
        ok: true,
        valid: decoded[0],
        rawRet,
      };
    } catch (err) {
      results.directPqcVerifyCall = {
        ok: false,
        error: serializeErr(err),
      };
    }
  }

  const fullReport = {
    inputSummary,
    aiEnabled,
    results,
  };

  console.log(
    "[isolateRegisterFailure full output]",
    JSON.stringify(fullReport, null, 2),
  );
  return fullReport;
}