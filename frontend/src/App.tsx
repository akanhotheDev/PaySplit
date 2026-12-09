import { useEffect, useState } from 'react'
import {
  getHealth,
  getDashboard,
  calculateAllocation,
} from './services/api'

import type {
  DashboardResponse,
  AllocationResponse,
  AllocationRule,
} from './services/api'
import './App.css'

const allocations = [
  { name: 'Personal Savings', category: 'Savings', amount: '₦150,000', percentage: 30, color: '#16a36a' },
  { name: 'House Rent', category: 'Bills', amount: '₦100,000', percentage: 20, color: '#5685ed' },
  { name: 'Family Support', category: 'Transfers', amount: '₦75,000', percentage: 15, color: '#e6a23c' },
  { name: 'Emergency Fund', category: 'Savings', amount: '₦50,000', percentage: 10, color: '#9467db' },
]

const transactions = [
  { name: 'Personal Savings', date: 'Dec 09, 2026', amount: '₦150,000', status: 'Completed' },
  { name: 'House Rent', date: 'Dec 09, 2026', amount: '₦100,000', status: 'Completed' },
  { name: 'Family Support', date: 'Dec 09, 2026', amount: '₦75,000', status: 'Pending' },
]

function formatNaira(kobo: number): string {
  return new Intl.NumberFormat('en-NG', {
    style: 'currency',
    currency: 'NGN',
    minimumFractionDigits: 2,
  }).format(kobo / 100)
}

function App() {
  const [apiStatus, setApiStatus] = useState('Checking...')
  const [dashboard, setDashboard] = useState<DashboardResponse | null>(null)
  const [dashboardError, setDashboardError] = useState(false)
  const [salaryInput, setSalaryInput] = useState('500000')
  const [allocationResult, setAllocationResult] = useState<AllocationResponse | null>(null)
  const [allocationLoading, setAllocationLoading] = useState(false)
  const [allocationError, setAllocationError] = useState('')
  type Theme = 'light' | 'dark' | 'system'

const [theme, setTheme] = useState<Theme>(() => {
  const savedTheme = localStorage.getItem('paysplit-theme')

  if (
    savedTheme === 'light' ||
    savedTheme === 'dark' ||
    savedTheme === 'system'
  ) {
    return savedTheme
  }

  return 'system'
})
const [allocationRules, setAllocationRules] = useState<AllocationRule[]>(() => {
  try {
    const savedRules = localStorage.getItem('paysplit-rules')

    if (savedRules) {
      return JSON.parse(savedRules) as AllocationRule[]
    }
  } catch {
    console.error('Could not load saved allocation rules.')
  }

  return [
    {
      id: 'savings',
      name: 'Personal Savings',
      category: 'Savings',
      type: 'percentage',
      value: 3000,
      priority: 1,
      destination: 'savings-account',
      enabled: true,
    },
    {
      id: 'rent',
      name: 'House Rent',
      category: 'Bills',
      type: 'fixed',
      value: 10000000,
      priority: 2,
      destination: 'rent-account',
      enabled: true,
    },
    {
      id: 'family',
      name: 'Family Support',
      category: 'Transfers',
      type: 'fixed',
      value: 7500000,
      priority: 3,
      destination: 'family-account',
      enabled: true,
    },
  ]
})

useEffect(() => {
  localStorage.setItem('paysplit-rules', JSON.stringify(allocationRules))
}, [allocationRules])

const [ruleName, setRuleName] = useState('')
const [ruleCategory, setRuleCategory] = useState('Savings')
const [ruleType, setRuleType] = useState<'fixed' | 'percentage'>('fixed')
const [ruleValue, setRuleValue] = useState('')
const [rulePriority, setRulePriority] = useState('1')
const [ruleDestination, setRuleDestination] = useState('')
const [ruleError, setRuleError] = useState('')
const [ruleSuccess, setRuleSuccess] = useState('')
const [editingRuleId, setEditingRuleId] = useState<string | null>(null)

async function handleCalculateAllocation() {
  setAllocationLoading(true)
  setAllocationError('')
  setAllocationResult(null)

  try {
    const salaryNaira = Number(salaryInput)

    if (!Number.isSafeInteger(salaryNaira) || salaryNaira <= 0) {
      throw new Error('Enter a valid salary amount.')
    }

    const result = await calculateAllocation(
      salaryNaira * 100,
      allocationRules,
    )

    setAllocationResult(result)
  } catch (error) {
    setAllocationError(
      error instanceof Error ? error.message : 'Allocation calculation failed.',
    )
  } finally {
    setAllocationLoading(false)
  }
}
function handleAddRule() {
  setRuleError('')
  setRuleSuccess('')
  setRuleError('')

  const value = Number(ruleValue)
  const priority = Number(rulePriority)

  if (!ruleName.trim() || !ruleDestination.trim()) {
    setRuleError('Rule name and destination are required.')
    return
  }
const duplicateName = allocationRules.some(
  (rule) =>
    rule.name.trim().toLowerCase() === ruleName.trim().toLowerCase() &&
    rule.id !== editingRuleId,
)

if (duplicateName) {
  setRuleError('A rule with this name already exists.')
  return
}
  if (!Number.isFinite(value) || value <= 0) {
    setRuleError('Enter a valid allocation amount or percentage.')
    return
  }

  if (ruleType === 'percentage' && value > 100) {
    setRuleError('Percentage cannot exceed 100%.')
    return
  }

  if (!Number.isSafeInteger(Math.round(value * 100))) {
    setRuleError('The allocation value is too large.')
    return
  }

  if (!Number.isInteger(priority) || priority <= 0) {
    setRuleError('Priority must be a positive whole number.')
    return
  }

const wasEditing = editingRuleId !== null

 const newRule: AllocationRule = {
  id: editingRuleId ?? crypto.randomUUID(),
  name: ruleName.trim(),
  category: ruleCategory,
  type: ruleType,
  value: Math.round(value * 100),
  priority,
  destination: ruleDestination.trim(),
  enabled: true,
}

setAllocationRules((currentRules) =>
  editingRuleId
    ? currentRules.map((rule) =>
        rule.id === editingRuleId ? newRule : rule,
      )
    : [...currentRules, newRule],
)

  setRuleName('')
  setRuleValue('')
  setRulePriority('1')
  setRuleDestination('')
  setEditingRuleId(null)
  setRuleSuccess(
  wasEditing
    ? 'Allocation rule updated successfully.'
    : 'Allocation rule created successfully.',
  )
}
function handleDeleteRule(ruleId: string) {
  setAllocationRules((currentRules) =>
    currentRules.filter((rule) => rule.id !== ruleId),
  )
}

function handleToggleRule(ruleId: string) {
  setAllocationRules((currentRules) =>
    currentRules.map((rule) =>
      rule.id === ruleId
        ? { ...rule, enabled: !rule.enabled }
        : rule,
    ),
  )
}

function handleEditRule(rule: AllocationRule) {
  setEditingRuleId(rule.id)
  setRuleName(rule.name)
  setRuleCategory(rule.category)
  setRuleType(rule.type)
  setRuleValue(
    rule.type === 'fixed'
      ? String(rule.value / 100)
      : String(rule.value / 100),
  )
  setRulePriority(String(rule.priority))
  setRuleDestination(rule.destination)
  setRuleError('')
}

useEffect(() => {
  const media = window.matchMedia('(prefers-color-scheme: dark)')

  const applyTheme = () => {
    const resolvedTheme =
      theme === 'system'
        ? media.matches ? 'dark' : 'light'
        : theme

    document.documentElement.dataset.theme = resolvedTheme
    localStorage.setItem('paysplit-theme', theme)
  }

  applyTheme()

  if (theme === 'system') {
    media.addEventListener('change', applyTheme)

    return () => {
      media.removeEventListener('change', applyTheme)
    }
  }
}, [theme])

  useEffect(() => {
    getHealth()
      .then((data) => setApiStatus(data.status === 'ok' ? 'Connected' : 'Unavailable'))
      .catch(() => setApiStatus('Offline'))

    getDashboard()
      .then((data) => {
        setDashboard(data)
        setDashboardError(false)
      })
      .catch(() => setDashboardError(true))
  }, [])

  const salaryReceived = dashboard
    ? formatNaira(dashboard.salaryReceivedKobo)
    : dashboardError ? 'Unavailable' : 'Loading...'

  const allocated = dashboard
    ? formatNaira(dashboard.allocatedKobo)
    : dashboardError ? 'Unavailable' : 'Loading...'

  const remaining = dashboard
    ? formatNaira(dashboard.remainingKobo)
    : dashboardError ? 'Unavailable' : 'Loading...'

  const allocationPercentage = dashboard && dashboard.salaryReceivedKobo > 0
    ? Math.round((dashboard.allocatedKobo / dashboard.salaryReceivedKobo) * 100)
    : 0

  return (
    <div className="app-shell">
      <aside className="sidebar">
        <div className="brand">
          <div className="brand-icon">P</div>
          <span>Pay<span className="brand-light">Split</span></span>
        </div>

        <div className="nav-label">MAIN MENU</div>

        <nav className="navigation">
          <a className="nav-item active" href="#dashboard">
            <span>▦</span> Dashboard
          </a>
          <a className="nav-item" href="#allocations">
            <span>⇄</span> Allocations
          </a>
          <a className="nav-item" href="#transactions">
            <span>↗</span> Transactions
          </a>
          <a className="nav-item" href="#accounts">
            <span>▤</span> My Accounts
          </a>
        </nav>

        <div className="nav-label settings-label">PREFERENCES</div>

        <nav className="navigation">
          <a className="nav-item" href="#settings">
            <span>⚙</span> Settings
          </a>
          <a className="nav-item" href="#help">
            <span>?</span> Help & Support
          </a>
        </nav>

        <div className="sidebar-bottom">
          <div className="upgrade-card">
            <div className="upgrade-icon">✦</div>
            <strong>Take control of your money</strong>
            <p>Let PaySplit handle your salary distribution automatically.</p>
          </div>

          <div className="profile">
            <div className="avatar">AY</div>
            <div>
              <strong>Akanho Yusuf</strong>
              <small>Personal Account</small>
            </div>
            <span className="profile-menu">···</span>
          </div>
        </div>
      </aside>

      <main className="main-content" id="dashboard">
        <header className="topbar">
          <div>
            <p className="breadcrumb">Pages / Dashboard</p>
            <h2>Dashboard</h2>
          </div>

          <div className="topbar-actions">
            <label className="theme-selector">
  <span>Theme</span>
  <select
    value={theme}
    onChange={(event) => setTheme(event.target.value as Theme)}
    aria-label="Choose appearance theme"
  >
    <option value="light">☀ Light</option>
    <option value="dark">☾ Dark</option>
    <option value="system">⚙ System</option>
  </select>
</label>
            <button className="icon-button" aria-label="Notifications">♧</button>
            <div className="top-avatar">AY</div>
          </div>
        </header>

        <div className="demo-notice">
          <span>ⓘ</span>
          Demonstration dashboard — figures shown are sample data, not real account balances.
          <strong style={{ marginLeft: '12px' }}>
            API: {apiStatus}
          </strong>
        </div>

        {dashboardError && (
          <div className="demo-notice">
            Could not load dashboard data. Check that the PaySplit API is running.
          </div>
        )}

        <section className="welcome-section">
          <div>
            <h1>Good morning, Akanho 👋</h1>
            <p>Here's what's happening with your money today.</p>
          </div>
          <button className="date-button">▦ &nbsp; December 2026</button>
        </section>

        <section className="stats-grid">
          <article className="stat-card balance-card">
            <div className="stat-heading">
              <span>Total salary received</span>
              <span className="stat-icon green-icon">₦</span>
            </div>
            <h2>{salaryReceived}</h2>
            <p className="stat-footnote">December salary · Sample data</p>
          </article>

          <article className="stat-card">
            <div className="stat-heading">
              <span>Total allocated</span>
              <span className="stat-icon blue-icon">⇄</span>
            </div>
            <h2>{allocated}</h2>
            <p className="positive-text">
              {dashboard ? `${allocationPercentage}% of salary allocated` : 'Loading summary...'}
            </p>
          </article>

          <article className="stat-card">
            <div className="stat-heading">
              <span>Remaining balance</span>
              <span className="stat-icon purple-icon">◉</span>
            </div>
            <h2>{remaining}</h2>
            <p className="stat-footnote">Available for allocation</p>
          </article>

          <article className="stat-card">
            <div className="stat-heading">
              <span>Active allocation rules</span>
              <span className="stat-icon orange-icon">☷</span>
            </div>
            <h2>{dashboard ? dashboard.activeRules : '—'}</h2>
            <p className="stat-footnote">All rules enabled · Demo data</p>
          </article>
        </section>
        <section className="panel" style={{ marginBottom: '24px' }}>
  <div className="panel-heading">
    <div>
      <h3>Create allocation rule</h3>
      <p>Decide how your salary should be distributed.</p>
    </div>
  </div>

  <form
    onSubmit={(event) => {
      event.preventDefault()
      handleAddRule()
    }}
    style={{ display: 'grid', gap: '14px' }}
  >
    <input
      value={ruleName}
      onChange={(event) => setRuleName(event.target.value)}
      placeholder="Rule name (e.g. Emergency Savings)"
    />

    <select
      value={ruleCategory}
      onChange={(event) => setRuleCategory(event.target.value)}
    >
      <option value="Savings">Savings</option>
      <option value="Bills">Bills</option>
      <option value="Transfers">Transfers</option>
      <option value="Investment">Investment</option>
      <option value="Other">Other</option>
    </select>

    <select
      value={ruleType}
      onChange={(event) =>
        setRuleType(event.target.value as 'fixed' | 'percentage')
      }
    >
      <option value="fixed">Fixed amount (₦)</option>
      <option value="percentage">Percentage (%)</option>
    </select>

    <input
      type="number"
      min="0.01"
      step="0.01"
      value={ruleValue}
      onChange={(event) => setRuleValue(event.target.value)}
      placeholder={ruleType === 'fixed' ? 'Amount in naira' : 'Percentage'}
    />

    <input
      type="number"
      min="1"
      step="1"
      value={rulePriority}
      onChange={(event) => setRulePriority(event.target.value)}
      placeholder="Priority"
    />

    <input
      value={ruleDestination}
      onChange={(event) => setRuleDestination(event.target.value)}
      placeholder="Destination (e.g. savings account)"
    />

    {ruleError && (
      <p role="alert" style={{ color: '#dc2626' }}>
        {ruleError}
      </p>
    )}

  {ruleSuccess && (
    <p role="status" className="rule-success">
      {ruleSuccess}
    </p>
  )}

 <button type="submit" className="primary-button">
  {editingRuleId ? 'Save Changes' : 'Add allocation rule'}
</button>

{editingRuleId && (
  <button
    type="button"
    onClick={() => {
      setEditingRuleId(null)
      setRuleName('')
      setRuleValue('')
      setRulePriority('1')
      setRuleDestination('')
      setRuleError('')
    }}
  >
    Cancel Edit
  </button>
)}
  </form>
</section>
<section className="panel" style={{ marginBottom: '24px' }}>
  <div className="panel-heading">
    <div>
      <h3>Your allocation rules</h3>
      <p>{allocationRules.length} rules configured</p>
    </div>
  </div>

  {allocationRules.length === 0 ? (
    <p>No allocation rules yet. Create your first rule above.</p>
  ) : (
    allocationRules.map((rule) => (
  <div
    key={rule.id}
    style={{
      display: 'flex',
      justifyContent: 'space-between',
      alignItems: 'center',
      gap: '16px',
      padding: '14px 0',
      borderBottom: '1px solid var(--border-color)',
      flexWrap: 'wrap',
    }}
  >
    <div className="allocation-rule-details">
      <strong>
        {rule.name} {!rule.enabled && '(Paused)'}
      </strong>
      <p>{rule.category} · Priority {rule.priority}</p>
      <small>
        {rule.type === 'fixed'
          ? formatNaira(rule.value)
          : `${rule.value / 100}%`}
        {' · '}
        {rule.destination}
      </small>
    </div>
    <button
      type="button"
      onClick={() => handleToggleRule(rule.id)}
      style={{
        padding: '8px 12px',
        borderRadius: '6px',
        border: '1px solid var(--accent)',
        color: 'var(--accent)',
        background: 'var(--card-bg)',
        cursor: 'pointer',
      }}
    >
      {rule.enabled ? 'Pause' : 'Enable'}
    </button>
    <div style={{ display: 'flex', gap: '8px' }}>
      <button
        type="button"
        className="edit-rule-button"
        onClick={() => handleEditRule(rule)}
      >
        Edit
      </button>

      <button
        type="button"
        className="delete-rule-button"
        onClick={() => handleDeleteRule(rule.id)}
      >
        Delete
      </button>
    </div>
  </div>
))
  )}
</section>
        <section className="panel" style={{ marginBottom: '24px' }}>
  <div className="panel-heading">
    <div>
      <h3>Test salary allocation</h3>
      <p>Enter a salary to see how PaySplit distributes it.</p>
    </div>
  </div>

  <div style={{ display: 'flex', gap: '12px', flexWrap: 'wrap' }}>
    <input
      type="number"
      min="1"
      step="1"
      value={salaryInput}
      onChange={(event) => setSalaryInput(event.target.value)}
      placeholder="Enter salary in naira"
      style={{ padding: '12px', borderRadius: '8px', flex: '1', minWidth: '180px' }}
    />

    <button
      className="primary-button"
      onClick={handleCalculateAllocation}
      disabled={allocationLoading}
    >
      {allocationLoading ? 'Calculating...' : 'Calculate allocation'}
    </button>
  </div>

  {allocationError && (
    <p role="alert" style={{ color: '#dc2626', marginTop: '12px' }}>
      {allocationError}
    </p>
  )}

  {allocationResult && (
    <div style={{ marginTop: '20px' }}>
      <h4>Calculation result</h4>
      <p>Total allocated: {formatNaira(allocationResult.totalAllocatedKobo)}</p>
      <p>Remaining: {formatNaira(allocationResult.remainingKobo)}</p>

      {allocationResult.results.map((item) => (
        <div key={item.ruleId} style={{ padding: '12px 0', borderBottom: '1px solid #eee' }}>
          <strong>{item.name}</strong>
          <p>Requested: {formatNaira(item.requestedKobo)}</p>
          <p>Allocated: {formatNaira(item.allocatedKobo)}</p>
          {item.shortfallKobo > 0 && (
            <p style={{ color: '#dc2626' }}>
              Shortfall: {formatNaira(item.shortfallKobo)}
            </p>
          )}
        </div>
      ))}
    </div>
  )}
</section>
        <section className="content-grid">
          <article className="panel allocation-panel" id="allocations">
            <div className="panel-heading">
              <div>
                <h3>Salary allocation</h3>
                <p>How your December salary is distributed</p>
              </div>
              <button className="text-button">View rules →</button>
            </div>

            <div className="allocation-total">
              <div>
                <small>Total allocated</small>
                <h2>{allocated}</h2>
              </div>
              <span className="allocation-percent">
                {dashboard ? `${allocationPercentage}%` : '—'}
              </span>
            </div>

            <div className="progress-track">
              {allocations.map((item) => (
                <div
                  key={item.name}
                  style={{
                    width: `${item.percentage}%`,
                    backgroundColor: item.color,
                  }}
                />
              ))}
            </div>

            <div className="allocation-list">
              {allocations.map((item) => (
                <div className="allocation-row" key={item.name}>
                  <div className="allocation-name">
                    <span className="legend-dot" style={{ backgroundColor: item.color }} />
                    <div>
                      <strong>{item.name}</strong>
                      <small>{item.category}</small>
                    </div>
                  </div>
                  <div className="allocation-value">
                    <strong>{item.amount}</strong>
                    <small>{item.percentage}%</small>
                  </div>
                </div>
              ))}
            </div>
          </article>

          <article className="panel cycle-panel">
            <div className="panel-heading">
              <div>
                <h3>Next salary cycle</h3>
                <p>Your upcoming distribution</p>
              </div>
              <span className="calendar-icon">▦</span>
            </div>

            <div className="cycle-date">
              <div className="calendar-box">
                <small>JAN</small>
                <strong>09</strong>
              </div>
              <div>
                <strong>January salary</strong>
                <p>Expected salary date</p>
              </div>
            </div>

            <div className="cycle-divider" />

            <div className="cycle-detail">
              <span>Expected salary</span>
              <strong>₦500,000.00</strong>
            </div>
            <div className="cycle-detail">
              <span>Active rules</span>
              <strong>{dashboard ? `${dashboard.activeRules} allocations` : 'Loading...'}</strong>
            </div>

            <button className="primary-button">Manage allocations</button>
          </article>
        </section>

        <section className="panel transactions-panel" id="transactions">
          <div className="panel-heading">
            <div>
              <h3>Recent transactions</h3>
              <p>Latest activity across your allocations</p>
            </div>
            <button className="text-button">View all →</button>
          </div>

          <div className="table-wrapper">
            <table>
              <thead>
                <tr>
                  <th>DESTINATION</th>
                  <th>DATE</th>
                  <th>AMOUNT</th>
                  <th>STATUS</th>
                </tr>
              </thead>
              <tbody>
                {transactions.map((transaction) => (
                  <tr key={transaction.name}>
                    <td>
                      <div className="transaction-name">
                        <span className="transaction-icon">↗</span>
                        <strong>{transaction.name}</strong>
                      </div>
                    </td>
                    <td>{transaction.date}</td>
                    <td className="amount-cell">{transaction.amount}</td>
                    <td>
                      <span className={`status-badge ${transaction.status.toLowerCase()}`}>
                        {transaction.status}
                      </span>
                    </td>
                  </tr>
                ))}
              </tbody>
            </table>
          </div>
        </section>

        <footer className="footer">
          <span>© 2026 PaySplit. All rights reserved.</span>
          <span>Money management, made simpler.</span>
        </footer>
      </main>
    </div>
  )
}

export default App