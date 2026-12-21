use std::sync::Arc;

use alloy::primitives::Address;
mod api;
mod store;
mod watcher;

use api::AppState;
use eyre::{Ok, Result};
use redis::aio::MultiplexedConnection;
use store::{models::Repo, redis::RedisRepo};

async fn connect_redis() -> redis::RedisResult<MultiplexedConnection> {
    let client = redis::Client::open("redis://127.0.0.1:6380")?;
    client.get_multiplexed_async_connection().await
}

#[tokio::main]
async fn main() -> Result<()>{
    println!("Hello, world!");
    let rpc_url=std::env::var("RPC_URL")?;
    let agent_contract_addr:Address=std::env::var("AGENT_ADDRESS")?.parse()?;
    
    let con = connect_redis().await?;
    let repo = Arc::new(Repo::new(
        RedisRepo::new(con.clone()),
        RedisRepo::new(con.clone()),
        RedisRepo::new(con.clone()),
        RedisRepo::new(con),
    ));

    let state = AppState { repo };
    let bind_addr = std::env::var("BIND_ADDR").unwrap_or_else(|_| "0.0.0.0:3000".to_string());
    let listener = tokio::net::TcpListener::bind(&bind_addr).await?;
    println!("Listening on {bind_addr}");
    axum::serve(listener, api::router(state)).await?;

    Ok(())
}
