const API_BASE_URL = '/api'

export interface HealthResponse {
  status: string
  service: string
}

export async function getHealth(): Promise<HealthResponse> {
  const response = await fetch(`${API_BASE_URL}/healthz`)

  if (!response.ok) {
    throw new Error(`API request failed: ${response.status}`)
  }

  return response.json() as Promise<HealthResponse>
}

export interface DashboardResponse {
  salaryReceivedKobo: number
  allocatedKobo: number
  remainingKobo: number
  activeRules: number
}

export async function getDashboard(): Promise<DashboardResponse> {
  const response = await fetch(`${API_BASE_URL}/dashboard`)

  if (!response.ok) {
    throw new Error(`Dashboard request failed: ${response.status}`)
  }

  return response.json() as Promise<DashboardResponse>
}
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
  const response = await fetch(`${API_BASE_URL}/allocations/calculate`, {
    method: 'POST',
    headers: {
      'Content-Type': 'application/json',
    },
    body: JSON.stringify({ salaryKobo, rules }),
  })

  if (!response.ok) {
    const message = await response.text()
    throw new Error(message || `Allocation request failed: ${response.status}`)
  }

  return response.json() as Promise<AllocationResponse>
}
