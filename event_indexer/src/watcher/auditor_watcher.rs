use std::time::Duration;

use alloy::{
    primitives::Address, providers::Provider, rpc::types::Filter, sol, sol_types::SolEvent,
};

use eyre::Result;
use futures_util::StreamExt;
use tokio::time::sleep;

sol! {
    event AuditorRegistered(address indexed auditor, uint256 trustScore,string baseModel );
    event AuditorStatusUpdated(address indexed auditor, bool active);
    event AuditorSlashed(
        bytes32 indexed txId,
        address indexed auditor,
        uint256 oldScore,
        uint256 newScore,
        uint256 penalty
    );

}

pub async fn run<P: Provider + Clone>(p: P, contract: Address) -> Result<()> {
    let filter = Filter::new().address(contract);
    loop {
        match p.subscribe_logs(&filter).await {
            Ok(res) => {
                let mut stream = res.into_stream();
                while let Some(log) = stream.next().await {
                    match log.topic0() {
                        Some(&AuditorRegistered::SIGNATURE_HASH) => {
                            if let Ok(decoded) = AuditorRegistered::decode_log(&log.inner) {
                                println!(
                                    "[AuditorRegistered] auditor={:?} score={} baseModel={}",
                                    decoded.auditor, decoded.trustScore, decoded.baseModel
                                );
                            }
                        }
                        Some(&AuditorStatusUpdated::SIGNATURE_HASH) => {
                            if let Ok(decoded) = AuditorStatusUpdated::decode_log(&log.inner) {
                                println!(
                                    "[AuditorStatusUpdated] auditor={:?} active={}",
                                    decoded.auditor, decoded.active
                                );
                            }
                        }
                        Some(&AuditorSlashed::SIGNATURE_HASH) => {
                            if let Ok(decoded) = AuditorSlashed::decode_log(&log.inner) {
                                println!(
                                    "[AuditorSlashed] txId={:?} auditor={:?} oldScore={} newScore={} penalty={}",
                                    decoded.txId,
                                    decoded.auditor,
                                    decoded.oldScore,
                                    decoded.newScore,
                                    decoded.penalty
                                );
                            }
                        }
                        None => {}
                        _=>{}
                    }
                }
            }
            Err(e) => {}
        }
        sleep(Duration::from_secs(4)).await;
    }
}
