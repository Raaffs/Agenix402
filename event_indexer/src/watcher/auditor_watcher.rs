use std::sync::Arc;
use std::time::Duration;

use alloy::{
    primitives::Address, providers::Provider, rpc::types::Filter, sol, sol_types::SolEvent,
};

use eyre::Result;
use futures_util::StreamExt;
use tokio::time::sleep;

use crate::store::models::{Auditor, AuditorRepo};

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

pub async fn run<P: Provider + Clone>(p: P, contract: Address, auditor_repo:Arc<dyn AuditorRepo>) -> Result<()> {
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
                                let auditor=Auditor{
                                    address: decoded.auditor,
                                    score: decoded.trustScore.wrapping_to(),
                                    base_model: decoded.baseModel.clone()
                                };
                                let repo=Arc::clone(&auditor_repo);
                                tokio::spawn(async move{
                                    if let Err(e) = repo.add_auditor(vec![auditor]).await{
                                        eprint!("Failed to add auditor {e}")
                                    }
                                }); 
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

                                let repo = Arc::clone(&auditor_repo);
                                let auditor = decoded.auditor;
                                let new_score = decoded.newScore.to::<u64>();
                                tokio::spawn(async move {
                                    if let Err(e) = repo.update_auditor_score(auditor, new_score).await {
                                        eprintln!("Failed to update auditor score for {auditor:?}: {e}");
                                    }
                                });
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
