use alloy::{
    primitives::Address
};

#[derive(Debug, Clone)]
pub struct Watcher{
    pub agent_contract: Address,
    pub auditor_contract: Address,
    pub tx_contract: Address,
}