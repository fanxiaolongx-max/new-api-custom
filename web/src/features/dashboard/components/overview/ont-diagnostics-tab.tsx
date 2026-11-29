/*
Copyright (C) 2023-2026 QuantumNous

This program is free software: you can redistribute it and/or modify
it under the terms of the GNU Affero General Public License as
published by the Free Software Foundation, either version 3 of the
License, or (at your option) any later version.
*/
import { useMutation, useQuery } from '@tanstack/react-query'
import {
  Activity,
  Cable,
  Cpu,
  Download,
  FileArchive,
  Play,
  RefreshCw,
} from 'lucide-react'
import { useEffect, useState } from 'react'
import { useTranslation } from 'react-i18next'
import { toast } from 'sonner'

import { Badge } from '@/components/ui/badge'
import { Button } from '@/components/ui/button'
import { Input } from '@/components/ui/input'
import { Label } from '@/components/ui/label'
import { Progress } from '@/components/ui/progress'
import {
  Table,
  TableBody,
  TableCell,
  TableHead,
  TableHeader,
  TableRow,
} from '@/components/ui/table'
import {
  downloadONTCollectArchive,
  getONTCollectStatus,
  startONTCollect,
  updateONTDeviceAlias,
  type ONTCollectStatus,
  type ONTDeviceSummary,
  type ONTEthernetSummary,
  type ONTFeatures,
  type ONTOpticSummary,
} from '@/features/dashboard/ont-api'
import { formatONTBytes } from '@/features/dashboard/ont-traffic'
import { toIntlLocale } from '@/i18n/languages'

interface ONTDiagnosticsTabProps {
  features?: ONTFeatures | null
  enabled: boolean
  onUpdated: () => void
}

function rxHealthBadge(
  rxRaw: string,
  losRaw: string,
  t: (k: string) => string
): { label: string; className: string } {
  if (losRaw === '1') {
    return {
      label: t('Optical LOS alarm'),
      className: 'border-rose-500/40 bg-rose-500/10 text-rose-500',
    }
  }
  const rx = Number.parseFloat(rxRaw)
  if (!Number.isFinite(rx)) {
    return {
      label: t('Unknown'),
      className: 'border-muted-foreground/30 text-muted-foreground',
    }
  }
  if (rx >= -27 && rx <= -8) {
    return {
      label: t('Optical normal (-27 to -8 dBm)'),
      className: 'border-emerald-500/40 bg-emerald-500/10 text-emerald-500',
    }
  }
  return {
    label: t('Optical power out of range'),
    className: 'border-amber-500/40 bg-amber-500/10 text-amber-500',
  }
}

function formatMvToVolts(mvRaw: string): string {
  const n = Number.parseFloat(mvRaw)
  if (!Number.isFinite(n)) return '—'
  if (n > 100) return `${(n / 1000).toFixed(3)} V (${mvRaw} mV)`
  return `${n.toFixed(3)} V`
}

export function ONTDiagnosticsTab(props: ONTDiagnosticsTabProps) {
  const { t, i18n } = useTranslation()
  const locale = toIntlLocale(i18n.language) ?? 'en'
  const optic: ONTOpticSummary | null | undefined = props.features?.optic
  const ethernet: ONTEthernetSummary | null | undefined =
    props.features?.ethernet
  const device: ONTDeviceSummary | null | undefined = props.features?.device
  const initialCollect: ONTCollectStatus | null | undefined =
    props.features?.collect

  const [alias, setAlias] = useState(device?.device_alias ?? '')
  useEffect(() => {
    setAlias(device?.device_alias ?? '')
  }, [device?.device_alias])

  const [liveCollect, setLiveCollect] = useState<ONTCollectStatus | null>(null)
  const effectiveCollect = liveCollect ?? initialCollect ?? null
  const isCollecting = effectiveCollect?.state === 'collecting'
  let collectStatusText = t('Idle')
  if (effectiveCollect?.state === 'collecting') {
    collectStatusText = t('Collecting ({{pct}}%)', {
      pct: effectiveCollect.percentage,
    })
  } else if (effectiveCollect?.download_ready) {
    collectStatusText = t('Bundle ready')
  }

  const statusPoll = useQuery({
    queryKey: ['system', 'ont', 'collect-status'],
    queryFn: getONTCollectStatus,
    enabled: props.enabled && isCollecting,
    refetchInterval: 2500,
    retry: false,
  })
  useEffect(() => {
    if (statusPoll.data) {
      setLiveCollect(statusPoll.data)
      if (statusPoll.data.state !== 'collecting') {
        props.onUpdated()
      }
    }
    // eslint-disable-next-line react-hooks/exhaustive-deps
  }, [statusPoll.data])

  const startCollectMut = useMutation({
    mutationFn: startONTCollect,
    onSuccess: (st) => {
      setLiveCollect(st)
      toast.success(t('Fault information collection started'))
      props.onUpdated()
    },
    onError: (err: Error) => toast.error(err.message),
  })

  const downloadMut = useMutation({
    mutationFn: downloadONTCollectArchive,
    onSuccess: () => toast.success(t('Diagnostic bundle downloaded')),
    onError: (err: Error) => toast.error(err.message),
  })

  const aliasMut = useMutation({
    mutationFn: updateONTDeviceAlias,
    onSuccess: () => {
      toast.success(t('ONT device alias updated'))
      props.onUpdated()
    },
    onError: (err: Error) => toast.error(err.message),
  })

  const opticBadge = optic
    ? rxHealthBadge(optic.rev_optic_power, optic.los_status, t)
    : null

  return (
    <div className='space-y-4'>
      <div className='grid gap-4 lg:grid-cols-2'>
        {/* Optical Transceiver Diagnostics */}
        <section className='bg-muted/10 space-y-3 rounded-xl border p-4'>
          <div className='flex flex-wrap items-center justify-between gap-2'>
            <div className='flex items-center gap-2'>
              <Activity className='size-4 text-sky-500' aria-hidden='true' />
              <h5 className='text-sm font-semibold'>
                {t('Optical transceiver info')}
              </h5>
            </div>
            {opticBadge && (
              <Badge variant='outline' className={opticBadge.className}>
                {opticBadge.label}
              </Badge>
            )}
          </div>
          {optic?.available ? (
            <dl className='grid grid-cols-2 gap-x-4 gap-y-2 text-xs sm:grid-cols-3'>
              <div>
                <dt className='text-muted-foreground'>{t('Receive power')}</dt>
                <dd className='font-mono font-semibold'>
                  {optic.rev_optic_power || '—'} dBm
                </dd>
              </div>
              <div>
                <dt className='text-muted-foreground'>{t('Transmit power')}</dt>
                <dd className='font-mono font-semibold'>
                  {optic.trans_optic_power || '—'} dBm
                </dd>
              </div>
              <div>
                <dt className='text-muted-foreground'>{t('Temperature')}</dt>
                <dd className='font-mono font-semibold'>
                  {optic.temperature_c || '—'} °C
                </dd>
              </div>
              <div>
                <dt className='text-muted-foreground'>{t('Voltage')}</dt>
                <dd className='font-mono'>
                  {formatMvToVolts(optic.voltage_mv)}
                </dd>
              </div>
              <div>
                <dt className='text-muted-foreground'>
                  {t('Laser bias current')}
                </dt>
                <dd className='font-mono'>{optic.bias_current_ma || '—'} mA</dd>
              </div>
              <div>
                <dt className='text-muted-foreground'>{t('Wavelength (Tx/Rx)')}</dt>
                <dd className='font-mono'>
                  {optic.tx_wavelength_nm || '—'} /{' '}
                  {optic.rx_wavelength_nm || '—'} nm
                </dd>
              </div>
              <div>
                <dt className='text-muted-foreground'>{t('Vendor / SN')}</dt>
                <dd className='font-mono break-all'>
                  {[optic.vendor_name, optic.vendor_sn]
                    .filter(Boolean)
                    .join(' · ') || '—'}
                </dd>
              </div>
              <div>
                <dt className='text-muted-foreground'>
                  {t('Max reach / Date')}
                </dt>
                <dd className='font-mono'>
                  {optic.max_tx_distance_km || '—'} km ·{' '}
                  {optic.date_code || '—'}
                </dd>
              </div>
              <div>
                <dt className='text-muted-foreground'>
                  {t('GPON packets (Rx / Tx)')}
                </dt>
                <dd className='font-mono text-[11px]'>
                  {optic.packets_received || '0'} / {optic.packets_sent || '0'}
                </dd>
              </div>
              <div className='col-span-2 sm:col-span-3'>
                <dt className='text-muted-foreground'>
                  {t('GPON errors / discards (TxErr / RxErr / Drop)')}
                </dt>
                <dd className='font-mono text-[11px]'>
                  {optic.errors_sent || '0'} / {optic.errors_received || '0'} /{' '}
                  {optic.discard_packets_received || '0'}
                </dd>
              </div>
            </dl>
          ) : (
            <p className='text-muted-foreground text-xs'>
              {t('Optical transceiver details not yet collected.')}
            </p>
          )}
        </section>

        {/* Device Info & Fault Bundle Export */}
        <section className='bg-muted/10 space-y-3 rounded-xl border p-4'>
          <div className='flex flex-wrap items-center justify-between gap-2'>
            <div className='flex items-center gap-2'>
              <Cpu className='size-4 text-violet-500' aria-hidden='true' />
              <h5 className='text-sm font-semibold'>
                {t('Device & fault diagnostics')}
              </h5>
            </div>
            {device?.ont_status && (
              <Badge variant='outline' className='font-mono text-[10px]'>
                GPON {device.ont_status} · ID {device.ont_id || '—'}
              </Badge>
            )}
          </div>
          {device?.available ? (
            <dl className='grid grid-cols-2 gap-x-4 gap-y-2 text-xs'>
              <div>
                <dt className='text-muted-foreground'>{t('Model')}</dt>
                <dd className='font-mono font-semibold'>
                  {device.model_name || '—'}
                </dd>
              </div>
              <div>
                <dt className='text-muted-foreground'>{t('Serial number')}</dt>
                <dd className='font-mono break-all'>
                  {device.serial_number || '—'}
                </dd>
              </div>
              <div>
                <dt className='text-muted-foreground'>
                  {t('Hardware version')}
                </dt>
                <dd className='font-mono'>{device.hardware_version || '—'}</dd>
              </div>
              <div>
                <dt className='text-muted-foreground'>
                  {t('Software version')}
                </dt>
                <dd className='font-mono break-all'>
                  {device.software_version || '—'}
                </dd>
              </div>
              <div>
                <dt className='text-muted-foreground'>{t('Build time')}</dt>
                <dd className='font-mono'>{device.release_time || '—'}</dd>
              </div>
              <div>
                <dt className='text-muted-foreground'>{t('MAC address')}</dt>
                <dd className='font-mono'>{device.mac || '—'}</dd>
              </div>
              {device.voice_line_status && (
                <div>
                  <dt className='text-muted-foreground'>
                    {t('Voice line status')}
                  </dt>
                  <dd className='font-mono'>
                    {device.voice_line_status}
                    {device.voice_phy_status
                      ? ` (${device.voice_phy_status})`
                      : ''}
                  </dd>
                </div>
              )}
            </dl>
          ) : (
            <p className='text-muted-foreground text-xs'>
              {t('Device identity details not yet collected.')}
            </p>
          )}

          <div className='flex flex-wrap items-end gap-2 border-t pt-3'>
            <div className='min-w-[160px] flex-1 space-y-1'>
              <Label htmlFor='ont-device-alias' className='text-xs'>
                {t('Device alias')}
              </Label>
              <Input
                id='ont-device-alias'
                value={alias}
                onChange={(e) => setAlias(e.target.value)}
                placeholder={t('Optional ONT label')}
                className='h-8 text-xs'
              />
            </div>
            <Button
              size='sm'
              variant='outline'
              disabled={!props.enabled || aliasMut.isPending}
              onClick={() => aliasMut.mutate(alias)}
            >
              {t('Save alias')}
            </Button>
          </div>

          <div className='space-y-2 border-t pt-3'>
            <div className='flex flex-wrap items-center justify-between gap-2'>
              <div className='flex items-center gap-2 text-xs font-medium'>
                <FileArchive
                  className='size-3.5 text-amber-500'
                  aria-hidden='true'
                />
                <span>{t('One-click fault diagnostic collection')}</span>
              </div>
              <Badge variant='outline' className='text-[10px]'>
                {collectStatusText}
              </Badge>
            </div>
            {isCollecting && (
              <Progress value={effectiveCollect?.percentage ?? 0} />
            )}
            <div className='flex flex-wrap gap-2'>
              <Button
                size='sm'
                variant='outline'
                disabled={
                  !props.enabled || isCollecting || startCollectMut.isPending
                }
                onClick={() => startCollectMut.mutate()}
              >
                {isCollecting ? (
                  <RefreshCw className='size-3.5 animate-spin' />
                ) : (
                  <Play className='size-3.5' />
                )}
                {t('Start collection')}
              </Button>
              <Button
                size='sm'
                variant='secondary'
                disabled={
                  !props.enabled ||
                  !effectiveCollect?.download_ready ||
                  downloadMut.isPending
                }
                onClick={() => downloadMut.mutate()}
              >
                <Download className='size-3.5' />
                {t('Download bundle')}
              </Button>
            </div>
          </div>
        </section>
      </div>

      {/* Ethernet Ports Diagnostics Table */}
      <section className='bg-muted/10 space-y-3 rounded-xl border p-4'>
        <div className='flex flex-wrap items-center justify-between gap-2'>
          <div className='flex items-center gap-2'>
            <Cable className='size-4 text-emerald-500' aria-hidden='true' />
            <h5 className='text-sm font-semibold'>
              {t('Ethernet port diagnostics')}
            </h5>
          </div>
          {ethernet?.available && (
            <div className='text-muted-foreground flex flex-wrap gap-3 font-mono text-[11px]'>
              {ethernet.main_up_port && (
                <span>
                  {t('Uplink')}: {ethernet.main_up_port} (
                  {ethernet.up_port_mode || '—'})
                </span>
              )}
              {ethernet.lan_mac && <span>LAN MAC: {ethernet.lan_mac}</span>}
            </div>
          )}
        </div>
        {ethernet?.available && ethernet.ports.length > 0 ? (
          <Table>
            <TableHeader>
              <TableRow>
                <TableHead>{t('Port')}</TableHead>
                <TableHead>{t('Link status')}</TableHead>
                <TableHead>{t('Speed / Duplex')}</TableHead>
                <TableHead>{t('RX bytes / packets')}</TableHead>
                <TableHead>{t('TX bytes / packets')}</TableHead>
                <TableHead>{t('Errors / Drops')}</TableHead>
              </TableRow>
            </TableHeader>
            <TableBody>
              {ethernet.ports.map((port) => (
                <TableRow key={port.index}>
                  <TableCell className='font-mono font-medium'>
                    {port.name}
                  </TableCell>
                  <TableCell>
                    <Badge
                      variant='outline'
                      className={
                        port.link_up
                          ? 'border-emerald-500/40 bg-emerald-500/10 text-emerald-500'
                          : 'text-muted-foreground'
                      }
                    >
                      {port.link_up ? t('Link up') : t('Link down')}
                    </Badge>
                  </TableCell>
                  <TableCell className='font-mono text-xs'>
                    {port.link_up
                      ? `${port.speed_label} · ${port.duplex === 'full' ? t('Full duplex') : t('Half duplex')}`
                      : '—'}
                  </TableCell>
                  <TableCell className='font-mono text-xs'>
                    {formatONTBytes(port.rx_bytes, locale)} ·{' '}
                    {port.rx_packets.toLocaleString(locale)}
                  </TableCell>
                  <TableCell className='font-mono text-xs'>
                    {formatONTBytes(port.tx_bytes, locale)} ·{' '}
                    {port.tx_packets.toLocaleString(locale)}
                  </TableCell>
                  <TableCell className='font-mono text-xs'>
                    {port.rx_errors}/{port.rx_drops}/{port.tx_drops}
                  </TableCell>
                </TableRow>
              ))}
            </TableBody>
          </Table>
        ) : (
          <p className='text-muted-foreground text-xs'>
            {t('Ethernet port telemetry not yet collected.')}
          </p>
        )}
      </section>
    </div>
  )
}
