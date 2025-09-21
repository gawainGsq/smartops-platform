export interface User {
  id: number
  username: string
  email: string
  role: 'admin' | 'user'
  is_active: boolean
  created_at: string
  updated_at: string
}

export interface Server {
  id: number
  name: string
  ip_address: string
  hostname?: string
  os_type?: string
  os_version?: string
  cpu_cores?: number
  memory_gb?: number
  disk_gb?: number
  status: 'online' | 'offline' | 'unknown'
  group_id?: number
  group?: ServerGroup
  created_at: string
  updated_at: string
}

export interface ServerGroup {
  id: number
  name: string
  description?: string
  created_at: string
}

export interface MonitorMetric {
  id: number
  server_id: number
  server?: Server
  metric_type: 'cpu' | 'memory' | 'disk' | 'network'
  value: number
  timestamp: string
}

export interface Alert {
  id: number
  rule_id: number
  rule?: AlertRule
  server_id: number
  server?: Server
  metric_value: number
  status: 'active' | 'resolved'
  triggered_at: string
  resolved_at?: string
}

export interface AlertRule {
  id: number
  name: string
  metric_type: 'cpu' | 'memory' | 'disk' | 'network'
  threshold: number
  operator: '>' | '<' | '>=' | '<='
  is_active: boolean
  created_at: string
}

export interface Inspection {
  id: number
  server_id: number
  server?: Server
  inspector_id: number
  inspector?: User
  status: 'pending' | 'running' | 'completed' | 'failed'
  started_at: string
  completed_at?: string
  result?: Record<string, any>
}

export interface AIConversation {
  id: number
  user_id: number
  user?: User
  session_id: string
  question: string
  answer?: string
  status: 'pending' | 'completed' | 'failed'
  created_at: string
}

export interface OperationLog {
  id: number
  user_id: number
  user?: User
  action: string
  resource_type: string
  resource_id?: number
  details?: Record<string, any>
  ip_address?: string
  user_agent?: string
  created_at: string
}

export interface ApiResponse<T = any> {
  message: string
  data: T
}

export interface PaginatedResponse<T = any> {
  message: string
  data: {
    items: T[]
    total: number
    page: number
    page_size: number
    pages: number
  }
}

export interface LoginRequest {
  username: string
  password: string
}

export interface LoginResponse {
  token: string
  user: User
}

export interface CreateServerRequest {
  name: string
  ip_address: string
  hostname?: string
  os_type?: string
  os_version?: string
  cpu_cores?: number
  memory_gb?: number
  disk_gb?: number
  group_id?: number
}

export interface CreateUserRequest {
  username: string
  email: string
  password: string
  role?: 'admin' | 'user'
}

export interface ChatRequest {
  question: string
  context?: string
}

export interface AnalyzeRequest {
  server_id: number
  metric_type: 'cpu' | 'memory' | 'disk' | 'network'
}
