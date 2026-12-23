use std::sync::Arc;

use alloy::{primitives::Address, providers::{DynProvider, ProviderBuilder}};
mod api;
mod store;
mod watcher;

use api::AppState;
use eyre::{Ok, Result};
use redis::aio::MultiplexedConnection;
use store::{models::Repo, redis::RedisRepo};

use crate::{
    store::models::{AgentRepo, AuditRecordedRepo, AuditorRepo, TxOpenedEventRepo},
    watcher::{agent_watcher, auditor_watcher, tx_watcher},
};

async fn connect_redis() -> redis::RedisResult<MultiplexedConnection> {
    let client = redis::Client::open("redis://127.0.0.1:6380")?;
    client.get_multiplexed_async_connection().await
}

fn spawn_watchers(
    repo: Arc<Repo>,
    rpc_provider: DynProvider,
    agent_contract_addr: Address,
    auditor_contract_addr: Address,
    tx_contract_addr: Address,
) {
    let agent_repo = Arc::clone(&repo.agent);
    let agent_provider = rpc_provider.clone();
    tokio::spawn(async move {
        if let Err(e) = agent_watcher::run(agent_provider, agent_contract_addr, agent_repo).await {
            eprintln!("agent_watcher failed: {e}");
        }
    });

    let auditor_repo = Arc::clone(&repo.auditor);
    let auditor_provider = rpc_provider.clone();
    tokio::spawn(async move {
        if let Err(e) =
            auditor_watcher::run(auditor_provider, auditor_contract_addr, auditor_repo).await
        {
            eprintln!("auditor_watcher failed: {e}");
        }
    });

    let tx_opened_repo = Arc::clone(&repo.tx_opened);
    let audit_recorded_repo = Arc::clone(&repo.audit_recorded);
    tokio::spawn(async move {
        if let Err(e) = tx_watcher::run(
            rpc_provider,
            tx_contract_addr,
            tx_opened_repo,
            audit_recorded_repo,
        )
        .await
        {
            eprintln!("tx_watcher failed: {e}");
        }
    });
}

#[tokio::main]
async fn main() -> Result<()> {
    let agent_contract_addr: Address = std::env::var("AGENT_ADDRESS")?.parse()?;
    let auditor_contract_addr: Address = std::env::var("AUDITOR_ADDRESS")?.parse()?;
    let tx_contract_addr: Address = std::env::var("TX_ADDRESS")?.parse()?;
    let rpc_url = std::env::var("RPC_URL")?.parse()?;
    let rpc_provider = DynProvider::new(ProviderBuilder::new().connect_http(rpc_url));

    let conn = connect_redis().await?;

    let redis_repo=Arc::new(RedisRepo::new(conn));

    let repo = Arc::new(Repo::new(
        Arc::clone(&redis_repo) as Arc<dyn AgentRepo>,
        Arc::clone(&redis_repo) as Arc<dyn AuditorRepo>,
        Arc::clone(&redis_repo) as Arc<dyn TxOpenedEventRepo>,
        Arc::clone(&redis_repo) as Arc<dyn AuditRecordedRepo>,
    ));



    spawn_watchers(
        Arc::clone(&repo),
        rpc_provider,
        agent_contract_addr,
        auditor_contract_addr,
        tx_contract_addr,
    );

    let state = AppState { repo };
    let bind_addr = std::env::var("BIND_ADDR").unwrap_or_else(|_| "0.0.0.0:3000".to_string());
    let listener = tokio::net::TcpListener::bind(&bind_addr).await?;
    println!("Listening on {bind_addr}");
    axum::serve(listener, api::router(state)).await?;

    Ok(())
}
