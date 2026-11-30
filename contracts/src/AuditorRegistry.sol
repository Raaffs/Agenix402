// SPDX-License-Identifier: MIT
pragma solidity ^0.8.20;

contract AuditorRegistry {
    uint8 public constant MODE_PREDICTION = 0;
    uint8 public constant MODE_BINARY_CONFIDENCE = 1;

    uint256 public constant DEFAULT_TRUST_SCORE = 50;
    uint256 public constant PREDICTION_TOLERANCE = 10;
    uint256 public constant BASE_SLASH = 10;
    uint256 public constant MAX_SLASH_PER_ROUND = 35;

    struct AuditorRecord {
        uint256 trustScore;
        bool active;
        string baseModel;
    }

    struct AuditSubmission {
        address auditor;
        uint256 score;
        bool approved;
        uint256 confidence;
    }

    address public owner;
    address public txChannel;

    mapping(address => AuditorRecord) public auditors;
    mapping(bytes32 => AuditSubmission[]) private txSubmissions;

    event AuditorRegistered(address indexed auditor, uint256 trustScore,string baseModel );
    event AuditorStatusUpdated(address indexed auditor, bool active);
    event TxChannelUpdated(address indexed newTxChannel);
    event AuditorSlashed(
        bytes32 indexed txId,
        address indexed auditor,
        uint256 oldScore,
        uint256 newScore,
        uint256 penalty
    );

    error NotOwner();
    error NotTxChannel();
    error AlreadyRegistered(address auditor);
    error AuditorNotFound(address auditor);
    error InvalidAuditData();
    error UnknownAuditMode(uint8 mode);

    constructor(address _txChannel) {
        owner = msg.sender;
        txChannel = _txChannel;
    }

    modifier onlyOwner() {
        if (msg.sender != owner) revert NotOwner();
        _;
    }

    modifier onlyTxChannel() {
        if (msg.sender != txChannel) revert NotTxChannel();
        _;
    }

    function setTxChannel(address _txChannel) external onlyOwner {
        txChannel = _txChannel;
        emit TxChannelUpdated(_txChannel);
    }

    function registerAuditor(string memory _baseModel) external {

        auditors[msg.sender] = AuditorRecord({
            trustScore: DEFAULT_TRUST_SCORE,
            active: true,
            baseModel: _baseModel
        });

        emit AuditorRegistered(msg.sender, DEFAULT_TRUST_SCORE,_baseModel);
    }


    function setAuditorActive(address auditor, bool active) external onlyOwner {
        AuditorRecord storage rec = auditors[auditor];
        rec.active = active;
        emit AuditorStatusUpdated(auditor, active);
    }

    function slashscore(
        bytes32 txId,
        address[] calldata auditorList,
        uint256[] calldata scores,
        uint8 mode
    ) external onlyTxChannel {
        uint256 n = auditorList.length;
        if (n == 0 || n != scores.length) revert InvalidAuditData();
        if (mode != MODE_PREDICTION && mode != MODE_BINARY_CONFIDENCE) {
            revert UnknownAuditMode(mode);
        }

        delete txSubmissions[txId];
        for (uint256 i = 0; i < n; i++) {
            txSubmissions[txId].push(AuditSubmission({
                auditor: auditorList[i],
                score: scores[i],
                approved: scores[i] >= 50,
                confidence: scores[i]
            }));
        }

        if (n < 2) return;

        if (mode == MODE_PREDICTION) {
            _evaluatePrediction(txId, auditorList, scores);
        } else {
            _evaluateBinaryConfidence(txId, auditorList, scores);
        }
    }

    function _evaluatePrediction(
        bytes32 txId,
        address[] calldata auditorList,
        uint256[] calldata scores
    ) internal {
        uint256 median = _median(scores);
        uint256 n = scores.length;

        for (uint256 i = 0; i < n; i++) {
            uint256 dev = scores[i] > median ? scores[i] - median : median - scores[i];
            if (dev <= PREDICTION_TOLERANCE) continue;

            uint256 excess = dev - PREDICTION_TOLERANCE;
            uint256 penalty = (BASE_SLASH * excess * excess) / (PREDICTION_TOLERANCE * PREDICTION_TOLERANCE);
            if (penalty == 0) penalty = 1;
            if (penalty > MAX_SLASH_PER_ROUND) penalty = MAX_SLASH_PER_ROUND;

            _applySlash(txId, auditorList[i], penalty);
        }
    }

    function _evaluateBinaryConfidence(
        bytes32 txId,
        address[] calldata auditorList,
        uint256[] calldata scores
    ) internal {
        uint256 n = scores.length;
        uint256 yesCount = 0;
        for (uint256 i = 0; i < n; i++) {
            if (scores[i] >= 50) yesCount++;
        }

        bool majorityYes = yesCount * 2 >= n;
        uint256 medianConf = _median(scores);

        for (uint256 i = 0; i < n; i++) {
            bool votedYes = scores[i] >= 50;
            uint256 penalty = 0;

            if (votedYes != majorityYes) {
                uint256 conf = scores[i] >= 50 ? scores[i] : (100 - scores[i]);
                penalty = BASE_SLASH + (BASE_SLASH * conf) / 100;
            } else {
                uint256 confDev = scores[i] > medianConf ? scores[i] - medianConf : medianConf - scores[i];
                if (confDev > 25) {
                    penalty = (BASE_SLASH * (confDev - 25)) / 50;
                }
            }

            if (penalty > MAX_SLASH_PER_ROUND) penalty = MAX_SLASH_PER_ROUND;
            if (penalty > 0) {
                _applySlash(txId, auditorList[i], penalty);
            }
        }
    }

    function _applySlash(bytes32 txId, address auditor, uint256 penalty) internal {
        AuditorRecord storage rec = auditors[auditor];

        uint256 oldScore = rec.trustScore;
        uint256 newScore = penalty >= oldScore ? 0 : oldScore - penalty;
        rec.trustScore = newScore;

        emit AuditorSlashed(txId, auditor, oldScore, newScore, penalty);
    }

    function _median(uint256[] calldata values) internal pure returns (uint256) {
        uint256 n = values.length;
        uint256[] memory sorted = new uint256[](n);
        for (uint256 i = 0; i < n; i++) sorted[i] = values[i];

        for (uint256 i = 0; i < n; i++) {
            for (uint256 j = i + 1; j < n; j++) {
                if (sorted[j] < sorted[i]) {
                    uint256 tmp = sorted[i];
                    sorted[i] = sorted[j];
                    sorted[j] = tmp;
                }
            }
        }

        if (n % 2 == 1) return sorted[n / 2];
        return (sorted[n / 2 - 1] + sorted[n / 2]) / 2;
    }

    function isActiveAuditor(address auditor) external view returns (bool) {
        return auditors[auditor].active;
    }

    function getTrustScore(address auditor) external view returns (uint256) {
        return auditors[auditor].trustScore;
    }

    function getTxSubmissions(bytes32 txId) external view returns (AuditSubmission[] memory) {
        return txSubmissions[txId];
    }
}