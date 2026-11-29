/*
Copyright (C) 2023-2026 QuantumNous

This program is free software: you can redistribute it and/or modify
it under the terms of the GNU Affero General Public License as
published by the Free Software Foundation, either version 3 of the
License, or (at your option) any later version.

This program is distributed in the hope that it will be useful,
but WITHOUT ANY WARRANTY; without even the implied warranty of
MERCHANTABILITY or FITNESS FOR A PARTICULAR PURPOSE. See the
GNU Affero General Public License for more details.

You should have received a copy of the GNU Affero General Public License
along with this program. If not, see <https://www.gnu.org/licenses/>.

For commercial licensing, please contact support@quantumnous.com
*/
import { api } from '@/lib/api'

export interface ONTConfig {
  enabled: boolean
  address: string
  username: string
  interval_seconds: number
  insecure_tls: boolean
  password_set: boolean
}

export interface ONTOpticSummary {
  available: boolean
  link_status: string
  los_status: string
  trans_optic_power: string
  rev_optic_power: string
  voltage_mv: string
  temperature_c: string
  bias_current_ma: string
  vendor_name: string
  vendor_sn: string
  date_code: string
  tx_wavelength_nm: string
  rx_wavelength_nm: string
  max_tx_distance_km: string
  olt_budget_class?: string
  olt_tx_power?: string
  olt_pon_identifier?: string
  bytes_sent?: string
  bytes_received?: string
  packets_sent?: string
  packets_received?: string
  errors_sent?: string
  errors_received?: string
  discard_packets_received?: string
}

export interface ONTEthernetPort {
  index: number
  name: string
  domain: string
  link_up: boolean
  duplex: string
  speed_mbps: number
  speed_label: string
  tx_bytes: number
  rx_bytes: number
  tx_packets: number
  rx_packets: number
  rx_errors: number
  tx_errors: number
  rx_drops: number
  tx_drops: number
}

export interface ONTEthernetSummary {
  available: boolean
  lan_mac: string
  wlan_mac: string
  main_up_port: string
  up_port_mode: string
  ports: ONTEthernetPort[]
}

export interface ONTDeviceSummary {
  available: boolean
  model_name: string
  vendor_id: string
  description: string
  serial_number: string
  hardware_version: string
  software_version: string
  release_time: string
  manufacture_info: string
  device_alias: string
  mac: string
  ont_id: string
  ont_status: string
  voice_line_status?: string
  voice_phy_status?: string
}

export interface ONTCollectStatus {
  available: boolean
  status_code: string
  state: 'idle' | 'collecting' | 'ready' | string
  percentage: number
  download_ready: boolean
}

export interface ONTMirrorPortState {
  available: boolean
  active: boolean
  eth_port_num: number
  pon_port_value: number
  pon_mode: string
  src1: number
  src2: number
  dest: number
  type: number
  time_minutes: number
  remaining_minutes: number
}

export interface ONTRemoteMirrorInterface {
  label: string
  value: string
  kind: 'lan' | 'wlan' | string
}

export interface ONTRemoteMirrorState {
  available: boolean
  remote_mirror_supported?: boolean
  mirror_active: boolean
  source_ip: string
  dest_ip: string
  direction: 'ALL' | 'inbound' | 'outbound' | string
  interface: string
  interfaces: ONTRemoteMirrorInterface[]
  chunked_supported?: boolean
  chunked_download_supported?: boolean
  chunked_error?: string
  chunked_active: boolean
  chunked_mode: 'Internet' | 'Voice' | 'Wireless' | string
  chunked_max_minutes: number
  chunked_elapsed_min: number
  chunked_bytes: number
}

export interface ONTLEDOffSchedule {
  domain: string
  start_time: string
  end_time: string
}

export interface ONTLEDState {
  available: boolean
  mode: 'Enable' | 'Forbid' | 'ForbidDelay' | string
  switch_value: number
  max_schedules: number
  schedules: ONTLEDOffSchedule[]
}

export interface ONTFTPServerConfig {
  domain: string
  enabled: boolean
  username: string
  port: number
  root_dir: string
}

export interface ONTSFTPServerConfig {
  domain: string
  enabled: boolean
  port: number
  lan_enable: boolean
  wan_enable: boolean
  status: string
  max_idle_sec: number
  max_duration_sec: number
  online_sec: number
}

export interface ONTSFTPClientConfig {
  domain: string
  enabled: boolean
  username: string
  root_dir: string
  permission: 'read_only' | 'read_write' | string
}

export interface ONTFTPDownloadTask {
  domain: string
  username: string
  url: string
  port: string
  local_path: string
  status: string
  device: string
}

export interface ONTUSBStorageState {
  available: boolean
  samba_supported: boolean
  devices: string[]
  lan_ips: string[]
  ftp: ONTFTPServerConfig
  sftp: ONTSFTPServerConfig
  sftp_clients: ONTSFTPClientConfig[]
  downloads: ONTFTPDownloadTask[]
}

export interface ONTDLNADirectory {
  domain: string
  active: boolean
  path: string
  path_utf: string
}

export interface ONTDLNAState {
  available: boolean
  enabled: boolean
  share_all_path: boolean
  max_dirs: number
  directories: ONTDLNADirectory[]
}

export interface ONTLANPublicIPItem {
  domain: string
  enabled: boolean
  ip_address: string
  subnet_mask: string
}

export interface ONTLANPublicIPState {
  available: boolean
  max_instances: number
  instances: ONTLANPublicIPItem[]
}

export interface ONTEasyMeshStation {
  mac: string
  link: string
}

export interface ONTEasyMeshNode {
  mac: string
  link?: string
  role: string
  children?: ONTEasyMeshNode[]
  stations?: ONTEasyMeshStation[]
}

export interface ONTEasyMeshState {
  available: boolean
  enabled: boolean
  fit_ap_disabled: boolean
  rssi_threshold_2g?: number | null
  rssi_threshold_5g?: number | null
  topology?: ONTEasyMeshNode | null
}

export interface ONTDDNSWANOption {
  domain: string
  name: string
  service_list: string
}

export interface ONTDDNSRule {
  domain: string
  wan_domain: string
  wan_name: string
  enabled: boolean
  provider: string
  username: string
  port: number
  domain_name: string
  host_name: string
  salt_address?: string
  status: string
  last_error: string
  last_update_time: string
}

export interface ONTDDNSState {
  available: boolean
  supported_providers: string[]
  wan_options: ONTDDNSWANOption[]
  rules: ONTDDNSRule[]
}

export interface ONTUPnPMapping {
  enabled: boolean
  lease_duration: number
  remote_host: string
  external_port: string
  internal_port: string
  protocol: string
  internal_client: string
  description: string
}

export interface ONTUPnPState {
  available: boolean
  enabled: boolean
  slave_enabled: boolean
  port_mappings: ONTUPnPMapping[]
}

export interface ONTDoSState {
  available: boolean
  editable: boolean
  firewall_level: string
  syn_flood: boolean
  icmp_echo_reply: boolean
  icmp_redirect: boolean
  land: boolean
  smurf: boolean
  winnuke: boolean
  ping_sweep: boolean
  port_scan_supported: boolean
  port_scan: boolean
  fragment_flood: boolean
}

export interface ONTFeatures {
  collected_at?: number
  optic?: ONTOpticSummary | null
  ethernet?: ONTEthernetSummary | null
  device?: ONTDeviceSummary | null
  collect?: ONTCollectStatus | null
  mirror_port?: ONTMirrorPortState | null
  remote_mirror?: ONTRemoteMirrorState | null
  led?: ONTLEDState | null
  usb?: ONTUSBStorageState | null
  dlna?: ONTDLNAState | null
  lan_public_ip?: ONTLANPublicIPState | null
  easymesh?: ONTEasyMeshState | null
  ddns?: ONTDDNSState | null
  upnp?: ONTUPnPState | null
  dos?: ONTDoSState | null
}

export interface ONTOverview {
  config: ONTConfig
  state: 'disabled' | 'pending' | 'collecting' | 'ok' | 'partial' | 'error'
  error?: string
  last_attempt: number
  last_success: number
  next_poll: number
  features?: ONTFeatures | null
  failures?: { path: string; error?: string }[]
  current?: ONTPoint
  history_error?: boolean
  pages: {
    path: string
    error?: string
    records: { name: string; fields: Record<string, string> }[]
  }[]
}

export interface ONTEvent {
  id: string
  timestamp: number
  kind:
    | 'optical_shift'
    | 'ip_changed'
    | 'link_down'
    | 'link_up'
    | 'device_alarm'
    | 'collection_failed'
    | 'collection_recovered'
  severity: 'info' | 'warning' | 'critical'
  metric?: string
  connection?: string
  previous?: string
  current?: string
}

export interface ONTTrafficCounter {
  id: string
  category: 'wan' | 'ethernet' | 'wlan' | 'pon'
  name: string
  service: string
  source: string
  rx_bytes: string | null
  tx_bytes: string | null
}

export interface ONTPoint {
  traffic?: ONTTrafficCounter[]
  timestamp: number
  collected: boolean
  rx_power: number | null
  tx_power: number | null
  temperature: number | null
  voltage: number | null
  bias_current: number | null
  online: boolean | null
  internet_ip: string
  wan: {
    id: string
    name: string
    service: string
    ip: string
    status: string
    online: boolean | null
  }[]
  sources: Record<string, string>
  events: ONTEvent[]
  active_alarms?: string[]
  alarm_reported?: boolean
  error?: string
}

export interface ONTHistory {
  points: ONTPoint[]
  events: ONTEvent[]
  total_samples: number
  retention_days: number
  downsampled: boolean
}

export async function getONTHistory(hours: number): Promise<ONTHistory> {
  const response = await api.get<{ success: boolean; data: ONTHistory }>(
    '/api/system/ont/history',
    { params: { hours } }
  )
  return response.data.data
}

export type ONTConfigInput = Omit<ONTConfig, 'password_set'> & {
  password?: string
}

export async function getONTOverview(): Promise<ONTOverview> {
  const response = await api.get<{ success: boolean; data: ONTOverview }>(
    '/api/system/ont'
  )
  return response.data.data
}

export async function saveONTConfig(config: ONTConfigInput): Promise<void> {
  try {
    await api.put('/api/system/ont/settings', config, {
      skipErrorHandler: true,
    })
  } catch {
    // Axios errors contain the request body. Never retain credentials in a
    // mutation error or pass them to the application's console error logger.
    throw new Error(
      'ONT settings could not be saved. Check the settings and server configuration.'
    )
  }
}

export async function refreshONT(): Promise<void> {
  await api.post('/api/system/ont/refresh')
}

function ontActionErrorMessage(err: unknown): Error {
  const maybe = err as { response?: { data?: { message?: string } } }
  const msg = maybe?.response?.data?.message
  return new Error(msg || 'ONT operation failed. Please verify the device state and try again.')
}

async function postONTAction<Req, Res>(url: string, body: Req, sensitive = false): Promise<Res> {
  try {
    const response = await api.post<{ success: boolean; data: Res; message?: string }>(
      url,
      body,
      sensitive ? { skipErrorHandler: true } : undefined
    )
    return response.data.data
  } catch (err) {
    if (sensitive) {
      throw ontActionErrorMessage(err)
    }
    throw err
  }
}

async function deleteONTAction<Res>(url: string, domain: string): Promise<Res> {
  const response = await api.delete<{ success: boolean; data: Res }>(url, {
    data: { domain },
  })
  return response.data.data
}

export async function refreshONTSection(section: string): Promise<ONTFeatures> {
  return postONTAction<{ section: string }, ONTFeatures>(
    '/api/system/ont/section/refresh',
    { section }
  )
}

export async function getONTCollectStatus(): Promise<ONTCollectStatus> {
  const response = await api.get<{ success: boolean; data: ONTCollectStatus }>(
    '/api/system/ont/collect/status'
  )
  return response.data.data
}

export async function startONTCollect(): Promise<ONTCollectStatus> {
  return postONTAction<Record<string, never>, ONTCollectStatus>(
    '/api/system/ont/collect/start',
    {}
  )
}

export async function downloadONTCollectArchive(): Promise<void> {
  const response = await api.get<Blob>('/api/system/ont/collect/download', {
    responseType: 'blob',
    skipErrorHandler: true,
  })
  const contentType = String(response.headers?.['content-type'] ?? '')
  if (contentType.includes('application/json')) {
    const text = await response.data.text()
    try {
      const parsed = JSON.parse(text) as { message?: string }
      throw new Error(parsed.message || 'Diagnostic archive download failed')
    } catch (e) {
      if (e instanceof Error) throw e
      throw new Error('Diagnostic archive download failed')
    }
  }
  const cd = String(response.headers?.['content-disposition'] ?? '')
  const match = cd.match(/filename="?([^";]+)"?/i)
  const filename = match?.[1] || 'ont-fault-diagnostics.tar.gz'
  const url = URL.createObjectURL(response.data)
  const anchor = document.createElement('a')
  anchor.href = url
  anchor.download = filename
  document.body.appendChild(anchor)
  anchor.click()
  anchor.remove()
  URL.revokeObjectURL(url)
}

export async function updateONTDeviceAlias(alias: string): Promise<ONTDeviceSummary> {
  return postONTAction<{ alias: string }, ONTDeviceSummary>(
    '/api/system/ont/device-alias',
    { alias }
  )
}

export interface ONTMirrorPortPayload {
  enable: boolean
  src1: number
  src2: number
  dest: number
  type: number
  time_minutes: number
}

export async function applyONTMirrorPort(payload: ONTMirrorPortPayload): Promise<ONTMirrorPortState> {
  return postONTAction<ONTMirrorPortPayload, ONTMirrorPortState>(
    '/api/system/ont/mirror-port',
    payload
  )
}

export interface ONTRemoteMirrorPayload {
  action: 'start' | 'stop'
  source_ip: string
  dest_ip: string
  direction: string
  interface: string
}

export async function applyONTRemoteMirror(payload: ONTRemoteMirrorPayload): Promise<ONTRemoteMirrorState> {
  return postONTAction<ONTRemoteMirrorPayload, ONTRemoteMirrorState>(
    '/api/system/ont/remote-mirror',
    payload
  )
}

export interface ONTChunkedCapturePayload {
  action: 'start' | 'stop'
  mode: 'Internet' | 'Voice' | 'Wireless' | string
  max_minutes: number
}

export async function applyONTChunkedCapture(payload: ONTChunkedCapturePayload): Promise<ONTRemoteMirrorState> {
  return postONTAction<ONTChunkedCapturePayload, ONTRemoteMirrorState>(
    '/api/system/ont/chunked-capture',
    payload
  )
}

export async function applyONTLEDMode(mode: 'Enable' | 'Forbid' | 'ForbidDelay' | string): Promise<ONTLEDState> {
  return postONTAction<{ mode: string }, ONTLEDState>(
    '/api/system/ont/led/mode',
    { mode }
  )
}

export async function saveONTLEDSchedule(payload: {
  domain?: string
  start_time: string
  end_time: string
}): Promise<ONTLEDState> {
  return postONTAction<typeof payload, ONTLEDState>(
    '/api/system/ont/led/schedule',
    payload
  )
}

export async function deleteONTLEDSchedule(domain: string): Promise<ONTLEDState> {
  return deleteONTAction<ONTLEDState>('/api/system/ont/led/schedule', domain)
}

export async function applyONTFTPServer(payload: {
  enabled: boolean
  username: string
  password?: string
  port: number
  root_dir: string
}): Promise<ONTUSBStorageState> {
  return postONTAction<typeof payload, ONTUSBStorageState>(
    '/api/system/ont/usb/ftp',
    payload,
    true
  )
}

export async function applyONTSFTPServer(payload: {
  enabled: boolean
  port: number
  lan_enable: boolean
  wan_enable: boolean
  max_idle_sec: number
}): Promise<ONTUSBStorageState> {
  return postONTAction<typeof payload, ONTUSBStorageState>(
    '/api/system/ont/usb/sftp',
    payload
  )
}

export async function saveONTSFTPClient(payload: {
  domain?: string
  enabled: boolean
  username: string
  password?: string
  root_dir: string
  permission: 'read_only' | 'read_write' | string
}): Promise<ONTUSBStorageState> {
  return postONTAction<typeof payload, ONTUSBStorageState>(
    '/api/system/ont/usb/sftp-client',
    payload,
    true
  )
}

export async function deleteONTSFTPClient(domain: string): Promise<ONTUSBStorageState> {
  return deleteONTAction<ONTUSBStorageState>('/api/system/ont/usb/sftp-client', domain)
}

export async function applyONTDLNA(payload: {
  enabled: boolean
  share_all_path: boolean
  dir_domain?: string
  directory?: string
}): Promise<ONTDLNAState> {
  return postONTAction<typeof payload, ONTDLNAState>(
    '/api/system/ont/dlna',
    payload
  )
}

export async function deleteONTDLNADirectory(domain: string): Promise<ONTDLNAState> {
  return deleteONTAction<ONTDLNAState>('/api/system/ont/dlna', domain)
}

export async function saveONTLANPublicIP(payload: {
  domain?: string
  enabled: boolean
  ip_address: string
  subnet_mask: string
}): Promise<ONTLANPublicIPState> {
  return postONTAction<typeof payload, ONTLANPublicIPState>(
    '/api/system/ont/lan-public-ip',
    payload
  )
}

export async function deleteONTLANPublicIP(domain: string): Promise<ONTLANPublicIPState> {
  return deleteONTAction<ONTLANPublicIPState>('/api/system/ont/lan-public-ip', domain)
}

export async function applyONTEasyMesh(payload: {
  enabled?: boolean
  rssi_threshold_2g?: number
  rssi_threshold_5g?: number
}): Promise<ONTEasyMeshState> {
  return postONTAction<typeof payload, ONTEasyMeshState>(
    '/api/system/ont/easymesh',
    payload
  )
}

export async function saveONTDDNS(payload: {
  domain?: string
  wan_domain: string
  enabled: boolean
  provider: string
  username: string
  password?: string
  port: number
  domain_name: string
  host_name: string
  salt_address?: string
}): Promise<ONTDDNSState> {
  return postONTAction<typeof payload, ONTDDNSState>(
    '/api/system/ont/ddns',
    payload,
    true
  )
}

export async function deleteONTDDNS(domain: string): Promise<ONTDDNSState> {
  return deleteONTAction<ONTDDNSState>('/api/system/ont/ddns', domain)
}

export async function applyONTUPnP(enabled: boolean): Promise<ONTUPnPState> {
  return postONTAction<{ enabled: boolean }, ONTUPnPState>(
    '/api/system/ont/upnp',
    { enabled }
  )
}

export async function applyONTDoS(payload: {
  syn_flood: boolean
  icmp_echo_reply: boolean
  icmp_redirect: boolean
  land: boolean
  smurf: boolean
  winnuke: boolean
  ping_sweep: boolean
  port_scan: boolean
  fragment_flood: boolean
}): Promise<ONTDoSState> {
  return postONTAction<typeof payload, ONTDoSState>(
    '/api/system/ont/dos',
    payload
  )
}
