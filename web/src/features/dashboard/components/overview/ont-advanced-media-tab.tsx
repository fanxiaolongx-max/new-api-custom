/*
Copyright (C) 2023-2026 QuantumNous

This program is free software: you can redistribute it and/or modify
it under the terms of the GNU Affero General Public License as
published by the Free Software Foundation, either version 3 of the
License, or (at your option) any later version.
*/
import { useMutation } from '@tanstack/react-query'
import { Film, HardDrive, Lightbulb, Plus, Trash2 } from 'lucide-react'
import { useEffect, useState } from 'react'
import { useTranslation } from 'react-i18next'
import { toast } from 'sonner'

import { Badge } from '@/components/ui/badge'
import { Button } from '@/components/ui/button'
import { Input } from '@/components/ui/input'
import { Label } from '@/components/ui/label'
import { NativeSelect } from '@/components/ui/native-select'
import { Switch } from '@/components/ui/switch'
import {
  applyONTDLNA,
  applyONTFTPServer,
  applyONTLEDMode,
  applyONTSFTPServer,
  deleteONTDLNADirectory,
  deleteONTLEDSchedule,
  deleteONTSFTPClient,
  saveONTLEDSchedule,
  saveONTSFTPClient,
  type ONTFeatures,
} from '@/features/dashboard/ont-api'

interface ONTAdvancedMediaTabProps {
  features?: ONTFeatures | null
  enabled: boolean
  onUpdated: () => void
}

export function ONTAdvancedMediaTab(props: ONTAdvancedMediaTabProps) {
  const { t } = useTranslation()
  const led = props.features?.led
  const usb = props.features?.usb
  const dlna = props.features?.dlna

  // LED state
  const [startTime, setStartTime] = useState('23:00')
  const [endTime, setEndTime] = useState('07:00')

  // FTP Server state
  const [ftpEnabled, setFtpEnabled] = useState(Boolean(usb?.ftp.enabled))
  const [ftpUser, setFtpUser] = useState(usb?.ftp.username ?? '')
  const [ftpPassword, setFtpPassword] = useState('')
  const [ftpPort, setFtpPort] = useState(String(usb?.ftp.port || 21))
  const [ftpRoot, setFtpRoot] = useState(usb?.ftp.root_dir || '/mnt/usb/')

  // SFTP Server state
  const [sftpEnabled, setSftpEnabled] = useState(Boolean(usb?.sftp.enabled))
  const [sftpPort, setSftpPort] = useState(String(usb?.sftp.port || 8022))
  const [sftpLan, setSftpLan] = useState(Boolean(usb?.sftp.lan_enable))
  const [sftpWan, setSftpWan] = useState(Boolean(usb?.sftp.wan_enable))
  const [sftpIdle, setSftpIdle] = useState(String(usb?.sftp.max_idle_sec || 300))

  // SFTP Client new/edit state
  const [clientDomain, setClientDomain] = useState('')
  const [clientEnabled, setClientEnabled] = useState(true)
  const [clientUser, setClientUser] = useState('')
  const [clientPwd, setClientPwd] = useState('')
  const [clientDir, setClientDir] = useState('/mnt/usb/')
  const [clientPerm, setClientPerm] = useState<'read_only' | 'read_write'>(
    'read_write'
  )

  // DLNA state
  const [dlnaEnabled, setDlnaEnabled] = useState(Boolean(dlna?.enabled))
  const [dlnaShareAll, setDlnaShareAll] = useState(
    dlna ? dlna.share_all_path : true
  )
  const [dlnaDir, setDlnaDir] = useState('/mnt/usb/')

  useEffect(() => {
    if (usb) {
      setFtpEnabled(usb.ftp.enabled)
      setFtpUser(usb.ftp.username)
      setFtpPort(String(usb.ftp.port || 21))
      setFtpRoot(usb.ftp.root_dir || '/mnt/usb/')
      setSftpEnabled(usb.sftp.enabled)
      setSftpPort(String(usb.sftp.port || 8022))
      setSftpLan(usb.sftp.lan_enable)
      setSftpWan(usb.sftp.wan_enable)
      setSftpIdle(String(usb.sftp.max_idle_sec || 300))
    }
  }, [usb])

  useEffect(() => {
    if (dlna) {
      setDlnaEnabled(dlna.enabled)
      setDlnaShareAll(dlna.share_all_path)
    }
  }, [dlna])

  const ledModeMut = useMutation({
    mutationFn: applyONTLEDMode,
    onSuccess: () => {
      toast.success(t('LED mode updated'))
      props.onUpdated()
    },
    onError: (err: Error) => toast.error(err.message),
  })

  const ledAddMut = useMutation({
    mutationFn: saveONTLEDSchedule,
    onSuccess: () => {
      toast.success(t('LED schedule saved'))
      props.onUpdated()
    },
    onError: (err: Error) => toast.error(err.message),
  })

  const ledDelMut = useMutation({
    mutationFn: deleteONTLEDSchedule,
    onSuccess: () => {
      toast.success(t('LED schedule removed'))
      props.onUpdated()
    },
    onError: (err: Error) => toast.error(err.message),
  })

  const ftpMut = useMutation({
    mutationFn: applyONTFTPServer,
    onSuccess: () => {
      setFtpPassword('')
      toast.success(t('FTP server configuration saved'))
      props.onUpdated()
    },
    onError: (err: Error) => {
      setFtpPassword('')
      toast.error(err.message)
    },
  })

  const sftpMut = useMutation({
    mutationFn: applyONTSFTPServer,
    onSuccess: () => {
      toast.success(t('SFTP server configuration saved'))
      props.onUpdated()
    },
    onError: (err: Error) => toast.error(err.message),
  })

  const sftpClientMut = useMutation({
    mutationFn: saveONTSFTPClient,
    onSuccess: () => {
      setClientDomain('')
      setClientUser('')
      setClientPwd('')
      toast.success(t('SFTP client account saved'))
      props.onUpdated()
    },
    onError: (err: Error) => {
      setClientPwd('')
      toast.error(err.message)
    },
  })

  const sftpClientDelMut = useMutation({
    mutationFn: deleteONTSFTPClient,
    onSuccess: () => {
      toast.success(t('SFTP client account deleted'))
      props.onUpdated()
    },
    onError: (err: Error) => toast.error(err.message),
  })

  const dlnaMut = useMutation({
    mutationFn: applyONTDLNA,
    onSuccess: () => {
      toast.success(t('DLNA media sharing updated'))
      props.onUpdated()
    },
    onError: (err: Error) => toast.error(err.message),
  })

  const dlnaDelMut = useMutation({
    mutationFn: deleteONTDLNADirectory,
    onSuccess: () => {
      toast.success(t('DLNA directory removed'))
      props.onUpdated()
    },
    onError: (err: Error) => toast.error(err.message),
  })

  let ledModeText = t('Off / Scheduled')
  if (led?.mode === 'Enable') {
    ledModeText = t('Always on')
  } else if (led?.mode === 'ForbidDelay') {
    ledModeText = t('Off after 30m')
  }

  return (
    <div className='space-y-4'>
      <div className='grid gap-4 lg:grid-cols-2'>
        {/* LED Control */}
        <section className='bg-muted/10 space-y-3 rounded-xl border p-4'>
          <div className='flex items-center justify-between gap-2'>
            <div className='flex items-center gap-2'>
              <Lightbulb className='size-4 text-amber-500' aria-hidden='true' />
              <h5 className='text-sm font-semibold'>
                {t('LED indicator control')}
              </h5>
            </div>
            {led?.available && (
              <Badge variant='outline' className='text-[10px]'>
                {ledModeText}
              </Badge>
            )}
          </div>
          <div className='flex flex-wrap gap-2'>
            <Button
              size='sm'
              variant={led?.mode === 'Enable' ? 'default' : 'outline'}
              disabled={!props.enabled || !led?.available || ledModeMut.isPending}
              onClick={() => ledModeMut.mutate('Enable')}
            >
              {t('Turn LEDs on')}
            </Button>
            <Button
              size='sm'
              variant={led?.mode === 'Forbid' ? 'default' : 'outline'}
              disabled={!props.enabled || !led?.available || ledModeMut.isPending}
              onClick={() => ledModeMut.mutate('Forbid')}
            >
              {t('Turn off / Use schedule')}
            </Button>
            <Button
              size='sm'
              variant={led?.mode === 'ForbidDelay' ? 'default' : 'outline'}
              disabled={!props.enabled || !led?.available || ledModeMut.isPending}
              onClick={() => ledModeMut.mutate('ForbidDelay')}
            >
              {t('Off after 30 min')}
            </Button>
          </div>
          <div className='space-y-2 border-t pt-3'>
            <p className='text-muted-foreground text-xs'>
              {t('LED off schedule periods (00:00–23:59, max 4)')}
            </p>
            {(led?.schedules ?? []).map((item) => (
              <div
                key={item.domain}
                className='bg-background flex items-center justify-between rounded-md border px-2.5 py-1.5 text-xs'
              >
                <span className='font-mono'>
                  {item.start_time} – {item.end_time}
                </span>
                <Button
                  size='sm'
                  variant='ghost'
                  className='h-6 px-2 text-rose-500'
                  disabled={!props.enabled || ledDelMut.isPending}
                  onClick={() => ledDelMut.mutate(item.domain)}
                >
                  <Trash2 className='size-3.5' />
                </Button>
              </div>
            ))}
            <div className='flex flex-wrap items-end gap-2'>
              <div className='space-y-1'>
                <Label htmlFor='led-start' className='text-[11px]'>
                  {t('Start time')}
                </Label>
                <Input
                  id='led-start'
                  value={startTime}
                  onChange={(e) => setStartTime(e.target.value)}
                  className='h-8 w-24 font-mono text-xs'
                  placeholder='23:00'
                />
              </div>
              <div className='space-y-1'>
                <Label htmlFor='led-end' className='text-[11px]'>
                  {t('End time')}
                </Label>
                <Input
                  id='led-end'
                  value={endTime}
                  onChange={(e) => setEndTime(e.target.value)}
                  className='h-8 w-24 font-mono text-xs'
                  placeholder='07:00'
                />
              </div>
              <Button
                size='sm'
                variant='outline'
                disabled={
                  !props.enabled ||
                  !led?.available ||
                  ledAddMut.isPending ||
                  (led?.schedules?.length ?? 0) >= 4
                }
                onClick={() =>
                  ledAddMut.mutate({ start_time: startTime, end_time: endTime })
                }
              >
                <Plus className='size-3.5' />
                {t('Add period')}
              </Button>
            </div>
          </div>
        </section>

        {/* DLNA Media Sharing */}
        <section className='bg-muted/10 space-y-3 rounded-xl border p-4'>
          <div className='flex items-center justify-between gap-2'>
            <div className='flex items-center gap-2'>
              <Film className='size-4 text-sky-500' aria-hidden='true' />
              <h5 className='text-sm font-semibold'>
                {t('DLNA media sharing')}
              </h5>
            </div>
            <div className='flex items-center gap-2'>
              <Label htmlFor='dlna-enable' className='text-xs'>
                {t('Enabled')}
              </Label>
              <Switch
                id='dlna-enable'
                checked={dlnaEnabled}
                disabled={!props.enabled || !dlna?.available}
                onCheckedChange={setDlnaEnabled}
              />
            </div>
          </div>
          <div className='flex items-center justify-between rounded-lg border px-3 py-2 text-xs'>
            <Label htmlFor='dlna-share-all'>
              {t('Share all USB directories')}
            </Label>
            <Switch
              id='dlna-share-all'
              checked={dlnaShareAll}
              disabled={!props.enabled || !dlna?.available}
              onCheckedChange={setDlnaShareAll}
            />
          </div>
          {!dlnaShareAll && (
            <div className='space-y-2'>
              {(dlna?.directories ?? []).map((dir) => (
                <div
                  key={dir.domain}
                  className='bg-background flex items-center justify-between rounded-md border px-2.5 py-1.5 text-xs'
                >
                  <span className='font-mono break-all'>
                    {dir.path_utf || dir.path}
                  </span>
                  <Button
                    size='sm'
                    variant='ghost'
                    className='h-6 px-2 text-rose-500'
                    disabled={!props.enabled || dlnaDelMut.isPending}
                    onClick={() => dlnaDelMut.mutate(dir.domain)}
                  >
                    <Trash2 className='size-3.5' />
                  </Button>
                </div>
              ))}
              <div className='space-y-1'>
                <Label htmlFor='dlna-dir-input' className='text-[11px]'>
                  {t('Directory path')}
                </Label>
                <Input
                  id='dlna-dir-input'
                  value={dlnaDir}
                  onChange={(e) => setDlnaDir(e.target.value)}
                  className='h-8 font-mono text-xs'
                />
              </div>
            </div>
          )}
          <Button
            size='sm'
            disabled={!props.enabled || !dlna?.available || dlnaMut.isPending}
            onClick={() =>
              dlnaMut.mutate({
                enabled: dlnaEnabled,
                share_all_path: dlnaShareAll,
                directory: dlnaShareAll ? '' : dlnaDir,
              })
            }
          >
            {t('Apply DLNA settings')}
          </Button>
        </section>
      </div>

      {/* USB Storage / FTP / SFTP */}
      <section className='bg-muted/10 space-y-4 rounded-xl border p-4'>
        <div className='flex flex-wrap items-center justify-between gap-2'>
          <div className='flex items-center gap-2'>
            <HardDrive className='size-4 text-emerald-500' aria-hidden='true' />
            <h5 className='text-sm font-semibold'>
              {t('USB storage, FTP & SFTP sharing')}
            </h5>
          </div>
          <div className='flex flex-wrap gap-1.5'>
            <Badge variant='outline' className='text-[10px]'>
              {usb && usb.devices.length > 0
                ? t('{{count}} USB device(s)', { count: usb.devices.length })
                : t('No USB disk connected')}
            </Badge>
            {!usb?.samba_supported && (
              <Badge
                variant='outline'
                className='border-amber-500/30 text-[10px] text-amber-500'
              >
                {t('Firmware uses FTP / SFTP (Samba unavailable)')}
              </Badge>
            )}
          </div>
        </div>
        {usb && usb.devices.length > 0 && (
          <div className='flex flex-wrap gap-2 text-xs'>
            {usb.devices.map((dev) => (
              <Badge key={dev} variant='secondary' className='font-mono'>
                {dev}
              </Badge>
            ))}
          </div>
        )}
        <div className='grid gap-4 lg:grid-cols-2'>
          {/* FTP Server */}
          <div className='space-y-3 rounded-lg border p-3'>
            <div className='flex items-center justify-between'>
              <span className='text-xs font-semibold'>{t('FTP server')}</span>
              <Switch
                aria-label={t('Enable FTP server')}
                checked={ftpEnabled}
                disabled={!props.enabled || !usb?.available}
                onCheckedChange={setFtpEnabled}
              />
            </div>
            <div className='grid grid-cols-2 gap-2'>
              <div className='space-y-1'>
                <Label htmlFor='ftp-user' className='text-[11px]'>
                  {t('Username')}
                </Label>
                <Input
                  id='ftp-user'
                  value={ftpUser}
                  onChange={(e) => setFtpUser(e.target.value)}
                  className='h-8 text-xs'
                />
              </div>
              <div className='space-y-1'>
                <Label htmlFor='ftp-pass' className='text-[11px]'>
                  {t('New password (optional)')}
                </Label>
                <Input
                  id='ftp-pass'
                  type='password'
                  value={ftpPassword}
                  onChange={(e) => setFtpPassword(e.target.value)}
                  placeholder='••••••••'
                  className='h-8 text-xs'
                />
              </div>
              <div className='space-y-1'>
                <Label htmlFor='ftp-port' className='text-[11px]'>
                  {t('Port')}
                </Label>
                <Input
                  id='ftp-port'
                  type='number'
                  value={ftpPort}
                  onChange={(e) => setFtpPort(e.target.value)}
                  className='h-8 font-mono text-xs'
                />
              </div>
              <div className='space-y-1'>
                <Label htmlFor='ftp-root' className='text-[11px]'>
                  {t('Root path')}
                </Label>
                <Input
                  id='ftp-root'
                  value={ftpRoot}
                  onChange={(e) => setFtpRoot(e.target.value)}
                  className='h-8 font-mono text-xs'
                />
              </div>
            </div>
            {usb?.lan_ips && usb.lan_ips.length > 0 && ftpEnabled && (
              <p className='text-muted-foreground font-mono text-[11px]'>
                ftp://{usb.lan_ips[0]}:{ftpPort}
              </p>
            )}
            <Button
              size='sm'
              disabled={!props.enabled || !usb?.available || ftpMut.isPending}
              onClick={() =>
                ftpMut.mutate({
                  enabled: ftpEnabled,
                  username: ftpUser,
                  password: ftpPassword || undefined,
                  port: Number.parseInt(ftpPort, 10) || 21,
                  root_dir: ftpRoot,
                })
              }
            >
              {t('Save FTP server')}
            </Button>
          </div>

          {/* SFTP Server */}
          <div className='space-y-3 rounded-lg border p-3'>
            <div className='flex items-center justify-between'>
              <span className='text-xs font-semibold'>
                {t('SFTP server')} ({usb?.sftp.status || 'DOWN'})
              </span>
              <Switch
                aria-label={t('Enable SFTP server')}
                checked={sftpEnabled}
                disabled={!props.enabled || !usb?.available}
                onCheckedChange={setSftpEnabled}
              />
            </div>
            <div className='grid grid-cols-2 gap-2'>
              <div className='space-y-1'>
                <Label htmlFor='sftp-port' className='text-[11px]'>
                  {t('Port')}
                </Label>
                <Input
                  id='sftp-port'
                  type='number'
                  value={sftpPort}
                  onChange={(e) => setSftpPort(e.target.value)}
                  className='h-8 font-mono text-xs'
                />
              </div>
              <div className='space-y-1'>
                <Label htmlFor='sftp-idle' className='text-[11px]'>
                  {t('Idle timeout (60–300s)')}
                </Label>
                <Input
                  id='sftp-idle'
                  type='number'
                  value={sftpIdle}
                  onChange={(e) => setSftpIdle(e.target.value)}
                  className='h-8 font-mono text-xs'
                />
              </div>
            </div>
            <div className='flex flex-wrap gap-4 text-xs'>
              <label className='flex items-center gap-2'>
                <Switch
                  checked={sftpLan}
                  disabled={!props.enabled || !usb?.available}
                  onCheckedChange={setSftpLan}
                />
                {t('LAN access')}
              </label>
              <label className='flex items-center gap-2'>
                <Switch
                  checked={sftpWan}
                  disabled={!props.enabled || !usb?.available}
                  onCheckedChange={setSftpWan}
                />
                {t('WAN access')}
              </label>
            </div>
            <Button
              size='sm'
              disabled={!props.enabled || !usb?.available || sftpMut.isPending}
              onClick={() =>
                sftpMut.mutate({
                  enabled: sftpEnabled,
                  port: Number.parseInt(sftpPort, 10) || 8022,
                  lan_enable: sftpLan,
                  wan_enable: sftpWan,
                  max_idle_sec: Number.parseInt(sftpIdle, 10) || 300,
                })
              }
            >
              {t('Save SFTP server')}
            </Button>
          </div>
        </div>

        {/* SFTP Client Accounts */}
        <div className='space-y-2 border-t pt-3'>
          <p className='text-xs font-semibold'>{t('SFTP client accounts')}</p>
          {(usb?.sftp_clients ?? []).map((client) => (
            <div
              key={client.domain}
              className='bg-background flex flex-wrap items-center justify-between gap-2 rounded-md border px-2.5 py-1.5 text-xs'
            >
              <div className='flex flex-wrap items-center gap-2'>
                <span className='font-semibold'>{client.username}</span>
                <span className='text-muted-foreground font-mono'>
                  {client.root_dir}
                </span>
                <Badge variant='outline' className='text-[10px]'>
                  {client.permission === 'read_only'
                    ? t('Read-only')
                    : t('Read & write')}
                </Badge>
                <Badge variant='outline' className='text-[10px]'>
                  {client.enabled ? t('Enabled') : t('Disabled')}
                </Badge>
              </div>
              <div className='flex items-center gap-1'>
                <Button
                  size='sm'
                  variant='ghost'
                  className='h-6 px-2 text-xs'
                  onClick={() => {
                    setClientDomain(client.domain)
                    setClientEnabled(client.enabled)
                    setClientUser(client.username)
                    setClientPwd('')
                    setClientDir(client.root_dir || '/mnt/usb/')
                    setClientPerm(
                      client.permission === 'read_only'
                        ? 'read_only'
                        : 'read_write'
                    )
                  }}
                >
                  {t('Edit')}
                </Button>
                <Button
                  size='sm'
                  variant='ghost'
                  className='h-6 px-2 text-rose-500'
                  disabled={!props.enabled || sftpClientDelMut.isPending}
                  onClick={() => sftpClientDelMut.mutate(client.domain)}
                >
                  <Trash2 className='size-3.5' />
                </Button>
              </div>
            </div>
          ))}
          <div className='grid gap-2 sm:grid-cols-5'>
            <Input
              value={clientUser}
              onChange={(e) => setClientUser(e.target.value)}
              placeholder={t('Username')}
              className='h-8 text-xs'
            />
            <Input
              type='password'
              value={clientPwd}
              onChange={(e) => setClientPwd(e.target.value)}
              placeholder={clientDomain ? t('New password (optional)') : t('Password')}
              className='h-8 text-xs'
            />
            <Input
              value={clientDir}
              onChange={(e) => setClientDir(e.target.value)}
              placeholder='/mnt/usb/'
              className='h-8 font-mono text-xs'
            />
            <NativeSelect
              value={clientPerm}
              onChange={(e) =>
                setClientPerm(
                  e.target.value === 'read_only' ? 'read_only' : 'read_write'
                )
              }
              className='h-8 w-full text-xs'
            >
              <option value='read_write'>{t('Read & write')}</option>
              <option value='read_only'>{t('Read-only')}</option>
            </NativeSelect>
            <div className='flex items-center gap-2'>
              <Switch
                aria-label={t('Account enabled')}
                checked={clientEnabled}
                onCheckedChange={setClientEnabled}
              />
              <Button
                size='sm'
                disabled={
                  !props.enabled || !usb?.available || sftpClientMut.isPending
                }
                onClick={() =>
                  sftpClientMut.mutate({
                    domain: clientDomain || undefined,
                    enabled: clientEnabled,
                    username: clientUser,
                    password: clientPwd || undefined,
                    root_dir: clientDir,
                    permission: clientPerm,
                  })
                }
              >
                {clientDomain ? t('Update account') : t('Add account')}
              </Button>
            </div>
          </div>
        </div>
      </section>
    </div>
  )
}
