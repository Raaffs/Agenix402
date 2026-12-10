use alloy::{
    primitives::{Address}
};
mod watcher;
use eyre::{Ok, Result};
mod store;
use axum::{
    
};

#[derive(Clone)]
pub struct AppState{

} 


#[tokio::main]
async fn main() -> Result<()>{
    println!("Hello, world!");
    let rpc_url=std::env::var("RPC_URL")?;
    let agent_contract_addr:Address=std::env::var("AGENT_ADDRESS")?.parse()?;

    Ok(())
}
