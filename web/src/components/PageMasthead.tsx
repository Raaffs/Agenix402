import type { PageKey } from './TopBar';

interface PageMeta {
  index: string;
  eyebrow: string;
  title: string;
  description: string;
}

const PAGE_META: Record<PageKey, PageMeta> = {
  recent: {
    index: '01',
    eyebrow: 'Network overview',
    title: 'Recent activity',
    description:
      'A live record of value and coordination moving across QoreDiana Testnet.',
  },
  txchannel: {
    index: '02',
    eyebrow: 'Transaction channels',
    title: 'Tx channels',
    description:
      'Open transactions, auditor submissions and finalization events across the TxChannel contract.',
  },
  auditor: {
    index: '03',
    eyebrow: 'Auditor registry',
    title: 'Auditors',
    description:
      'Registered auditors, their base models and current trust scores on QoreDiana.',
  },
  agent: {
    index: '04',
    eyebrow: 'Agent registry',
    title: 'Agents',
    description:
      'Registered agents, their capability metadata and latest on-chain trust scores.',
  },
};

interface PageMastheadProps {
  page: PageKey;
}

export function PageMasthead({ page }: PageMastheadProps) {
  const meta = PAGE_META[page];

  return (
    <header className="page-masthead">
      <div className="masthead-meta">
        <span className="masthead-index">{meta.index}</span>
        <span className="masthead-eyebrow">{meta.eyebrow}</span>
        <span className="masthead-network">
          <span className="masthead-dot" aria-hidden="true" />
          QoreDiana Testnet
        </span>
      </div>

      <div className="masthead-body">
        <h1>{meta.title}</h1>
        <p>{meta.description}</p>
      </div>
    </header>
  );
}
