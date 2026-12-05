import { useCallback, useEffect, useMemo, useState } from 'react';
import { Contract, JsonRpcProvider } from 'ethers';
import {
  AUDITOR_REGISTRY_ABI,
  CONTRACTS,
  QOREDIANA_TESTNET,
  TX_CHANNEL_ABI,
} from '../config/contracts';
import { DataTable, type ColumnDef } from '../components/DataTable';

export interface TxChannelRow {
  txId: string;
  from: string;
  agent: string;
  inputHash: string;
  mode: string;
  expiresAt: number;
  auditCount: number;
  finalized: boolean;
  txHash: string;
}

export interface TxChannelEventRow {
  eventName: string;
  source: string;
  txId: string;
  actor: string;
  detail: string;
  blockNumber: number;
  logIndex: number;
  txHash: string;
}

const BLOCK_CHUNK_SIZE = 500;
const CONCURRENCY = 6;
// Keep lookback modest (e.g. 20_000 blocks) so initial load stays fast on testnets
const MAX_LOOKBACK_BLOCKS = 20_000;

const MODE_LABELS: Record<number, string> = {
  0: 'Prediction',
  1: 'Binary Confidence',
};

const shorten = (value: string, chars = 6) =>
  value.length > chars * 2 + 2 ? `${value.slice(0, chars + 2)}...${value.slice(-chars)}` : value;

const sameAddress = (a: string | null, b: string | null) =>
  Boolean(a && b && a.toLowerCase() === b.toLowerCase());

const modeLabel = (mode: bigint | number | string) =>
  MODE_LABELS[Number(mode)] ?? `Mode ${String(mode)}`;

const formatTimestamp = (seconds: bigint | number) => {
  const ms = Number(seconds) * 1000;
  if (!Number.isFinite(ms) || ms <= 0) return '—';
  return new Date(ms).toLocaleString();
};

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

async function queryEventsInChunks(
  registry: Contract,
  provider: JsonRpcProvider,
  filters: any | any[],
) {
  const filterList = Array.isArray(filters) ? filters : [filters];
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
          const results = await Promise.all(
            filterList.map((filter) => registry.queryFilter(filter, from, to)),
          );
          return results.flat();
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

interface TxChannelPageProps {
  walletAddress: string | null;
}

export function TxChannelPage({ walletAddress }: TxChannelPageProps) {
  const [txs, setTxs] = useState<TxChannelRow[]>([]);
  const [events, setEvents] = useState<TxChannelEventRow[]>([]);
  const [isLoading, setIsLoading] = useState<boolean>(true);
  const [fetchError, setFetchError] = useState<string | null>(null);

  const fetchTxChannelData = useCallback(async () => {
    setIsLoading(true);
    setFetchError(null);

    try {
      const rpcProvider = new JsonRpcProvider(QOREDIANA_TESTNET.rpcUrl);
      const channel = new Contract(CONTRACTS.TxChannel, TX_CHANNEL_ABI, rpcProvider);
      const auditorRegistry = new Contract(
        CONTRACTS.AuditorRegistry,
        AUDITOR_REGISTRY_ABI,
        rpcProvider,
      );

      const [channelEvents, txChannelUpdatedEvents] = await Promise.all([
        queryEventsInChunks(channel, rpcProvider, [
          channel.filters.TxOpened(),
          channel.filters.AuditRecorded(),
          channel.filters.TxFinalized(),
        ]),
        queryEventsInChunks(
          auditorRegistry,
          rpcProvider,
          auditorRegistry.filters.TxChannelUpdated(),
        ),
      ]);

      const eventNameOf = (ev: any): string => ev.eventName ?? ev.fragment?.name ?? '';
      const openedEvents = channelEvents.filter((ev) => eventNameOf(ev) === 'TxOpened');
      const auditEvents = channelEvents.filter((ev) => eventNameOf(ev) === 'AuditRecorded');
      const finalizedEvents = channelEvents.filter((ev) => eventNameOf(ev) === 'TxFinalized');

      const auditCountByTx = new Map<string, number>();
      for (const ev of auditEvents) {
        if ('args' in ev && ev.args) {
          auditCountByTx.set(String(ev.args.txId), Number(ev.args.count ?? 0));
        }
      }

      const finalizedTxIds = new Set<string>();
      for (const ev of finalizedEvents) {
        if ('args' in ev && ev.args) {
          finalizedTxIds.add(String(ev.args.txId));
        }
      }

      const rows: TxChannelRow[] = openedEvents
        .filter((ev) => 'args' in ev && ev.args)
        .map((ev) => {
          const txId = String(ev.args.txId);
          return {
            txId,
            from: String(ev.args.from),
            agent: String(ev.args.agent),
            inputHash: String(ev.args.inputHash ?? ''),
            mode: modeLabel(ev.args.mode ?? 0),
            expiresAt: Number(ev.args.expiresAt ?? 0),
            auditCount: auditCountByTx.get(txId) ?? 0,
            finalized: finalizedTxIds.has(txId),
            txHash: ev.transactionHash,
          };
        })
        .reverse();

      const eventRows: TxChannelEventRow[] = [
        ...openedEvents.map((ev) => ({
          eventName: 'TxOpened',
          source: 'TxChannel',
          txId: String(ev.args?.txId ?? ''),
          actor: String(ev.args?.from ?? ''),
          detail: `agent ${shorten(String(ev.args?.agent ?? ''))} · ${modeLabel(ev.args?.mode ?? 0)}`,
          blockNumber: ev.blockNumber,
          logIndex: ev.index,
          txHash: ev.transactionHash,
        })),
        ...auditEvents.map((ev) => ({
          eventName: 'AuditRecorded',
          source: 'TxChannel',
          txId: String(ev.args?.txId ?? ''),
          actor: String(ev.args?.auditor ?? ''),
          detail: `score ${String(ev.args?.score ?? 0)} · audit count ${String(ev.args?.count ?? 0)}`,
          blockNumber: ev.blockNumber,
          logIndex: ev.index,
          txHash: ev.transactionHash,
        })),
        ...finalizedEvents.map((ev) => ({
          eventName: 'TxFinalized',
          source: 'TxChannel',
          txId: String(ev.args?.txId ?? ''),
          actor: String(ev.args?.agent ?? ''),
          detail: modeLabel(ev.args?.mode ?? 0),
          blockNumber: ev.blockNumber,
          logIndex: ev.index,
          txHash: ev.transactionHash,
        })),
        ...txChannelUpdatedEvents.map((ev) => ({
          eventName: 'TxChannelUpdated',
          source: 'AuditorRegistry',
          txId: '',
          actor: String(ev.args?.newTxChannel ?? ''),
          detail: 'AuditorRegistry tx channel updated',
          blockNumber: ev.blockNumber,
          logIndex: ev.index,
          txHash: ev.transactionHash,
        })),
      ].sort((a, b) => b.blockNumber - a.blockNumber || b.logIndex - a.logIndex);

      setTxs(rows);
      setEvents(eventRows);
    } catch (err: any) {
      setFetchError(err?.message || 'Failed to fetch TxChannel activity.');
    } finally {
      setIsLoading(false);
    }
  }, []);

  useEffect(() => {
    fetchTxChannelData();
  }, [fetchTxChannelData]);

  const visibleTxs = useMemo(() => {
    if (!walletAddress) return txs;
    return txs.filter(
      (row) => sameAddress(row.from, walletAddress) || sameAddress(row.agent, walletAddress),
    );
  }, [txs, walletAddress]);

  const txColumns: ColumnDef<TxChannelRow>[] = useMemo(
    () => [
      {
        key: 'txId',
        header: 'Transaction ID',
        render: (row) => (
          <code className="mono-badge" title={row.txId}>
            {shorten(row.txId, 6)}
          </code>
        ),
      },
      {
        key: 'from',
        header: 'From',
        render: (row) => (
          <code className="muted-code" title={row.from}>
            {shorten(row.from)}
          </code>
        ),
      },
      {
        key: 'agent',
        header: 'Agent',
        render: (row) => (
          <code className="muted-code" title={row.agent}>
            {shorten(row.agent)}
          </code>
        ),
      },
      {
        key: 'mode',
        header: 'Mode',
        render: (row) => <span>{row.mode}</span>,
      },
      {
        key: 'auditCount',
        header: 'Audits',
        align: 'right',
        render: (row) => <span className="muted-value">{row.auditCount}</span>,
      },
      {
        key: 'status',
        header: 'Status',
        render: (row) => {
          const expired = !row.finalized && row.expiresAt > 0 && Date.now() > row.expiresAt * 1000;
          if (row.finalized) return <span className="score-pill">Finalized</span>;
          if (expired) return <span className="muted-value">Expired</span>;
          return <span className="status-open">Open</span>;
        },
      },
      {
        key: 'expiresAt',
        header: 'Expires At',
        render: (row) => <span className="muted-value">{formatTimestamp(row.expiresAt)}</span>,
      },
      {
        key: 'inputHash',
        header: 'Input Hash',
        render: (row) => (
          <code className="muted-code" title={row.inputHash}>
            {shorten(row.inputHash, 5)}
          </code>
        ),
      },
    ],
    [],
  );

  const eventColumns: ColumnDef<TxChannelEventRow>[] = useMemo(
    () => [
      {
        key: 'eventName',
        header: 'Event',
        render: (row) => <code className="mono-badge">{row.eventName}</code>,
      },
      {
        key: 'actor',
        header: 'Actor',
        render: (row) => (
          <code className="muted-code" title={row.actor}>
            {shorten(row.actor)}
          </code>
        ),
      },
      {
        key: 'txId',
        header: 'Transaction ID',
        render: (row) =>
          row.txId ? (
            <code className="muted-code" title={row.txId}>
              {shorten(row.txId, 6)}
            </code>
          ) : (
            <span className="muted-value">—</span>
          ),
      },
      {
        key: 'detail',
        header: 'Details',
        render: (row) => <span>{row.detail || '—'}</span>,
      },
      {
        key: 'source',
        header: 'Source',
        render: (row) => <span className="muted-value">{row.source}</span>,
      },
      {
        key: 'blockNumber',
        header: 'Block',
        align: 'right',
        render: (row) => <span className="muted-value">{row.blockNumber}</span>,
      },
      {
        key: 'txHash',
        header: 'Tx Hash',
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
    <div className="page-stack">
      <section className="card">
        <div className="card-header">
          <div>
            <h2>
              {walletAddress ? 'Your Tx Channels' : 'Tx Channels'} ({visibleTxs.length})
            </h2>
            <p className="section-subtitle">
              {walletAddress
                ? `Transactions opened by or addressed to ${shorten(walletAddress)} on TxChannel.`
                : 'Transactions opened on TxChannel, loaded from on-chain events. Connect QoreX to filter by your address.'}
            </p>
          </div>
          <button
            className="btn-secondary btn-sm"
            onClick={fetchTxChannelData}
            disabled={isLoading}
          >
            Refresh
          </button>
        </div>

        {fetchError && <div className="alert alert-error">{fetchError}</div>}

        <DataTable
          columns={txColumns}
          data={visibleTxs}
          rowKey={(row) => `${row.txId}-${row.txHash}`}
          isLoading={isLoading}
          emptyTitle={walletAddress ? 'No tx channels for your address' : 'No tx channels opened yet'}
          emptyDescription={
            walletAddress
              ? 'Tx channels opened by or addressed to your wallet will appear here.'
              : 'Transactions opened on the TxChannel contract will appear here.'
          }
        />
      </section>

      <section className="card">
        <div className="card-header">
          <div>
            <h2>TxChannel Events ({events.length})</h2>
            <p className="section-subtitle">
              TxOpened, AuditRecorded and TxFinalized from TxChannel, plus TxChannelUpdated from
              AuditorRegistry.
            </p>
          </div>
        </div>

        <DataTable
          columns={eventColumns}
          data={events}
          rowKey={(row) => `${row.txHash}-${row.logIndex}`}
          isLoading={isLoading}
          emptyTitle="No TxChannel events yet"
          emptyDescription="Events emitted by TxChannel and AuditorRegistry will appear here."
        />
      </section>
    </div>
  );
}
