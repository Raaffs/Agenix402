use std::vec;

use alloy::primitives::{Address, B256, U256};
use async_trait::async_trait;

pub struct Auditor{
    address: Address,
    score: u64,
    base_model : String
}

pub struct Agent{
    address: Address,
    score: U256,
    uri: String,
    mldsa_pub_key_hash: u32,
    mldsa_signature_hash: u32
}

pub struct TxOpenedEvent{
    pub tx_id: B256,
    pub from: Address,
    pub agent: Address,
    pub input_hash: B256,
    pub mode: u8,
    pub expires_at: u64
}

pub struct AuditRecordedEvent{
    pub tx_id: B256,
    pub auditor: Address,
    pub score: U256,
    pub count: U256
}

#[async_trait]
pub trait AuditorRepo:Send + Sync {
    async fn get_auditors(&self)->eyre::Result<vec::Vec<Auditor>>;
    async fn add_auditor(&self, auditors: vec::Vec<Auditor>)-> eyre::Result<()>;
    async fn update_auditor_score(&self, address: Address, score: u64)-> eyre::Result<()>; 
}

#[async_trait]
pub trait  AgentRepo:Send+ Sync{
    async fn add_agent(&self, agent: Agent)->eyre::Result<()>;
}

#[async_trait]
pub trait TxOpenedEventRepo: Send + Sync {
    async fn add_tx_opened(&self, event: TxOpenedEvent) -> eyre::Result<()>;
    async fn get_tx_opened(&self, tx_id: B256) -> eyre::Result<Option<TxOpenedEvent>>;
    async fn get_tx_opened_for(&self, user: Address) -> eyre::Result<Option<TxOpenedEvent>>;
}

#[async_trait]
pub trait AuditRecordedRepo: Send + Sync {
    async fn add_audit_recorded(&self, event: AuditRecordedEvent) -> eyre::Result<()>;
    async fn get_audit_records(&self, tx_id: B256) -> eyre::Result<Vec<AuditRecordedEvent>>;
}