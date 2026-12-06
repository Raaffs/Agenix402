use alloy::{
    primitives::{Address, address},
    sol,
    sol_types::SolEvent,
    rpc::types::Filter
};
mod watcher;
use eyre::{Ok, Result};
use std::{ops::Add, time::Duration};


#[tokio::main]
async fn main() -> Result<()>{
    println!("Hello, world!");
    let rpc_url=std::env::var("RPC_URL")?;
    let agent_contract_addr:Address=std::env::var("AGENT_ADDRESS")?.parse()?;

    Ok(())
}
