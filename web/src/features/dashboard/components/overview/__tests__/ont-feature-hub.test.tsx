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
import { QueryClient, QueryClientProvider } from '@tanstack/react-query'
import { render, screen, waitFor } from '@testing-library/react'
import userEvent from '@testing-library/user-event'
import { createInstance } from 'i18next'
import { I18nextProvider } from 'react-i18next'
import { beforeEach, describe, expect, test, vi } from 'vitest'

import type { ONTFeatures, ONTOverview } from '@/features/dashboard/ont-api'
import en from '@/i18n/locales/en.json'

import { ONTFeatureHub } from '../ont-feature-hub'

const mocks = vi.hoisted(() => ({
  refreshONTSection: vi.fn(),
  getONTCollectStatus: vi.fn(),
  startONTCollect: vi.fn(),
  downloadONTCollectArchive: vi.fn(),
  updateONTDeviceAlias: vi.fn(),
  applyONTLEDMode: vi.fn(),
  saveONTLEDSchedule: vi.fn(),
  saveONTLANPublicIP: vi.fn(),
  applyONTUPnP: vi.fn(),
  applyONTDoS: vi.fn(),
}))

vi.mock('@/features/dashboard/ont-api', async (importOriginal) => {
  const actual =
    await importOriginal<typeof import('@/features/dashboard/ont-api')>()
  return {
    ...actual,
    refreshONTSection: mocks.refreshONTSection,
    getONTCollectStatus: mocks.getONTCollectStatus,
    startONTCollect: mocks.startONTCollect,
    downloadONTCollectArchive: mocks.downloadONTCollectArchive,
    updateONTDeviceAlias: mocks.updateONTDeviceAlias,
    applyONTLEDMode: mocks.applyONTLEDMode,
    saveONTLEDSchedule: mocks.saveONTLEDSchedule,
    saveONTLANPublicIP: mocks.saveONTLANPublicIP,
    applyONTUPnP: mocks.applyONTUPnP,
    applyONTDoS: mocks.applyONTDoS,
  }
})

const sampleFeatures: ONTFeatures = {
  collected_at: 1795859786,
  optic: {
    available: true,
    link_status: 'up',
    los_status: '0',
    trans_optic_power: '2.35',
    rev_optic_power: '-14.95',
    voltage_mv: '3287',
    temperature_c: '41',
    bias_current_ma: '8',
    vendor_name: 'HUAWEI',
    vendor_sn: 'HW1234',
    date_code: '240101',
    tx_wavelength_nm: '1310',
    rx_wavelength_nm: '1490',
    max_tx_distance_km: '20',
  },
  ethernet: {
    available: true,
    lan_mac: '11:22:33:44:55:66',
    wlan_mac: '11:22:33:44:55:67',
    main_up_port: 'PON',
    up_port_mode: 'GPON',
    ports: [
      {
        index: 1,
        name: 'LAN 1',
        domain: 'InternetGatewayDevice.X_HW_DEBUG.AMP.LANPort.1.CommonConfig',
        link_up: true,
        duplex: 'full',
        speed_mbps: 2500,
        speed_label: '2.5 Gbps',
        tx_bytes: 1024,
        rx_bytes: 2048,
        tx_packets: 10,
        rx_packets: 20,
        rx_errors: 0,
        tx_errors: 0,
        rx_drops: 0,
        tx_drops: 0,
      },
      {
        index: 2,
        name: 'LAN 2',
        domain: 'InternetGatewayDevice.X_HW_DEBUG.AMP.LANPort.2.CommonConfig',
        link_up: false,
        duplex: '',
        speed_mbps: 0,
        speed_label: '--',
        tx_bytes: 0,
        rx_bytes: 0,
        tx_packets: 0,
        rx_packets: 0,
        rx_errors: 0,
        tx_errors: 0,
        rx_drops: 0,
        tx_drops: 0,
      },
    ],
  },
  device: {
    available: true,
    model_name: 'HG8145V5',
    vendor_id: 'HWTC',
    description: 'EchoLife HG8145V5',
    serial_number: '48575443AABBCCDD',
    hardware_version: '155D.A',
    software_version: 'V5R022C10S445',
    release_time: '2024-06-01',
    manufacture_info: 'HW',
    device_alias: 'Lab-ONT',
    mac: '11:22:33:44:55:66',
    ont_id: '5',
    ont_status: 'O5',
  },
  collect: {
    available: true,
    status_code: '2',
    state: 'ready',
    percentage: 100,
    download_ready: true,
  },
  led: {
    available: true,
    mode: 'Forbid',
    switch_value: 1,
    max_schedules: 4,
    schedules: [
      {
        domain:
          'InternetGatewayDevice.X_HW_SSMPPDT.Deviceinfo.X_HW_LedOffTime.1',
        start_time: '23:00',
        end_time: '07:00',
      },
    ],
  },
  usb: {
    available: true,
    samba_supported: false,
    devices: ['usb1_1'],
    lan_ips: ['192.168.100.1'],
    ftp: {
      domain: 'InternetGatewayDevice.X_HW_ServiceManage',
      enabled: true,
      username: 'ftpuser',
      port: 21,
      root_dir: '/mnt/usb1_1',
    },
    sftp: {
      domain: 'InternetGatewayDevice.X_HW_SFTP.X_HW_SFTP_ServerInfo',
      enabled: false,
      port: 8022,
      lan_enable: true,
      wan_enable: false,
      status: 'DOWN',
      max_idle_sec: 300,
      max_duration_sec: 3600,
      online_sec: 0,
    },
    sftp_clients: [
      {
        domain: 'InternetGatewayDevice.X_HW_SFTP.X_HW_SFTP_ClientInfo.1',
        enabled: true,
        username: 'rouser',
        root_dir: '/mnt/usb1_1',
        permission: 'read_only',
      },
    ],
    downloads: [],
  },
  dlna: {
    available: true,
    enabled: true,
    share_all_path: true,
    max_dirs: 10,
    directories: [],
  },
  mirror_port: {
    available: true,
    active: false,
    eth_port_num: 4,
    pon_port_value: 10,
    pon_mode: 'GPON',
    src1: 0,
    src2: 0,
    dest: 1,
    type: 2,
    time_minutes: 15,
    remaining_minutes: 0,
  },
  remote_mirror: {
    available: true,
    mirror_active: false,
    source_ip: '',
    dest_ip: '',
    direction: 'ALL',
    interface: 'ALL',
    interfaces: [
      {
        label: 'LAN 1',
        value: 'InternetGatewayDevice.LANDevice.1.LANEthernetInterfaceConfig.1',
        kind: 'lan',
      },
    ],
    chunked_active: false,
    chunked_mode: 'Internet',
    chunked_max_minutes: 20,
    chunked_elapsed_min: 0,
    chunked_bytes: 0,
  },
  lan_public_ip: {
    available: true,
    max_instances: 2,
    instances: [],
  },
  easymesh: {
    available: true,
    enabled: true,
    fit_ap_disabled: false,
    rssi_threshold_2g: -72,
    rssi_threshold_5g: -68,
    topology: {
      mac: 'AABBCCDDEE01',
      link: 'Ethernet',
      role: 'Controller',
      children: [
        {
          mac: 'AABBCCDDEE02',
          link: '5G',
          role: 'Agent',
          stations: [{ mac: '112233445566', link: '5G' }],
        },
      ],
    },
  },
  ddns: {
    available: true,
    supported_providers: ['no-ip', 'dyndns'],
    wan_options: [
      {
        domain:
          'InternetGatewayDevice.WANDevice.1.WANConnectionDevice.1.WANPPPConnection.1',
        name: 'INTERNET_R_VID_100',
        service_list: 'INTERNET',
      },
    ],
    rules: [
      {
        domain:
          'InternetGatewayDevice.WANDevice.1.WANConnectionDevice.1.WANPPPConnection.1.X_HW_DDNSConfiguration.1',
        wan_domain:
          'InternetGatewayDevice.WANDevice.1.WANConnectionDevice.1.WANPPPConnection.1',
        wan_name: 'INTERNET_R_VID_100',
        enabled: true,
        provider: 'no-ip',
        username: 'user1',
        port: 8245,
        domain_name: 'noip.com',
        host_name: 'home.ddns.net',
        status: 'Up',
        last_error: 'None',
        last_update_time: '',
      },
    ],
  },
  upnp: {
    available: true,
    enabled: true,
    slave_enabled: true,
    port_mappings: [
      {
        enabled: true,
        lease_duration: 3600,
        remote_host: '',
        external_port: '51820',
        internal_port: '51820',
        protocol: 'UDP',
        internal_client: '192.168.100.10',
        description: 'WireGuard',
      },
    ],
  },
  dos: {
    available: true,
    editable: true,
    firewall_level: 'CUSTOM',
    syn_flood: true,
    icmp_echo_reply: true,
    icmp_redirect: false,
    land: true,
    smurf: true,
    winnuke: true,
    ping_sweep: false,
    port_scan_supported: false,
    port_scan: false,
    fragment_flood: false,
  },
}

const sampleOverview: ONTOverview = {
  config: {
    enabled: true,
    address: 'https://192.168.100.1',
    username: 'admin',
    interval_seconds: 300,
    insecure_tls: true,
    password_set: true,
  },
  state: 'ok',
  last_attempt: 1795859786,
  last_success: 1795859786,
  next_poll: 1795860086,
  features: sampleFeatures,
  pages: [],
}

async function renderHub(overview: ONTOverview = sampleOverview) {
  const i18n = createInstance()
  await i18n.init({ lng: 'en', fallbackLng: 'en', resources: { en } })
  const client = new QueryClient({
    defaultOptions: { queries: { retry: false }, mutations: { retry: false } },
  })
  render(
    <QueryClientProvider client={client}>
      <I18nextProvider i18n={i18n}>
        <ONTFeatureHub overview={overview} />
      </I18nextProvider>
    </QueryClientProvider>
  )
}

beforeEach(() => {
  vi.resetAllMocks()
  mocks.refreshONTSection.mockResolvedValue(sampleFeatures)
  mocks.getONTCollectStatus.mockResolvedValue(sampleFeatures.collect)
  mocks.startONTCollect.mockResolvedValue(sampleFeatures.collect)
  mocks.downloadONTCollectArchive.mockResolvedValue(undefined)
  mocks.updateONTDeviceAlias.mockResolvedValue(sampleFeatures.device)
  mocks.applyONTLEDMode.mockResolvedValue(sampleFeatures.led)
  mocks.saveONTLEDSchedule.mockResolvedValue(sampleFeatures.led)
  mocks.saveONTLANPublicIP.mockResolvedValue(sampleFeatures.lan_public_ip)
  mocks.applyONTUPnP.mockResolvedValue(sampleFeatures.upnp)
  mocks.applyONTDoS.mockResolvedValue(sampleFeatures.dos)
})

describe('ONTFeatureHub', () => {
  test('renders diagnostics metrics, ethernet speed labels, and triggers collection actions', async () => {
    const user = userEvent.setup({ delay: null })
    await renderHub()

    expect(screen.getByText('Optical normal (-27 to -8 dBm)')).toBeVisible()
    expect(screen.getByText('-14.95 dBm')).toBeVisible()
    expect(screen.getByText('2.5 Gbps · Full duplex')).toBeVisible()
    expect(screen.getByText('HG8145V5')).toBeVisible()

    const downloadBtn = screen.getByRole('button', {
      name: 'Download bundle',
    })
    expect(downloadBtn).toBeEnabled()
    await user.click(downloadBtn)
    await waitFor(() =>
      expect(mocks.downloadONTCollectArchive).toHaveBeenCalledTimes(1)
    )

    await user.click(screen.getByRole('button', { name: 'Save alias' }))
    await waitFor(() =>
      expect(mocks.updateONTDeviceAlias.mock.calls[0]?.[0]).toBe('Lab-ONT')
    )
  })

  test('renders advanced media controls, EasyMesh tree, and confirms high-risk public IP rules', async () => {
    const user = userEvent.setup({ delay: null })
    await renderHub()

    await user.click(screen.getByRole('tab', { name: /Advanced & tools/i }))
    expect(
      screen.getByText('Firmware uses FTP / SFTP (Samba unavailable)')
    ).toBeVisible()
    expect(screen.getByText('rouser')).toBeVisible()

    await user.click(screen.getByRole('button', { name: 'Turn LEDs on' }))
    await waitFor(() =>
      expect(mocks.applyONTLEDMode.mock.calls[0]?.[0]).toBe('Enable')
    )

    await user.click(
      screen.getByRole('tab', { name: /Packet mirror, EasyMesh & Public IP/i })
    )
    expect(screen.getByLabelText('Source port 1')).toHaveValue('10')
    expect(screen.getByLabelText('Destination port')).toHaveValue('2')
    expect(screen.getByLabelText('Duration (min)')).toHaveValue('15')
    expect(screen.getByLabelText('Router source IP')).toHaveValue('192.168.100.1')
    expect(screen.getByText(/CoreDumpdisplayFlag=0/i)).toBeVisible()
    await user.click(screen.getByRole('button', { name: 'LAN 1 -> LAN 2' }))
    expect(screen.getByLabelText('Source port 1')).toHaveValue('1')
    expect(screen.getByText('Controller')).toBeVisible()
    expect(screen.getByText('Agent')).toBeVisible()
    expect(screen.getByText('AABBCCDDEE02')).toBeVisible()

    await user.type(screen.getByLabelText('Public IPv4 address'), '198.51.100.10')
    const maskInput = screen.getByLabelText('Subnet mask')
    await user.clear(maskInput)
    await user.type(maskInput, '255.255.255.240')
    await user.click(screen.getByRole('button', { name: 'Add rule' }))
    expect(mocks.saveONTLANPublicIP).not.toHaveBeenCalled()

    await user.click(screen.getByRole('button', { name: 'Confirm' }))
    await waitFor(() =>
      expect(mocks.saveONTLANPublicIP.mock.calls[0]?.[0]).toEqual(
        expect.objectContaining({
          ip_address: '198.51.100.10',
          subnet_mask: '255.255.255.240',
        })
      )
    )
  })

  test('renders DDNS/UPnP tables and confirms DoS rules before submission', async () => {
    const user = userEvent.setup({ delay: null })
    await renderHub()

    await user.click(screen.getByRole('tab', { name: /Network & security/i }))
    expect(screen.getByText('noip.com')).toBeVisible()
    expect(screen.getByText('192.168.100.10')).toBeVisible()
    expect(screen.getByText('WireGuard')).toBeVisible()

    await user.click(
      screen.getByRole('button', { name: 'Apply DoS protection' })
    )
    expect(mocks.applyONTDoS).not.toHaveBeenCalled()
    await user.click(screen.getByRole('button', { name: 'Confirm' }))
    await waitFor(() =>
      expect(mocks.applyONTDoS.mock.calls[0]?.[0]).toEqual(
        expect.objectContaining({
          syn_flood: true,
          icmp_echo_reply: true,
          land: true,
        })
      )
    )
  })
})
