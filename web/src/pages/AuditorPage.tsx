import { useCallback, useEffect, useMemo, useState } from 'react';
import { Contract, JsonRpcProvider } from 'ethers';
import { AUDITOR_REGISTRY_ABI, CONTRACTS, QOREDIANA_TESTNET } from '../config/contracts';
import { DataTable, type ColumnDef } from '../components/DataTable';

export interface RegisteredAuditorRow {
  auditor: string;
  baseModel: string;
  registeredTrustScore: string;
  latestTrustScore: string;
  txHash: string;
}

const BLOCK_CHUNK_SIZE = 500;
const CONCURRENCY = 6;
// Keep lookback modest (e.g. 20_000 blocks) so initial load stays fast on testnets
const MAX_LOOKBACK_BLOCKS = 20_000;

const shorten = (value: string, chars = 6) =>
  value.length > chars * 2 + 2 ? `${value.slice(0, chars + 2)}...${value.slice(-chars)}` : value;

function extractLowestHeight(err: unknown): number | null {
  const e = err as any;
  const msg = String(e?.shortMessage ?? e?.info?.error?.message ?? e?.message ?? '');
  const match = msg.match(/lowest height is\s+(\d+)/i);
  if (match) {
    return Number(match[1]);
  }
  return null;
}

function isPrunedBlockError(err: unknown): boolean {
  const e = err as any;
  const msg = String(e?.shortMessage ?? e?.info?.error?.message ?? e?.message ?? '').toLowerCase();
  return msg.includes('not available') || msg.includes('lowest height') || msg.includes('pruned');
}

async function resolveStartBlock(provider: JsonRpcProvider, latestBlock: number): Promise<number> {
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

async function queryEventsInChunks(registry: Contract, provider: JsonRpcProvider, filter: any) {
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

export function AuditorPage() {
  const [auditors, setAuditors] = useState<RegisteredAuditorRow[]>([]);
  const [isLoading, setIsLoading] = useState<boolean>(true);
  const [fetchError, setFetchError] = useState<string | null>(null);

  const fetchRegisteredAuditors = useCallback(async () => {
    setIsLoading(true);
    setFetchError(null);

    try {
      const rpcProvider = new JsonRpcProvider(QOREDIANA_TESTNET.rpcUrl);
      const registry = new Contract(CONTRACTS.AuditorRegistry, AUDITOR_REGISTRY_ABI, rpcProvider);

      const filter = registry.filters.AuditorRegistered();
      const events = await queryEventsInChunks(registry, rpcProvider, filter);

      const latestEventByAuditor = new Map<string, any>();
      for (const ev of events) {
        if ('args' in ev && ev.args) {
          latestEventByAuditor.set(String(ev.args.auditor).toLowerCase(), ev);
        }
      }

      const rows: RegisteredAuditorRow[] = await Promise.all(
        Array.from(latestEventByAuditor.values()).map(async (ev) => {
          const auditorAddr: string = ev.args.auditor;
          const registeredTrustScore = (ev.args.trustScore ?? 0n).toString();
          let latestTrustScore = registeredTrustScore;

          try {
            const onChainScore: bigint = await registry.getTrustScore(auditorAddr);
            latestTrustScore = onChainScore.toString();
          } catch {
            // Fallback to event trust score if view call reverts
          }

          return {
            auditor: auditorAddr,
            baseModel: String(ev.args.baseModel ?? ''),
            registeredTrustScore,
            latestTrustScore,
            txHash: ev.transactionHash,
          };
        }),
      );

      setAuditors(rows.reverse());
    } catch (err: any) {
      setFetchError(err?.message || 'Failed to fetch registered auditors.');
    } finally {
      setIsLoading(false);
    }
  }, []);

  useEffect(() => {
    fetchRegisteredAuditors();
  }, [fetchRegisteredAuditors]);

  const columns: ColumnDef<RegisteredAuditorRow>[] = useMemo(
    () => [
      {
        key: 'auditor',
        header: 'Auditor Address',
        render: (row) => (
          <code className="mono-badge" title={row.auditor}>
            {shorten(row.auditor)}
          </code>
        ),
      },
      {
        key: 'baseModel',
        header: 'Base Model',
        render: (row) => <span title={row.baseModel}>{row.baseModel || '—'}</span>,
      },
      {
        key: 'latestTrustScore',
        header: 'Latest Trust Score',
        align: 'right',
        render: (row) => <span className="score-pill">{row.latestTrustScore}</span>,
      },
      {
        key: 'registeredTrustScore',
        header: 'Registered Score',
        align: 'right',
        render: (row) => <span className="muted-value">{row.registeredTrustScore}</span>,
      },
      {
        key: 'txHash',
        header: 'Registration Tx',
        render: (row) => (
          <code className="muted-code" title={row.txHash}>
            {shorten(row.txHash, 8)}
          </code>
        ),
      },
    ],
    [],
  );

  return (
    <section className="card">
      <div className="card-header">
        <div>
          <h2>Registered Auditors ({auditors.length})</h2>
          <p className="section-subtitle">
            Auditors registered on AuditorRegistry, loaded from on-chain events.
          </p>
        </div>
        <button className="btn-secondary btn-sm" onClick={fetchRegisteredAuditors} disabled={isLoading}>
          Refresh
        </button>
      </div>

      {fetchError && <div className="alert alert-error">{fetchError}</div>}

      <DataTable
        columns={columns}
        data={auditors}
        rowKey={(row) => `${row.auditor}-${row.txHash}`}
        isLoading={isLoading}
        emptyTitle="No auditors registered yet"
        emptyDescription="Auditors will appear here once they register on the AuditorRegistry contract."
      />
    </section>
  );
}
