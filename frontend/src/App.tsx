import { useEffect, useState } from 'react';
import {
  Activity,
  BarChart3,
  DollarSign,
  Gavel,
  HeartPulse,
  Layers,
  Lock,
  Plus,
  RefreshCw,
  Trash2,
} from 'lucide-react';
import {
  api,
  Auction,
  Campaign,
  formatMicros,
  OverviewAnalytics,
  ReadinessStatus,
} from './api';

type Tab = 'overview' | 'campaigns' | 'auctions' | 'health';

export default function App() {
  const [tab, setTab] = useState<Tab>('overview');
  const [overview, setOverview] = useState<OverviewAnalytics | null>(null);
  const [campaigns, setCampaigns] = useState<Campaign[]>([]);
  const [auctions, setAuctions] = useState<Auction[]>([]);
  const [readiness, setReadiness] = useState<ReadinessStatus | null>(null);
  const [error, setError] = useState<string | null>(null);
  const [loading, setLoading] = useState(false);

  // Admin auth state
  const [token, setToken] = useState<string>(() => localStorage.getItem('pulsebid_token') || '');
  const [username, setUsername] = useState('');
  const [password, setPassword] = useState('');

  // Create campaign form
  const [campName, setCampName] = useState('');
  const [advId, setAdvId] = useState('');
  const [totalBudget, setTotalBudget] = useState('100');
  const [maxBid, setMaxBid] = useState('5');

  // Execute auction form
  const [slotId, setSlotId] = useState('homepage-leaderboard');
  const [floorPrice, setFloorPrice] = useState('0.50');
  const [bidCampaignId, setBidCampaignId] = useState('');
  const [bidAmount, setBidAmount] = useState('1.25');
  const [lastAuction, setLastAuction] = useState<Auction | null>(null);

  const loadAll = async () => {
    setLoading(true);
    setError(null);
    try {
      const [ov, camps, aucs, rdy] = await Promise.all([
        api.getOverview(),
        api.listCampaigns(),
        api.listAuctions(),
        api.getReadiness().catch(() => null),
      ]);
      setOverview(ov);
      setCampaigns(camps.campaigns || []);
      setAuctions(aucs.auctions || []);
      setReadiness(rdy);
      if (!bidCampaignId && camps.campaigns?.length > 0) {
        setBidCampaignId(camps.campaigns[0].id);
      }
    } catch (e) {
      setError(e instanceof Error ? e.message : 'Failed to connect to PulseBid backend');
    } finally {
      setLoading(false);
    }
  };

  useEffect(() => {
    void loadAll();
  }, []);

  const handleLogin = async (e: React.FormEvent) => {
    e.preventDefault();
    setError(null);
    try {
      const res = await api.login(username, password);
      setToken(res.access_token);
      localStorage.setItem('pulsebid_token', res.access_token);
      setPassword('');
    } catch (err) {
      setError(err instanceof Error ? err.message : 'Login failed');
    }
  };

  const handleCreateCampaign = async (e: React.FormEvent) => {
    e.preventDefault();
    if (!token) {
      setError('Admin login required to create campaigns');
      return;
    }
    setError(null);
    try {
      await api.createCampaign(token, {
        name: campName,
        advertiser_id: advId,
        total_budget_micros: Math.round(parseFloat(totalBudget) * 1_000_000),
        max_bid_micros: Math.round(parseFloat(maxBid) * 1_000_000),
      });
      setCampName('');
      setAdvId('');
      await loadAll();
    } catch (err) {
      setError(err instanceof Error ? err.message : 'Failed to create campaign');
    }
  };

  const handleDeleteCampaign = async (id: string) => {
    if (!token) {
      setError('Admin login required to delete campaigns');
      return;
    }
    try {
      await api.deleteCampaign(token, id);
      await loadAll();
    } catch (err) {
      setError(err instanceof Error ? err.message : 'Failed to delete campaign');
    }
  };

  const handleExecuteAuction = async (e: React.FormEvent) => {
    e.preventDefault();
    setError(null);
    try {
      const res = await api.executeAuction(
        {
          slot_id: slotId,
          floor_price_micros: Math.round(parseFloat(floorPrice) * 1_000_000),
          bids: [
            {
              campaign_id: bidCampaignId,
              amount_micros: Math.round(parseFloat(bidAmount) * 1_000_000),
            },
          ],
        },
        `ui-${Date.now()}`
      );
      setLastAuction(res);
      await loadAll();
    } catch (err) {
      setError(err instanceof Error ? err.message : 'Auction execution failed');
    }
  };

  return (
    <div className="min-h-screen bg-slate-950 text-slate-100 flex flex-col">
      {/* Topbar */}
      <header className="border-b border-slate-800 bg-slate-900/70 backdrop-blur px-6 py-4 flex items-center justify-between">
        <div className="flex items-center gap-3">
          <div className="p-2 rounded-lg bg-indigo-600/20 border border-indigo-500/30 text-indigo-400">
            <Gavel className="w-5 h-5" />
          </div>
          <div>
            <h1 className="text-lg font-semibold tracking-tight">PulseBid</h1>
            <p className="text-xs text-slate-400">Real-Time Ad Auction &amp; Bidding Engine</p>
          </div>
        </div>

        <div className="flex items-center gap-3">
          <button
            onClick={() => void loadAll()}
            className="inline-flex items-center gap-2 px-3 py-1.5 rounded-lg bg-slate-800 hover:bg-slate-700 text-xs font-medium border border-slate-700 transition"
          >
            <RefreshCw className={`w-3.5 h-3.5 ${loading ? 'animate-spin' : ''}`} />
            Refresh
          </button>
          {token ? (
            <button
              onClick={() => {
                setToken('');
                localStorage.removeItem('pulsebid_token');
              }}
              className="px-3 py-1.5 rounded-lg bg-emerald-950/60 border border-emerald-700/50 text-emerald-300 text-xs font-medium"
            >
              Admin Authenticated
            </button>
          ) : (
            <span className="px-3 py-1.5 rounded-lg bg-slate-800 border border-slate-700 text-slate-400 text-xs">
              Read-Only Mode
            </span>
          )}
        </div>
      </header>

      {/* Navigation */}
      <nav className="border-b border-slate-800 bg-slate-900/40 px-6 flex gap-6 text-sm">
        {(
          [
            ['overview', 'Overview', BarChart3],
            ['campaigns', 'Campaigns & Budgets', Layers],
            ['auctions', 'Auctions & History', Activity],
            ['health', 'System Health', HeartPulse],
          ] as const
        ).map(([key, label, Icon]) => (
          <button
            key={key}
            onClick={() => setTab(key)}
            className={`py-3 border-b-2 inline-flex items-center gap-2 font-medium transition ${
              tab === key
                ? 'border-indigo-500 text-indigo-400'
                : 'border-transparent text-slate-400 hover:text-slate-200'
            }`}
          >
            <Icon className="w-4 h-4" />
            {label}
          </button>
        ))}
      </nav>

      <main className="flex-1 p-6 max-w-7xl w-full mx-auto space-y-6">
        {error && (
          <div className="p-4 rounded-lg bg-rose-950/60 border border-rose-800 text-rose-200 text-sm">
            {error}
          </div>
        )}

        {tab === 'overview' && (
          <>
            <div className="grid grid-cols-1 sm:grid-cols-2 lg:grid-cols-4 gap-4">
              <StatCard
                title="Active Campaigns"
                value={overview ? `${overview.active_campaigns} / ${overview.total_campaigns}` : '—'}
                icon={<Layers className="w-4 h-4 text-indigo-400" />}
              />
              <StatCard
                title="Completed Auctions"
                value={overview ? `${overview.completed_auctions} / ${overview.total_auctions}` : '—'}
                icon={<Gavel className="w-4 h-4 text-emerald-400" />}
              />
              <StatCard
                title="Total Spend"
                value={overview ? formatMicros(overview.total_spend_micros) : '—'}
                icon={<DollarSign className="w-4 h-4 text-amber-400" />}
              />
              <StatCard
                title="Avg Winning Bid"
                value={overview ? formatMicros(overview.average_winning_bid_micros) : '—'}
                icon={<Activity className="w-4 h-4 text-sky-400" />}
              />
            </div>

            {/* Live Auction Runner */}
            <section className="rounded-xl bg-slate-900 border border-slate-800 p-5 space-y-4">
              <h2 className="text-base font-semibold">Execute Real-Time Auction</h2>
              <form onSubmit={handleExecuteAuction} className="grid grid-cols-1 md:grid-cols-5 gap-3">
                <input
                  value={slotId}
                  onChange={(e) => setSlotId(e.target.value)}
                  placeholder="Slot ID"
                  className="px-3 py-2 rounded-lg bg-slate-950 border border-slate-800 text-sm"
                  required
                />
                <input
                  value={floorPrice}
                  onChange={(e) => setFloorPrice(e.target.value)}
                  placeholder="Floor ($)"
                  type="number"
                  step="0.01"
                  className="px-3 py-2 rounded-lg bg-slate-950 border border-slate-800 text-sm"
                  required
                />
                <input
                  value={bidCampaignId}
                  onChange={(e) => setBidCampaignId(e.target.value)}
                  placeholder="Campaign ID (cmp_...)"
                  className="px-3 py-2 rounded-lg bg-slate-950 border border-slate-800 text-sm"
                  required
                />
                <input
                  value={bidAmount}
                  onChange={(e) => setBidAmount(e.target.value)}
                  placeholder="Bid ($)"
                  type="number"
                  step="0.01"
                  className="px-3 py-2 rounded-lg bg-slate-950 border border-slate-800 text-sm"
                  required
                />
                <button
                  type="submit"
                  className="px-4 py-2 rounded-lg bg-indigo-600 hover:bg-indigo-500 text-sm font-medium transition"
                >
                  Run Auction
                </button>
              </form>
              {lastAuction && (
                <div className="p-3 rounded-lg bg-slate-950 border border-slate-800 text-xs text-slate-300">
                  Auction <span className="font-mono text-indigo-400">{lastAuction.id}</span> — Status:{' '}
                  <span className="font-semibold">{lastAuction.status}</span> — Winning Amount:{' '}
                  <span className="text-emerald-400">{formatMicros(lastAuction.winning_amount_micros)}</span>
                </div>
              )}
            </section>
          </>
        )}

        {tab === 'campaigns' && (
          <div className="space-y-6">
            {!token ? (
              <section className="rounded-xl bg-slate-900 border border-slate-800 p-5 max-w-md space-y-3">
                <div className="flex items-center gap-2 text-sm font-semibold">
                  <Lock className="w-4 h-4 text-indigo-400" />
                  Admin Login (Required for Campaign Mutations)
                </div>
                <form onSubmit={handleLogin} className="space-y-3">
                  <input
                    value={username}
                    onChange={(e) => setUsername(e.target.value)}
                    placeholder="Admin Username"
                    className="w-full px-3 py-2 rounded-lg bg-slate-950 border border-slate-800 text-sm"
                    required
                  />
                  <input
                    type="password"
                    value={password}
                    onChange={(e) => setPassword(e.target.value)}
                    placeholder="Admin Password"
                    className="w-full px-3 py-2 rounded-lg bg-slate-950 border border-slate-800 text-sm"
                    required
                  />
                  <button
                    type="submit"
                    className="w-full py-2 rounded-lg bg-indigo-600 hover:bg-indigo-500 text-sm font-medium"
                  >
                    Sign In
                  </button>
                </form>
              </section>
            ) : (
              <section className="rounded-xl bg-slate-900 border border-slate-800 p-5 space-y-3">
                <h2 className="text-base font-semibold flex items-center gap-2">
                  <Plus className="w-4 h-4 text-indigo-400" /> Create Campaign
                </h2>
                <form onSubmit={handleCreateCampaign} className="grid grid-cols-1 md:grid-cols-5 gap-3">
                  <input
                    value={campName}
                    onChange={(e) => setCampName(e.target.value)}
                    placeholder="Campaign Name"
                    className="px-3 py-2 rounded-lg bg-slate-950 border border-slate-800 text-sm"
                    required
                  />
                  <input
                    value={advId}
                    onChange={(e) => setAdvId(e.target.value)}
                    placeholder="Advertiser ID"
                    className="px-3 py-2 rounded-lg bg-slate-950 border border-slate-800 text-sm"
                    required
                  />
                  <input
                    value={totalBudget}
                    onChange={(e) => setTotalBudget(e.target.value)}
                    type="number"
                    step="0.01"
                    placeholder="Total Budget ($)"
                    className="px-3 py-2 rounded-lg bg-slate-950 border border-slate-800 text-sm"
                    required
                  />
                  <input
                    value={maxBid}
                    onChange={(e) => setMaxBid(e.target.value)}
                    type="number"
                    step="0.01"
                    placeholder="Max Bid ($)"
                    className="px-3 py-2 rounded-lg bg-slate-950 border border-slate-800 text-sm"
                    required
                  />
                  <button
                    type="submit"
                    className="px-4 py-2 rounded-lg bg-indigo-600 hover:bg-indigo-500 text-sm font-medium"
                  >
                    Create
                  </button>
                </form>
              </section>
            )}

            <section className="rounded-xl bg-slate-900 border border-slate-800 overflow-hidden">
              <table className="w-full text-left text-sm">
                <thead className="bg-slate-900/90 border-b border-slate-800 text-slate-400 text-xs uppercase">
                  <tr>
                    <th className="px-4 py-3">Campaign</th>
                    <th className="px-4 py-3">Status</th>
                    <th className="px-4 py-3">Remaining / Total Budget</th>
                    <th className="px-4 py-3">Max Bid</th>
                    <th className="px-4 py-3 text-right">Actions</th>
                  </tr>
                </thead>
                <tbody className="divide-y divide-slate-800">
                  {campaigns.length === 0 ? (
                    <tr>
                      <td colSpan={5} className="px-4 py-8 text-center text-slate-500">
                        No campaigns found.
                      </td>
                    </tr>
                  ) : (
                    campaigns.map((c) => {
                      const pct = c.total_budget_micros > 0 ? (c.remaining_budget_micros / c.total_budget_micros) * 100 : 0;
                      return (
                        <tr key={c.id} className="hover:bg-slate-800/40">
                          <td className="px-4 py-3">
                            <div className="font-medium">{c.name}</div>
                            <div className="text-xs font-mono text-slate-500">{c.id}</div>
                          </td>
                          <td className="px-4 py-3">
                            <span className="px-2 py-0.5 rounded-full text-xs bg-slate-800 border border-slate-700">
                              {c.status}
                            </span>
                          </td>
                          <td className="px-4 py-3">
                            <div className="text-xs mb-1">
                              {formatMicros(c.remaining_budget_micros)} / {formatMicros(c.total_budget_micros)}
                            </div>
                            <div className="w-40 h-1.5 bg-slate-800 rounded-full overflow-hidden">
                              <div className="h-full bg-indigo-500" style={{ width: `${pct}%` }} />
                            </div>
                          </td>
                          <td className="px-4 py-3">{formatMicros(c.max_bid_micros)}</td>
                          <td className="px-4 py-3 text-right">
                            {token && (
                              <button
                                onClick={() => void handleDeleteCampaign(c.id)}
                                className="p-1.5 rounded hover:bg-rose-950 text-rose-400"
                                title="Delete campaign"
                              >
                                <Trash2 className="w-4 h-4" />
                              </button>
                            )}
                          </td>
                        </tr>
                      );
                    })
                  )}
                </tbody>
              </table>
            </section>
          </div>
        )}

        {tab === 'auctions' && (
          <section className="rounded-xl bg-slate-900 border border-slate-800 overflow-hidden">
            <table className="w-full text-left text-sm">
              <thead className="bg-slate-900/90 border-b border-slate-800 text-slate-400 text-xs uppercase">
                <tr>
                  <th className="px-4 py-3">Auction ID</th>
                  <th className="px-4 py-3">Slot</th>
                  <th className="px-4 py-3">Status</th>
                  <th className="px-4 py-3">Winner Campaign</th>
                  <th className="px-4 py-3">Winning Amount</th>
                  <th className="px-4 py-3">Bids</th>
                </tr>
              </thead>
              <tbody className="divide-y divide-slate-800">
                {auctions.length === 0 ? (
                  <tr>
                    <td colSpan={6} className="px-4 py-8 text-center text-slate-500">
                      No auctions executed yet.
                    </td>
                  </tr>
                ) : (
                  auctions.map((a) => (
                    <tr key={a.id} className="hover:bg-slate-800/40">
                      <td className="px-4 py-3 font-mono text-xs text-indigo-400">{a.id}</td>
                      <td className="px-4 py-3">{a.slot_id}</td>
                      <td className="px-4 py-3">{a.status}</td>
                      <td className="px-4 py-3 font-mono text-xs">{a.winning_campaign_id || '—'}</td>
                      <td className="px-4 py-3 text-emerald-400">{formatMicros(a.winning_amount_micros)}</td>
                      <td className="px-4 py-3">{a.bid_count}</td>
                    </tr>
                  ))
                )}
              </tbody>
            </table>
          </section>
        )}

        {tab === 'health' && (
          <section className="rounded-xl bg-slate-900 border border-slate-800 p-5 space-y-4">
            <h2 className="text-base font-semibold">System Readiness &amp; Dependencies</h2>
            {readiness ? (
              <div className="grid grid-cols-1 sm:grid-cols-3 gap-4">
                {Object.entries(readiness.checks).map(([k, v]) => (
                  <div key={k} className="p-4 rounded-lg bg-slate-950 border border-slate-800">
                    <div className="text-xs uppercase text-slate-400">{k}</div>
                    <div className="mt-1 text-sm font-semibold text-emerald-400">{v}</div>
                  </div>
                ))}
              </div>
            ) : (
              <p className="text-sm text-slate-400">Backend readiness endpoint unreachable.</p>
            )}
          </section>
        )}
      </main>
    </div>
  );
}

function StatCard({ title, value, icon }: { title: string; value: string; icon: React.ReactNode }) {
  return (
    <div className="rounded-xl bg-slate-900 border border-slate-800 p-4 flex items-center justify-between">
      <div>
        <div className="text-xs text-slate-400">{title}</div>
        <div className="mt-1 text-xl font-semibold tracking-tight">{value}</div>
      </div>
      <div className="p-2.5 rounded-lg bg-slate-950 border border-slate-800">{icon}</div>
    </div>
  );
}
