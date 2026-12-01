import { useCallback, useEffect, useMemo, useState } from 'react';
import { Contract, JsonRpcProvider } from 'ethers';
import { AGENT_REGISTRY_ABI, CONTRACTS, QOREDIANA_TESTNET } from '../config/contracts';
import { DataTable, type ColumnDef } from '../components/DataTable';
import { RegisterAgentButton } from '../components/RegisterAgentModal';

export interface RegisteredAgentRow {
  agent: string;
  agentCardURI: string;
  compositeScore: string;
  latestTrustScore: string;
  pubKeyHash: string;
  sigHash: string;
  txHash: string;
}

const BLOCK_CHUNK_SIZE = 500;
const CONCURRENCY = 6;
// Keep lookback modest (e.g. 20_000 blocks) so initial load stays fast on testnets
const MAX_LOOKBACK_BLOCKS = 20_000;

const shorten = (value: string, chars = 6) =>
  value.length > chars * 2 + 2 ? `${value.slice(0, chars + 2)}...${value.slice(-chars)}` : value;

function extractLowestHeight(err: any): number | null {
  const msg = String(
    err?.shortMessage ?? err?.info?.error?.message ?? err?.message ?? ''
  );
  const match = msg.match(/lowest height is\s+(\d+)/i);
  if (match) {
    return Number(match[1]);
  }
  return null;
}

function isPrunedBlockError(err: any): boolean {
  const msg = String(
    err?.shortMessage ?? err?.info?.error?.message ?? err?.message ?? ''
  ).toLowerCase();
  return (
    msg.includes('not available') ||
    msg.includes('lowest height') ||
    msg.includes('pruned')
  );
}

async function resolveStartBlock(
  provider: JsonRpcProvider,
  latestBlock: number,
): Promise<number> {
  let candidate = Math.max(0, latestBlock - MAX_LOOKBACK_BLOCKS);
  const step = 5_000;
  let guard = 0;

  while (candidate < latestBlock && guard < 100) {
    guard += 1;
    try {
      const block = await provider.getBlock(candidate);
      if (block) {
        return candidate;
      }
      candidate = Math.min(latestBlock, candidate + step);
    } catch (err) {
      const lowest = extractLowestHeight(err);
      if (lowest !== null) {
        return Math.min(latestBlock, Math.max(candidate, lowest));
      }
      if (!isPrunedBlockError(err)) {
        throw err;
      }
      candidate = Math.min(latestBlock, candidate + step);
    }
  }

  return Math.max(0, latestBlock - Math.min(MAX_LOOKBACK_BLOCKS, 2_000));
}

async function queryEventsInChunks(
  registry: Contract,
  provider: JsonRpcProvider,
  filter: any,
) {
  const latestBlock = await provider.getBlockNumber();
  const startBlock = await resolveStartBlock(provider, latestBlock);

  const ranges: Array<{ from: number; to: number }> = [];
  for (let from = startBlock; from <= latestBlock; from += BLOCK_CHUNK_SIZE) {
    const to = Math.min(from + BLOCK_CHUNK_SIZE - 1, latestBlock);
    ranges.push({ from, to });
  }

  const allEvents: any[] = [];
  for (let i = 0; i < ranges.length; i += CONCURRENCY) {
    const batch = ranges.slice(i, i + CONCURRENCY);
    const chunkResults = await Promise.all(
      batch.map(async ({ from, to }) => {
        try {
          return await registry.queryFilter(filter, from, to);
        } catch (err) {
          if (isPrunedBlockError(err)) {
            return [];
          }
          throw err;
        }
      }),
    );
    for (const evs of chunkResults) {
      allEvents.push(...evs);
    }
  }

  return allEvents;
}

interface AgentPageProps {
  walletAddress: string | null;
  onConnect: (address: string) => void;
  onRegisterActionReady: (action: React.ReactNode) => void;
}

export function AgentPage({ walletAddress, onConnect, onRegisterActionReady }: AgentPageProps) {
  const [agents, setAgents] = useState<RegisteredAgentRow[]>([]);
  const [isLoading, setIsLoading] = useState<boolean>(true);
  const [fetchError, setFetchError] = useState<string | null>(null);

  const fetchRegisteredAgents = useCallback(async () => {
    setIsLoading(true);
    setFetchError(null);

    try {
      const rpcProvider = new JsonRpcProvider(QOREDIANA_TESTNET.rpcUrl);
      const registry = new Contract(CONTRACTS.AgentRegistry, AGENT_REGISTRY_ABI, rpcProvider);

      const filter = registry.filters.AgentRegistered();
      const events = await queryEventsInChunks(registry, rpcProvider, filter);

      const latestEventByAgent = new Map<string, any>();
      for (const ev of events) {
        if ('args' in ev && ev.args) {
          latestEventByAgent.set(ev.args.agent.toLowerCase(), ev);
        }
      }

      const rows: RegisteredAgentRow[] = await Promise.all(
        Array.from(latestEventByAgent.values()).map(async (ev) => {
          const agentAddr: string = ev.args.agent;
          const rawEventScore = ev.args.score ?? ev.args.compositeScore ?? 0n;
          const pubKeyHash: string = ev.args.mldsaPubKeyHash ?? ev.args.pubKeyHash ?? '';
          const sigHash: string = ev.args.mldsaSigHash ?? ev.args.sigHash ?? '';
          let latestScore = rawEventScore.toString();

          try {
            const onChainScore: bigint = await registry.getLatestAgentTrustScore(agentAddr);
            latestScore = onChainScore.toString();
          } catch {
            // Fallback to event score if view call reverts
          }

          return {
            agent: agentAddr,
            agentCardURI: ev.args.agentCardURI,
            compositeScore: rawEventScore.toString(),
            latestTrustScore: latestScore,
            pubKeyHash,
            sigHash,
            txHash: ev.transactionHash,
          };
        })
      );

      setAgents(rows.reverse());
    } catch (err: any) {
      setFetchError(err?.message || 'Failed to fetch registered agents.');
    } finally {
      setIsLoading(false);
    }
  }, []);

  useEffect(() => {
    fetchRegisteredAgents();
  }, [fetchRegisteredAgents]);

  useEffect(() => {
    onRegisterActionReady(
      <RegisterAgentButton
        connectedAddress={walletAddress}
        onConnect={onConnect}
        onRegistered={fetchRegisteredAgents}
      />
    );
    return () => onRegisterActionReady(null);
  }, [walletAddress, onConnect, fetchRegisteredAgents, onRegisterActionReady]);

  const columns: ColumnDef<RegisteredAgentRow>[] = useMemo(
    () => [
      {
        key: 'agent',
        header: 'Agent Address',
        render: (row) => (
          <code className="mono-badge" title={row.agent}>
            {shorten(row.agent)}
          </code>
        ),
      },
      {
        key: 'agentCardURI',
        header: 'Agent Card URI',
        render: (row) => (
          <a
            href={
              row.agentCardURI.startsWith('ipfs://')
                ? `https://ipfs.io/ipfs/${row.agentCardURI.slice(7)}`
                : row.agentCardURI
            }
            target="_blank"
            rel="noreferrer"
            className="uri-link"
          >
            {row.agentCardURI}
          </a>
        ),
      },
      {
        key: 'latestTrustScore',
        header: 'Latest Trust Score',
        align: 'right',
        render: (row) => <span className="score-pill">{row.latestTrustScore}</span>,
      },
      {
        key: 'pubKeyHash',
        header: 'ML-DSA PubKey Hash',
        render: (row) => (
          <code className="muted-code" title={row.pubKeyHash}>
            {shorten(row.pubKeyHash, 5)}
          </code>
        ),
      },
      {
        key: 'sigHash',
        header: 'Signature Hash',
        render: (row) => (
          <code className="muted-code" title={row.sigHash}>
            {shorten(row.sigHash, 5)}
          </code>
        ),
      },
    ],
    []
  );

  return (
    <section className="card">
      <div className="card-header">
        <div>
          <h2>Registered Agents ({agents.length})</h2>
          <p className="section-subtitle">Agents registered on AgentRegistry, loaded from on-chain events.</p>
        </div>
        <button className="btn-secondary btn-sm" onClick={fetchRegisteredAgents} disabled={isLoading}>
          Refresh
        </button>
      </div>

      {fetchError && <div className="alert alert-error">{fetchError}</div>}

      <DataTable
        columns={columns}
        data={agents}
        rowKey={(row) => `${row.agent}-${row.txHash}`}
        isLoading={isLoading}
        emptyTitle="No agents registered yet"
        emptyDescription="Click Register Agent above to sign with QoreX and add the first agent."
      />
    </section>
  );
}
