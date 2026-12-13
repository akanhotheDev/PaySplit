import { useEffect, useState } from 'react'
import paysplitLogoBlue from './assets/paysplit-logo-blue.png'
import paysplitLogoBlack from './assets/paysplit-logo-black.png'
import {
  getHealth,
  getAdminOverview,
  getFinancialHistory,
  calculateAllocation,
  login,
  getAdminUsers,

  register,
  getToken,
  getUserEmail,
  getAllocationRules,
  getDestinations,
  createDestination,
  updateDestination,
  createAllocationRule,
  updateAllocationRule,
  deleteAllocationRule,
  logout,
} from './services/api'

import type { AdminUser } from './services/api'
import type {
  AllocationResponse,
  AllocationRule,
  AllocationRuleInput,
  Destination,
  CreateDestinationInput,
  SplitHistoryEntry,
  AdminOverview,
} from './services/api'
import './App.css'

function formatNaira(kobo: number): string {
  return new Intl.NumberFormat('en-NG', {
    style: 'currency',
    currency: 'NGN',
    minimumFractionDigits: 2,
  }).format(kobo / 100)
}

function App() {
  const [authenticated, setAuthenticated] = useState(() => Boolean(getToken()))
  const [showAuth, setShowAuth] = useState(false)
  const [mobileMenuOpen, setMobileMenuOpen] = useState(false)
  const [activePage, setActivePage] = useState('Home')
  const [adminOverview, setAdminOverview] = useState<AdminOverview | null>(null)
  const [adminUsers, setAdminUsers] = useState<AdminUser[]>([])
  const [authMode, setAuthMode] = useState<'login' | 'register'>('login')
  const [authEmail, setAuthEmail] = useState('')
  const [authFirstName, setAuthFirstName] = useState('')
  const [authLastName, setAuthLastName] = useState('')
  const [authPhoneNumber, setAuthPhoneNumber] = useState('')
  const [authPassword, setAuthPassword] = useState('')
  const [showAuthPassword, setShowAuthPassword] = useState(false)
  const [authError, setAuthError] = useState('')
  const [authLoading, setAuthLoading] = useState(false)

  useEffect(() => {
    if (!authenticated) return

    let active = true

    getAdminOverview()
      .then((overview) => {
        if (active) setAdminOverview(overview)
      })
      .catch(() => {
        if (active) setAdminOverview(null)
      })
    getAdminUsers()
      .then((users) => {
        if (active) setAdminUsers(users)
      })
      .catch((error) => {
        console.error('ADMIN USERS ERROR:', error)
        if (active) setAdminUsers([])
      })

    return () => {
      active = false
    }
  }, [authenticated])

  async function handleAuthSubmit(event: React.FormEvent<HTMLFormElement>) {
    event.preventDefault()
    setAuthError('')
    setAuthLoading(true)

    try {
      if (authMode === 'register') {
        await register(authEmail.trim(), authPassword, authFirstName.trim(), authLastName.trim(), authPhoneNumber.trim())
      } else {
        await login(authEmail.trim(), authPassword)
      }

      setAuthenticated(true)
    } catch (error) {
      setAuthError(
        error instanceof Error ? error.message : 'Authentication failed.',
      )
    } finally {
      setAuthLoading(false)
    }
  }

  function handleLogout() {
  logout()
  setAuthenticated(false)
  setAuthPassword('')
  setAuthEmail('')
  setShowAuthPassword(false)

  setAdminOverview(null)
  setAdminUsers([])
  setActivePage('Home')
  setAllocationRules([])
  setDestinations([])
  setFinancialHistory([])
  setFinancialHistoryError(false)
  setFinancialHistoryLoading(false)
}

  const [apiStatus, setApiStatus] = useState('Checking...')
  const [financialHistory, setFinancialHistory] = useState<SplitHistoryEntry[]>([])
  const [financialHistoryError, setFinancialHistoryError] = useState(false)
  const [financialHistoryLoading, setFinancialHistoryLoading] = useState(false)
  const [salaryInput, setSalaryInput] = useState('')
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
const [allocationRules, setAllocationRules] = useState<AllocationRule[]>([])
const [destinations, setDestinations] = useState<Destination[]>([])
const [destinationForm, setDestinationForm] = useState<CreateDestinationInput>({
  name: '',
  type: 'savings',
  accountName: '',
  accountNumber: '',
  bankName: '',
})
const [destinationError, setDestinationError] = useState('')
const [destinationSuccess, setDestinationSuccess] = useState('')
const [destinationLoading, setDestinationLoading] = useState(false)

const [walletModalOpen, setWalletModalOpen] = useState(false)
const [editingWalletId, setEditingWalletId] = useState<string | null>(null)
const [selectedWalletId, setSelectedWalletId] = useState<string | null>(null)
const [walletActivitySearch, setWalletActivitySearch] = useState('')
const [walletActivityFilter, setWalletActivityFilter] = useState<'All' | 'Money in' | 'Money out'>('All')


const [ruleName, setRuleName] = useState('')
const [ruleCategory, setRuleCategory] = useState('Savings')
const [ruleType, setRuleType] = useState<'fixed' | 'percentage'>('fixed')
const [ruleValue, setRuleValue] = useState('')
const [rulePriority, setRulePriority] = useState('1')
const [ruleDestination, setRuleDestination] = useState('')
const [ruleDestinationType, setRuleDestinationType] = useState<'savings' | 'bank_transfer'>('savings')
const [ruleError, setRuleError] = useState('')
const [ruleSuccess, setRuleSuccess] = useState('')
const [editingRuleId, setEditingRuleId] = useState<string | null>(null)
const [ruleModalOpen, setRuleModalOpen] = useState(false)
const [ruleSearch, setRuleSearch] = useState('')
const [ruleFilter, setRuleFilter] = useState<'All' | 'Active' | 'Paused'>('All')

useEffect(() => {
  let active = true

  if (!authenticated) return

  Promise.all([getAllocationRules(), getDestinations()])
    .then(([rules, userDestinations]) => {
      if (!active) return
      setAllocationRules(rules)
      setDestinations(userDestinations)
    })
    .catch((error) => {
      if (!active) return
      setRuleError(
        error instanceof Error
          ? error.message
          : 'Could not load your allocation data.',
      )
    })

  return () => {
    active = false
  }
}, [authenticated])


async function handleUpdateDestination(event: React.FormEvent<HTMLFormElement>) {
  event.preventDefault()

  if (!editingWalletId) return

  setDestinationError('')
  setDestinationSuccess('')
  setDestinationLoading(true)

  try {
    const updated = await updateDestination(editingWalletId, {
      ...destinationForm,
      name: destinationForm.name.trim(),
      accountName: destinationForm.accountName.trim(),
      accountNumber: destinationForm.accountNumber.trim(),
      bankName: destinationForm.bankName.trim(),
    })

    setDestinations((current) =>
      current.map((item) => item.id === updated.id ? updated : item),
    )
    setEditingWalletId(null)
    setWalletModalOpen(false)
    setDestinationSuccess('Wallet updated successfully.')
  } catch (error) {
    setDestinationError(
      error instanceof Error ? error.message : 'Could not update wallet.',
    )
  } finally {
    setDestinationLoading(false)
  }
}

async function handleCreateDestination(event: React.FormEvent<HTMLFormElement>) {
  event.preventDefault()
  setDestinationError('')
  setDestinationSuccess('')
  setDestinationLoading(true)

  try {
    const created = await createDestination({
      ...destinationForm,
      type: activePage === 'Beneficiaries' ? 'bank_transfer' : 'savings',
      name: destinationForm.name.trim(),
      accountName: destinationForm.accountName.trim(),
      accountNumber: destinationForm.accountNumber.trim(),
      bankName: destinationForm.bankName.trim(),
    })
    setDestinations((current) => [...current, created])
    setDestinationForm({
      name: '',
      type: 'savings',
      accountName: '',
      accountNumber: '',
      bankName: '',
    })
    setDestinationSuccess('Destination saved successfully.')
  } catch (error) {
    setDestinationError(
      error instanceof Error ? error.message : 'Could not save destination.',
    )
  } finally {
    setDestinationLoading(false)
  }
}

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
async function handleAddRule() {
  setRuleError('')
  setRuleSuccess('')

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
  const existingRule = allocationRules.find(
    (rule) => rule.id === editingRuleId,
  )

  const input: AllocationRuleInput = {
    name: ruleName.trim(),
    category: ruleCategory,
    type: ruleType,
    value: Math.round(value * 100),
    priority,
    destinationId: ruleDestination,
    enabled: existingRule?.enabled ?? true,
  }

  try {
    const savedRule = editingRuleId
      ? await updateAllocationRule(editingRuleId, input)
      : await createAllocationRule(input)

    setAllocationRules((currentRules) =>
      wasEditing
        ? currentRules.map((rule) =>
            rule.id === savedRule.id ? savedRule : rule,
          )
        : [...currentRules, savedRule],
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
    setRuleModalOpen(false)
  } catch (error) {
    setRuleError(
      error instanceof Error
        ? error.message
        : 'Could not save allocation rule.',
    )
  }
}

async function handleDeleteRule(ruleId: string) {
  setRuleError('')
  setRuleSuccess('')

  try {
    await deleteAllocationRule(ruleId)
    setAllocationRules((currentRules) =>
      currentRules.filter((rule) => rule.id !== ruleId),
    )
    setRuleSuccess('Allocation rule deleted successfully.')
  } catch (error) {
    setRuleError(
      error instanceof Error
        ? error.message
        : 'Could not delete allocation rule.',
    )
  }
}

async function handleToggleRule(ruleId: string) {
  setRuleError('')
  setRuleSuccess('')

  const rule = allocationRules.find((item) => item.id === ruleId)
  if (!rule) return

  const input: AllocationRuleInput = {
    name: rule.name,
    category: rule.category,
    type: rule.type,
    value: rule.value,
    priority: rule.priority,
    destinationId: rule.destination,
    enabled: !rule.enabled,
  }

  try {
    const updatedRule = await updateAllocationRule(ruleId, input)
    setAllocationRules((currentRules) =>
      currentRules.map((item) =>
        item.id === ruleId ? updatedRule : item,
      ),
    )
    setRuleSuccess(
      updatedRule.enabled ? 'Allocation rule enabled.' : 'Allocation rule paused.',
    )
  } catch (error) {
    setRuleError(
      error instanceof Error
        ? error.message
        : 'Could not update allocation rule.',
    )
  }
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
  setRuleDestinationType(
    destinations.find((item) => item.id === rule.destination)?.type === 'bank_transfer'
      ? 'bank_transfer'
      : 'savings',
  )
  setRuleError('')
  setRuleModalOpen(true)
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
    let active = true

    getHealth()
      .then((data) => {
        if (active) {
          setApiStatus(data.status === 'ok' ? 'Connected' : 'Unavailable')
        }
      })
      .catch(() => {
        if (active) setApiStatus('Offline')
      })

    if (!authenticated) {
  return () => {
    active = false
  }
}

    setFinancialHistoryLoading(true)

    getFinancialHistory()
      .then((entries) => {
        if (!active) return
        setFinancialHistory(entries)
        setFinancialHistoryError(false)
      })
      .catch(() => {
        if (active) setFinancialHistoryError(true)
      })
      .finally(() => {
        if (active) setFinancialHistoryLoading(false)
      })

    return () => {
      active = false
    }
  }, [authenticated])

  const salaryReceivedKobo = financialHistory.reduce(
    (total, entry) => total + entry.amountKobo,
    0,
  )
  const allocatedKobo = financialHistory.reduce(
    (total, entry) => total + entry.allocatedAmountKobo,
    0,
  )
  const remainingKobo = financialHistory.reduce(
    (total, entry) => total + entry.remainingAmountKobo,
    0,
  )

  const salaryReceived = financialHistoryError
    ? 'Unavailable'
    : formatNaira(salaryReceivedKobo)

  const allocated = financialHistoryError
    ? 'Unavailable'
    : formatNaira(allocatedKobo)

  const remaining = financialHistoryError
    ? 'Unavailable'
    : formatNaira(remainingKobo)

  const allocationPercentage = salaryReceivedKobo > 0
    ? Math.round((allocatedKobo / salaryReceivedKobo) * 100)
    : 0

  const activeRuleCount = allocationRules.filter((rule) => rule.enabled).length

  const filteredRules = allocationRules.filter((rule) => {
    const matchesSearch = `${rule.name} ${rule.destination} ${rule.category}`
      .toLowerCase()
      .includes(ruleSearch.trim().toLowerCase())

    const matchesFilter =
      ruleFilter === 'All' ||
      (ruleFilter === 'Active' && rule.enabled) ||
      (ruleFilter === 'Paused' && !rule.enabled)

    return matchesSearch && matchesFilter
  })


  const allocationColors = ['#16a36a', '#5685ed', '#e6a23c', '#9467db', '#d45d79']

  const allocationDisplay = allocationRules
    .filter((rule) => rule.enabled)
    .map((rule, index) => {
      const percentage = rule.type === 'percentage'
        ? rule.value / 100
        : salaryReceivedKobo > 0
          ? (rule.value / salaryReceivedKobo) * 100
          : 0

      return {
        ...rule,
        color: allocationColors[index % allocationColors.length],
        percentage: Math.max(0, Math.min(100, percentage)),
        valueLabel: rule.type === 'fixed'
          ? formatNaira(rule.value)
          : `${(rule.value / 100).toFixed(2)}%`,
        detailLabel: rule.type === 'fixed' ? 'Fixed amount' : 'Percentage of salary',
      }
    })

  if (!authenticated && !showAuth) {
    return (
      <div className="landing-page">
        <header className="landing-nav">
          <a className="landing-brand" href="#" onClick={(e) => e.preventDefault()}>
            <img className="landing-logo" src={paysplitLogoBlue} alt="PaySplit" />
          </a>
          <nav className={`landing-links ${mobileMenuOpen ? 'mobile-open' : ''}`} aria-label="Main navigation">
            <a className="selected" href="#home" onClick={() => setMobileMenuOpen(false)}>Home</a>
            <a href="#company" onClick={() => setMobileMenuOpen(false)}>Company</a>
            <a href="#blog" onClick={() => setMobileMenuOpen(false)}>Blog</a>
            <a href="#pricing" onClick={() => setMobileMenuOpen(false)}>Pricing</a>
            <a href="#pages" onClick={() => setMobileMenuOpen(false)}>Pages <span>⌄</span></a>
          </nav>
          <button
            type="button"
            className="landing-menu-toggle"
            aria-label={mobileMenuOpen ? 'Close navigation menu' : 'Open navigation menu'}
            aria-expanded={mobileMenuOpen}
            onClick={() => setMobileMenuOpen(!mobileMenuOpen)}
          >
            {mobileMenuOpen ? '✕' : '☰'}
          </button>
          <button className="landing-nav-cta" onClick={() => {
            setAuthMode('register')
            setShowAuth(true)
          }}>Get Started <span>→</span></button>
        </header>

        <main className="landing-hero" id="home">
          <div className="landing-copy">
            <h1>Manage Your Finances<br />Easier Than Ever</h1>
            <p>
              Take control of your money with smarter salary management.
              <br className="desktop-break" />
              Automate your finances and make every payday count.
            </p>
            <div className="landing-actions">
              <button className="landing-primary" onClick={() => {
                setAuthMode('register')
                setShowAuth(true)
              }}>Get Started <span>→</span></button>
              <button className="landing-login" onClick={() => {
                setAuthMode('login')
                setShowAuth(true)
              }}>Login <span>→</span></button>
            </div>
          </div>

          <div className="landing-card-scene" aria-hidden="true">
            <div className="landing-card landing-card-blue">
              <div className="landing-card-brand"><span>◆</span> Paysplit</div>
              <span className="landing-contactless">)))</span>
            </div>
            <div className="landing-card landing-card-dark">
              <div className="landing-card-brand"><span>◆</span> Paysplit</div>
              <span className="landing-contactless">)))</span>
            </div>
            <div className="landing-card landing-card-white">
              <div className="landing-card-top">
                <div className="landing-card-brand"><span>◆</span> Paysplit</div>
                <span className="landing-contactless">)))</span>
              </div>
              <div className="landing-card-number">Card Number</div>
              <div className="landing-card-digits">•••• &nbsp; •••• &nbsp; •••• &nbsp; 4829</div>
              <div className="landing-card-bottom">
                <span> CARD HOLDER<br /><strong>PAYSplit USER</strong></span>
                <span>VALID THRU<br /><strong>12/28</strong></span>
              </div>
            </div>
          </div>
        </main>
      </div>
    )
  }

  if (!authenticated) {
    return (
      <div className="auth-page">
        <form className="auth-card" autoComplete="off" onSubmit={handleAuthSubmit}>
          <button
            type="button"
            className="auth-back-home"
            onClick={() => setShowAuth(false)}
          >
            ← Back to home
          </button>
          <label className="auth-theme-selector">
            <span>Appearance</span>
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

          <div className="brand">
            <img
              className="auth-logo"
              src={theme === 'dark' ? paysplitLogoBlue : paysplitLogoBlack}
              alt="PaySplit"
            />
          </div>

          <h1>{authMode === 'login' ? 'Welcome back' : 'Create your account'}</h1>
          <p>
            {authMode === 'login'
              ? 'Sign in to manage your salary allocations.'
              : 'Create an account to get started with PaySplit.'}
          </p>

          {authMode === 'register' && (
            <>
              <div className="auth-name-grid">
                <div>
                  <label htmlFor="auth-first-name">First name</label>
                  <input id="auth-first-name" autoComplete="given-name" required value={authFirstName} onChange={(event) => setAuthFirstName(event.target.value)} />
                </div>
                <div>
                  <label htmlFor="auth-last-name">Last name</label>
                  <input id="auth-last-name" autoComplete="family-name" required value={authLastName} onChange={(event) => setAuthLastName(event.target.value)} />
                </div>
              </div>

              <label htmlFor="auth-phone">Phone number</label>
              <input id="auth-phone" type="tel" autoComplete="tel" required value={authPhoneNumber} onChange={(event) => setAuthPhoneNumber(event.target.value)} />
            </>
          )}

          <label htmlFor="auth-email">Email address</label>
          <input
            id="auth-email"
            type="email"
            name="paysplit-email"
            autoComplete="off"
            required
            value={authEmail}
            onChange={(event) => setAuthEmail(event.target.value)}
          />

          <label htmlFor="auth-password">Password</label>
          <div className="password-field">
            <input
              id="auth-password"
              type={showAuthPassword ? 'text' : 'password'}
              autoComplete={authMode === 'login' ? 'current-password' : 'new-password'}
              minLength={8}
              required
              value={authPassword}
              onChange={(event) => setAuthPassword(event.target.value)}
            />
            <button
              type="button"
              className="password-toggle"
              aria-label={showAuthPassword ? 'Hide password' : 'Show password'}
              onClick={() => setShowAuthPassword(!showAuthPassword)}
            >
              {showAuthPassword ? 'Hide' : 'Show'}
            </button>
          </div>

          {authError && <p role="alert" className="auth-error">{authError}</p>}

          <button className="primary-button" type="submit" disabled={authLoading}>
            {authLoading
              ? 'Please wait...'
              : authMode === 'login' ? 'Sign in' : 'Create account'}
          </button>

          <p className="auth-switch">
            {authMode === 'login' ? "Don't have an account?" : 'Already registered?'}
            {' '}
            <button
              type="button"
              className="text-button"
              onClick={() => {
                setAuthMode(authMode === 'login' ? 'register' : 'login')
                setAuthError('')
                setAuthEmail('')
                setAuthPassword('')
                setShowAuthPassword(false)
              }}
            >
              {authMode === 'login' ? 'Create one' : 'Sign in'}
            </button>
          </p>
        </form>
      </div>
    )
  }

  return (
    <div className="app-shell">
      <aside className="sidebar">
        <div className="brand sidebar-brand">
          <img
            className="sidebar-logo"
            src={paysplitLogoBlue}
            alt="PaySplit"
          />
        </div>

        <div className="nav-label">MAIN MENU</div>

        <nav className="navigation" aria-label="Main menu">
          {[
            ['Home', '▦'],
            ['Split Rules', '⇄'],
            ['Transactions', '↗'],
            ['Wallets', '▤'],
            ['Beneficiaries', '♧'],
            ...(adminOverview ? [['Admin', '◈']] : []),
          ].map(([page, icon]) => (
            <button
              key={page}
              type="button"
              className={`nav-item ${activePage === page ? 'active' : ''}`}
              aria-current={activePage === page ? 'page' : undefined}
              onClick={() => setActivePage(page)}
            >
              <span>{icon}</span> {page}
            </button>
          ))}
        </nav>

        <div className="nav-label settings-label">PREFERENCES</div>

        <nav className="navigation" aria-label="Preferences">
          {[
            ['Settings', '⚙'],
            ['Help & Support', '?'],
          ].map(([page, icon]) => (
            <button
              key={page}
              type="button"
              className={`nav-item ${activePage === page ? 'active' : ''}`}
              aria-current={activePage === page ? 'page' : undefined}
              onClick={() => setActivePage(page)}
            >
              <span>{icon}</span> {page}
            </button>
          ))}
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
              <strong>{getUserEmail() || 'PaySplit User'}</strong>
              <small>Personal Account</small>
            </div>
            <span className="profile-menu">···</span>
          </div>
        </div>
      </aside>

      <main className="main-content" id="dashboard">
        <header className="topbar">
          <div>
            <p className="breadcrumb">Pages / {activePage}</p>
            <h2>{activePage}</h2>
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
            <button className="secondary-button" type="button" onClick={handleLogout}>
              Log out
            </button>
            <div className="top-avatar">AY</div>
          </div>
        </header>

        {activePage !== 'Home' && (
          <section className="panel" style={{ marginTop: '24px' }}>
            {activePage === 'Admin' && (
              <>
                <div className="panel-heading">
                  <div>
                    <h3>Administration overview</h3>
                    <p>Monitor PaySplit users and account roles.</p>
                  </div>
                  <span className="positive-text">Administrator access</span>
                </div>

                {adminOverview && (
                <div className="stats-grid" style={{
                  gridTemplateColumns: 'repeat(auto-fit, minmax(190px, 1fr))',
                }}>
                  <article className="stat-card">
                    <div className="stat-heading">
                      <span>Total users</span>
                      <span className="stat-icon blue-icon">♙</span>
                    </div>
                    <h2>{adminOverview.totalUsers.toLocaleString()}</h2>
                    <p className="stat-footnote">Registered PaySplit accounts</p>
                  </article>

                  <article className="stat-card">
                    <div className="stat-heading">
                      <span>Administrators</span>
                      <span className="stat-icon purple-icon">◆</span>
                    </div>
                    <h2>{adminOverview.adminUsers.toLocaleString()}</h2>
                    <p className="stat-footnote">Accounts with admin privileges</p>
                  </article>

                  <article className="stat-card">
                    <div className="stat-heading">
                      <span>Regular users</span>
                      <span className="stat-icon green-icon">♧</span>
                    </div>
                    <h2>{adminOverview.regularUsers.toLocaleString()}</h2>
                    <p className="stat-footnote">Standard user accounts</p>
                  </article>
                </div>
                )}

                <section className="panel">
  <div className="panel-heading">
    <div>
      <h3>Registered users</h3>
      <p>View PaySplit accounts and their access roles.</p>
    </div>
    <span>{adminUsers.length} accounts</span>
  </div>

  <div style={{ overflowX: 'auto' }}>
    <table style={{ width: '100%', borderCollapse: 'collapse', textAlign: 'left' }}>
      <thead>
        <tr>
          <th>Email</th>
          <th>Name</th>
          <th>Phone</th>
          <th>Role</th>
        </tr>
      </thead>
      <tbody>
        {adminUsers.map((user) => (
          <tr key={user.id}>
            <td>{user.email}</td>
            <td>{`${user.firstName} ${user.lastName}`.trim() || '—'}</td>
            <td>{user.phoneNumber || '—'}</td>
            <td>
              <span className="positive-text">
                {user.role}
              </span>
            </td>
          </tr>
        ))}
        {adminUsers.length === 0 && (
          <tr>
            <td colSpan={4}>No users found.</td>
          </tr>
        )}
      </tbody>
    </table>
  </div>
</section>
              </>
            )}

            {activePage === 'Admin' && !adminOverview && (
              <div>
                <h3>Admin overview unavailable</h3>
                <p>Your administrator access could not be verified. Return to Home and sign in again.</p>
              </div>
            )}

            {activePage === 'Split Rules' && (
              <>
                <section className="split-overview">
                  <div className="split-overview-heading">
                    <div>
                      <span className="split-eyebrow">SALARY OVERVIEW</span>
                      <h3>Your money, organised.</h3>
                      <p>See how your salary is distributed across your rules.</p>
                    </div>
                    <button
                      type="button"
                      className="primary-button"
                      onClick={() => {
                        setEditingRuleId(null)
                        setRuleName('')
                        setRuleCategory('Savings')
                        setRuleType('fixed')
                        setRuleValue('')
                        setRulePriority('1')
                        setRuleDestination('')
                        setRuleDestinationType('savings')
                        setRuleError('')
                        setRuleSuccess('')
                        setRuleModalOpen(true)
                      }}
                    >
                      + Create split rule
                    </button>
                  </div>

                  <div className="split-summary-grid">
                    <article className="split-summary-card">
                      <span>Monthly salary income</span>
                      <strong>{salaryReceived}</strong>
                      <small>Total salary received</small>
                    </article>
                    <article className="split-summary-card">
                      <span>Total allocated</span>
                      <strong>{allocated}</strong>
                      <small>{activeRuleCount} active rules</small>
                    </article>
                    <article className="split-summary-card">
                      <span>Remaining balance</span>
                      <strong>{remaining}</strong>
                      <small>Not yet allocated</small>
                    </article>
                  </div>

                  <div className="split-progress-heading">
                    <span>Allocation progress</span>
                    <strong>{allocationPercentage}%</strong>
                  </div>
                  <div
                    className="split-progress-track"
                    role="progressbar"
                    aria-label="Salary allocation progress"
                    aria-valuenow={Math.min(100, allocationPercentage)}
                    aria-valuemin={0}
                    aria-valuemax={100}
                  >
                    {allocationDisplay.map((item) => (
                      <span
                        key={item.id}
                        style={{
                          width: `${item.percentage}%`,
                          backgroundColor: item.color,
                        }}
                        title={`${item.name}: ${item.valueLabel}`}
                      />
                    ))}
                  </div>
                  {allocationDisplay.length > 0 && (
                    <div className="split-legend">
                      {allocationDisplay.map((item) => (
                        <span key={item.id}>
                          <i style={{ backgroundColor: item.color }} />
                          {item.name}
                        </span>
                      ))}
                    </div>
                  )}
                </section>

                <section className="split-rules-section">
                  <div className="split-table-heading">
                    <div>
                      <span className="split-eyebrow">AUTOMATION</span>
                      <h3>All salary rules</h3>
                      <p>Manage how your salary is automatically distributed.</p>
                    </div>
                    <span className="split-rule-count">
                      {allocationRules.length} rules
                    </span>
                  </div>

                  <div className="split-toolbar">
                    <input
                      type="search"
                      className="split-search"
                      value={ruleSearch}
                      onChange={(event) => setRuleSearch(event.target.value)}
                      placeholder="Search rules or destinations..."
                      aria-label="Search salary rules"
                    />
                    <div className="split-filters" aria-label="Filter salary rules">
                      {(['All', 'Active', 'Paused'] as const).map((filter) => (
                        <button
                          key={filter}
                          type="button"
                          className={ruleFilter === filter ? 'active' : ''}
                          onClick={() => setRuleFilter(filter)}
                          aria-pressed={ruleFilter === filter}
                        >
                          {filter}
                        </button>
                      ))}
                    </div>
                  </div>

                  {ruleError && !ruleModalOpen && (
                    <p role="alert" className="split-feedback split-error">{ruleError}</p>
                  )}
                  {ruleSuccess && (
                    <p role="status" className="split-feedback split-success">{ruleSuccess}</p>
                  )}

                  <div className="split-table-wrap">
                    <table className="split-table">
                      <thead>
                        <tr>
                          <th>Rule name</th>
                          <th>Destination</th>
                          <th>Method</th>
                          <th>Date created</th>
                          <th>Monthly allocation</th>
                          <th>Status</th>
                          <th>Actions</th>
                        </tr>
                      </thead>
                      <tbody>
                        {filteredRules.map((rule) => {
                          const destination = destinations.find(
                            (item) => item.id === rule.destination,
                          )
                          return (
                            <tr key={rule.id}>
                              <td>
                                <strong>{rule.name}</strong>
                                <small>{rule.category} · Priority {rule.priority}</small>
                              </td>
                              <td>{destination?.name ?? rule.destination}</td>
                              <td>{rule.type === 'fixed' ? 'Fixed amount' : 'Percentage'}</td>
                              <td>—</td>
                              <td>
                                {rule.type === 'fixed'
                                  ? formatNaira(rule.value)
                                  : `${(rule.value / 100).toFixed(2)}%`}
                              </td>
                              <td>
                                <span className={`split-status ${rule.enabled ? 'enabled' : 'paused'}`}>
                                  {rule.enabled ? 'Active' : 'Paused'}
                                </span>
                              </td>
                              <td>
                                <div className="split-actions">
                                  <button type="button" onClick={() => handleEditRule(rule)} aria-label={`Edit ${rule.name}`}>Edit</button>
                                  <button type="button" onClick={() => handleToggleRule(rule.id)}>
                                    {rule.enabled ? 'Pause' : 'Enable'}
                                  </button>
                                  <button type="button" className="delete" onClick={() => handleDeleteRule(rule.id)} aria-label={`Delete ${rule.name}`}>Delete</button>
                                </div>
                              </td>
                            </tr>
                          )
                        })}
                        {filteredRules.length === 0 && (
                          <tr>
                            <td colSpan={7} className="split-empty">
                              {allocationRules.length === 0
                                ? 'No salary rules yet. Create your first split rule to get started.'
                                : 'No rules match your search or selected filter.'}
                            </td>
                          </tr>
                        )}
                      </tbody>
                    </table>
                  </div>
                </section>

                <details className="split-simulator">
                  <summary>Test salary allocation</summary>
                  <p>Enter a salary to preview how PaySplit distributes it.</p>
                  <div className="split-simulator-controls">
                    <input
                      type="number"
                      min="1"
                      step="1"
                      value={salaryInput}
                      onChange={(event) => setSalaryInput(event.target.value)}
                      placeholder="Enter salary in naira"
                    />
                    <button
                      className="primary-button"
                      onClick={handleCalculateAllocation}
                      disabled={allocationLoading}
                    >
                      {allocationLoading ? 'Calculating...' : 'Calculate allocation'}
                    </button>
                  </div>
                  {allocationError && <p role="alert" className="split-error">{allocationError}</p>}
                  {allocationResult && (
                    <div className="split-calculation-result">
                      <h4>Calculation result</h4>
                      <p>Total allocated: {formatNaira(allocationResult.totalAllocatedKobo)}</p>
                      <p>Remaining: {formatNaira(allocationResult.remainingKobo)}</p>
                      {allocationResult.results.map((item) => (
                        <div key={item.ruleId}>
                          <strong>{item.name}</strong>
                          <p>Requested: {formatNaira(item.requestedKobo)}</p>
                          <p>Allocated: {formatNaira(item.allocatedKobo)}</p>
                          {item.shortfallKobo > 0 && (
                            <p className="split-error">Shortfall: {formatNaira(item.shortfallKobo)}</p>
                          )}
                        </div>
                      ))}
                    </div>
                  )}
                </details>

                {ruleModalOpen && (
                  <div
                    className="split-modal-backdrop"
                    onMouseDown={(event) => {
                      if (event.target === event.currentTarget) setRuleModalOpen(false)
                    }}
                  >
                    <section
                      className="split-modal"
                      role="dialog"
                      aria-modal="true"
                      aria-labelledby="split-modal-title"
                    >
                      <div className="split-modal-heading">
                        <div>
                          <span className="split-eyebrow">SALARY AUTOMATION</span>
                          <h3 id="split-modal-title">
                            {editingRuleId ? 'Edit split rule' : 'Create split rule'}
                          </h3>
                          <p>Choose where your money should go and how much to allocate.</p>
                        </div>
                        <button
                          type="button"
                          className="split-modal-close"
                          onClick={() => setRuleModalOpen(false)}
                          aria-label="Close dialog"
                        >
                          ×
                        </button>
                      </div>

                      <form
                        className="split-modal-form"
                        onSubmit={(event) => {
                          event.preventDefault()
                          handleAddRule()
                        }}
                      >
                        <label>
                          Rule name
                          <input
                            value={ruleName}
                            onChange={(event) => setRuleName(event.target.value)}
                            placeholder="e.g. Monthly savings"
                            required
                          />
                        </label>

                        <div className="split-modal-two">
                          <label>
                            Priority
                            <input
                              type="number"
                              min="1"
                              step="1"
                              value={rulePriority}
                              onChange={(event) => setRulePriority(event.target.value)}
                              required
                            />
                          </label>
                          <label>
                            Category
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
                          </label>
                        </div>

                        <label>
                          Destination type
                          <select
                            value={ruleDestinationType}
                            onChange={(event) => {
                              setRuleDestinationType(event.target.value as 'savings' | 'bank_transfer')
                              setRuleDestination('')
                            }}
                          >
                            <option value="savings">Wallet</option>
                            <option value="bank_transfer">Beneficiary</option>
                          </select>
                        </label>

                        <label>
                          Select destination
                          <select
                            value={ruleDestination}
                            onChange={(event) => setRuleDestination(event.target.value)}
                            required
                          >
                            <option value="">Choose a destination</option>
                            {destinations
                              .filter((item) => item.type === ruleDestinationType)
                              .map((item) => (
                                <option key={item.id} value={item.id}>{item.name}</option>
                              ))}
                          </select>
                        </label>

                        <div className="split-modal-two">
                          <label>
                            Allocation method
                            <select
                              value={ruleType}
                              onChange={(event) => setRuleType(event.target.value as 'fixed' | 'percentage')}
                            >
                              <option value="fixed">Fixed amount (₦)</option>
                              <option value="percentage">Percentage (%)</option>
                            </select>
                          </label>
                          <label>
                            {ruleType === 'fixed' ? 'Amount (₦)' : 'Percentage (%)'}
                            <input
                              type="number"
                              min="0.01"
                              max={ruleType === 'percentage' ? '100' : undefined}
                              step="0.01"
                              value={ruleValue}
                              onChange={(event) => setRuleValue(event.target.value)}
                              placeholder={ruleType === 'fixed' ? 'Enter amount' : 'Enter percentage'}
                              required
                            />
                          </label>
                        </div>

                        {destinations.filter((item) => item.type === ruleDestinationType).length === 0 && (
                          <p className="split-modal-hint">
                            No {ruleDestinationType === 'savings' ? 'wallets' : 'beneficiaries'} found. Create one first from the {ruleDestinationType === 'savings' ? 'Wallets' : 'Beneficiaries'} page.
                          </p>
                        )}

                        {ruleError && <p role="alert" className="split-error">{ruleError}</p>}

                        <div className="split-modal-actions">
                          <button type="button" className="split-cancel-button" onClick={() => setRuleModalOpen(false)}>
                            Cancel
                          </button>
                          <button type="submit" className="primary-button">
                            {editingRuleId ? 'Save changes' : 'Activate split rule'}
                          </button>
                        </div>
                      </form>
                    </section>
                  </div>
                )}
              </>
            )}

            {activePage === 'Transactions' && (
              <>
                <div className="panel-heading">
                  <div>
                    <h3>Salary receipt history</h3>
                    <p>Recorded incoming salary payments.</p>
                  </div>
                </div>
                {financialHistoryLoading ? (
                  <p>Loading transaction history...</p>
                ) : financialHistoryError ? (
                  <p role="alert">Transaction history is currently unavailable.</p>
                ) : financialHistory.length === 0 ? (
                  <p>No salary receipts have been recorded yet.</p>
                ) : (
                  <div className="table-wrapper">
                    <table>
                      <thead>
                        <tr><th>Provider</th><th>Date</th><th>Amount</th><th>Status</th></tr>
                      </thead>
                      <tbody>
                        {financialHistory.map((entry) => (
                          <tr key={entry.receiptId}>
                            <td>{entry.provider}</td>
                            <td>{new Date(entry.receivedAt).toLocaleDateString('en-NG')}</td>
                            <td>{formatNaira(entry.amountKobo)}</td>
                            <td>{entry.splitStatus.replaceAll('_', ' ')}</td>
                          </tr>
                        ))}
                      </tbody>
                    </table>
                  </div>
                )}
              </>
            )}

            {(activePage === 'Wallets' || activePage === 'Beneficiaries') && (() => {
              const isBeneficiary = activePage === 'Beneficiaries'
              const visible = destinations.filter((item) =>
                isBeneficiary
                  ? item.type === 'bank_transfer'
                  : item.type === 'savings'
              )

              if (selectedWalletId && !isBeneficiary) {
                const wallet = destinations.find((item) => item.id === selectedWalletId)

                if (wallet) {
                  return (
                    <div className="destinations-page wallet-detail-page">
                      <button
                        type="button"
                        className="destination-view-button"
                        onClick={() => setSelectedWalletId(null)}
                      >
                        ← Back to wallets
                      </button>

                      <div className="destinations-heading">
                        <div>
                          <span className="section-eyebrow">SAVINGS WALLET</span>
                          <h2>{wallet.name}</h2>
                          <p>{wallet.accountName || 'Personal savings'}</p>
                        </div>
                        <button
                          type="button"
                          className="destination-create-button"
                          onClick={() => {
                            setEditingWalletId(wallet.id)
                            setDestinationForm({
                              name: wallet.name,
                              type: wallet.type,
                              accountName: wallet.accountName,
                              accountNumber: wallet.accountNumber,
                              bankName: wallet.bankName,
                            })
                            setDestinationError('')
                            setDestinationSuccess('')
                            setWalletModalOpen(true)
                          }}
                        >
                          Edit wallet
                        </button>
                      </div>

                      <div className="destination-summary-grid">
                        <article className="destination-summary-card">
                          <span>Available balance</span>
                          <strong>—</strong>
                          <small>Balance tracking not connected</small>
                        </article>
                        <article className="destination-summary-card">
                          <span>Total allocated</span>
                          <strong>—</strong>
                          <small>Allocation history unavailable</small>
                        </article>
                        <article className="destination-summary-card">
                          <span>Goal progress</span>
                          <strong>Not configured</strong>
                          <small>No savings target has been set</small>
                        </article>
                      </div>

                      <section className="wallet-goal-panel">
                        <div className="destination-list-heading">
                          <div>
                            <span className="section-eyebrow">SAVINGS PLAN</span>
                            <h3>Savings goal</h3>
                            <p>Track progress towards your personal savings target.</p>
                          </div>
                          <span className="destination-type-badge">Not configured</span>
                        </div>
                        <div className="wallet-goal-values">
                          <div>
                            <span>Current savings</span>
                            <strong>—</strong>
                          </div>
                          <div>
                            <span>Target amount</span>
                            <strong>—</strong>
                          </div>
                        </div>
                        <div className="wallet-goal-progress-track">
                          <div className="wallet-goal-progress-fill" />
                        </div>
                        <p className="wallet-goal-footnote">
                          Goal tracking will be available when savings balances and targets are supported.
                        </p>
                      </section>

                      <section className="wallet-activity-section">
                        <div className="destination-list-heading">
                          <div>
                            <h3>Linked split rule</h3>
                            <p>Rules directing salary allocations to this wallet.</p>
                          </div>
                        </div>
                        <div className="wallet-activity-empty">
                          <strong>Rule details unavailable</strong>
                          <p>Wallet-to-rule linking is not currently provided by the backend.</p>
                        </div>
                      </section>

                      <section className="wallet-activity-section">
                        <div className="destination-list-heading">
                          <div>
                            <h3>Transaction history</h3>
                            <p>Money allocated to or moved from this wallet.</p>
                          </div>
                        </div>
                        <div className="wallet-activity-empty">
                          <span>↗</span>
                          <strong>No wallet transactions to show</strong>
                          <p>Wallet-specific transaction tracking is not connected yet.</p>
                        </div>
                      </section>

                      {walletModalOpen && (
                        <div
                          className="destination-modal-backdrop"
                          onMouseDown={(event) => {
                            if (event.target === event.currentTarget) setWalletModalOpen(false)
                          }}
                        >
                          <form className="destination-modal" onSubmit={handleUpdateDestination}>
                            <div className="destination-modal-heading">
                              <div>
                                <span className="section-eyebrow">SAVINGS DESTINATION</span>
                                <h2>Edit wallet</h2>
                                <p>Update your savings wallet details.</p>
                              </div>
                              <button
                                type="button"
                                className="destination-modal-close"
                                aria-label="Close"
                                onClick={() => setWalletModalOpen(false)}
                              >
                                ×
                              </button>
                            </div>

                            <label>
                              Wallet name *
                              <input
                                required
                                autoFocus
                                value={destinationForm.name}
                                onChange={(event) => setDestinationForm({
                                  ...destinationForm, name: event.target.value,
                                })}
                                placeholder="e.g. Emergency savings"
                              />
                            </label>

                            <label>
                              Account holder name
                              <input
                                value={destinationForm.accountName}
                                onChange={(event) => setDestinationForm({
                                  ...destinationForm, accountName: event.target.value,
                                })}
                                placeholder="Enter account holder name"
                              />
                            </label>

                            <label>
                              Account number
                              <input
                                value={destinationForm.accountNumber}
                                onChange={(event) => setDestinationForm({
                                  ...destinationForm, accountNumber: event.target.value,
                                })}
                                placeholder="Enter account number"
                              />
                            </label>

                            <label>
                              Bank name
                              <input
                                value={destinationForm.bankName}
                                onChange={(event) => setDestinationForm({
                                  ...destinationForm, bankName: event.target.value,
                                })}
                                placeholder="Enter bank name"
                              />
                            </label>

                            {destinationError && (
                              <p role="alert" className="destination-feedback error">
                                {destinationError}
                              </p>
                            )}

                            <div className="destination-modal-actions">
                              <button
                                type="button"
                                className="destination-cancel-button"
                                onClick={() => setWalletModalOpen(false)}
                              >
                                Cancel
                              </button>
                              <button
                                type="submit"
                                className="destination-create-button"
                                disabled={destinationLoading}
                              >
                                {destinationLoading ? 'Saving...' : 'Save changes'}
                              </button>
                            </div>
                          </form>
                        </div>
                      )}
                    </div>
                  )
                }
              }

              return (
                <div className="destinations-page">
                  <div className="destination-tabs">
                    <button
                      type="button"
                      className={!isBeneficiary ? 'active' : ''}
                      onClick={() => {
                        setActivePage('Wallets')
                      }}
                    >
                      Savings wallets
                    </button>
                    <button
                      type="button"
                      className={isBeneficiary ? 'active' : ''}
                      onClick={() => {
                        setActivePage('Beneficiaries')
                      }}
                    >
                      Beneficiaries
                    </button>
                  </div>

                  <div className="destinations-heading">
                    <div>
                      <span className="section-eyebrow">
                        {isBeneficiary ? 'PAYMENT CONTACTS' : 'YOUR SAVINGS'}
                      </span>
                      <h2>{isBeneficiary ? 'Your beneficiaries' : 'Your wallets'}</h2>
                      <p>
                        {isBeneficiary
                          ? 'Manage the bank accounts you use for your allocations.'
                          : 'Organise the destinations where your money is allocated.'}
                      </p>
                    </div>
                    <button
                      type="button"
                      className="destination-create-button"
                      onClick={() => {
                        setEditingWalletId(null)
                        setDestinationError('')
                        setDestinationSuccess('')
                        setDestinationForm({
                          name: '',
                          type: isBeneficiary ? 'bank_transfer' : 'savings',
                          accountName: '',
                          accountNumber: '',
                          bankName: '',
                        })
                        setWalletModalOpen(true)
                      }}
                    >
                      <span>＋</span> {isBeneficiary ? 'Add beneficiary' : 'Create wallet'}
                    </button>
                  </div>

                  <div className="destination-summary-grid">
                    <article className="destination-summary-card">
                      <span>{isBeneficiary ? 'Saved beneficiaries' : 'Total wallets'}</span>
                      <strong>{visible.length}</strong>
                      <small>{isBeneficiary ? 'Bank destinations saved' : 'Savings destinations saved'}</small>
                    </article>
                    <article className="destination-summary-card">
                      <span>Available balance</span>
                      <strong>—</strong>
                      <small>Balance tracking not connected</small>
                    </article>
                    <article className="destination-summary-card">
                      <span>{isBeneficiary ? 'Verified accounts' : 'Active savings goals'}</span>
                      <strong>—</strong>
                      <small>{isBeneficiary ? 'Verification not available' : 'Goal tracking not configured'}</small>
                    </article>
                  </div>

                  <div className="destination-list-heading">
                    <div>
                      <h3>{isBeneficiary ? 'Saved beneficiaries' : 'Your savings wallets'}</h3>
                      <p>{visible.length} {isBeneficiary ? 'accounts' : 'wallets'} saved</p>
                    </div>
                  </div>

                  {visible.length === 0 ? (
                    <div className="destination-empty-state">
                      <div className="destination-empty-icon">
                        {isBeneficiary ? '♧' : '▤'}
                      </div>
                      <h3>{isBeneficiary ? 'No beneficiaries yet' : 'Your wallets start here'}</h3>
                      <p>
                        {isBeneficiary
                          ? 'Add a bank account to make it available as a destination for your split rules.'
                          : 'Create your first savings wallet to organise your salary allocations.'}
                      </p>
                      <button
                        type="button"
                        className="destination-create-button"
                        onClick={() => {
                          setEditingWalletId(null)
                          setDestinationError('')
                          setDestinationSuccess('')
                          setDestinationForm({
                            name: '',
                            type: isBeneficiary ? 'bank_transfer' : 'savings',
                            accountName: '',
                            accountNumber: '',
                            bankName: '',
                          })
                          setWalletModalOpen(true)
                        }}
                      >
                        {isBeneficiary ? '＋ Add beneficiary' : '＋ Create your first wallet'}
                      </button>
                    </div>
                  ) : (
                    <div className="destination-cards-grid">
                      {visible.map((item) => (
                        <article className="destination-card" key={item.id}>
                          <div className="destination-card-top">
                            <div className="destination-card-icon">
                              {isBeneficiary ? '♧' : '▤'}
                            </div>
                            <span className="destination-type-badge">
                              {isBeneficiary ? 'Bank account' : 'Savings wallet'}
                            </span>
                          </div>
                          <h3>{item.name}</h3>
                          <p className="destination-account-name">
                            {item.accountName || (isBeneficiary ? 'Account holder not provided' : 'Personal savings')}
                          </p>
                          <div className="destination-card-divider" />
                          <div className="destination-card-meta">
                            <span>{isBeneficiary ? 'Bank' : 'Balance'}</span>
                            <strong>{isBeneficiary ? (item.bankName || 'Not provided') : 'Not available'}</strong>
                          </div>
                          <div className="destination-card-meta">
                            <span>{isBeneficiary ? 'Account number' : 'Savings target'}</span>
                            <strong>
                              {isBeneficiary
                                ? (item.accountNumber ? `•••• ${item.accountNumber.slice(-4)}` : 'Not provided')
                                : 'Not configured'}
                            </strong>
                          </div>
                          <p className="destination-card-note">
                            {isBeneficiary
                              ? 'Transfers and account verification are not connected.'
                              : 'Balance and savings goal tracking are not connected.'}
                          </p>
                          {!isBeneficiary && (
                            <button
                              type="button"
                              className="destination-view-button"
                              onClick={() => setSelectedWalletId(item.id)}
                            >
                              View wallet →
                            </button>
                          )}
                        </article>
                      ))}
                    </div>
                  )}

                  <section className="wallet-activity-section">
                    <div className="destination-list-heading">
                      <div>
                        <h3>{isBeneficiary ? 'Beneficiary activity' : 'All wallet activity'}</h3>
                        <p>Review activity associated with your destinations.</p>
                      </div>
                    </div>
                    <div className="wallet-activity-toolbar">
                      <input
                        type="search"
                        value={walletActivitySearch}
                        onChange={(event) => setWalletActivitySearch(event.target.value)}
                        placeholder="Search activity..."
                        aria-label="Search wallet activity"
                      />
                      <select
                        value={walletActivityFilter}
                        onChange={(event) => setWalletActivityFilter(event.target.value as 'All' | 'Money in' | 'Money out')}
                        aria-label="Filter wallet activity"
                      >
                        <option value="All">All activity</option>
                        <option value="Money in">Money in</option>
                        <option value="Money out">Money out</option>
                      </select>
                    </div>
                    <div className="wallet-activity-empty">
                      <span>↗</span>
                      <strong>No wallet activity to show yet</strong>
                      <p>Wallet-specific transactions will appear here when transaction tracking is connected.</p>
                    </div>
                  </section>

                  {destinationError && <p role="alert" className="destination-feedback error">{destinationError}</p>}
                  {destinationSuccess && <p role="status" className="destination-feedback success">{destinationSuccess}</p>}

                  {walletModalOpen && (
                    <div
                      className="destination-modal-backdrop"
                      onMouseDown={(event) => {
                        if (event.target === event.currentTarget) setWalletModalOpen(false)
                      }}
                    >
                      <form className="destination-modal" onSubmit={editingWalletId ? handleUpdateDestination : handleCreateDestination}>
                        <div className="destination-modal-heading">
                          <div>
                            <span className="section-eyebrow">
                              {isBeneficiary ? 'PAYMENT CONTACT' : 'SAVINGS DESTINATION'}
                            </span>
                            <h2>{isBeneficiary ? 'Add beneficiary' : editingWalletId ? 'Edit wallet' : 'Create a wallet'}</h2>
                            <p>
                              {isBeneficiary
                                ? 'Enter the bank details for this beneficiary.'
                                : editingWalletId ? 'Update your savings wallet details.' : 'Give your savings destination a name and add its details.'}
                            </p>
                          </div>
                          <button
                            type="button"
                            className="destination-modal-close"
                            aria-label="Close"
                            onClick={() => setWalletModalOpen(false)}
                          >
                            ×
                          </button>
                        </div>

                        <label>
                          {isBeneficiary ? 'Beneficiary name *' : 'Wallet name *'}
                          <input
                            required
                            autoFocus
                            value={destinationForm.name}
                            onChange={(event) => setDestinationForm({
                              ...destinationForm, name: event.target.value,
                            })}
                            placeholder={isBeneficiary ? 'e.g. Rent account' : 'e.g. Emergency savings'}
                          />
                        </label>

                        <label>
                          Account holder name
                          <input
                            value={destinationForm.accountName}
                            onChange={(event) => setDestinationForm({
                              ...destinationForm, accountName: event.target.value,
                            })}
                            placeholder="Enter account holder name"
                          />
                        </label>

                        <label>
                          Account number
                          <input
                            value={destinationForm.accountNumber}
                            onChange={(event) => setDestinationForm({
                              ...destinationForm, accountNumber: event.target.value,
                            })}
                            placeholder="Enter account number"
                          />
                        </label>

                        <label>
                          Bank name
                          <input
                            value={destinationForm.bankName}
                            onChange={(event) => setDestinationForm({
                              ...destinationForm, bankName: event.target.value,
                            })}
                            placeholder="Enter bank name"
                          />
                        </label>

                        {destinationError && <p role="alert" className="destination-feedback error">{destinationError}</p>}

                        <div className="destination-modal-actions">
                          <button
                            type="button"
                            className="destination-cancel-button"
                            onClick={() => setWalletModalOpen(false)}
                          >
                            Cancel
                          </button>
                          <button
                            type="submit"
                            className="destination-create-button"
                            disabled={destinationLoading}
                          >
                            {destinationLoading ? 'Saving...' : isBeneficiary ? 'Save beneficiary' : 'Create wallet'}
                          </button>
                        </div>
                      </form>
                    </div>
                  )}
                </div>
              )
            })()}

            {activePage === 'Settings' && (
              <>
                <h3>Appearance settings</h3>
                <p>Choose how PaySplit should look.</p>
                <label className="theme-selector">
                  <span>Theme</span>
                  <select value={theme}
                    onChange={(event) => setTheme(event.target.value as Theme)}>
                    <option value="light">Light</option>
                    <option value="dark">Dark</option>
                    <option value="system">System default</option>
                  </select>
                </label>
              </>
            )}

            {activePage === 'Help & Support' && (
              <>
                <h3>Help & Support</h3>
                <p>Getting started with PaySplit</p>
                <ul>
                  <li>Create destinations for the accounts you want to allocate money to.</li>
                  <li>Set up allocation rules with fixed amounts or percentages.</li>
                  <li>Review your saved rules before any salary distribution.</li>
                  <li>Check Transactions to view salary receipts recorded by the system.</li>
                </ul>
                <p>Financial operations depend on the availability of supported payment-provider services.</p>
              </>
            )}
          </section>
        )}

        {activePage === 'Home' && (
          <>
        <div className="demo-notice">
          <span>ⓘ</span>
          Your financial summary is based on salary receipts recorded for your account.
          <strong style={{ marginLeft: '12px' }}>
            API: {apiStatus}
          </strong>
        </div>

        {financialHistoryError && (
          <div className="demo-notice">
            Could not load your financial history. Please refresh and try again.
          </div>
        )}

        <section className="welcome-section">
          <div>
            <h1>Welcome back 👋</h1>
            <p>Here's what's happening with your money today.</p>
          </div>
          <button className="date-button">
            ▦ &nbsp; {new Date().toLocaleDateString('en-NG', {
              month: 'long',
              year: 'numeric',
            })}
          </button>
        </section>

        <section className="stats-grid">
          <article className="stat-card balance-card">
            <div className="stat-heading">
              <span>Total salary received</span>
              <span className="stat-icon green-icon">₦</span>
            </div>
            <h2>{salaryReceived}</h2>
            <p className="stat-footnote">Recorded salary receipts</p>
          </article>

          <article className="stat-card">
            <div className="stat-heading">
              <span>Total allocated</span>
              <span className="stat-icon blue-icon">⇄</span>
            </div>
            <h2>{allocated}</h2>
            <p className="positive-text">
              {financialHistoryLoading ? 'Loading summary...' : `${allocationPercentage}% of recorded salary allocated`}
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
            <h2>{activeRuleCount}</h2>
            <p className="stat-footnote">Enabled rules on your account</p>
          </article>
        </section>

        <section className="content-grid">
          <article className="panel allocation-panel" id="allocations">
            <div className="panel-heading">
              <div>
                <h3>Configured allocations</h3>
                <p>How your saved rules will distribute future salary receipts</p>
              </div>
              <button className="text-button">View rules →</button>
            </div>

            <div className="allocation-total">
              <div>
                <small>Total allocated</small>
                <h2>{allocated}</h2>
              </div>
              <span className="allocation-percent">
                {financialHistoryLoading ? '—' : `${allocationPercentage}%`}
              </span>
            </div>

            <div className="progress-track">
              {allocationDisplay.map((item) => (
                <div
                  key={item.id}
                  title={item.name}
                  style={{
                    width: `${item.percentage}%`,
                    backgroundColor: item.color,
                  }}
                />
              ))}
            </div>

            <div className="allocation-list">
              {allocationDisplay.length === 0 ? (
                <p>No enabled allocation rules yet.</p>
              ) : (
                allocationDisplay.map((item) => (
                  <div className="allocation-row" key={item.id}>
                    <div className="allocation-name">
                      <span className="legend-dot" style={{ backgroundColor: item.color }} />
                      <div>
                        <strong>{item.name}</strong>
                        <small>{item.category} · {item.detailLabel}</small>
                      </div>
                    </div>
                    <div className="allocation-value">
                      <strong>{item.valueLabel}</strong>
                      <small>{item.type === 'percentage' ? `${(item.value / 100).toFixed(2)}%` : 'Fixed'}</small>
                    </div>
                  </div>
                ))
              )}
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
                <small>PAY</small>
                <strong>—</strong>
              </div>
              <div>
                <strong>No upcoming cycle</strong>
                <p>Salary schedule not configured</p>
              </div>
            </div>

            <div className="cycle-divider" />

            <div className="cycle-detail">
              <span>Expected salary</span>
              <strong>Not configured</strong>
            </div>
            <div className="cycle-detail">
              <span>Active rules</span>
              <strong>{activeRuleCount} allocations</strong>
            </div>

            <button className="primary-button">Manage allocations</button>
          </article>
        </section>

        <section className="panel transactions-panel" id="transactions">
          <div className="panel-heading">
            <div>
              <h3>Salary receipt history</h3>
              <p>Salary payments recorded against your account</p>
            </div>
            <button className="text-button">View all →</button>
          </div>

          <div className="table-wrapper">
            <table>
              <thead>
                <tr>
                  <th>PROVIDER</th>
                  <th>DATE RECEIVED</th>
                  <th>SALARY</th>
                  <th>SPLIT STATUS</th>
                </tr>
              </thead>
              <tbody>
                {financialHistoryLoading ? (
                  <tr>
                    <td colSpan={4}>Loading salary history...</td>
                  </tr>
                ) : financialHistory.length === 0 ? (
                  <tr>
                    <td colSpan={4}>No salary receipts recorded yet.</td>
                  </tr>
                ) : (
                  financialHistory.map((entry) => (
                    <tr key={entry.receiptId}>
                      <td>
                        <div className="transaction-name">
                          <span className="transaction-icon">↗</span>
                          <strong>{entry.provider}</strong>
                        </div>
                      </td>
                      <td>
                        {new Date(entry.receivedAt).toLocaleDateString('en-NG', {
                          day: '2-digit',
                          month: 'short',
                          year: 'numeric',
                        })}
                      </td>
                      <td className="amount-cell">
                        {formatNaira(entry.amountKobo)}
                      </td>
                      <td>
                        <span className={`status-badge ${entry.splitStatus.toLowerCase()}`}>
                          {entry.splitStatus.replaceAll('_', ' ')}
                        </span>
                      </td>
                    </tr>
                  ))
                )}
              </tbody>
            </table>
          </div>
        </section>

        <footer className="footer">
          <span>© 2026 PaySplit. All rights reserved.</span>
          <span>Money management, made simpler.</span>
        </footer>
          </>
        )}
      </main>
    </div>
  )
}

export default App
