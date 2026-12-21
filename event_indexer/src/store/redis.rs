use std::collections::HashSet;

use alloy::primitives::{Address, B256};
use async_trait::async_trait;
use redis::{AsyncCommands, aio::MultiplexedConnection};

use super::models::{
    Agent, AgentRepo, AuditRecordedEvent, AuditRecordedRepo, Auditor, AuditorRepo, TxOpenedEvent,
    TxOpenedEventRepo,
};

const AUDITORS_KEY: &str = "auditors";
const AGENTS_KEY: &str = "agents";

fn auditor_key(address: &Address) -> String {
    format!("auditor:{address}")
}

fn agent_key(address: &Address) -> String {
    format!("agent:{address}")
}

fn tx_opened_key(tx_id: &B256) -> String {
    format!("tx_opened:{tx_id}")
}

fn tx_opened_for_key(user: &Address) -> String {
    format!("tx_opened_for:{user}")
}

fn audit_recorded_key(tx_id: &B256) -> String {
    format!("audit_recorded:{tx_id}")
}

pub struct RedisRepo {
    conn: MultiplexedConnection,
}

impl RedisRepo {
    pub fn new(conn: MultiplexedConnection) -> Self {
        Self { conn }
    }
}

#[async_trait]
impl AuditorRepo for RedisRepo {
    async fn get_auditors(&self) -> eyre::Result<Vec<Auditor>> {
        let mut conn = self.conn.clone();

        let addresses: HashSet<String> = conn.smembers(AUDITORS_KEY).await?;
        if addresses.is_empty() {
            return Ok(Vec::new());
        }

        let keys: Vec<String> = addresses.into_iter().collect();
        let values: Vec<Option<String>> = conn.mget(keys).await?;

        let mut auditors = Vec::with_capacity(values.len());
        for value in values.into_iter().flatten() {
            auditors.push(serde_json::from_str(&value)?);
        }
        Ok(auditors)
    }

    async fn add_auditor(&self, auditors: Vec<Auditor>) -> eyre::Result<()> {
        if auditors.is_empty() {
            return Ok(());
        }

        let mut conn = self.conn.clone();
        let mut pipe = redis::pipe();

        for auditor in &auditors {
            let key = auditor_key(&auditor.address);
            pipe.set(&key, serde_json::to_string(auditor)?)
                .ignore()
                .sadd(AUDITORS_KEY, &key)
                .ignore();
        }
        
        pipe.query_async::<()>(&mut conn).await?;
        Ok(())
    }

    async fn update_auditor_score(&self, address: Address, score: u64) -> eyre::Result<()> {
        let mut conn = self.conn.clone();
        let key = auditor_key(&address);

        let existing: Option<String> = conn.get(&key).await?;
        let mut auditor = match existing {
            Some(value) => serde_json::from_str::<Auditor>(&value)?,
            None => Auditor {
                address,
                score,
                base_model: String::new(),
            },
        };
        auditor.score = score;

        let mut pipe = redis::pipe();
        pipe.set(&key, serde_json::to_string(&auditor)?)
            .ignore()
            .sadd(AUDITORS_KEY, &key)
            .ignore();
        pipe.query_async::<()>(&mut conn).await?;

        Ok(())
    }
}

#[async_trait]
impl AgentRepo for RedisRepo {
    async fn add_agent(&self, agent: Agent) -> eyre::Result<()> {
        let mut conn = self.conn.clone();
        let key = agent_key(&agent.address);

        let mut pipe = redis::pipe();
        pipe.set(&key, serde_json::to_string(&agent)?)
            .ignore()
            .sadd(AGENTS_KEY, &key)
            .ignore();
        pipe.query_async::<()>(&mut conn).await?;

        Ok(())
    }

    async fn get_agents(&self) -> eyre::Result<Vec<Agent>> {
        let mut conn = self.conn.clone();

        let keys: HashSet<String> = conn.smembers(AGENTS_KEY).await?;
        if keys.is_empty() {
            return Ok(Vec::new());
        }

        let keys: Vec<String> = keys.into_iter().collect();
        let values: Vec<Option<String>> = conn.mget(keys).await?;

        let mut agents = Vec::with_capacity(values.len());
        for value in values.into_iter().flatten() {
            agents.push(serde_json::from_str(&value)?);
        }
        Ok(agents)
    }

    async fn get_agent(&self, address: Address) -> eyre::Result<Option<Agent>> {
        let mut conn = self.conn.clone();
        let value: Option<String> = conn.get(agent_key(&address)).await?;

        match value {
            Some(value) => Ok(Some(serde_json::from_str(&value)?)),
            None => Ok(None),
        }
    }
}

#[async_trait]
impl TxOpenedEventRepo for RedisRepo {
    async fn add_tx_opened(&self, event: TxOpenedEvent) -> eyre::Result<()> {
        let mut conn = self.conn.clone();
        let tx_key = tx_opened_key(&event.tx_id);

        let mut pipe = redis::pipe();
        pipe.set(&tx_key, serde_json::to_string(&event)?)
            .ignore()
            .set(tx_opened_for_key(&event.from), &tx_key)
            .ignore();
        pipe.query_async::<()>(&mut conn).await?;

        Ok(())
    }

    async fn get_tx_opened(&self, tx_id: B256) -> eyre::Result<Option<TxOpenedEvent>> {
        let mut conn = self.conn.clone();
        let value: Option<String> = conn.get(tx_opened_key(&tx_id)).await?;

        match value {
            Some(value) => Ok(Some(serde_json::from_str(&value)?)),
            None => Ok(None),
        }
    }

    async fn get_tx_opened_for(&self, user: Address) -> eyre::Result<Option<TxOpenedEvent>> {
        let mut conn = self.conn.clone();

        let tx_key: Option<String> = conn.get(tx_opened_for_key(&user)).await?;
        let Some(tx_key) = tx_key else {
            return Ok(None);
        };

        let value: Option<String> = conn.get(tx_key).await?;
        match value {
            Some(value) => Ok(Some(serde_json::from_str(&value)?)),
            None => Ok(None),
        }
    }
}

#[async_trait]
impl AuditRecordedRepo for RedisRepo {
    async fn add_audit_recorded(&self, event: AuditRecordedEvent) -> eyre::Result<()> {
        let mut conn = self.conn.clone();
        let _: usize = conn
            .rpush(
                audit_recorded_key(&event.tx_id),
                serde_json::to_string(&event)?,
            )
            .await?;
        Ok(())
    }

    async fn get_audit_records(&self, tx_id: B256) -> eyre::Result<Vec<AuditRecordedEvent>> {
        let mut conn = self.conn.clone();

        let values: Vec<String> = conn.lrange(audit_recorded_key(&tx_id), 0, -1).await?;
        let mut records = Vec::with_capacity(values.len());
        for value in values {
            records.push(serde_json::from_str(&value)?);
        }
        Ok(records)
    }
}
