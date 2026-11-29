/*
Copyright (C) 2023-2026 QuantumNous

This program is free software: you can redistribute it and/or modify
it under the terms of the GNU Affero General Public License as
published by the Free Software Foundation, either version 3 of the
License, or (at your option) any later version.
*/
import { useMutation } from '@tanstack/react-query'
import {
  AlertTriangle,
  GitFork,
  Globe,
  Network,
  Radio,
  Trash2,
} from 'lucide-react'
import { useEffect, useRef, useState } from 'react'
import { useTranslation } from 'react-i18next'
import { toast } from 'sonner'

import { Alert, AlertDescription, AlertTitle } from '@/components/ui/alert'
import {
  AlertDialog,
  AlertDialogAction,
  AlertDialogCancel,
  AlertDialogContent,
  AlertDialogDescription,
  AlertDialogFooter,
  AlertDialogHeader,
  AlertDialogTitle,
} from '@/components/ui/alert-dialog'
import { Badge } from '@/components/ui/badge'
import { Button } from '@/components/ui/button'
import { Input } from '@/components/ui/input'
import { Label } from '@/components/ui/label'
import { NativeSelect } from '@/components/ui/native-select'
import { Switch } from '@/components/ui/switch'
import {
  applyONTChunkedCapture,
  applyONTEasyMesh,
  applyONTMirrorPort,
  applyONTRemoteMirror,
  deleteONTLANPublicIP,
  saveONTLANPublicIP,
  type ONTEasyMeshNode,
  type ONTEthernetPort,
  type ONTFeatures,
} from '@/features/dashboard/ont-api'

function formatMirrorPortOption(
  portNum: number,
  ethPorts: ONTEthernetPort[],
  t: (k: string) => string
): string {
  const info = ethPorts.find((p) => p.index === portNum)
  if (!info) return `LAN ${portNum}`
  if (info.link_up) {
    return `LAN ${portNum} (${info.speed_label || t('Up')} · ${t('Up')})`
  }
  return `LAN ${portNum} (${t('Idle · Down')})`
}

interface ONTAdvancedCaptureTabProps {
  features?: ONTFeatures | null
  enabled: boolean
  onUpdated: () => void
}

function EasyMeshNodeTree(props: { node: ONTEasyMeshNode; depth: number }) {
  const { t } = useTranslation()
  return (
    <div className={props.depth > 0 ? 'ml-4 border-l pl-3' : undefined}>
      <div className='bg-background my-1.5 flex flex-wrap items-center gap-2 rounded-md border px-2.5 py-1.5 text-xs'>
        <Badge variant='secondary' className='text-[10px]'>
          {props.node.role}
        </Badge>
        <span className='font-mono font-medium'>{props.node.mac || '—'}</span>
        {props.node.link && (
          <span className='text-muted-foreground text-[11px]'>
            {t('via {{link}}', { link: props.node.link })}
          </span>
        )}
      </div>
      {(props.node.stations ?? []).map((sta) => (
        <div
          key={`${sta.mac}-${sta.link}`}
          className='text-muted-foreground my-1 ml-4 flex items-center gap-2 text-[11px]'
        >
          <span>• {t('Station')}:</span>
          <span className='text-foreground font-mono'>{sta.mac}</span>
          <span>({sta.link})</span>
        </div>
      ))}
      {(props.node.children ?? []).map((child) => (
        <EasyMeshNodeTree
          key={child.mac}
          node={child}
          depth={props.depth + 1}
        />
      ))}
    </div>
  )
}

export function ONTAdvancedCaptureTab(props: ONTAdvancedCaptureTabProps) {
  const { t } = useTranslation()
  const mirror = props.features?.mirror_port
  const remote = props.features?.remote_mirror
  const mesh = props.features?.easymesh
  const pubIP = props.features?.lan_public_ip
  const ethPorts = props.features?.ethernet?.ports ?? []
  const portCount = mirror?.eth_port_num ?? 4
  const ponVal = mirror?.pon_port_value ?? 10
  const portOptions = Array.from({ length: portCount }, (_, i) => i + 1)

  const idleDestPort =
    ethPorts.find((p) => !p.link_up && p.index <= portCount)?.index ??
    portOptions.find((n) => n !== 1) ??
    2
  const fastestUpLanPort =
    [...ethPorts]
      .filter((p) => p.link_up && p.index <= portCount)
      .sort((a, b) => b.speed_mbps - a.speed_mbps)[0]?.index ?? 1
  const defaultRouterIP = props.features?.usb?.lan_ips?.[0] || '192.168.100.1'

  const mirrorEditedRef = useRef(false)

  // Port Mirroring state (default: PON all traffic -> idle LAN port, 15 min)
  const [src1, setSrc1] = useState(() =>
    mirror?.active && mirror.src1 ? mirror.src1 : ponVal
  )
  const [src2, setSrc2] = useState(() => (mirror?.active ? mirror.src2 : 0))
  const [destPort, setDestPort] = useState(() =>
    mirror?.active && mirror.dest ? mirror.dest : idleDestPort
  )
  const [mirrorType, setMirrorType] = useState(() =>
    mirror?.active ? mirror.type : 2
  )
  const [mirrorMinutes, setMirrorMinutes] = useState(() =>
    mirror?.active && mirror.time_minutes ? mirror.time_minutes : 15
  )

  // Remote Mirror & Chunked Capture state
  const [sip, setSip] = useState(() => remote?.source_ip || defaultRouterIP)
  const [dip, setDip] = useState(() => remote?.dest_ip || '')
  const [rmDirection, setRmDirection] = useState(() => remote?.direction || 'ALL')
  const [rmIface, setRmIface] = useState(() => remote?.interface || 'ALL')
  const [chunkMode, setChunkMode] = useState(() => remote?.chunked_mode || 'Internet')
  const [chunkMaxMin, setChunkMaxMin] = useState(() =>
    String(remote?.chunked_max_minutes || 15)
  )

  // EasyMesh state
  const [rssi2g, setRssi2g] = useState('-70')
  const [rssi5g, setRssi5g] = useState('-70')

  // LAN Public IP state + confirmation
  const [pubDomain, setPubDomain] = useState('')
  const [pubEnabled, setPubEnabled] = useState(true)
  const [pubAddr, setPubAddr] = useState('')
  const [pubMask, setPubMask] = useState('255.255.255.248')
  const [confirmState, setConfirmState] = useState<{
    title: string
    desc: string
    onConfirm: () => void
  } | null>(null)

  useEffect(() => {
    if (mirror && mirror.active) {
      if (mirror.src1) setSrc1(mirror.src1)
      setSrc2(mirror.src2)
      if (mirror.dest) setDestPort(mirror.dest)
      setMirrorType(mirror.type)
      if (mirror.time_minutes) setMirrorMinutes(mirror.time_minutes)
    } else if (!mirrorEditedRef.current) {
      setSrc1(ponVal)
      setDestPort(idleDestPort)
    }
  }, [mirror, ponVal, idleDestPort])

  useEffect(() => {
    if (remote) {
      if (remote.source_ip) {
        setSip(remote.source_ip)
      } else {
        setSip((prev) => prev || defaultRouterIP)
      }
      if (remote.dest_ip) setDip(remote.dest_ip)
      setRmDirection(remote.direction || 'ALL')
      setRmIface(remote.interface || 'ALL')
      setChunkMode(remote.chunked_mode || 'Internet')
      if (remote.chunked_active && remote.chunked_max_minutes) {
        setChunkMaxMin(String(remote.chunked_max_minutes))
      }
    }
  }, [remote, defaultRouterIP])

  useEffect(() => {
    if (mesh) {
      if (mesh.rssi_threshold_2g != null) setRssi2g(String(mesh.rssi_threshold_2g))
      if (mesh.rssi_threshold_5g != null) setRssi5g(String(mesh.rssi_threshold_5g))
    }
  }, [mesh])

  const mirrorMut = useMutation({
    mutationFn: applyONTMirrorPort,
    onSuccess: () => {
      toast.success(t('Port mirror configuration updated'))
      props.onUpdated()
    },
    onError: (err: Error) => toast.error(err.message),
  })

  const remoteMirrorMut = useMutation({
    mutationFn: applyONTRemoteMirror,
    onSuccess: () => {
      toast.success(t('Remote packet mirror updated'))
      props.onUpdated()
    },
    onError: (err: Error) => toast.error(err.message),
  })

  const chunkMut = useMutation({
    mutationFn: applyONTChunkedCapture,
    onSuccess: () => {
      toast.success(t('Real-time packet capture updated'))
      props.onUpdated()
    },
    onError: (err: Error) => toast.error(err.message),
  })

  const meshMut = useMutation({
    mutationFn: applyONTEasyMesh,
    onSuccess: () => {
      toast.success(t('EasyMesh settings updated'))
      props.onUpdated()
    },
    onError: (err: Error) => toast.error(err.message),
  })

  const pubSaveMut = useMutation({
    mutationFn: saveONTLANPublicIP,
    onSuccess: () => {
      setPubDomain('')
      toast.success(t('LAN public IP passthrough updated'))
      props.onUpdated()
    },
    onError: (err: Error) => toast.error(err.message),
  })

  const pubDelMut = useMutation({
    mutationFn: deleteONTLANPublicIP,
    onSuccess: () => {
      toast.success(t('LAN public IP rule removed'))
      props.onUpdated()
    },
    onError: (err: Error) => toast.error(err.message),
  })

  let remoteStatusText = t('Idle')
  if (remote?.mirror_active) {
    remoteStatusText = t('Remote mirror active')
  } else if (remote?.chunked_active) {
    remoteStatusText = t('Capturing ({{min}}m)', {
      min: remote.chunked_elapsed_min,
    })
  }

  return (
    <div className='space-y-4'>
      <div className='grid gap-4 lg:grid-cols-2'>
        {/* Hardware Port Mirroring */}
        <section className='bg-muted/10 space-y-3 rounded-xl border p-4'>
          <div className='flex items-center justify-between gap-2'>
            <div className='flex items-center gap-2'>
              <GitFork className='size-4 text-indigo-500' aria-hidden='true' />
              <h5 className='text-sm font-semibold'>
                {t('Hardware port mirroring')}
              </h5>
            </div>
            <div className='flex items-center gap-1.5'>
              {mirror?.available && (
                <Badge
                  variant='outline'
                  className='border-emerald-500/30 text-[10px] text-emerald-500'
                >
                  {t('Chipset supported')}
                </Badge>
              )}
              <Badge
                variant='outline'
                className={
                  mirror?.active
                    ? 'border-emerald-500/40 bg-emerald-500/10 text-emerald-500'
                    : 'text-muted-foreground'
                }
              >
                {mirror?.active
                  ? t('Active ({{mins}}m left)', {
                      mins: mirror.remaining_minutes,
                    })
                  : t('Stopped')}
              </Badge>
            </div>
          </div>
          {!mirror?.active && (
            <div className='flex flex-wrap items-center gap-1.5'>
              <span className='text-muted-foreground text-[11px]'>
                {t('Quick presets')}:
              </span>
              <Button
                type='button'
                size='sm'
                variant='outline'
                className='h-6 px-2 text-[11px]'
                onClick={() => {
                  mirrorEditedRef.current = true
                  setSrc1(ponVal)
                  setSrc2(0)
                  setDestPort(idleDestPort)
                  setMirrorType(2)
                  setMirrorMinutes(15)
                }}
              >
                {t('PON uplink -> LAN {{dest}}', { dest: idleDestPort })}
              </Button>
              {fastestUpLanPort !== idleDestPort && (
                <Button
                  type='button'
                  size='sm'
                  variant='outline'
                  className='h-6 px-2 text-[11px]'
                  onClick={() => {
                    mirrorEditedRef.current = true
                    setSrc1(fastestUpLanPort)
                    setSrc2(0)
                    setDestPort(idleDestPort)
                    setMirrorType(2)
                    setMirrorMinutes(15)
                  }}
                >
                  {t('LAN {{src}} -> LAN {{dest}}', {
                    src: fastestUpLanPort,
                    dest: idleDestPort,
                  })}
                </Button>
              )}
            </div>
          )}
          <div className='grid grid-cols-2 gap-2 sm:grid-cols-3'>
            <div className='space-y-1'>
              <Label htmlFor='mirror-src1' className='text-[11px]'>
                {t('Source port 1')}
              </Label>
              <NativeSelect
                id='mirror-src1'
                value={src1}
                disabled={Boolean(mirror?.active)}
                onChange={(e) => {
                  mirrorEditedRef.current = true
                  setSrc1(Number(e.target.value))
                }}
                className='h-8 w-full text-xs'
              >
                <option value={0}>{t('None')}</option>
                <option value={ponVal}>{t('PON (All WAN uplink)')}</option>
                {portOptions.map((n) => (
                  <option key={n} value={n}>
                    {formatMirrorPortOption(n, ethPorts, t)}
                  </option>
                ))}
              </NativeSelect>
            </div>
            <div className='space-y-1'>
              <Label htmlFor='mirror-src2' className='text-[11px]'>
                {t('Source port 2')}
              </Label>
              <NativeSelect
                id='mirror-src2'
                value={src2}
                disabled={Boolean(mirror?.active)}
                onChange={(e) => {
                  mirrorEditedRef.current = true
                  setSrc2(Number(e.target.value))
                }}
                className='h-8 w-full text-xs'
              >
                <option value={0}>{t('None')}</option>
                <option value={ponVal}>{t('PON (All WAN uplink)')}</option>
                {portOptions.map((n) => (
                  <option key={n} value={n}>
                    {formatMirrorPortOption(n, ethPorts, t)}
                  </option>
                ))}
              </NativeSelect>
            </div>
            <div className='space-y-1'>
              <Label htmlFor='mirror-dest' className='text-[11px]'>
                {t('Destination port')}
              </Label>
              <NativeSelect
                id='mirror-dest'
                value={destPort}
                disabled={Boolean(mirror?.active)}
                onChange={(e) => {
                  mirrorEditedRef.current = true
                  setDestPort(Number(e.target.value))
                }}
                className='h-8 w-full text-xs'
              >
                {portOptions.map((n) => (
                  <option key={n} value={n}>
                    {formatMirrorPortOption(n, ethPorts, t)}
                  </option>
                ))}
              </NativeSelect>
            </div>
            <div className='space-y-1'>
              <Label htmlFor='mirror-dir' className='text-[11px]'>
                {t('Direction')}
              </Label>
              <NativeSelect
                id='mirror-dir'
                value={mirrorType}
                disabled={Boolean(mirror?.active)}
                onChange={(e) => {
                  mirrorEditedRef.current = true
                  setMirrorType(Number(e.target.value))
                }}
                className='h-8 w-full text-xs'
              >
                <option value={2}>{t('All')}</option>
                <option value={0}>{t('Egress')}</option>
                <option value={1}>{t('Ingress')}</option>
              </NativeSelect>
            </div>
            <div className='space-y-1'>
              <Label htmlFor='mirror-dur' className='text-[11px]'>
                {t('Duration (min)')}
              </Label>
              <NativeSelect
                id='mirror-dur'
                value={mirrorMinutes}
                disabled={Boolean(mirror?.active)}
                onChange={(e) => {
                  mirrorEditedRef.current = true
                  setMirrorMinutes(Number(e.target.value))
                }}
                className='h-8 w-full text-xs'
              >
                {[5, 15, 30, 45, 60, 120].map((m) => (
                  <option key={m} value={m}>
                    {m}
                  </option>
                ))}
              </NativeSelect>
            </div>
          </div>
          <div className='bg-muted/30 text-muted-foreground space-y-1 rounded-lg border px-3 py-2 text-[11px]'>
            <p className='text-foreground font-medium'>
              {t('How to use hardware port mirroring')}
            </p>
            <p>
              {t(
                '1. Connect your capture PC by Ethernet cable to Destination port (LAN {{dest}}). 2. Start mirroring above. 3. Open Wireshark on that wired NIC with promiscuous mode enabled to see raw L2/VLAN/PPPoE frames at wire speed.',
                { dest: destPort }
              )}
            </p>
          </div>
          <div className='flex gap-2'>
            {!mirror?.active ? (
              <Button
                size='sm'
                disabled={
                  !props.enabled || !mirror?.available || mirrorMut.isPending
                }
                onClick={() =>
                  setConfirmState({
                    title: t('Enable port mirroring?'),
                    desc: t(
                      'All matching frames will be replicated to the destination LAN port.'
                    ),
                    onConfirm: () =>
                      mirrorMut.mutate({
                        enable: true,
                        src1,
                        src2,
                        dest: destPort,
                        type: mirrorType,
                        time_minutes: mirrorMinutes,
                      }),
                  })
                }
              >
                {t('Start port mirror')}
              </Button>
            ) : (
              <Button
                size='sm'
                variant='destructive'
                disabled={!props.enabled || mirrorMut.isPending}
                onClick={() =>
                  mirrorMut.mutate({
                    enable: false,
                    src1: mirror.src1,
                    src2: mirror.src2,
                    dest: mirror.dest,
                    type: mirror.type,
                    time_minutes: 0,
                  })
                }
              >
                {t('Stop port mirror')}
              </Button>
            )}
          </div>
        </section>

        {/* Remote Packet Mirroring & Real-time Capture */}
        <section className='bg-muted/10 space-y-3 rounded-xl border p-4'>
          <div className='flex items-center justify-between gap-2'>
            <div className='flex items-center gap-2'>
              <Radio className='size-4 text-rose-500' aria-hidden='true' />
              <h5 className='text-sm font-semibold'>
                {t('Remote packet capture & mirroring')}
              </h5>
            </div>
            <div className='flex items-center gap-1.5'>
              {remote?.available && (
                <Badge
                  variant='outline'
                  className={
                    remote.remote_mirror_supported === false
                      ? 'border-amber-500/30 text-[10px] text-amber-500'
                      : 'border-emerald-500/30 text-[10px] text-emerald-500'
                  }
                >
                  {remote.remote_mirror_supported === false
                    ? t('Mirror disabled by firmware')
                    : t('Firmware supported')}
                </Badge>
              )}
              <Badge variant='outline' className='text-[10px]'>
                {remoteStatusText}
              </Badge>
            </div>
          </div>
          <div className='grid grid-cols-2 gap-2'>
            <div className='space-y-1'>
              <Label htmlFor='rm-sip' className='text-[11px]'>
                {t('Router source IP')}
              </Label>
              <Input
                id='rm-sip'
                value={sip}
                onChange={(e) => setSip(e.target.value)}
                placeholder={defaultRouterIP}
                className='h-8 font-mono text-xs'
              />
            </div>
            <div className='space-y-1'>
              <Label htmlFor='rm-dip' className='text-[11px]'>
                {t('Capture PC destination IP')}
              </Label>
              <Input
                id='rm-dip'
                value={dip}
                onChange={(e) => setDip(e.target.value)}
                placeholder='192.168.100.100'
                className='h-8 font-mono text-xs'
              />
            </div>
            <div className='space-y-1'>
              <Label htmlFor='rm-dir' className='text-[11px]'>
                {t('Direction')}
              </Label>
              <NativeSelect
                id='rm-dir'
                value={rmDirection}
                onChange={(e) => setRmDirection(e.target.value)}
                className='h-8 w-full text-xs'
              >
                <option value='ALL'>{t('All')}</option>
                <option value='inbound'>{t('Inbound')}</option>
                <option value='outbound'>{t('Outbound')}</option>
              </NativeSelect>
            </div>
            <div className='space-y-1'>
              <Label htmlFor='rm-iface' className='text-[11px]'>
                {t('Interface')}
              </Label>
              <NativeSelect
                id='rm-iface'
                value={rmIface}
                onChange={(e) => setRmIface(e.target.value)}
                className='h-8 w-full text-xs'
              >
                <option value='ALL'>{t('All')}</option>
                {(remote?.interfaces ?? []).map((iface) => (
                  <option key={iface.value} value={iface.value}>
                    {iface.label}
                  </option>
                ))}
              </NativeSelect>
            </div>
          </div>
          <div className='bg-muted/30 text-muted-foreground space-y-1 rounded-lg border px-3 py-2 text-[11px]'>
            <p className='text-foreground font-medium'>
              {t('How to use remote packet mirroring')}
            </p>
            <p>
              {t(
                'Sends CPU-processed IP packets from the router to your PC over LAN/Wi-Fi. 1. Disable ICMP blocking in your PC firewall. 2. Keep Router source IP ({{sip}}) and set Capture PC destination IP to your computer LAN IP. 3. Filter ip.addr == {{sip}} in Wireshark and stop when finished.',
                { sip: sip || defaultRouterIP }
              )}
            </p>
          </div>
          <div className='flex flex-wrap gap-2'>
            {!remote?.mirror_active ? (
              <Button
                size='sm'
                disabled={
                  !props.enabled ||
                  !remote?.available ||
                  remote.remote_mirror_supported === false ||
                  remoteMirrorMut.isPending
                }
                onClick={() => {
                  if (!dip.trim()) {
                    toast.error(
                      t('Enter your capture PC IP in Destination IP first')
                    )
                    return
                  }
                  setConfirmState({
                    title: t('Start remote packet mirroring?'),
                    desc: t(
                      'Ensure PC ICMP firewall rules are disabled when receiving mirrored packets.'
                    ),
                    onConfirm: () =>
                      remoteMirrorMut.mutate({
                        action: 'start',
                        source_ip: sip,
                        dest_ip: dip,
                        direction: rmDirection,
                        interface: rmIface,
                      }),
                  })
                }}
              >
                {t('Start remote mirror')}
              </Button>
            ) : (
              <Button
                size='sm'
                variant='destructive'
                disabled={!props.enabled || remoteMirrorMut.isPending}
                onClick={() =>
                  remoteMirrorMut.mutate({
                    action: 'stop',
                    source_ip: sip,
                    dest_ip: dip,
                    direction: rmDirection,
                    interface: rmIface,
                  })
                }
              >
                {t('Stop remote mirror')}
              </Button>
            )}
          </div>
          <div className='space-y-2 border-t pt-3'>
            <div className='flex flex-wrap items-center justify-between gap-2'>
              <p className='text-xs font-medium'>
                {t('Real-time chunked capture')}
              </p>
              {remote?.available && (
                <Badge variant='outline' className='text-[10px]'>
                  {remote.chunked_supported === false
                    ? t('Status error ({{err}})', {
                        err: remote.chunked_error || 'unavailable',
                      })
                    : t('Counter active')}
                </Badge>
              )}
            </div>
            {remote?.available && !remote.chunked_download_supported && (
              <p className='text-muted-foreground text-[11px]'>
                {t(
                  'This firmware hides web coredump download (CoreDumpdisplayFlag=0). You can monitor captured bytes here, while Hardware Port Mirror or Remote Mirror is recommended for Wireshark.'
                )}
              </p>
            )}
            <div className='flex flex-wrap items-end gap-2'>
              <NativeSelect
                aria-label={t('Capture mode')}
                value={chunkMode}
                onChange={(e) => setChunkMode(e.target.value)}
                className='h-8 text-xs'
              >
                <option value='Internet'>{t('Broadband')}</option>
                <option value='Wireless'>{t('Wi-Fi')}</option>
                <option value='Voice'>{t('Voice')}</option>
              </NativeSelect>
              <Input
                type='number'
                aria-label={t('Capture duration (minutes)')}
                value={chunkMaxMin}
                onChange={(e) => setChunkMaxMin(e.target.value)}
                className='h-8 w-24 font-mono text-xs'
              />
              {!remote?.chunked_active ? (
                <Button
                  size='sm'
                  variant='outline'
                  disabled={
                    !props.enabled || !remote?.available || chunkMut.isPending
                  }
                  onClick={() =>
                    chunkMut.mutate({
                      action: 'start',
                      mode: chunkMode,
                      max_minutes: Number.parseInt(chunkMaxMin, 10) || 20,
                    })
                  }
                >
                  {t('Start capture')}
                </Button>
              ) : (
                <Button
                  size='sm'
                  variant='destructive'
                  disabled={!props.enabled || chunkMut.isPending}
                  onClick={() =>
                    chunkMut.mutate({
                      action: 'stop',
                      mode: chunkMode,
                      max_minutes: 20,
                    })
                  }
                >
                  {t('Stop capture')} ({remote.chunked_bytes} B)
                </Button>
              )}
            </div>
          </div>
        </section>
      </div>

      <div className='grid gap-4 lg:grid-cols-2'>
        {/* EasyMesh Topology */}
        <section className='bg-muted/10 space-y-3 rounded-xl border p-4'>
          <div className='flex items-center justify-between gap-2'>
            <div className='flex items-center gap-2'>
              <Network className='size-4 text-sky-500' aria-hidden='true' />
              <h5 className='text-sm font-semibold'>
                {t('EasyMesh topology & roaming')}
              </h5>
            </div>
            <div className='flex items-center gap-2'>
              <Label htmlFor='easymesh-toggle' className='text-xs'>
                {t('EasyMesh')}
              </Label>
              <Switch
                id='easymesh-toggle'
                checked={Boolean(mesh?.enabled)}
                disabled={
                  !props.enabled ||
                  !mesh?.available ||
                  Boolean(mesh?.fit_ap_disabled) ||
                  meshMut.isPending
                }
                onCheckedChange={(checked) =>
                  meshMut.mutate({ enabled: checked })
                }
              />
            </div>
          </div>
          {mesh?.enabled && (
            <div className='grid grid-cols-2 gap-2'>
              <div className='space-y-1'>
                <Label htmlFor='mesh-2g' className='text-[11px]'>
                  {t('2.4G RSSI threshold (-100 to -55 dBm)')}
                </Label>
                <Input
                  id='mesh-2g'
                  type='number'
                  value={rssi2g}
                  onChange={(e) => setRssi2g(e.target.value)}
                  className='h-8 font-mono text-xs'
                />
              </div>
              <div className='space-y-1'>
                <Label htmlFor='mesh-5g' className='text-[11px]'>
                  {t('5G RSSI threshold (-100 to -55 dBm)')}
                </Label>
                <Input
                  id='mesh-5g'
                  type='number'
                  value={rssi5g}
                  onChange={(e) => setRssi5g(e.target.value)}
                  className='h-8 font-mono text-xs'
                />
              </div>
              <div className='col-span-2'>
                <Button
                  size='sm'
                  variant='outline'
                  disabled={!props.enabled || meshMut.isPending}
                  onClick={() =>
                    meshMut.mutate({
                      rssi_threshold_2g: Number.parseInt(rssi2g, 10),
                      rssi_threshold_5g: Number.parseInt(rssi5g, 10),
                    })
                  }
                >
                  {t('Save roaming thresholds')}
                </Button>
              </div>
            </div>
          )}
          {mesh?.topology ? (
            <div className='rounded-lg border p-2.5'>
              <EasyMeshNodeTree node={mesh.topology} depth={0} />
            </div>
          ) : (
            <p className='text-muted-foreground text-xs'>
              {mesh?.enabled
                ? t('No EasyMesh agents detected yet.')
                : t('EasyMesh is currently disabled on this ONT.')}
            </p>
          )}
        </section>

        {/* LAN Public IP Passthrough */}
        <section className='bg-muted/10 space-y-3 rounded-xl border border-rose-500/20 p-4'>
          <div className='flex items-center justify-between gap-2'>
            <div className='flex items-center gap-2'>
              <Globe className='size-4 text-rose-500' aria-hidden='true' />
              <h5 className='text-sm font-semibold'>
                {t('LAN public IP passthrough')}
              </h5>
            </div>
            <Badge
              variant='outline'
              className='border-rose-500/40 text-[10px] text-rose-500'
            >
              {t('High-risk')}
            </Badge>
          </div>
          <Alert variant='destructive' className='py-2'>
            <AlertTriangle className='size-4' />
            <AlertTitle className='text-xs'>
              {t('Direct public IP exposure warning')}
            </AlertTitle>
            <AlertDescription className='text-[11px]'>
              {t(
                'Modifying LAN public-network host entries changes routing/NAT behavior for the target LAN host.'
              )}
            </AlertDescription>
          </Alert>
          {(pubIP?.instances ?? []).map((item) => (
            <div
              key={item.domain}
              className='bg-background flex items-center justify-between rounded-md border px-2.5 py-1.5 text-xs'
            >
              <div className='font-mono'>
                {item.ip_address} / {item.subnet_mask}{' '}
                <span className='text-muted-foreground'>
                  ({item.enabled ? t('Enabled') : t('Disabled')})
                </span>
              </div>
              <div className='flex gap-1'>
                <Button
                  size='sm'
                  variant='ghost'
                  className='h-6 px-2 text-xs'
                  onClick={() => {
                    setPubDomain(item.domain)
                    setPubEnabled(item.enabled)
                    setPubAddr(item.ip_address)
                    setPubMask(item.subnet_mask)
                  }}
                >
                  {t('Edit')}
                </Button>
                <Button
                  size='sm'
                  variant='ghost'
                  className='h-6 px-2 text-rose-500'
                  disabled={!props.enabled || pubDelMut.isPending}
                  onClick={() =>
                    setConfirmState({
                      title: t('Remove LAN public IP rule?'),
                      desc: t(
                        'Removing this rule disables public IP passthrough for this LAN address.'
                      ),
                      onConfirm: () => pubDelMut.mutate(item.domain),
                    })
                  }
                >
                  <Trash2 className='size-3.5' />
                </Button>
              </div>
            </div>
          ))}
          <div className='grid grid-cols-2 gap-2'>
            <div className='space-y-1'>
              <Label htmlFor='pub-ip' className='text-[11px]'>
                {t('Public IPv4 address')}
              </Label>
              <Input
                id='pub-ip'
                value={pubAddr}
                onChange={(e) => setPubAddr(e.target.value)}
                placeholder='192.0.2.2'
                className='h-8 font-mono text-xs'
              />
            </div>
            <div className='space-y-1'>
              <Label htmlFor='pub-mask' className='text-[11px]'>
                {t('Subnet mask')}
              </Label>
              <Input
                id='pub-mask'
                value={pubMask}
                onChange={(e) => setPubMask(e.target.value)}
                placeholder='255.255.255.248'
                className='h-8 font-mono text-xs'
              />
            </div>
          </div>
          <div className='flex items-center justify-between gap-2'>
            <label className='flex items-center gap-2 text-xs'>
              <Switch checked={pubEnabled} onCheckedChange={setPubEnabled} />
              {t('Enabled')}
            </label>
            <Button
              size='sm'
              variant='destructive'
              disabled={!props.enabled || !pubIP?.available || pubSaveMut.isPending}
              onClick={() =>
                setConfirmState({
                  title: t('Apply LAN public IP change?'),
                  desc: t(
                    'Misconfiguring a public IP subnet mask can disrupt LAN connectivity to this router.'
                  ),
                  onConfirm: () =>
                    pubSaveMut.mutate({
                      domain: pubDomain || undefined,
                      enabled: pubEnabled,
                      ip_address: pubAddr,
                      subnet_mask: pubMask,
                    }),
                })
              }
            >
              {pubDomain ? t('Update rule') : t('Add rule')}
            </Button>
          </div>
        </section>
      </div>

      <AlertDialog
        open={Boolean(confirmState)}
        onOpenChange={(open) => {
          if (!open) setConfirmState(null)
        }}
      >
        <AlertDialogContent>
          <AlertDialogHeader>
            <AlertDialogTitle>{confirmState?.title}</AlertDialogTitle>
            <AlertDialogDescription>{confirmState?.desc}</AlertDialogDescription>
          </AlertDialogHeader>
          <AlertDialogFooter>
            <AlertDialogCancel>{t('Cancel')}</AlertDialogCancel>
            <AlertDialogAction
              onClick={() => {
                confirmState?.onConfirm()
                setConfirmState(null)
              }}
            >
              {t('Confirm')}
            </AlertDialogAction>
          </AlertDialogFooter>
        </AlertDialogContent>
      </AlertDialog>
    </div>
  )
}
