use std::vec;

use alloy::primitives::{Address, B256, FixedBytes, U256, fixed_bytes};
use async_trait::async_trait;
use serde::{Deserialize, Serialize};

#[derive(Debug, Clone, Serialize, Deserialize)]
pub struct Auditor{
    pub address: Address,
    pub score: u64,
    pub base_model : String
}

#[derive(Debug, Clone, Serialize, Deserialize)]
pub struct Agent{
    pub address: Address,
    pub score: U256,
    pub uri: String,
    pub mldsa_pub_key_hash: FixedBytes<32>,
    pub mldsa_signature_hash: FixedBytes<32>
}

#[derive(Debug, Clone, Serialize, Deserialize)]
pub struct TxOpenedEvent{
    pub tx_id: B256,
    pub from: Address,
    pub agent: Address,
    pub input_hash: B256,
    pub mode: u8,
    pub expires_at: u64
}

#[derive(Debug, Clone, Serialize, Deserialize)]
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
    async fn get_agents(&self) -> eyre::Result<Vec<Agent>>;
    async fn get_agent(&self, address: Address) -> eyre::Result<Option<Agent>>;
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

pub struct Repo{
    pub agent: Box<dyn AgentRepo>,
    pub auditor: Box<dyn AuditorRepo>,
    pub tx_opened: Box<dyn TxOpenedEventRepo>,
    pub audit_recorded: Box<dyn AuditRecordedRepo>,
}

impl Repo{
    pub fn new(
        agent: impl AgentRepo +'static,
        auditor: impl AuditorRepo +'static,
        tx_open: impl TxOpenedEventRepo +'static,
        audit_record: impl AuditRecordedRepo + 'static,
    )->Self{
        Self{
            agent: Box::new(agent),
            auditor: Box::new(auditor),
            tx_opened: Box::new(tx_open),
            audit_recorded: Box::new(audit_record),
        }
    }
}