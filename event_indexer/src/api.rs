use std::sync::Arc;

use alloy::primitives::{Address, B256};
use axum::{
    Json, Router,
    extract::{Path, State},
    http::StatusCode,
    response::{IntoResponse, Response},
    routing::get,
};
use serde::Serialize;

use crate::store::models::{Agent, AuditRecordedEvent, Auditor, Repo, TxOpenedEvent};

/// Shared application state passed to Axum route handlers.
#[derive(Clone)]
pub struct AppState {
    pub repo: Arc<Repo>,
}

/// JSON error payload returned by API handlers.
#[derive(Serialize)]
struct ErrorBody {
    error: String,
}

/// Unified API error type mapped to HTTP status codes.
pub enum ApiError {
    BadRequest(String),
    NotFound(String),
    Internal(eyre::Report),
}

impl IntoResponse for ApiError {
    fn into_response(self) -> Response {
        let (status, message) = match self {
            Self::BadRequest(msg) => (StatusCode::BAD_REQUEST, msg),
            Self::NotFound(msg) => (StatusCode::NOT_FOUND, msg),
            Self::Internal(err) => {
                eprintln!("Internal server error: {err:?}");
                (
                    StatusCode::INTERNAL_SERVER_ERROR,
                    "internal server error".to_string(),
                )
            }
        };

        (status, Json(ErrorBody { error: message })).into_response()
    }
}

impl From<eyre::Report> for ApiError {
    fn from(err: eyre::Report) -> Self {
        Self::Internal(err)
    }
}

/// Health check response payload.
#[derive(Serialize)]
pub struct HealthResponse {
    pub status: &'static str,
}

/// Builds the Axum [`Router`] with all event-indexer endpoints.
pub fn router(state: AppState) -> Router {
    Router::new()
        .route("/health", get(health))
        .route("/agents", get(get_agents))
        .route("/agents/{address}", get(get_agent))
        .route("/auditors", get(get_auditors))
        .route("/tx/{tx_id}", get(get_tx_opened))
        .route("/tx/user/{address}", get(get_tx_opened_for))
        .route("/tx/{tx_id}/audits", get(get_audit_records))
        .with_state(state)
}

/// `GET /health` — Returns service liveness status.
pub async fn health() -> Json<HealthResponse> {
    Json(HealthResponse { status: "ok" })
}

/// `GET /agents` — Lists all indexed agents.
pub async fn get_agents(State(state): State<AppState>) -> Result<Json<Vec<Agent>>, ApiError> {
    let agents = state.repo.agent.get_agents().await?;
    Ok(Json(agents))
}

/// `GET /agents/{address}` — Fetches a single agent by its EVM address.
pub async fn get_agent(
    State(state): State<AppState>,
    Path(address): Path<String>,
) -> Result<Json<Agent>, ApiError> {
    let addr: Address = address
        .parse()
        .map_err(|_| ApiError::BadRequest(format!("invalid agent address: {address}")))?;

    let agent = state
        .repo
        .agent
        .get_agent(addr)
        .await?
        .ok_or_else(|| ApiError::NotFound(format!("agent not found: {addr}")))?;

    Ok(Json(agent))
}

pub async fn get_auditors(State(state): State<AppState>) -> Result<Json<Vec<Auditor>>, ApiError> {
    let auditors = state.repo.auditor.get_auditors().await?;
    Ok(Json(auditors))
}

/// `GET /tx/{tx_id}` — Fetches a `TxOpened` event by its `bytes32` transaction ID.
pub async fn get_tx_opened(
    State(state): State<AppState>,
    Path(tx_id): Path<String>,
) -> Result<Json<TxOpenedEvent>, ApiError> {
    let id: B256 = tx_id
        .parse()
        .map_err(|_| ApiError::BadRequest(format!("invalid tx_id: {tx_id}")))?;

    let event = state
        .repo
        .tx_opened
        .get_tx_opened(id)
        .await?
        .ok_or_else(|| ApiError::NotFound(format!("tx not found: {id}")))?;

    Ok(Json(event))
}

/// `GET /tx/user/{address}` — Fetches the latest `TxOpened` event for a user address.
pub async fn get_tx_opened_for(
    State(state): State<AppState>,
    Path(address): Path<String>,
) -> Result<Json<TxOpenedEvent>, ApiError> {
    let user: Address = address
        .parse()
        .map_err(|_| ApiError::BadRequest(format!("invalid user address: {address}")))?;

    let event = state
        .repo
        .tx_opened
        .get_tx_opened_for(user)
        .await?
        .ok_or_else(|| ApiError::NotFound(format!("no tx found for user: {user}")))?;

    Ok(Json(event))
}

/// `GET /tx/{tx_id}/audits` — Lists all `AuditRecorded` events for a `bytes32` transaction ID.
pub async fn get_audit_records(
    State(state): State<AppState>,
    Path(tx_id): Path<String>,
) -> Result<Json<Vec<AuditRecordedEvent>>, ApiError> {
    let id: B256 = tx_id
        .parse()
        .map_err(|_| ApiError::BadRequest(format!("invalid tx_id: {tx_id}")))?;

    let records = state.repo.audit_recorded.get_audit_records(id).await?;
    Ok(Json(records))
}
