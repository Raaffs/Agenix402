export const QOREDIANA_TESTNET = {
  evmChainId: 9800,
  evmChainIdHex: '0x2648',
  nativeChainId: 'qorechain-diana',
  chainName: 'QoreChain Testnet (Diana)',
  rpcUrl: 'https://evm-testnet.qore.host',
  nativeCurrency: {
    name: 'QOR',
    symbol: 'QOR',
    decimals: 18,
  },
};

export const CONTRACTS = {
  AgentRegistry: '0xc04C510E4F95a1460856518113a0Ba3dC3F4Bb76',
  AuditorRegistry: '0xf0340CAfa586da1Aa7d0b99C49F8578BF56Bd8D1',
  TxChannel: '0x3b8b1E11B90ab682176804066F0A4ecE639aB211',
} as const;

export const MLDSA87_LENGTHS = {
  pubKeyBytes: 2592,
  sigBytes: 4627,
} as const;

export const AGENT_REGISTRY_ABI = [
  'function Register((address agent, uint256 riskScore, uint256 trustScore, bytes32 mldsaPubKeyHash, bytes32 mldsaSigHash) agent, string agentCardURI, bytes mldsaPubKey, bytes message, bytes mldsaSignature) public',
  'function getLatestAgentTrustScore(address agent) public view returns (uint256)',
  'function agents(address) public view returns (address agent, uint256 riskScore, uint256 trustScore, bytes32 mldsaPubKeyHash, bytes32 mldsaSigHash)',
  'function aiPrecompilesEnabled() public view returns (bool)',
  'function NO_AI_SCORE() public view returns (uint256)',
  'function fetchPrecompileSignals(address account) public view returns (uint256 score, uint256 level, uint256 anomalyScore, bool flagged)',
  'function verifyMLDSA87(bytes calldata mldsaPubKey, bytes calldata message, bytes calldata mldsaSignature) public view returns (bool)',
  'event AgentRegistered(address indexed agent, uint256 score, string agentCardURI, bytes32 indexed mldsaPubKeyHash, bytes32 mldsaSigHash)',
  'event AgentReject(address indexed agent, uint32 riskScore, string reason)',
  'error ZeroAddress()',
  'error AlreadyRegistered(address agent)',
  'error PrecompileFailed(address precompile)',
  'error InvalidMLDSAPublicKeyLength(uint256 provided, uint256 expected)',
  'error InvalidMLDSASignatureLength(uint256 provided, uint256 expected)',
  'error InvalidMLDSASignature()',
] as const;

export const AUDITOR_REGISTRY_ABI = [
  'function getTrustScore(address auditor) external view returns (uint256)',
  'function auditors(address) external view returns (uint256 trustScore, bool active, string baseModel)',
  'event AuditorRegistered(address indexed auditor, uint256 trustScore, string baseModel)',
  'event TxChannelUpdated(address indexed newTxChannel)',
] as const;

export const TX_CHANNEL_ABI = [
  'function getTxSummary(bytes32 txId) external view returns (address from, address agent, bytes32 inputHash, uint8 mode, uint64 expiresAt, bool finalized, uint256 auditCount)',
  'function getTxAudits(bytes32 txId) external view returns (address[] auditorsList, uint256[] scoresList)',
  'event TxOpened(bytes32 indexed txId, address indexed from, address indexed agent, bytes32 inputHash, uint8 mode, uint64 expiresAt)',
  'event AuditRecorded(bytes32 indexed txId, address indexed auditor, uint256 score, uint256 count)',
  'event TxFinalized(bytes32 indexed txId, address indexed agent, uint8 mode)',
] as const;
