use std::{ sync::Arc, time::Duration};

use alloy::{
    primitives::{Address}, 
    providers::{Provider}, 
    rpc::types::{Filter}, 
    sol, sol_types::SolEvent
};

use tokio::time::sleep;
use eyre::Result;
use futures_util::StreamExt;

use crate::store::models::{Agent, AgentRepo};

sol! {  
    event AgentRegistered(
        address indexed agent,
        uint256 score,
        string agentCardURI,
        bytes32 indexed mldsaPubKeyHash,
        bytes32 mldsaSigHash
    );
}

pub async fn run<P:Provider + Clone>(
    provider:P,
    contract_address: Address,
    agent_repo : Arc<dyn AgentRepo>
)->Result<()>{
    let filter=Filter::new().address(contract_address);
    loop{
        match provider
        .subscribe_logs(&filter)
        .await{
            Ok(res)=>{
                let mut stream=res.into_stream();
                while let Some(log) = stream.next().await{
                    if let Ok(decoded)=AgentRegistered::decode_log(&log.inner){
                        println!(
                            "agent={:?} score={} uri={}",
                            decoded.agent, decoded.score, decoded.agentCardURI, 
                        );
                        let agent=Agent{
                            address: decoded.agent,
                            score: decoded.score,
                            uri: decoded.agentCardURI.clone(),
                            mldsa_pub_key_hash: decoded.mldsaPubKeyHash,
                            mldsa_signature_hash: decoded.mldsaPubKeyHash
                        };
                        let repo=Arc::clone(&agent_repo);
                        tokio::spawn(async move{
                            if let Err(e)=repo.add_agent(agent).await{
                                eprint!("Failed to add agent {e}")
                            }
                        });
                    }
                }
            }

            Err(e)=>{
                eprintln!("Subscribe failed: {e}; retrying...");
            }
        }
        sleep(Duration::from_secs(2)).await;
    }
}
