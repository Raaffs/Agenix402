// SPDX-License-Identifier: UNLICENSED
pragma solidity ^0.8.13;

interface IAIRiskScore {
    function aiRiskScore(bytes calldata data) external view returns (uint256 score, uint256 level);
}

interface IAIAnomalyCheck {
    function aiAnomalyCheck(address account, uint256 amount) external view returns (uint256 anomalyScore, bool flagged);
}

contract AgentRegistry {
    address public constant AI_RISK_PRECOMPILE = 0x0000000000000000000000000000000000000B01;
    address public constant AI_ANOMALY_PRECOMPILE = 0x0000000000000000000000000000000000000B02;

    modifier onlyOwner() {
        if (msg.sender != owner) revert NotOwner();
        _;
    }
    
    address owner; 
    uint256 maxRiskLevel;
    uint256 maxAnomalyScore;
    uint256 maxCompositeScore;
    constructor(uint256 _maxRiskLevel, uint256 _maxAnomalyScore) {
        owner = msg.sender;
        maxRiskLevel = _maxRiskLevel;
        maxAnomalyScore = _maxAnomalyScore;
    }


    uint256 public constant INITIAL_TRUST_SCORE=50;
    struct Agent{
        address agent;
        uint256 riskScore;
        uint256 trustScore;
    }
    mapping(address=>Agent) public agents;

    event AgentReject(address indexed agent, uint32 riskScore, string reason);
    event AgentRegistered(address indexed agent,uint256 score, string agentCardURI);

    error NotOwner();
    error ZeroAddress();
    error AlreadyRegistered(address agent);
    error PrecompileFailed(address precompile);
    error InvalidWeights();


    uint256 public riskWeight = 60;
    uint256 public anomalyWeight = 40;

    function setWeights(uint256 _riskWeight, uint256 _anomalyWeight) external onlyOwner {
        if (_riskWeight + _anomalyWeight != 100) revert InvalidWeights();
        riskWeight = _riskWeight;
        anomalyWeight = _anomalyWeight;
    }


    function Register(Agent memory agent,string calldata agentCardURI)public{
        if (agent.agent == address(0)) revert ZeroAddress();
        if (agents[agent.agent].agent != address(0)) revert AlreadyRegistered(agent.agent);
        (uint256 score, uint256 level, uint256 anomalyScore, bool flagged) = fetchPrecompileSignals(agent.agent);
        uint256 compositeScore = ((score * riskWeight) + (anomalyScore * anomalyWeight)) / 100;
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
        agent.riskScore = compositeScore;
        agent.trustScore = INITIAL_TRUST_SCORE;
        agents[agent.agent] = agent;

        emit AgentRegistered(agent.agent,compositeScore, agentCardURI);
    }

    function getLatestAgentTrustScore(address agent) public view returns (uint256){
        return agents[agent].trustScore;
    } 

    function fetchPrecompileSignals(address account)
        public
        view
        returns (uint256 score, uint256 level, uint256 anomalyScore, bool flagged)
    {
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
