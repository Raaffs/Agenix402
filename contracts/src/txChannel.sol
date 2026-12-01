// SPDX-License-Identifier: MIT
pragma solidity ^0.8.20;

interface IAuditorRegistry {
    function isActiveAuditor(address auditor) external view returns (bool);
    function slashscore(
        bytes32 txId,
        address[] calldata auditorList,
        uint256[] calldata scores,
        uint8 mode
    ) external;
}

interface  IAgentRegistry {
    function slashtrustscore(address agentAddr) external;
}


contract TxChannel {
    uint256 public constant WINDOW = 10 minutes;

    IAuditorRegistry public immutable auditorSlash;
    IAgentRegistry public immutable agentSlash;

    uint256 public immutable requiredAuditors;
    uint256 public nonce;

    struct TxState {
        address from;
        address agent;
        bytes32 inputHash;
        uint8 mode;
        uint64 expiresAt;
        bool finalized;
        address[] auditors;
        uint256[] scores;
    }

    mapping(bytes32 => TxState) private txStates;
    mapping(bytes32 => mapping(address => bool)) public hasAudited;

    event TxOpened(
        bytes32 indexed txId,
        address indexed from,
        address indexed agent,
        bytes32 inputHash,
        uint8 mode,
        uint64 expiresAt
    );
    event AuditRecorded(bytes32 indexed txId, address indexed auditor, uint256 score, uint256 count);
    event TxFinalized(bytes32 indexed txId, address indexed agent, uint8 mode);

    error ZeroAddress();
    error InvalidRequiredAuditors();
    error TxAlreadyExists(bytes32 txId);
    error TxNotFound(bytes32 txId);
    error TxExpired(bytes32 txId);
    error TxAlreadyFinalized(bytes32 txId);
    error NotActiveAuditor(address auditor);
    error AlreadyAudited(bytes32 txId, address auditor);

    constructor(address _auditorRegistry, address _agentRegistry, uint256 _requiredAuditors) {
        if (_auditorRegistry == address(0) || _agentRegistry==address(0)) revert ZeroAddress();
        if (_requiredAuditors == 0) revert InvalidRequiredAuditors();
        auditorSlash = IAuditorRegistry(_auditorRegistry);
        agentSlash=IAgentRegistry(_agentRegistry);
        requiredAuditors = _requiredAuditors;
    }

    function openTx(
        address agent,
        bytes32 inputHash,
        uint8 mode
    ) external returns (bytes32 txId) {
        if (agent == address(0)) revert ZeroAddress();

        uint256 currentNonce = ++nonce;
        txId = keccak256(
            abi.encodePacked(msg.sender, agent, inputHash, mode, block.chainid, address(this), currentNonce)
        );

        TxState storage st = txStates[txId];
        if (st.expiresAt != 0) revert TxAlreadyExists(txId);

        uint64 exp = uint64(block.timestamp + WINDOW);
        st.from = msg.sender;
        st.agent = agent;
        st.inputHash = inputHash;
        st.mode = mode;
        st.expiresAt = exp;

        emit TxOpened(txId, msg.sender, agent, inputHash, mode, exp);
    }

    function audit(bytes32 txId, uint256 score) external {
        if (!auditorSlash.isActiveAuditor(msg.sender)) revert NotActiveAuditor(msg.sender);

        TxState storage st = txStates[txId];
        if (st.expiresAt == 0) revert TxNotFound(txId);
        if (st.finalized) revert TxAlreadyFinalized(txId);
        if (block.timestamp > st.expiresAt) revert TxExpired(txId);
        if (hasAudited[txId][msg.sender]) revert AlreadyAudited(txId, msg.sender);

        hasAudited[txId][msg.sender] = true;
        st.auditors.push(msg.sender);
        st.scores.push(score);

        emit AuditRecorded(txId, msg.sender, score, st.auditors.length);

        if (st.auditors.length >= requiredAuditors) {
            st.finalized = true;
            agentSlash.slashtrustscore(txStates[txId].agent);
            auditorSlash.slashscore(txId, st.auditors, st.scores, st.mode);
            emit TxFinalized(txId, st.agent, st.mode);
            _onTxCompleted(txId, st.from, st.agent, st.inputHash, st.mode, st.scores);
        }
    }

    function _onTxCompleted(
        bytes32 txId,
        address from,
        address agent,
        bytes32 inputHash,
        uint8 mode,
        uint256[] memory scores
    ) internal virtual {
        // Hook for agent / client settlement or reputation updates
        txId;
        from;
        agent;
        inputHash;
        mode;
        scores;
    }

    function getTxSummary(bytes32 txId)
        external
        view
        returns (
            address from,
            address agent,
            bytes32 inputHash,
            uint8 mode,
            uint64 expiresAt,
            bool finalized,
            uint256 auditCount
        )
    {
        TxState storage st = txStates[txId];
        return (
            st.from,
            st.agent,
            st.inputHash,
            st.mode,
            st.expiresAt,
            st.finalized,
            st.auditors.length
        );
    }

    function getTxAudits(bytes32 txId)
        external
        view
        returns (address[] memory auditorsList, uint256[] memory scoresList)
    {
        TxState storage st = txStates[txId];
        return (st.auditors, st.scores);
    }
}