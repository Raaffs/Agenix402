// SPDX-License-Identifier: UNLICENSED
pragma solidity ^0.8.13;

interface IAIRiskScore {
    function aiRiskScore(bytes calldata data) external view returns (uint256 score, uint256 level);
}

interface IAIAnomalyCheck {
    function aiAnomalyCheck(address account, uint256 amount) external view returns (uint256 anomalyScore, bool flagged);
}

interface IPQCVerify {
    function verify(
        bytes calldata publicKey,
        bytes calldata message,
        bytes calldata signature
    ) external view returns (bool valid);
}

contract AgentRegistry {
    address public constant AI_RISK_PRECOMPILE = 0x0000000000000000000000000000000000000B01;
    address public constant AI_ANOMALY_PRECOMPILE = 0x0000000000000000000000000000000000000B02;
    address public constant PQC_VERIFY_PRECOMPILE = 0x0000000000000000000000000000000000000a01;
    address public slashRegistry;

    uint256 public constant MLDSA87_PUBKEY_LEN = 2592;
    uint256 public constant MLDSA87_SIG_LEN = 4627;
    uint256 public constant NO_AI_SCORE = type(uint256).max;

    bool public aiPrecompilesEnabled;
    bool public pqcPrecompileEnabled;

    modifier onlyOwner() {
        if (msg.sender != owner) revert NotOwner();
        _;
    }

    modifier onlySlashRegistry() {
        if (msg.sender != slashRegistry) revert NotSlashRegistry();
        _;
    }

    address owner;
    uint256 maxRiskLevel;
    uint256 maxAnomalyScore;
    uint256 maxCompositeScore;

    constructor(uint256 _maxRiskLevel, uint256 _maxAnomalyScore, uint256 _maxCompositeScore) {
        owner = msg.sender;
        maxRiskLevel = _maxRiskLevel;
        maxAnomalyScore = _maxAnomalyScore;
        maxCompositeScore = _maxCompositeScore;
        aiPrecompilesEnabled = false;
        pqcPrecompileEnabled = false;
    }

    function setAIPrecompilesEnabled(bool enabled) external onlyOwner {
        aiPrecompilesEnabled = enabled;
    }

    function setPQCPrecompileEnabled(bool enabled) external onlyOwner {
        pqcPrecompileEnabled = enabled;
    }

    function setSlashRegistry(address addr) external onlyOwner {
        slashRegistry = addr;
    }

    uint256 public constant INITIAL_TRUST_SCORE = 50;

    struct Agent {
        address agent;
        uint256 riskScore;
        uint256 trustScore;
        bytes32 mldsaPubKeyHash;
        bytes32 mldsaSigHash;
    }

    mapping(address => Agent) public agents;

    event AgentReject(address indexed agent, uint32 riskScore, string reason);
    event AgentRegistered(
        address indexed agent,
        uint256 score,
        string agentCardURI,
        bytes32 indexed mldsaPubKeyHash,
        bytes32 mldsaSigHash
    );

    error NotSlashRegistry();
    error AgentNotRegistered(address agent);
    error NotOwner();
    error ZeroAddress();
    error UnauthorizedSigner(address sender, address agent);
    error AlreadyRegistered(address agent);
    error PrecompileFailed(address precompile);
    error InvalidWeights();
    error InvalidMLDSAPublicKeyLength(uint256 provided, uint256 expected);
    error InvalidMLDSASignatureLength(uint256 provided, uint256 expected);
    error InvalidMLDSASignature();

    uint256 public riskWeight = 60;
    uint256 public anomalyWeight = 40;

    function setWeights(uint256 _riskWeight, uint256 _anomalyWeight) external onlyOwner {
        if (_riskWeight + _anomalyWeight != 100) revert InvalidWeights();
        riskWeight = _riskWeight;
        anomalyWeight = _anomalyWeight;
    }

    function Register(
        Agent memory agent,
        string calldata agentCardURI,
        bytes calldata mldsaPubKey,
        bytes calldata message,
        bytes calldata mldsaSignature
    ) public {
        if (agent.agent == address(0)) revert ZeroAddress();
        if (msg.sender != agent.agent) revert UnauthorizedSigner(msg.sender, agent.agent);
        if (agents[agent.agent].agent != address(0)) revert AlreadyRegistered(agent.agent);

        if (mldsaPubKey.length != MLDSA87_PUBKEY_LEN) {
            revert InvalidMLDSAPublicKeyLength(mldsaPubKey.length, MLDSA87_PUBKEY_LEN);
        }
        if (mldsaSignature.length != MLDSA87_SIG_LEN) {
            revert InvalidMLDSASignatureLength(mldsaSignature.length, MLDSA87_SIG_LEN);
        }

        if (pqcPrecompileEnabled) {
            if (!verifyMLDSA87(mldsaPubKey, message, mldsaSignature)) {
                revert InvalidMLDSASignature();
            }
        }

        uint256 compositeScore = NO_AI_SCORE;

        if (aiPrecompilesEnabled) {
            (uint256 score, uint256 level, uint256 anomalyScore, bool flagged) = fetchPrecompileSignals(agent.agent);
            compositeScore = ((score * riskWeight) + (anomalyScore * anomalyWeight)) / 100;
            uint32 reportedScore = compositeScore > type(uint32).max
                ? type(uint32).max
                : uint32(compositeScore);

            if (flagged) {
                emit AgentReject(agent.agent, reportedScore, "ai anomaly flagged");
                return;
            }
            if (level > maxRiskLevel) {
                emit AgentReject(agent.agent, reportedScore, "risk level exceeded");
                return;
            }
            if (compositeScore > maxCompositeScore) {
                emit AgentReject(agent.agent, reportedScore, "composite risk score exceeded");
                return;
            }
        }

        bytes32 pubKeyHash = keccak256(mldsaPubKey);
        bytes32 sigHash = keccak256(mldsaSignature);

        agent.riskScore = compositeScore;
        agent.trustScore = INITIAL_TRUST_SCORE;
        agent.mldsaPubKeyHash = pubKeyHash;
        agent.mldsaSigHash = sigHash;
        agents[agent.agent] = agent;

        emit AgentRegistered(agent.agent, compositeScore, agentCardURI, pubKeyHash, sigHash);
    }

    function slashtrustscore(address agentAddr) external onlySlashRegistry {
        Agent storage record = agents[agentAddr];
        if (record.agent == address(0)) revert AgentNotRegistered(agentAddr);

        record.trustScore = record.trustScore > 10 ? record.trustScore - 10 : 0;
    }

    function verifyMLDSA87(
        bytes calldata mldsaPubKey,
        bytes calldata message,
        bytes calldata mldsaSignature
    ) public view returns (bool) {
        (bool ok, bytes memory ret) = PQC_VERIFY_PRECOMPILE.staticcall(
            abi.encodeWithSelector(IPQCVerify.verify.selector, mldsaPubKey, message, mldsaSignature)
        );
        if (!ok || ret.length < 32) {
            revert PrecompileFailed(PQC_VERIFY_PRECOMPILE);
        }
        return abi.decode(ret, (bool));
    }

    function getLatestAgentTrustScore(address agent) public view returns (uint256) {
        return agents[agent].trustScore;
    }

    function fetchPrecompileSignals(address account)
        public
        view
        returns (uint256 score, uint256 level, uint256 anomalyScore, bool flagged)
    {
        if (!aiPrecompilesEnabled) {
            return (NO_AI_SCORE, NO_AI_SCORE, NO_AI_SCORE, false);
        }

        (bool okRisk, bytes memory riskData) = AI_RISK_PRECOMPILE.staticcall(
            abi.encodeWithSelector(IAIRiskScore.aiRiskScore.selector, abi.encodePacked(account))
        );
        if (!okRisk || riskData.length < 64) {
            revert PrecompileFailed(AI_RISK_PRECOMPILE);
        }
        (score, level) = abi.decode(riskData, (uint256, uint256));

        (bool okAnom, bytes memory anomData) = AI_ANOMALY_PRECOMPILE.staticcall(
            abi.encodeWithSelector(IAIAnomalyCheck.aiAnomalyCheck.selector, account, INITIAL_TRUST_SCORE)
        );
        if (!okAnom || anomData.length < 64) {
            revert PrecompileFailed(AI_ANOMALY_PRECOMPILE);
        }
        (anomalyScore, flagged) = abi.decode(anomData, (uint256, bool));
    }
}