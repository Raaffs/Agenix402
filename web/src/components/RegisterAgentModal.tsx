import React, { useState } from "react";
import {
  Alert,
  Box,
  Button,
  Dialog,
  DialogActions,
  DialogContent,
  DialogTitle,
  IconButton,
  Stack,
  TextField,
  Typography,
} from "@mui/material";
import { isolateRegisterFailure } from "../utils/debugPrecompiles";
import CloseRoundedIcon from "@mui/icons-material/CloseRounded";
import AddRoundedIcon from "@mui/icons-material/AddRounded";
import VerifiedUserRoundedIcon from "@mui/icons-material/VerifiedUserRounded";
import { Contract, Interface, keccak256, sha256 } from "ethers";
import {
  AGENT_REGISTRY_ABI,
  CONTRACTS,
  MLDSA87_LENGTHS,
  QOREDIANA_TESTNET,
} from "../config/contracts";
import {
  connectQorexWallet,
  signAgentRegistrationPayload,
} from "../utils/qorexWallet";

interface RegisterAgentProps {
  connectedAddress: string | null;
  onConnect: (address: string) => void;
  onRegistered: () => void;
}

const iface = new Interface(AGENT_REGISTRY_ABI);

// Change to "sha256" if your contract hashes mldsaPubKey and mldsaSignature with sha256
const HASH_ALGO: "keccak256" | "sha256" = "keccak256";

// Set to e.g. 2_500_000n only if eth_estimateGas reverts with empty data while staticCall/tx can run
const FALLBACK_GAS_LIMIT: bigint | undefined = undefined;

function hashBytesHex(hexValue: string, algo: "keccak256" | "sha256"): string {
  return algo === "sha256" ? sha256(hexValue) : keccak256(hexValue);
}

function hexByteLen(hexValue: string): number {
  const clean =
    hexValue.startsWith("0x") || hexValue.startsWith("0X")
      ? hexValue.slice(2)
      : hexValue;
  return Math.floor(clean.length / 2);
}

function formatContractError(err: any): string {
  const data = err?.data || err?.info?.error?.data || err?.error?.data;
  if (typeof data === "string" && data.startsWith("0x") && data.length > 2) {
    try {
      const parsed = iface.parseError(data);
      if (parsed) {
        return `${parsed.name}(${parsed.args.map((a) => String(a)).join(", ")})`;
      }
    } catch {
      // Ignore if selector isn't in ABI
    }
  }

  console.error("[RegisterAgentButton error details]", {
    code: err?.code,
    action: err?.action,
    reason: err?.reason,
    shortMessage: err?.shortMessage,
    data: data ?? null,
    infoError: err?.info?.error ?? null,
    message: err?.message,
  });

  const baseMsg =
    err?.reason || err?.shortMessage || err?.message || "Registration failed.";
  return data ? `${baseMsg} (data: ${String(data)})` : baseMsg;
}

export const RegisterAgentButton: React.FC<RegisterAgentProps> = ({
  connectedAddress,
  onConnect,
  onRegistered,
}) => {
  const [isOpen, setIsOpen] = useState(false);
  const [agentCardURI, setAgentCardURI] = useState("");
  const [qorAddressOverride, setQorAddressOverride] = useState("");
  const [status, setStatus] = useState<string | null>(null);
  const [error, setError] = useState<string | null>(null);
  const [isSubmitting, setIsSubmitting] = useState(false);

  const handleClose = () => {
    if (isSubmitting) return;
    setIsOpen(false);
    setError(null);
    setStatus(null);
  };

  const handleRegister = async (e: React.FormEvent) => {
    e.preventDefault();
    setError(null);
    setStatus(null);
    setIsSubmitting(true);

    try {
      setStatus("Connecting to QoreX Wallet & checking QoreDiana Testnet...");
      const { evmAddress, provider } = await connectQorexWallet();
      onConnect(evmAddress);

      setStatus(
        `Fetching ML-DSA-87 key & signing ${CONTRACTS.AgentRegistry.slice(0, 8)}...:${QOREDIANA_TESTNET.evmChainId} in QoreX...`,
      );
      const { mldsaPubKeyHex, messageHex, mldsaSignatureHex } =
        await signAgentRegistrationPayload(
          qorAddressOverride.trim() || undefined,
        );

      const pubKeyBytes = hexByteLen(mldsaPubKeyHex);
      const sigBytes = hexByteLen(mldsaSignatureHex);
      if (pubKeyBytes !== MLDSA87_LENGTHS.pubKeyBytes) {
        throw new Error(
          `Invalid ML-DSA-87 public key length: got ${pubKeyBytes} bytes, expected ${MLDSA87_LENGTHS.pubKeyBytes}.`,
        );
      }
      if (sigBytes !== MLDSA87_LENGTHS.sigBytes) {
        throw new Error(
          `Invalid ML-DSA-87 signature length: got ${sigBytes} bytes, expected ${MLDSA87_LENGTHS.sigBytes}.`,
        );
      }
            const rawMessage = `${CONTRACTS.AgentRegistry}:${QOREDIANA_TESTNET.evmChainId}`;
      const signer1 = await provider.getSigner();
      const signerAddress1 = await signer1.getAddress();

      const debugReport = await isolateRegisterFailure(signer1, {
        account: signerAddress1,
        mldsaPubKeyHex,
        rawMessage,
        mldsaSignatureHex,
      });
      console.log("Debug report:", debugReport);

      const signer = await provider.getSigner();
      const signerAddress = await signer.getAddress();
      const registry = new Contract(
        CONTRACTS.AgentRegistry,
        AGENT_REGISTRY_ABI,
        signer,
      );



      setStatus("Checking existing registration on AgentRegistry...");
      const existing = await registry.agents(signerAddress);
      const existingAddr = String(existing?.agent ?? existing?.[0] ?? "");
      if (
        existingAddr &&
        existingAddr.toLowerCase() !==
          "0x0000000000000000000000000000000000000000"
      ) {
        throw new Error(
          `Address ${signerAddress} is already registered in AgentRegistry.`,
        );
      }

      const mldsaPubKeyHash = hashBytesHex(mldsaPubKeyHex, HASH_ALGO);
      const mldsaSigHash = hashBytesHex(mldsaSignatureHex, HASH_ALGO);

      const agentStruct = {
        agent: signerAddress,
        riskScore: 0,
        trustScore: 0,
        mldsaPubKeyHash,
        mldsaSigHash,
      };

      const resolvedURI =
        agentCardURI.trim() || `ipfs://agent-${signerAddress.slice(2, 8)}`;

      const registerArgs = [
        agentStruct,
        resolvedURI,
        mldsaPubKeyHex,
        messageHex,
        mldsaSignatureHex,
      ] as const;

      setStatus("Simulating Register call on QoreDiana Testnet...");
      try {
        await registry.Register.staticCall(...registerArgs);
      } catch (simErr: any) {
        throw new Error(`Simulation reverted: ${formatContractError(simErr)}`);
      }

      setStatus("Submitting Register transaction to QoreDiana Testnet...");
      const tx = FALLBACK_GAS_LIMIT
        ? await registry.Register(...registerArgs, {
            gasLimit: FALLBACK_GAS_LIMIT,
          })
        : await registry.Register(...registerArgs);

      setStatus(`Confirming on-chain (${tx.hash.slice(0, 10)}...)...`);
      await tx.wait();

      setStatus("Agent registered on QoreDiana Testnet.");
      setAgentCardURI("");
      onRegistered();
      setTimeout(() => {
        setIsOpen(false);
        setStatus(null);
      }, 1200);
    } catch (err: any) {
      setError(formatContractError(err));
      setStatus(null);
    } finally {
      setIsSubmitting(false);
    }
  };

  return (
    <>
      <Button
        variant="contained"
        startIcon={<AddRoundedIcon />}
        onClick={() => setIsOpen(true)}
      >
        Register Agent
      </Button>

      <Dialog
        open={isOpen}
        onClose={handleClose}
        fullWidth
        maxWidth="sm"
        slotProps={{
          paper: {
            sx: {
              borderRadius: 3.5,
              border: "1px solid",
              borderColor: "divider",
              boxShadow: "0 24px 48px -12px rgba(15, 23, 42, 0.16)",
            },
          },
        }}
      >
        <DialogTitle
          sx={{
            display: "flex",
            alignItems: "center",
            justifyContent: "space-between",
            pb: 1.5,
          }}
        >
          <Stack direction="row" spacing={1.5}>
            <Box
              sx={{
                width: 36,
                height: 36,
                borderRadius: 2,
                bgcolor: "primary.light",
                color: "primary.main",
                display: "grid",
                placeItems: "center",
              }}
            >
              <VerifiedUserRoundedIcon fontSize="small" />
            </Box>
            <Box>
              <Typography variant="h6">Register Agent</Typography>
              <Typography variant="caption" color="text.secondary">
                Sign payload with QoreX ML-DSA-87 & submit to AgentRegistry
              </Typography>
            </Box>
          </Stack>
          <IconButton
            size="small"
            onClick={handleClose}
            disabled={isSubmitting}
          >
            <CloseRoundedIcon fontSize="small" />
          </IconButton>
        </DialogTitle>

        <form onSubmit={handleRegister}>
          <DialogContent dividers sx={{ py: 2.5 }}>
            <Stack spacing={2.25}>
              <TextField
                label="Agent Card URI"
                placeholder="ipfs://Qm... or https://agent.example.com/card.json"
                value={agentCardURI}
                onChange={(e) => setAgentCardURI(e.target.value)}
                disabled={isSubmitting}
                required
                fullWidth
                helperText="Metadata URI pointing to your agent's capability card."
              />

              <TextField
                label="Qore Bech32 Address (optional override)"
                placeholder="qor1..."
                value={qorAddressOverride}
                onChange={(e) => setQorAddressOverride(e.target.value)}
                disabled={isSubmitting}
                fullWidth
                helperText="Leave blank to read from QoreX native getKey; set if getKey omits bech32Address."
              />

              <Box
                sx={{
                  p: 1.75,
                  borderRadius: 2.5,
                  bgcolor: "#F8FAFC",
                  border: "1px solid",
                  borderColor: "divider",
                  fontSize: "0.8rem",
                }}
              >
                <Stack spacing={0.75}>
                  <Box
                    sx={{
                      display: "flex",
                      justifyContent: "space-between",
                      gap: 2,
                    }}
                  >
                    <Typography
                      variant="caption"
                      color="text.secondary"
                      sx={{ fontWeight: 600 }}
                    >
                      Contract
                    </Typography>
                    <Typography
                      variant="caption"
                      sx={{
                        fontFamily: '"JetBrains Mono", monospace',
                        wordBreak: "break-all",
                      }}
                    >
                      {CONTRACTS.AgentRegistry}
                    </Typography>
                  </Box>
                  <Box
                    sx={{
                      display: "flex",
                      justifyContent: "space-between",
                      gap: 2,
                    }}
                  >
                    <Typography
                      variant="caption"
                      color="text.secondary"
                      sx={{ fontWeight: 600 }}
                    >
                      Network
                    </Typography>
                    <Typography variant="caption" sx={{ fontWeight: 600 }}>
                      {QOREDIANA_TESTNET.chainName} (
                      {QOREDIANA_TESTNET.evmChainId})
                    </Typography>
                  </Box>
                  {connectedAddress && (
                    <Box
                      sx={{
                        display: "flex",
                        justifyContent: "space-between",
                        gap: 2,
                      }}
                    >
                      <Typography
                        variant="caption"
                        color="text.secondary"
                        sx={{ fontWeight: 600 }}
                      >
                        Signer
                      </Typography>
                      <Typography
                        variant="caption"
                        sx={{ fontFamily: '"JetBrains Mono", monospace' }}
                      >
                        {connectedAddress}
                      </Typography>
                    </Box>
                  )}
                </Stack>
              </Box>

              {status && (
                <Alert severity="info" sx={{ borderRadius: 2 }}>
                  {status}
                </Alert>
              )}
              {error && (
                <Alert severity="error" sx={{ borderRadius: 2 }}>
                  {error}
                </Alert>
              )}
            </Stack>
          </DialogContent>

          <DialogActions sx={{ px: 3, py: 2 }}>
            <Button
              variant="outlined"
              color="inherit"
              onClick={handleClose}
              disabled={isSubmitting}
            >
              Cancel
            </Button>
            <Button type="submit" variant="contained" disabled={isSubmitting}>
              {isSubmitting ? "Signing & Registering..." : "Sign & Register"}
            </Button>
          </DialogActions>
        </form>
      </Dialog>
    </>
  );
};