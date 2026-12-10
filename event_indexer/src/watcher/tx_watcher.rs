use std::time::Duration;

use alloy::{
    primitives::Address, providers::Provider, rpc::types::Filter, sol, sol_types::SolEvent,
};

use eyre::Result;
use futures_util::StreamExt;
use tokio::time::sleep;

use crate::store::models::{AuditRecordedEvent, TxOpenedEvent};

sol! {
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
}

impl From<TxOpened> for TxOpenedEvent {
    fn from(event: TxOpened) -> Self {
        Self {
            tx_id: event.txId,
            from: event.from,
            agent: event.agent,
            input_hash: event.inputHash,
            mode: event.mode,
            expires_at: event.expiresAt,
        }
    }
}

impl From<AuditRecorded> for AuditRecordedEvent {
    fn from(event: AuditRecorded) -> Self {
        Self {
            tx_id: event.txId,
            auditor: event.auditor,
            score: event.score,
            count: event.count,
        }
    }
}

pub async fn run<P: Provider + Clone>(p: P, contract: Address) -> Result<()> {
    let filter = Filter::new().address(contract);
    loop {
        match p.subscribe_logs(&filter).await {
            Ok(res) => {
                let mut stream = res.into_stream();
                while let Some(log) = stream.next().await {
                    match log.topic0() {
                        Some(&TxOpened::SIGNATURE_HASH) => {
                            if let Ok(decoded) = TxOpened::decode_log(&log.inner) {
                                println!(
                                    "[TxOpened] txId={:?} from={:?} agent={:?} inputHash={:?} mode={} expiresAt={}",
                                    decoded.txId,
                                    decoded.from,
                                    decoded.agent,
                                    decoded.inputHash,
                                    decoded.mode,
                                    decoded.expiresAt
                                );
                            }
                        }
                        Some(&AuditRecorded::SIGNATURE_HASH) => {
                            if let Ok(decoded) = AuditRecorded::decode_log(&log.inner) {
                                println!(
                                    "[AuditRecorded] txId={:?} auditor={:?} score={} count={}",
                                    decoded.txId, decoded.auditor, decoded.score, decoded.count
                                );
                            }
                        }
                        Some(&TxFinalized::SIGNATURE_HASH) => {
                            if let Ok(decoded) = TxFinalized::decode_log(&log.inner) {
                                println!(
                                    "[TxFinalized] txId={:?} agent={:?} mode={}",
                                    decoded.txId, decoded.agent, decoded.mode
                                );
                            }
                        }
                        _ => {}
                    }
                }
            }
            Err(_e) => {}
        }
    }
    Ok(())
}
