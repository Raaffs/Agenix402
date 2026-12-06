import { useCallback, useState } from 'react';
import { TopBar, type PageKey } from './components/TopBar';
import { PageMasthead } from './components/PageMasthead';
import { AgentPage } from './pages/AgentPage';
import { AuditorPage } from './pages/AuditorPage';
import { LandingPage } from './pages/LandingPage';
import { RecentTxPage } from './pages/RecentTxPage';
import { TxChannelPage } from './pages/TxChannelPage';
import { connectQorexWallet } from './utils/qorexWallet';
import './App.css';

export function App() {
  const [activePage, setActivePage] = useState<PageKey>('home');
  const [walletAddress, setWalletAddress] = useState<string | null>(null);
  const [pageAction, setPageAction] = useState<React.ReactNode>(null);

  const handleConnectClick = async () => {
    try {
      const { evmAddress } = await connectQorexWallet();
      setWalletAddress(evmAddress);
    } catch (err: any) {
      alert(err?.message || 'Could not connect QoreX Wallet');
    }
  };

  const handleRegisterActionReady = useCallback((action: React.ReactNode) => {
    setPageAction(action);
  }, []);

  return (
    <div className="app-shell">
      <TopBar
        activePage={activePage}
        onNavigate={setActivePage}
        walletAddress={walletAddress}
        onConnect={handleConnectClick}
        actionSlot={activePage === 'agent' ? pageAction : null}
      />

      <main className="page-container">
        <PageMasthead page={activePage} />

        {activePage === 'home' && (
          <LandingPage
            onNavigate={setActivePage}
            onConnect={handleConnectClick}
            walletAddress={walletAddress}
          />
        )}
        {activePage === 'recent' && <RecentTxPage />}
        {activePage === 'txchannel' && <TxChannelPage walletAddress={walletAddress} />}
        {activePage === 'auditor' && <AuditorPage />}
        {activePage === 'agent' && (
          <AgentPage
            walletAddress={walletAddress}
            onConnect={setWalletAddress}
            onRegisterActionReady={handleRegisterActionReady}
          />
        )}
      </main>
    </div>
  );
}

export default App;
