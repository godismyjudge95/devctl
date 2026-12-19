// Typed fetch wrappers for all REST endpoints.

export interface ServiceState {
  id: string
  label: string
  description: string
  install_version: string
  status: 'running' | 'stopped' | 'pending' | 'unknown' | 'warning'
  version: string
  log: string
  installed: boolean
  installable: boolean
  required: boolean
  has_credentials: boolean
  latest_version: string
  update_available: boolean
}

export interface Site {
  id: string
  domain: string
  root_path: string
  php_version: string
  aliases: string   // JSON array string
  spx_enabled: number
  https: number
  cors: number
  auto_discovered: number
  public_dir: string
  parent_site_id: string | null
  worktree_branch: string | null
  is_git_repo: number
  git_remote_url: string
  framework: string
  created_at: string
  updated_at: string
  node?: SiteNode
  /** null while project config is off or the site has no .devctl.yaml. */
  project_config?: SiteProjectConfig | null
  /** Set for a proxy site. Caddy sends its requests upstream, not to PHP. A
   *  proxy site made from a PHP site keeps its root path and workers. */
  proxy?: SiteProxy | null
  /** Set while the site is served on the tailnet (devctl sites:tailnet). */
  tailnet?: SiteTailnet | null
}

/** A site served with HTTPS on this machine's Tailscale name. */
export interface SiteTailnet {
  /** HTTPS port on the tailnet name. */
  port: number
  /** Loopback port of the site's Caddy server that tailscale serve uses. */
  local_port: number
  url: string
}

/** Where a proxy site sends its requests. */
export interface SiteProxy {
  /** http(s)://host:port; the API also accepts host:port. */
  upstream: string
  /** Send the site's own Host header instead of the upstream host:port. */
  preserve_host: boolean
}

/** Site fields a .devctl.yaml can set, by their API names. */
export type ProjectConfigField =
  'php_version' | 'node' | 'public_dir' | 'https' | 'cors' | 'spx_enabled' | 'aliases' | 'workers' | 'services' | 'proxy'

/** What a site's .devctl.yaml (and .devctl.local.yaml) controls. */
export interface SiteProjectConfig {
  files: string[]
  managed: ProjectConfigField[]
  /** Parse or validation error with file and line; nothing is applied while set. */
  error?: string
  services: RequiredService[]
}

/** A service the project needs. status is 'missing' when it is not installed. */
export interface RequiredService {
  id: string
  label: string
  status: 'missing' | ServiceState['status']
}

/** Node version a site asks for (from its files) and the installed version it runs. */
export interface SiteNode {
  version: string   // as written in the file; '' when no file names one
  file: string      // absolute path of that file
  resolved: string  // installed version used; '' when none matches
}

export interface Share {
  site_id: string
  domain: string
  status: 'starting' | 'active' | 'failed'
  url?: string
  error?: string
  started_at: string
}

export interface Branch {
  name: string
  is_remote: boolean
  is_current: boolean
}

export interface WorktreeConfig {
  symlinks: string[]
  copies: string[]
}

export interface CreateWorktreeInput {
  branch: string
  create_branch: boolean
  symlinks: string[]
  copies: string[]
}

export interface Dump {
  id: number
  file: string | null
  line: number | null
  nodes: string   // JSON string
  timestamp: number
  site_domain: string | null
}

export interface Settings {
  [key: string]: string
}

async function request<T>(method: string, path: string, body?: unknown): Promise<T> {
  const res = await fetch(path, {
    method,
    headers: body ? { 'Content-Type': 'application/json' } : {},
    body: body ? JSON.stringify(body) : undefined,
  })
  if (!res.ok) {
    const err = await res.json().catch(() => ({ error: res.statusText }))
    throw new Error(err.error ?? res.statusText)
  }
  if (res.status === 204) return undefined as T
  const ct = res.headers.get('Content-Type') ?? ''
  if (!ct.includes('application/json')) return undefined as T
  return res.json()
}

export type ServiceCredentials = Record<string, string>
export type ServiceDetails = Record<string, string>

// --- Services ---
export interface HelperState {
  id: string
  label: string
  description: string
  homepage: string
  aliases?: string[]
  installed: boolean
  default: boolean
  version: string
  latest_version: string
  update_available: boolean
}

export const getServices = () => request<ServiceState[]>('GET', '/api/services')
export const getHelpers = () => request<HelperState[]>('GET', '/api/helpers')
export function installHelperStream(id: string, callbacks: StreamCallbacks): AbortController {
  return runServiceStream('POST', `/api/helpers/${id}/install`, callbacks)
}
export function updateHelperStream(id: string, callbacks: StreamCallbacks): AbortController {
  return runServiceStream('POST', `/api/helpers/${id}/update`, callbacks)
}
export const uninstallHelper = (id: string) => request<void>('DELETE', `/api/helpers/${id}`)

// --- Node.js ---
export interface NodeVersion {
  version: string
  default: boolean
  sites: string[]
}
export interface NodeState {
  fnm_installed: boolean
  versions: NodeVersion[]
}
export const getNode = () => request<NodeState>('GET', '/api/node')
export function installNodeStream(version: string, callbacks: StreamCallbacks): AbortController {
  return runServiceStream('POST', `/api/node/install?version=${encodeURIComponent(version)}`, callbacks)
}
export const uninstallNode = (version: string) =>
  request<void>('DELETE', `/api/node/versions/${encodeURIComponent(version)}`)
export const setSiteNode = (id: string, version: string) =>
  request<SiteNode>('PUT', `/api/sites/${id}/node`, { version })

// --- Doctor ---
export type DoctorSeverity = 'ok' | 'warn' | 'fail'
export interface DoctorCheck {
  id: string
  title: string
  severity: DoctorSeverity
  message: string
  details?: string[]
  remedy?: string
  fixable: boolean
}
export interface DoctorReport {
  checks: DoctorCheck[]
}
export interface DoctorFixReport extends DoctorReport {
  fixes: { id: string; error?: string }[]
}
export const getDoctor = () => request<DoctorReport>('GET', '/api/doctor')
export const fixDoctor = (ids: string[] = []) =>
  request<DoctorFixReport>('POST', '/api/doctor/fix', { ids })
export const startService = (id: string) => request<void>('POST', `/api/services/${id}/start`)
export const stopService = (id: string) => request<void>('POST', `/api/services/${id}/stop`)
export const restartService = (id: string) => request<void>('POST', `/api/services/${id}/restart`)
export const clearServiceLogs = (id: string) => request<void>('DELETE', `/api/services/${id}/logs`)
export const getServiceCredentials = (id: string) =>
  request<ServiceCredentials>('GET', `/api/services/${id}/credentials`)
export const getServiceDetails = (id: string) =>
  request<ServiceDetails>('GET', `/api/services/${id}/details`)

export interface StreamCallbacks {
  onOutput: (chunk: string) => void
  onDone: (data?: unknown) => void
  onError: (message: string) => void
  /** Events other than output, done, and error (for example "step"). */
  onEvent?: (type: string, data: unknown) => void
}

/**
 * Streams install output via SSE-over-fetch.
 * Calls onOutput for each chunk, onDone on success, onError on failure.
 * Returns an AbortController so the caller can cancel.
 */
export function installServiceStream(id: string, callbacks: StreamCallbacks): AbortController {
  return runServiceStream('POST', `/api/services/${id}/install`, callbacks)
}

/**
 * Streams purge output via SSE-over-fetch.
 * Pass preserveData=true to keep the service's data directory.
 */
export function purgeServiceStream(id: string, callbacks: StreamCallbacks, preserveData = false): AbortController {
  const path = preserveData ? `/api/services/${id}?preserve_data=true` : `/api/services/${id}`
  return runServiceStream('DELETE', path, callbacks)
}

/**
 * Streams update output via SSE-over-fetch.
 * Calls onOutput for each chunk, onDone on success, onError on failure.
 */
export function updateServiceStream(id: string, callbacks: StreamCallbacks): AbortController {
  return runServiceStream('POST', `/api/services/${id}/update`, callbacks)
}

function runServiceStream(method: string, path: string, callbacks: StreamCallbacks, body?: unknown): AbortController {
  const ctrl = new AbortController()

  ;(async () => {
    let res: Response
    try {
      res = await fetch(path, {
        method,
        signal: ctrl.signal,
        headers: body ? { 'Content-Type': 'application/json' } : {},
        body: body ? JSON.stringify(body) : undefined,
      })
    } catch (e: any) {
      if (e?.name !== 'AbortError') callbacks.onError(e?.message ?? 'Network error')
      return
    }

    if (!res.ok || !res.body) {
      const err = await res.json().catch(() => ({ error: res.statusText }))
      callbacks.onError(err.error ?? res.statusText)
      return
    }

    const reader = res.body.getReader()
    const decoder = new TextDecoder()
    let buf = ''

    while (true) {
      let done: boolean, value: Uint8Array | undefined
      try {
        ;({ done, value } = await reader.read())
      } catch {
        break
      }
      if (done) break

      buf += decoder.decode(value, { stream: true })
      const events = buf.split('\n\n')
      buf = events.pop() ?? ''

      for (const block of events) {
        if (!block.trim()) continue
        let eventType = 'message'
        let data = ''
        for (const line of block.split('\n')) {
          if (line.startsWith('event: ')) eventType = line.slice(7).trim()
          else if (line.startsWith('data: ')) data = line.slice(6)
        }
        if (!data) continue
        try {
          const parsed = JSON.parse(data)
          if (eventType === 'output') {
            callbacks.onOutput(typeof parsed === 'string' ? parsed : JSON.stringify(parsed))
          } else if (eventType === 'done') {
            callbacks.onDone(parsed)
          } else if (eventType === 'error') {
            callbacks.onError(parsed.error ?? 'Unknown error')
          } else {
            callbacks.onEvent?.(eventType, parsed)
          }
        } catch {
          // ignore malformed SSE data
        }
      }
    }
  })()

  return ctrl
}

export interface SiteInput {
  domain?: string
  root_path?: string
  php_version?: string
  aliases?: string[]
  spx_enabled?: number
  https?: number
  cors?: number
  auto_discovered?: number
  public_dir?: string
  proxy?: SiteProxy
}

// --- Sites ---
export const getSites = () => request<Site[]>('GET', '/api/sites')

export interface SiteTemplateOption {
  id: string
  label: string
  default: string
  /** Absent for a free-text option. */
  choices?: { value: string; label: string }[]
}

export interface SiteTemplate {
  id: string
  label: string
  description: string
  options: SiteTemplateOption[]
}

export interface NewSiteRequest {
  name: string
  template: string
  php_version?: string
  options: Record<string, string>
}

export interface NewSiteStep {
  index: number
  total: number
  label: string
}

export interface NewSiteDone {
  site: Site
  url: string
}

export const getSiteTemplates = () =>
  request<{ templates: SiteTemplate[] }>('GET', '/api/sites/templates').then(r => r.templates)

export interface NewSiteCallbacks {
  onOutput: (chunk: string) => void
  onStep: (step: NewSiteStep) => void
  onDone: (result: NewSiteDone) => void
  onError: (message: string) => void
}

/**
 * Creates a project from a template, streaming progress via SSE-over-fetch.
 * Validation errors (400, 409) arrive through onError before any step.
 */
export function newSiteStream(req: NewSiteRequest, callbacks: NewSiteCallbacks): AbortController {
  return runServiceStream('POST', '/api/sites/new', {
    onOutput: callbacks.onOutput,
    onDone: (data) => callbacks.onDone(data as NewSiteDone),
    onError: callbacks.onError,
    onEvent: (type, data) => {
      if (type === 'step') callbacks.onStep(data as NewSiteStep)
    },
  }, req)
}
export const createSite = (data: SiteInput) =>
  request<Site>('POST', '/api/sites', data)
export const getSite = (id: string) => request<Site>('GET', `/api/sites/${id}`)
export const updateSite = (id: string, data: SiteInput) =>
  request<Site>('PUT', `/api/sites/${id}`, data)
export const deleteSite = (id: string) => request<void>('DELETE', `/api/sites/${id}`)
export const enableSPX = (id: string) => request<void>('POST', `/api/sites/${id}/spx/enable`)
export const disableSPX = (id: string) => request<void>('POST', `/api/sites/${id}/spx/disable`)
export const getShares = () => request<Share[]>('GET', '/api/shares')
export const shareSite = (id: string) => request<Share>('POST', `/api/sites/${id}/share`)
export const unshareSite = (id: string) => request<void>('DELETE', `/api/sites/${id}/share`)
export const detectSite = (rootPath: string) =>
  request<{ public_dir: string; framework: string }>('GET', `/api/sites/detect?root_path=${encodeURIComponent(rootPath)}`)
export const refreshSiteMetadata = () =>
  request<{ updated: number }>('POST', '/api/sites/refresh-metadata')

// --- Worktrees ---
export const getSiteBranches = (id: string) =>
  request<Branch[]>('GET', `/api/sites/${id}/branches`)
export const getWorktreeConfig = (id: string) =>
  request<WorktreeConfig>('GET', `/api/sites/${id}/worktree-config`)
export const putWorktreeConfig = (id: string, data: WorktreeConfig) =>
  request<WorktreeConfig>('PUT', `/api/sites/${id}/worktree-config`, data)
export const getSiteWorktrees = (id: string) =>
  request<Site[]>('GET', `/api/sites/${id}/worktrees`)
export const createWorktree = (id: string, data: CreateWorktreeInput) =>
  request<Site>('POST', `/api/sites/${id}/worktrees`, data)
export const removeWorktree = (parentId: string, worktreeId: string) =>
  request<void>('DELETE', `/api/sites/${parentId}/worktrees/${worktreeId}`)

// --- Dumps ---
export const getDumps = (params?: { page?: number; limit?: number; site?: string }) => {
  const q = new URLSearchParams()
  if (params?.page) q.set('page', String(params.page))
  if (params?.limit) q.set('limit', String(params.limit))
  if (params?.site) q.set('site', params.site)
  return request<Dump[]>('GET', `/api/dumps?${q}`)
}
export const clearDumps = () => request<void>('DELETE', '/api/dumps')

// --- Request inspector ---
export type RequestKind = 'http' | 'command' | 'job'
export type RequestProblemKind = 'n_plus_one' | 'duplicate' | 'slow_query' | 'slow_request'

export interface RequestCaller {
  file: string
  line: number
}

export interface RequestMeta {
  kind: RequestKind
  method?: string
  url?: string
  host?: string
  route?: string
  action?: string
  status?: number
  command?: string
  artisan?: string
  job?: string
  queue?: string
  connection?: string
  job_id?: string | number
  attempt?: number
  job_status?: string
  parent?: string
  pid?: number
  php?: string
  sapi?: string
  started_at?: number
  duration_ms?: number
  memory_peak?: number
  dropped?: number
}

export interface RequestProblem {
  kind: RequestProblemKind
  sql?: string
  caller?: RequestCaller
  count?: number
  ms: number
  event?: number
}

export interface RequestSummary {
  id: string
  meta: RequestMeta
  final: boolean
  updated_at: string
  counts: Record<string, number>
  query_ms: number
  problems: RequestProblem[]
}

interface EventBase {
  t: number
  caller?: RequestCaller
}

export type RequestEvent = EventBase & (
  | { kind: 'query'; sql: string; bindings: unknown; ms: number | null; conn?: string; driver?: string | null; error?: string }
  | { kind: 'log'; level: string; message: string }
  | { kind: 'exception'; class: string; message: string; file: string; line: number; trace?: { file: string | null; line: number | null; fn: string }[] }
  | { kind: 'job'; phase: string; name: string; connection?: string; id?: string | number | null }
  | { kind: 'cache'; op: string; key: string; store?: string | null }
  | { kind: 'http'; method?: string | null; url: string; status?: number; ms?: number | null; error?: string }
  | { kind: 'view'; name: string; path?: string | null }
)

export interface RequestDetail extends RequestSummary {
  events: RequestEvent[]
  dumps: Dump[]
}

export const getRequests = (params?: { site?: string; kind?: RequestKind; problems?: boolean; limit?: number }) => {
  const q = new URLSearchParams()
  if (params?.site) q.set('site', params.site)
  if (params?.kind) q.set('kind', params.kind)
  if (params?.problems) q.set('problems', 'true')
  if (params?.limit) q.set('limit', String(params.limit))
  return request<RequestSummary[]>('GET', `/api/requests?${q}`)
}
export const getRequest = (id: string) => request<RequestDetail>('GET', `/api/requests/${encodeURIComponent(id)}`)
export const clearRequests = () => request<void>('DELETE', '/api/requests')

// --- Settings ---
export const getSettings = () => request<Settings>('GET', '/api/settings')
export const getResolvedSettings = () => request<Settings>('GET', '/api/settings/resolved')
export const putSettings = (data: Settings) => request<void>('PUT', '/api/settings', data)

// --- Service settings (mailpit, mysql, dns, and php-fpm-* only) ---
export interface MailpitServiceSettings {
  http_port: string
  smtp_port: string
}
export interface MySQLServiceSettings {
  port: string
  bind_address: string
}
export interface MeilisearchServiceSettings {
  env: string
  args: string
}
export type PHPServiceSettings = PHPSettings
export interface DNSServiceSettings {
  port: string
  target_ip: string
  tld: string
  system_dns_configured: boolean
}

export interface PostgresExtensionStatus {
  id: string
  label: string
  files_installed: boolean
  preload_configured: boolean
  wired: boolean
  ready: boolean
  version?: string
  note?: string
  requires_peer?: string
}

export interface PostgresServiceSettings {
  extensions: PostgresExtensionStatus[]
}

export const getServiceSettings = (id: string) =>
  request<MailpitServiceSettings | MySQLServiceSettings | MeilisearchServiceSettings | PHPServiceSettings | DNSServiceSettings | PostgresServiceSettings>('GET', `/api/services/${id}/settings`)
export const putServiceSettings = (id: string, data: MailpitServiceSettings | MySQLServiceSettings | MeilisearchServiceSettings | PHPServiceSettings | DNSServiceSettings) =>
  request<{ status: string }>('PUT', `/api/services/${id}/settings`, data)

// --- DNS system integration ---
export const detectDNSIP = () => request<{ ip: string }>('GET', '/api/dns/detect-ip')
export const checkSystemDNS = () => request<{ configured: boolean }>('GET', '/api/dns/setup')
export const setupSystemDNS = () => request<{ status: string }>('POST', '/api/dns/setup')
export const teardownSystemDNS = () => request<{ status: string }>('DELETE', '/api/dns/setup')

// --- Service config (php-fpm-* and mysql only) ---
export const getServiceConfig = (id: string, file: string) =>
  request<{ content: string }>('GET', `/api/services/${id}/config/${file}`)
export const putServiceConfig = (id: string, file: string, content: string) =>
  request<void>('PUT', `/api/services/${id}/config/${file}`, { content })

// --- Mail ---
export const getMailConfig = () =>
  request<{ http_port: string; smtp_port: string }>('GET', '/api/mail/config')

export interface MailAddress {
  Name: string
  Address: string
}

export interface MailAttachmentMeta {
  PartID: string
  FileName: string
  ContentType: string
  Size: number
}

export interface MailMessage {
  ID: string
  MessageID: string
  Read: boolean
  From: MailAddress
  To: MailAddress[]
  Cc: MailAddress[] | null
  Bcc: MailAddress[] | null
  ReplyTo: MailAddress[]
  Subject: string
  Created: string
  Tags: string[]
  Size: number
  Attachments: number
  Snippet: string
}

export interface MailMessageDetail extends Omit<MailMessage, 'Attachments'> {
  ReturnPath: string
  Date: string
  Text: string
  HTML: string
  Inline: MailAttachmentMeta[]
  Attachments: MailAttachmentMeta[]
}

export interface MailListResponse {
  total: number
  unread: number
  count: number
  start: number
  tags: string[]
  messages: MailMessage[]
}

export interface MailWsEvent {
  Type: 'new' | 'update' | 'delete' | 'stats'
  Data: unknown
}

export const listMessages = (limit = 25, start = 0) =>
  request<MailListResponse>('GET', `/api/mail/api/v1/messages?limit=${limit}&start=${start}`)

export const getMessage = (id: string) =>
  request<MailMessageDetail>('GET', `/api/mail/api/v1/message/${id}`)

export const getMessageHeaders = (id: string) =>
  request<Record<string, string[]>>('GET', `/api/mail/api/v1/message/${id}/headers`)

export const getRawMessage = async (id: string): Promise<string> => {
  const res = await fetch(`/api/mail/api/v1/message/${id}/raw`)
  if (!res.ok) throw new Error(res.statusText)
  return res.text()
}

export const searchMessages = (query: string, limit = 25, start = 0) =>
  request<MailListResponse>('GET', `/api/mail/api/v1/search?query=${encodeURIComponent(query)}&limit=${limit}&start=${start}`)

export const deleteMessages = (ids: string[]) =>
  request<void>('DELETE', '/api/mail/api/v1/messages', { IDs: ids })

// Mailpit silently ignores {"IDs":["*"]}; a bodyless DELETE is required to
// delete all messages. Do not pass a body here.
export const deleteAllMessages = () =>
  request<void>('DELETE', '/api/mail/api/v1/messages')

export const markRead = (ids: string[], read: boolean) =>
  request<void>('PUT', '/api/mail/api/v1/messages', { IDs: ids, Read: read })

export const getTags = () =>
  request<string[]>('GET', '/api/mail/api/v1/tags')

export const mailHtmlUrl = (id: string) => `/api/mail/view/${id}.html`
export const mailPartUrl = (id: string, partID: string) => `/api/mail/api/v1/message/${id}/part/${partID}`

// --- PHP ---
export interface XdebugStatus {
  available: boolean
  enabled: boolean
  mode: string
}

export interface PHPVersion {
  version: string
  fpm_socket: string
  status: 'running' | 'stopped' | 'unknown'
  xdebug: XdebugStatus
}

export interface PHPSettings {
  upload_max_filesize: string
  memory_limit: string
  max_execution_time: string
  post_max_size: string
}

export const getPHPVersions = () => request<PHPVersion[]>('GET', '/api/php/versions')
export const installPHP = (ver: string) =>
  request<PHPVersion[]>('POST', `/api/php/versions/${ver}/install`, {})
export const uninstallPHP = (ver: string) =>
  request<void>('DELETE', `/api/php/versions/${ver}`)
export const startPHPVersion = (ver: string) =>
  request<void>('POST', `/api/php/versions/${ver}/start`)
export const stopPHPVersion = (ver: string) =>
  request<void>('POST', `/api/php/versions/${ver}/stop`)
export const restartPHPVersion = (ver: string) =>
  request<void>('POST', `/api/php/versions/${ver}/restart`)
export const setPHPXdebug = (ver: string, enabled: boolean, mode?: string) =>
  request<XdebugStatus>('PUT', `/api/php/versions/${ver}/xdebug`, { enabled, mode: mode ?? '' })
// scope is 'all' or a PHP version; overrides lists the keys set in that scope.
export interface PHPSettingsView extends PHPSettings {
  scope: string
  overrides: string[]
}

const phpSettingsPath = (version?: string) =>
  version ? `/api/php/settings?version=${encodeURIComponent(version)}` : '/api/php/settings'
export const getPHPSettings = (version?: string) =>
  request<PHPSettingsView>('GET', phpSettingsPath(version))
export const setPHPSettings = (data: Partial<PHPSettings>, version?: string) =>
  request<PHPSettingsView>('PUT', phpSettingsPath(version), data)
export const unsetPHPIni = (scope: string, key: string) =>
  request<void>('DELETE', `/api/php/ini/${encodeURIComponent(scope)}/${encodeURIComponent(key)}`)

// --- TLS ---
export const getTLSCertURL = () => '/api/tls/cert'
export const trustTLS = () => request<{ status: string; output: string }>('POST', '/api/tls/trust')

// --- System ---
export const restartDevctl = () => request<{ status: string }>('POST', '/api/restart')

// --- SPX Profiler ---
export interface SpxProfile {
  key: string
  php_version: string
  domain: string
  method: string
  uri: string
  wall_time_ms: number
  peak_memory_bytes: number
  called_func_count: number
  timestamp: number
}

export interface SpxFunction {
  name: string
  calls: number
  inclusive_ms: number
  exclusive_ms: number
  inclusive_pct: number
  exclusive_pct: number
}

export interface SpxEvent {
  depth: number
  name: string
  start_ms: number
  duration_ms: number
}

export interface SpxProfileDetail extends SpxProfile {
  functions: SpxFunction[]
  events: SpxEvent[]
}

export const getSpxProfiles = (domain?: string) => {
  const q = domain ? `?domain=${encodeURIComponent(domain)}` : ''
  return request<SpxProfile[]>('GET', `/api/spx/profiles${q}`)
}
export const getSpxProfile = (key: string) =>
  request<SpxProfileDetail>('GET', `/api/spx/profiles/${encodeURIComponent(key)}`)
export const deleteSpxProfile = (key: string) =>
  request<void>('DELETE', `/api/spx/profiles/${encodeURIComponent(key)}`)
export const clearSpxProfiles = (domain?: string) => {
  const q = domain ? `?domain=${encodeURIComponent(domain)}` : ''
  return request<void>('DELETE', `/api/spx/profiles${q}`)
}

// --- Logs ---
export interface LogFileInfo {
  id: string
  name: string
  path: string
  size: number
}

export const getLogs = () => request<LogFileInfo[]>('GET', '/api/logs')
export const clearLog = (id: string) => request<void>('DELETE', `/api/logs/${encodeURIComponent(id)}`)
/** Last bytes of a log file as text; '' when the file does not exist yet. */
export async function getLogTail(id: string, bytes = 4096): Promise<string> {
  const res = await fetch(`/api/logs/${encodeURIComponent(id)}/tail?bytes=${bytes}`)
  if (res.status === 404) return ''
  if (!res.ok) throw new Error(res.statusText)
  return res.text()
}

// --- Workers ---
export type WorkerType = 'server' | 'queue' | 'horizon' | 'schedule' | 'vite' | 'custom'
export const WORKER_TYPES: { type: WorkerType; label: string; runs: string }[] = [
  { type: 'server', label: 'Server', runs: 'go run . serve (Laravel Go)' },
  { type: 'queue', label: 'Queue', runs: 'php artisan queue:work, or go run . queue:work' },
  { type: 'horizon', label: 'Horizon', runs: 'php artisan horizon' },
  { type: 'schedule', label: 'Scheduler', runs: 'php artisan schedule:work, or go run . schedule:work' },
  { type: 'vite', label: 'Vite', runs: 'npm run dev' },
  { type: 'custom', label: 'Custom', runs: 'any shell command' },
]
export type WorkerStatus = 'running' | 'stopped' | 'restarting' | 'failed'
export interface Worker {
  id: number
  site_id: string
  domain: string
  type: WorkerType
  command: string
  enabled: boolean
  status: WorkerStatus
  error?: string
  crashes: number
  crash_loop: boolean
  log_id: string
  command_line: string
}
export type WorkerAction = 'start' | 'stop' | 'restart'
export const listWorkers = () => request<Worker[]>('GET', '/api/workers')
export const createWorker = (siteId: string, type: WorkerType, command = '') =>
  request<Worker>('POST', '/api/workers', { site_id: siteId, type, command })
export const runWorkerAction = (id: number, action: WorkerAction) =>
  request<Worker>('POST', `/api/workers/${id}/${action}`)
export const deleteWorker = (id: number) => request<void>('DELETE', `/api/workers/${id}`)

// --- MaxIO ---

export interface MaxIOBucket {
  name: string
  creationDate: string
}

export interface MaxIOObject {
  key: string
  size: number
  lastModified: string
  etag: string
  storageClass: string
}

export interface MaxIOListResult {
  objects: MaxIOObject[]
  prefixes: string[]  // virtual "folders"
  isTruncated: boolean
}

export interface MaxIOBucketVisibility {
  publicRead: boolean
  publicList: boolean
}

// XML parsing helpers
function parseXML(text: string): Document {
  return new DOMParser().parseFromString(text, 'application/xml')
}

function getText(el: Element | Document, tag: string): string {
  return el.querySelector(tag)?.textContent ?? ''
}

/** List all buckets. Calls S3 GET / */
export async function listBuckets(): Promise<MaxIOBucket[]> {
  const res = await fetch('/api/maxio/s3/')
  if (!res.ok) throw new Error(`listBuckets: ${res.status} ${res.statusText}`)
  const text = await res.text()
  const doc = parseXML(text)
  return Array.from(doc.querySelectorAll('Bucket')).map(b => ({
    name: getText(b, 'Name'),
    creationDate: getText(b, 'CreationDate'),
  }))
}

/** Create a bucket. */
export async function createBucket(name: string): Promise<void> {
  const res = await fetch(`/api/maxio/s3/${encodeURIComponent(name)}`, { method: 'PUT' })
  if (!res.ok) throw new Error(`createBucket: ${res.status} ${res.statusText}`)
}

/** Delete an empty bucket. */
export async function deleteBucket(name: string): Promise<void> {
  const res = await fetch(`/api/maxio/s3/${encodeURIComponent(name)}`, { method: 'DELETE' })
  if (!res.ok) throw new Error(`deleteBucket: ${res.status} ${res.statusText}`)
}

/** List ALL objects under a prefix recursively (no delimiter — no virtual folder splitting).
 *  Used for subtree moves: fetches every key under a given prefix. */
export async function listAllObjects(bucket: string, prefix: string): Promise<MaxIOObject[]> {
  let continuationToken: string | undefined
  const all: MaxIOObject[] = []
  do {
    const q = new URLSearchParams({ 'list-type': '2', prefix })
    if (continuationToken) q.set('continuation-token', continuationToken)
    const res = await fetch(`/api/maxio/s3/${encodeURIComponent(bucket)}?${q}`)
    if (!res.ok) throw new Error(`listAllObjects: ${res.status} ${res.statusText}`)
    const doc = parseXML(await res.text())
    for (const c of Array.from(doc.querySelectorAll('Contents'))) {
      all.push({
        key: getText(c, 'Key'),
        size: parseInt(getText(c, 'Size') || '0', 10),
        lastModified: getText(c, 'LastModified'),
        etag: getText(c, 'ETag').replace(/"/g, ''),
        storageClass: getText(c, 'StorageClass'),
      })
    }
    const truncated = getText(doc, 'IsTruncated') === 'true'
    continuationToken = truncated ? getText(doc, 'NextContinuationToken') : undefined
  } while (continuationToken)
  return all
}

/** List objects (and common prefixes = virtual folders) in a bucket under prefix. */
export async function listObjects(bucket: string, prefix = ''): Promise<MaxIOListResult> {
  const q = new URLSearchParams({ 'list-type': '2', delimiter: '/', prefix })
  const res = await fetch(`/api/maxio/s3/${encodeURIComponent(bucket)}?${q}`)
  if (!res.ok) throw new Error(`listObjects: ${res.status} ${res.statusText}`)
  const text = await res.text()
  const doc = parseXML(text)

  const objects: MaxIOObject[] = Array.from(doc.querySelectorAll('Contents')).map(c => ({
    key: getText(c, 'Key'),
    size: parseInt(getText(c, 'Size') || '0', 10),
    lastModified: getText(c, 'LastModified'),
    etag: getText(c, 'ETag').replace(/"/g, ''),
    storageClass: getText(c, 'StorageClass'),
  }))

  const prefixes = Array.from(doc.querySelectorAll('CommonPrefixes')).map(p =>
    getText(p, 'Prefix')
  )

  const isTruncated = getText(doc, 'IsTruncated') === 'true'

  return { objects, prefixes, isTruncated }
}

/** Delete a single object. */
export async function deleteObject(bucket: string, key: string): Promise<void> {
  const res = await fetch(`/api/maxio/s3/${encodeURIComponent(bucket)}/${key}`, { method: 'DELETE' })
  if (!res.ok) throw new Error(`deleteObject: ${res.status} ${res.statusText}`)
}

/** Bulk-delete objects. */
export async function deleteObjects(bucket: string, keys: string[]): Promise<void> {
  const objectsXML = keys.map(k => `<Object><Key>${k}</Key></Object>`).join('')
  const body = `<?xml version="1.0" encoding="UTF-8"?><Delete><Quiet>true</Quiet>${objectsXML}</Delete>`
  const md5 = await computeMD5Base64(body)
  const res = await fetch(`/api/maxio/s3/${encodeURIComponent(bucket)}?delete`, {
    method: 'POST',
    headers: {
      'Content-Type': 'application/xml',
      'Content-MD5': md5,
    },
    body,
  })
  if (!res.ok) throw new Error(`deleteObjects: ${res.status} ${res.statusText}`)
}

async function computeMD5Base64(text: string): Promise<string> {
  const buf = new TextEncoder().encode(text)
  const hash = await crypto.subtle.digest('MD5', buf).catch(() => null)
  if (!hash) {
    // Fallback: send without Content-MD5 (some S3 impls don't require it)
    return ''
  }
  const arr = Array.from(new Uint8Array(hash))
  const b64 = btoa(String.fromCharCode(...arr))
  return b64
}

/** Upload an object using XHR for progress events. */
export function uploadObject(
  bucket: string,
  key: string,
  file: File,
  onProgress: (pct: number) => void,
): Promise<void> {
  return new Promise((resolve, reject) => {
    const xhr = new XMLHttpRequest()
    xhr.open('PUT', `/api/maxio/s3/${encodeURIComponent(bucket)}/${key}`)
    xhr.setRequestHeader('Content-Type', file.type || 'application/octet-stream')
    xhr.upload.addEventListener('progress', (e) => {
      if (e.lengthComputable) onProgress(Math.round((e.loaded / e.total) * 100))
    })
    xhr.onload = () => {
      if (xhr.status >= 200 && xhr.status < 300) resolve()
      else reject(new Error(`upload ${key}: ${xhr.status} ${xhr.statusText}`))
    }
    xhr.onerror = () => reject(new Error(`upload ${key}: network error`))
    xhr.send(file)
  })
}

/** Copy an object within the same bucket (S3 server-side copy). */
export async function copyObject(bucket: string, srcKey: string, dstKey: string): Promise<void> {
  const res = await fetch(`/api/maxio/s3/${encodeURIComponent(bucket)}/${dstKey}`, {
    method: 'PUT',
    headers: {
      'x-amz-copy-source': `/${encodeURIComponent(bucket)}/${srcKey}`,
      'Content-Length': '0',
    },
  })
  if (!res.ok) throw new Error(`copyObject: ${res.status} ${res.statusText}`)
}

/** Upload a zero-byte object to create a virtual folder (key ends with '/'). */
export async function createFolder(bucket: string, key: string): Promise<void> {
  const res = await fetch(`/api/maxio/s3/${encodeURIComponent(bucket)}/${key}`, {
    method: 'PUT',
    headers: {
      'Content-Type': 'application/octet-stream',
      'Content-Length': '0',
    },
    body: '',
  })
  if (!res.ok) throw new Error(`createFolder: ${res.status} ${res.statusText}`)
}

/** Same-origin S3 proxy path for a bucket object (avoids cross-origin CORS to s3.maxio.test). */
export function maxioObjectPath(bucket: string, key: string): string {
  return `/api/maxio/s3/${encodeURIComponent(bucket)}/${key}`
}

// --- Databases ---

export interface DatabaseCapabilities {
  create_database: boolean
  drop_database: boolean
  create_table: boolean
  drop_table: boolean
  truncate: boolean
  row_edit: boolean
  row_insert: boolean
  schemas: boolean
  rename_database: boolean
  duplicate_database: boolean
  rename_table: boolean
  duplicate_table: boolean
  alter_table: boolean
  import_export: boolean
}

export interface DatabaseEngine {
  id: string
  label: string
  kind: string
  installed: boolean
  running: boolean
  host?: string
  port?: string
  capabilities: DatabaseCapabilities
}

export interface DatabaseCatalog {
  name: string
  system: boolean
}

export interface DatabaseTable {
  name: string
  schema?: string
  type: string
  rows?: number | null
  engine?: string
  comment?: string
  internal?: boolean
}

export interface DatabaseColumn {
  name: string
  type: string
  nullable: boolean
  default?: string | null
  key?: string
  extra?: string
  comment?: string
  primary_key: boolean
  auto_increment: boolean
}

export interface DatabaseIndex {
  name: string
  unique: boolean
  primary: boolean
  columns: string[]
  type?: string
}

export interface DatabaseStructure {
  columns: DatabaseColumn[]
  indexes: DatabaseIndex[]
  create_sql?: string
  primary_key: string[]
}

export interface DatabaseRowsResult {
  columns: DatabaseColumn[]
  rows: unknown[][]
  total: number
  estimated: boolean
  limit: number
  offset: number
  primary_key: string[]
  duration_ms: number
}

export interface DatabaseQueryResult {
  columns: DatabaseColumn[]
  rows: unknown[][]
  rows_affected: number
  limited: boolean
  duration_ms: number
  statement: string
}

export interface DatabaseColumnDef {
  name: string
  type: string
  nullable: boolean
  default?: string | null
  primary_key: boolean
  unique: boolean
  auto_increment: boolean
}

export const listDatabaseEngines = () =>
  request<{ engines: DatabaseEngine[] }>('GET', '/api/databases')

export const listDatabaseCatalogs = (engine: string) =>
  request<{ databases: DatabaseCatalog[] }>('GET', `/api/databases/${engine}/databases`)

export const createDatabaseCatalog = (engine: string, name: string) =>
  request<{ status: string }>('POST', `/api/databases/${engine}/databases`, { name })

export const dropDatabaseCatalog = (engine: string, name: string) =>
  request<{ status: string }>('DELETE', `/api/databases/${engine}/databases/${encodeURIComponent(name)}`)

function dbQuery(params: Record<string, string | number | undefined>): string {
  const q = new URLSearchParams()
  for (const [k, v] of Object.entries(params)) {
    if (v === undefined || v === '') continue
    q.set(k, String(v))
  }
  const s = q.toString()
  return s ? `?${s}` : ''
}

export const listDatabaseTables = (engine: string, database: string) =>
  request<{ tables: DatabaseTable[] }>('GET', `/api/databases/${engine}/tables${dbQuery({ database })}`)

export const getDatabaseStructure = (engine: string, database: string, table: string, schema?: string) =>
  request<DatabaseStructure>('GET', `/api/databases/${engine}/structure${dbQuery({ database, table, schema })}`)

export const getDatabaseRows = (
  engine: string,
  opts: { database: string; table: string; schema?: string; limit?: number; offset?: number; sort?: string; dir?: string; where?: string },
) =>
  request<DatabaseRowsResult>('GET', `/api/databases/${engine}/rows${dbQuery(opts)}`)

export const insertDatabaseRow = (engine: string, body: { database: string; schema?: string; table: string; values: Record<string, unknown> }) =>
  request<{ status: string }>('POST', `/api/databases/${engine}/rows`, body)

export const updateDatabaseRow = (engine: string, body: { database: string; schema?: string; table: string; key: Record<string, unknown>; values: Record<string, unknown> }) =>
  request<{ status: string }>('PUT', `/api/databases/${engine}/rows`, body)

export const deleteDatabaseRows = (engine: string, body: { database: string; schema?: string; table: string; keys: Record<string, unknown>[] }) =>
  request<{ status: string }>('DELETE', `/api/databases/${engine}/rows`, body)

export const createDatabaseTable = (engine: string, body: { database: string; schema?: string; name: string; columns: DatabaseColumnDef[] }) =>
  request<{ status: string }>('POST', `/api/databases/${engine}/tables`, body)

export const dropDatabaseTable = (engine: string, body: { database: string; schema?: string; table: string }) =>
  request<{ status: string }>('DELETE', `/api/databases/${engine}/tables`, body)

export const truncateDatabaseTable = (engine: string, body: { database: string; schema?: string; table: string }) =>
  request<{ status: string }>('POST', `/api/databases/${engine}/truncate`, body)

export const runDatabaseQuery = (engine: string, body: { database: string; sql: string; limit?: number }) =>
  request<DatabaseQueryResult>('POST', `/api/databases/${engine}/query`, body)

export const renameDatabaseCatalog = (engine: string, from: string, to: string) =>
  request<{ status: string }>('POST', `/api/databases/${engine}/databases/rename`, { from, to })

export const duplicateDatabaseCatalog = (engine: string, from: string, to: string) =>
  request<{ status: string }>('POST', `/api/databases/${engine}/databases/duplicate`, { from, to })

export const renameDatabaseTable = (engine: string, body: { database: string; schema?: string; from: string; to: string }) =>
  request<{ status: string }>('POST', `/api/databases/${engine}/tables/rename`, body)

export const duplicateDatabaseTable = (engine: string, body: { database: string; schema?: string; from: string; to: string }) =>
  request<{ status: string }>('POST', `/api/databases/${engine}/tables/duplicate`, body)

export const addDatabaseColumn = (engine: string, body: { database: string; schema?: string; table: string; column: DatabaseColumnDef }) =>
  request<{ status: string }>('POST', `/api/databases/${engine}/columns`, body)

export const dropDatabaseColumn = (engine: string, body: { database: string; schema?: string; table: string; column: string }) =>
  request<{ status: string }>('DELETE', `/api/databases/${engine}/columns`, body)

export const alterDatabaseColumn = (engine: string, body: { database: string; schema?: string; table: string; column: string; next: DatabaseColumnDef }) =>
  request<{ status: string }>('PUT', `/api/databases/${engine}/columns`, body)

export const renameDatabaseColumn = (engine: string, body: { database: string; schema?: string; table: string; from: string; to: string }) =>
  request<{ status: string }>('POST', `/api/databases/${engine}/columns/rename`, body)

export async function exportDatabaseTable(
  engine: string,
  body: { database: string; schema?: string; table: string; format: string; where?: string; sort?: string; dir?: string },
): Promise<void> {
  const res = await fetch(`/api/databases/${engine}/export`, {
    method: 'POST',
    headers: { 'Content-Type': 'application/json' },
    body: JSON.stringify(body),
  })
  if (!res.ok) {
    const err = await res.json().catch(() => ({ error: res.statusText }))
    throw new Error(err.error ?? res.statusText)
  }
  const blob = await res.blob()
  const cd = res.headers.get('Content-Disposition') ?? ''
  const match = /filename="([^"]+)"/.exec(cd)
  saveBlob(blob, match?.[1] ?? `${body.table}.${body.format}`)
}

function saveBlob(blob: Blob, filename: string) {
  const url = URL.createObjectURL(blob)
  const a = document.createElement('a')
  a.href = url
  a.download = filename
  a.click()
  setTimeout(() => URL.revokeObjectURL(url), 10_000)
}

export interface DatabaseImportResult {
  status: string
  /** SQL bytes fed to the engine (after gunzip). */
  bytes: number
  created: boolean
}

/**
 * Streams a .sql or .sql.gz file into a database. XHR, because fetch cannot
 * report upload progress. The server feeds the engine as it reads, so upload
 * progress tracks import progress.
 */
export function importDatabaseDump(
  engine: string,
  name: string,
  file: Blob,
  opts: { create: boolean; signal?: AbortSignal; onProgress?: (loaded: number, total: number) => void },
): Promise<DatabaseImportResult> {
  return new Promise((resolve, reject) => {
    const xhr = new XMLHttpRequest()
    const query = opts.create ? '?create=1' : ''
    xhr.open('POST', `/api/databases/${engine}/databases/${encodeURIComponent(name)}/import${query}`)
    xhr.setRequestHeader('Content-Type', 'application/sql')
    xhr.upload.onprogress = (e) => opts.onProgress?.(e.loaded, e.lengthComputable ? e.total : file.size)
    xhr.onload = () => {
      let body: Partial<DatabaseImportResult> & { error?: string } = {}
      try {
        body = JSON.parse(xhr.responseText)
      } catch {}
      if (xhr.status >= 200 && xhr.status < 300) resolve(body as DatabaseImportResult)
      else reject(new Error(body.error ?? (xhr.statusText || `HTTP ${xhr.status}`)))
    }
    xhr.onerror = () => reject(new Error('The upload to devctl failed.'))
    xhr.onabort = () => reject(new DOMException('Import cancelled', 'AbortError'))
    opts.signal?.addEventListener('abort', () => xhr.abort())
    xhr.send(file)
  })
}

/** Downloads a full SQL dump (mysqldump / pg_dump) of one database. */
export async function exportDatabaseDump(engine: string, name: string, onProgress?: (bytes: number) => void): Promise<void> {
  const res = await fetch(`/api/databases/${engine}/databases/${encodeURIComponent(name)}/export`)
  if (!res.ok || !res.body) {
    const err = await res.json().catch(() => ({ error: res.statusText }))
    throw new Error(err.error ?? res.statusText)
  }
  const reader = res.body.getReader()
  const parts: Blob[] = []
  let chunks: Uint8Array<ArrayBuffer>[] = []
  let chunkBytes = 0
  let total = 0
  for (;;) {
    let next: ReadableStreamReadResult<Uint8Array<ArrayBuffer>>
    try {
      next = await reader.read()
    } catch {
      throw new Error('The dump stopped before it finished. See the devctl log for the engine error.')
    }
    if (next.done) break
    chunks.push(next.value)
    chunkBytes += next.value.length
    total += next.value.length
    onProgress?.(total)
    // Fold chunks into Blobs so a large dump can leave the JS heap.
    if (chunkBytes >= 16 << 20) {
      parts.push(new Blob(chunks))
      chunks = []
      chunkBytes = 0
    }
  }
  parts.push(new Blob(chunks))
  const cd = res.headers.get('Content-Disposition') ?? ''
  // Go's mime.FormatMediaType sends only filename*=utf-8''… for non-ASCII names.
  const encoded = /filename\*=utf-8''([^;]+)/i.exec(cd)?.[1]
  const plain = /filename="?([^";]+)"?/.exec(cd)?.[1]
  const filename = encoded ? decodeURIComponent(encoded) : plain
  saveBlob(new Blob(parts, { type: 'application/sql' }), filename ?? `${name}.sql`)
}

/** Fetch object bytes via the devctl S3 proxy (same-origin; no presigned URL / CORS). */
export async function fetchObject(bucket: string, key: string): Promise<ArrayBuffer> {
  const res = await fetch(maxioObjectPath(bucket, key))
  if (!res.ok) throw new Error(`fetchObject ${key}: ${res.status} ${res.statusText}`)
  return res.arrayBuffer()
}

/** Get a presigned URL for external sharing (points at s3.maxio.test). */
export async function getPresignedUrl(bucket: string, key: string): Promise<string> {
  const q = new URLSearchParams({ bucket, key })
  const data = await request<{ url: string }>('GET', `/api/maxio/presign?${q}`)
  return data.url
}

export const getBucketVisibility = (bucket: string) =>
  request<MaxIOBucketVisibility>('GET', `/api/maxio/buckets/${encodeURIComponent(bucket)}/visibility`)

export const setBucketVisibility = (bucket: string, body: MaxIOBucketVisibility) =>
  request<MaxIOBucketVisibility>('PUT', `/api/maxio/buckets/${encodeURIComponent(bucket)}/visibility`, body)

/** Direct HTTPS URL for objects in a bucket with public_read enabled. */
export function maxioPublicObjectUrl(bucket: string, key: string): string {
  const trimmed = key.startsWith('/') ? key.slice(1) : key
  return `https://s3.maxio.test/${encodeURIComponent(bucket)}/${trimmed}`
}

// --- Self-update ---

export interface SelfUpdateStatus {
  current_version: string
  latest_version: string
  update_available: boolean
}

export const getSelfUpdateStatus = () =>
  request<SelfUpdateStatus>('GET', '/api/self/update/status')

/**
 * Streams self-update progress via SSE-over-fetch.
 * Calls onOutput for each progress line, onDone on success, onError on failure.
 * Returns an AbortController so the caller can cancel.
 */
export function applySelfUpdateStream(callbacks: StreamCallbacks): AbortController {
  return runServiceStream('POST', '/api/self/update/apply', callbacks)
}
