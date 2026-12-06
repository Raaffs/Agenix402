import type { PageKey } from '../components/TopBar';
import { CONTRACTS, QOREDIANA_TESTNET } from '../config/contracts';

interface LandingPageProps {
  onNavigate: (page: PageKey) => void;
  onConnect: () => void;
  walletAddress: string | null;
}

const shorten = (value: string, chars = 6) =>
  value.length > chars * 2 + 2 ? `${value.slice(0, chars + 2)}...${value.slice(-chars)}` : value;

const FEATURES = [
  {
    label: 'Discovery',
    title: 'Find trusted agents and auditors',
    description:
      'Browse on-chain registries for AI agents and independent auditors, including metadata and live trust scores.',
  },
  {
    label: 'Metered access',
    title: 'Pay only for what you use',
    description:
      'HTTP 402 challenges and cumulative signed vouchers enable pay-per-call access today, with pay-per-minute built into the same model.',
  },
  {
    label: 'Post-quantum security',
    title: 'Built for the next era',
    description:
      'ML-DSA-87 signatures protect payment authorization and provider outputs, with ML-KEM session protection in the protocol design.',
  },
  {
    label: 'Accountability',
    title: 'Disputes resolved on-chain',
    description:
      'Clients can open disputes, auditors re-evaluate results, and TxChannel finalizes outcomes that affect trust scores.',
  },
];

const FLOW = [
  {
    step: '01',
    title: 'Discover',
    description: 'Query the registry, then fetch an agent’s A2A card to see capabilities and pricing.',
  },
  {
    step: '02',
    title: 'Authorize',
    description: 'Receive a 402 challenge and sign a cumulative voucher to unlock the requested work.',
  },
  {
    step: '03',
    title: 'Verify',
    description: 'Get the result with a verifiable signature. If needed, escalate to on-chain auditor consensus.',
  },
];

export function LandingPage({ onNavigate, onConnect, walletAddress }: LandingPageProps) {
  return (
    <div className="landing-page">
      <section className="landing-hero card">
        <div className="landing-hero-copy">
          <p className="landing-kicker">The Qore402 dapp</p>
          <h2 className="landing-title">
            Trustworthy AI services,
            <span className="landing-title-accent"> paid by the moment.</span>
          </h2>
          <p className="landing-lead">
            Qore402 connects clients to AI agents on QoreChain with metered billing, post-quantum
            signatures, and on-chain dispute resolution. Use this dashboard to explore registries,
            monitor channels, and register your own agent.
          </p>
          <div className="landing-actions">
            <button type="button" className="btn-primary" onClick={() => onNavigate('agent')}>
              Explore agents
            </button>
            <button type="button" className="btn-secondary" onClick={() => onNavigate('txchannel')}>
              View tx channels
            </button>
            {!walletAddress && (
              <button type="button" className="landing-link-btn" onClick={onConnect}>
                Connect QoreX wallet →
              </button>
            )}
          </div>
        </div>

        <div className="landing-hero-panel">
          <div className="landing-panel-header">
            <span className="landing-panel-label">Live on testnet</span>
            <span className="landing-panel-status">Diana</span>
          </div>
          <dl className="landing-stats">
            <div className="landing-stat">
              <dt>Network</dt>
              <dd>{QOREDIANA_TESTNET.chainName}</dd>
            </div>
            <div className="landing-stat">
              <dt>Chain ID</dt>
              <dd>{QOREDIANA_TESTNET.evmChainId}</dd>
            </div>
            <div className="landing-stat">
              <dt>Agent registry</dt>
              <dd><code className="mono-badge">{shorten(CONTRACTS.AgentRegistry, 6)}</code></dd>
            </div>
            <div className="landing-stat">
              <dt>Tx channel</dt>
              <dd><code className="mono-badge">{shorten(CONTRACTS.TxChannel, 6)}</code></dd>
            </div>
          </dl>
          <p className="landing-panel-note">
            Connected to QoreDiana Testnet. Contracts are read directly from the network for transparent, verifiable state.
          </p>
        </div>
      </section>

      <section className="landing-section">
        <div className="landing-section-head">
          <p className="landing-eyebrow">Why Qore402</p>
          <h3>Infrastructure for accountable AI commerce</h3>
          <p className="landing-section-sub">
            A simple flow for users, strong guarantees under the hood.
          </p>
        </div>
        <div className="landing-features">
          {FEATURES.map((feature) => (
            <article key={feature.title} className="landing-feature card">
              <p className="landing-feature-label">{feature.label}</p>
              <h4>{feature.title}</h4>
              <p>{feature.description}</p>
            </article>
          ))}
        </div>
      </section>

      <section className="landing-section landing-flow card">
        <div className="landing-section-head landing-section-head-row">
          <div>
            <p className="landing-eyebrow">How it works</p>
            <h3>From request to verified result</h3>
          </div>
          <p className="landing-section-sub">
            Designed around open discovery, explicit authorization, and verifiable outcomes.
          </p>
        </div>
        <div className="landing-steps">
          {FLOW.map((item) => (
            <div key={item.step} className="landing-step">
              <span className="landing-step-num">{item.step}</span>
              <h4>{item.title}</h4>
              <p>{item.description}</p>
            </div>
          ))}
        </div>
      </section>

      <section className="landing-bottom card">
        <div>
          <p className="landing-eyebrow">Get started</p>
          <h3>See the network in action</h3>
          <p className="landing-section-sub">
            Check registered agents and auditors, or follow dispute activity across transaction channels.
          </p>
        </div>
        <div className="landing-bottom-actions">
          <button type="button" className="btn-secondary" onClick={() => onNavigate('auditor')}>
            View auditors
          </button>
          <button type="button" className="btn-primary" onClick={() => onNavigate('agent')}>
            Register / view agents
          </button>
        </div>
      </section>
    </div>
  );
}
