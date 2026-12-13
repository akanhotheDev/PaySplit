const API_BASE_URL = import.meta.env.VITE_API_BASE_URL || '/api'
const TOKEN_KEY = 'paysplit-token'
const USER_ID_KEY = 'paysplit-user-id'
const USER_EMAIL_KEY = 'paysplit-user-email'

async function apiRequest<T>(
  path: string,
  options: RequestInit = {},
  authenticated = false,
): Promise<T> {
  const headers = new Headers(options.headers)
  headers.set('Content-Type', 'application/json')

  if (authenticated) {
    const token = getToken()
    if (!token) throw new Error('Please sign in to continue.')
    headers.set('Authorization', `Bearer ${token}`)
  }

  const response = await fetch(`${API_BASE_URL}${path}`, {
    ...options,
    headers,
  })

  if (!response.ok) {
    const message = await response.text()
    throw new Error(message || `Request failed: ${response.status}`)
  }

  if (response.status === 204) return undefined as T

  return response.json() as Promise<T>
}

// Authentication

export interface AuthResponse {
  userId: string
  email: string
  token: string
}

export function getToken(): string | null {
  return localStorage.getItem(TOKEN_KEY)
}

export function getUserId(): string | null {
  return localStorage.getItem(USER_ID_KEY)
}

export function getUserEmail(): string | null {
  return localStorage.getItem(USER_EMAIL_KEY)
}

function saveSession(session: AuthResponse): void {
  localStorage.setItem(TOKEN_KEY, session.token)
  localStorage.setItem(USER_ID_KEY, session.userId)
  localStorage.setItem(USER_EMAIL_KEY, session.email)
}

export function logout(): void {
  localStorage.removeItem(TOKEN_KEY)
  localStorage.removeItem(USER_ID_KEY)
  localStorage.removeItem(USER_EMAIL_KEY)
}

export async function register(
  email: string,
  password: string,
  firstName: string,
  lastName: string,
  phoneNumber: string,
): Promise<AuthResponse> {
  const session = await apiRequest<AuthResponse>('/auth/register', {
    method: 'POST',
    body: JSON.stringify({ email, password, firstName, lastName, phoneNumber }),
  })

  saveSession(session)
  return session
}

export async function login(
  email: string,
  password: string,
): Promise<AuthResponse> {
  const session = await apiRequest<AuthResponse>('/auth/login', {
    method: 'POST',
    body: JSON.stringify({ email, password }),
  })

  saveSession(session)
  return session
}

// Health

export interface HealthResponse {
  status: string
  service: string
}

export async function getHealth(): Promise<HealthResponse> {
  return apiRequest<HealthResponse>('/healthz')
}

// Dashboard

export interface DashboardResponse {
  salaryReceivedKobo: number
  allocatedKobo: number
  remainingKobo: number
  activeRules: number
}

export async function getDashboard(): Promise<DashboardResponse> {
  return apiRequest<DashboardResponse>('/dashboard')
}

// Financial history

export interface SplitHistoryEntry {
  receiptId: string
  provider: string
  amountKobo: number
  receiptStatus: string
  receivedAt: string
  splitRunId: string
  allocatedAmountKobo: number
  remainingAmountKobo: number
  splitStatus: string
}

export async function getFinancialHistory(): Promise<SplitHistoryEntry[]> {
  return apiRequest<SplitHistoryEntry[]>('/financial-history', {}, true)
}

// Destinations

export interface Destination {
  id: string
  name: string
  type: 'savings' | 'bank_transfer' | 'other'
  accountName: string
  accountNumber: string
  bankName: string
}

export type CreateDestinationInput = Omit<Destination, 'id'>

export async function getDestinations(): Promise<Destination[]> {
  return apiRequest<Destination[]>('/destinations', {}, true)
}

export async function createDestination(
  input: CreateDestinationInput,
): Promise<Destination> {
  return apiRequest<Destination>(
    '/destinations',
    {
      method: 'POST',
      body: JSON.stringify(input),
    },
    true,
  )
}

export async function updateDestination(
  id: string,
  input: CreateDestinationInput,
): Promise<Destination> {
  return apiRequest<Destination>(
    `/destinations/${id}`,
    {
      method: 'PUT',
      body: JSON.stringify({
        name: input.name,
        accountName: input.accountName,
        accountNumber: input.accountNumber,
        bankName: input.bankName,
      }),
    },
    true,
  )
}

// Allocation rules

export interface AllocationRule {
  id: string
  name: string
  category: string
  type: 'fixed' | 'percentage'
  value: number
  priority: number
  destination: string
  enabled: boolean
}

export interface AllocationRuleInput {
  name: string
  category: string
  type: 'fixed' | 'percentage'
  value: number
  priority: number
  destinationId: string
  enabled?: boolean
}

interface StoredAllocationRule {
  id: string
  name: string
  category: string
  type: 'fixed' | 'percentage'
  value: number
  priority: number
  destinationId: string
  enabled: boolean
}

function mapStoredRule(rule: StoredAllocationRule): AllocationRule {
  return {
    id: rule.id,
    name: rule.name,
    category: rule.category,
    type: rule.type,
    value: rule.value,
    priority: rule.priority,
    destination: rule.destinationId,
    enabled: rule.enabled,
  }
}

export async function getAllocationRules(): Promise<AllocationRule[]> {
  const rules = await apiRequest<StoredAllocationRule[]>(
    '/allocation-rules',
    {},
    true,
  )
  return rules.map(mapStoredRule)
}

export async function createAllocationRule(
  input: AllocationRuleInput,
): Promise<AllocationRule> {
  const rule = await apiRequest<StoredAllocationRule>(
    '/allocation-rules',
    {
      method: 'POST',
      body: JSON.stringify(input),
    },
    true,
  )
  return mapStoredRule(rule)
}

export async function updateAllocationRule(
  id: string,
  input: AllocationRuleInput,
): Promise<AllocationRule> {
  const rule = await apiRequest<StoredAllocationRule>(
    `/allocation-rules/${encodeURIComponent(id)}`,
    {
      method: 'PUT',
      body: JSON.stringify(input),
    },
    true,
  )
  return mapStoredRule(rule)
}

export async function deleteAllocationRule(id: string): Promise<void> {
  return apiRequest<void>(
    `/allocation-rules/${encodeURIComponent(id)}`,
    { method: 'DELETE' },
    true,
  )
}

// Allocation calculator

export interface AllocationResult {
  ruleId: string
  name: string
  requestedKobo: number
  allocatedKobo: number
  shortfallKobo: number
  priority: number
}

export interface AllocationResponse {
  salaryKobo: number
  totalAllocatedKobo: number
  remainingKobo: number
  results: AllocationResult[]
}

export async function calculateAllocation(
  salaryKobo: number,
  rules: AllocationRule[],
): Promise<AllocationResponse> {
  return apiRequest<AllocationResponse>('/allocations/calculate', {
    method: 'POST',
    body: JSON.stringify({ salaryKobo, rules }),
  })
}

// Admin

export interface AdminOverview {
  totalUsers: number
  adminUsers: number
  regularUsers: number
}

export async function getAdminOverview(): Promise<AdminOverview> {
  return apiRequest<AdminOverview>('/admin/overview', {}, true)
}

export interface AdminUser {
  id: string
  email: string
  firstName: string
  lastName: string
  phoneNumber: string
  role: string
}

export async function getAdminUsers(): Promise<AdminUser[]> {
  return apiRequest<AdminUser[]>('/admin/users', {}, true)
}