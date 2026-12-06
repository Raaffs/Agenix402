use std::{ops::Add, time::Duration};

use alloy::{
    primitives::{Address, address}, 
    providers::{Provider}, 
    rpc::types::{Filter, trace::filter}, 
    sol, sol_types::SolEvent
};

use tokio::time::sleep;
use eyre::Result;
use futures_util::StreamExt;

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
    contract_address: Address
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
                            decoded.agent, decoded.score, decoded.agentCardURI
                        );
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
