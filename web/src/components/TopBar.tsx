import { CONTRACTS, QOREDIANA_TESTNET } from '../config/contracts';

type PageKey = 'home' | 'recent' | 'txchannel' | 'auditor' | 'agent';

interface TopBarProps {
  activePage: PageKey;
  onNavigate: (page: PageKey) => void;
  walletAddress: string | null;
  onConnect: () => void;
  actionSlot?: React.ReactNode;
}

const shorten = (value: string, chars = 6) =>
  value.length > chars * 2 + 2 ? `${value.slice(0, chars + 2)}...${value.slice(-chars)}` : value;

const NAV_ITEMS: Array<{ key: PageKey; label: string }> = [
  { key: 'home', label: 'Overview' },
  { key: 'recent', label: 'Recent Tx' },
  { key: 'txchannel', label: 'Tx Channel' },
  { key: 'auditor', label: 'Auditor' },
  { key: 'agent', label: 'Agent' },
];

export function TopBar({ activePage, onNavigate, walletAddress, onConnect, actionSlot }: TopBarProps) {
  return (
    <header className="app-topbar">
      <div className="app-topbar-inner">
        <div className="brand-block">
          <div className="brand-row">
            <span className="brand-mark" aria-hidden="true">
              Q
            </span>
            <span className="brand-name">Qore402</span>
            <span className="network-badge">Testnet</span>
          </div>
          <p className="brand-subtitle">
            QoreDiana Testnet (ID: {QOREDIANA_TESTNET.evmChainId}) · Contract:{' '}
            <code>{shorten(CONTRACTS.AgentRegistry)}</code>
          </p>
        </div>

        <nav className="top-nav" aria-label="Primary pages">
          {NAV_ITEMS.map((item) => (
            <button
              key={item.key}
              type="button"
              className={`top-nav-link${activePage === item.key ? ' active' : ''}`}
              onClick={() => onNavigate(item.key)}
            >
              {item.label}
            </button>
          ))}
        </nav>

        <div className="topbar-actions">
          {walletAddress ? (
            <span className="wallet-chip">QoreX: {shorten(walletAddress, 4)}</span>
          ) : (
            <button className="btn-secondary" onClick={onConnect}>
              Connect QoreX
            </button>
          )}
          {actionSlot}
        </div>
      </div>
    </header>
  );
}

export type { PageKey };
