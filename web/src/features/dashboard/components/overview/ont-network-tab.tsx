/*
Copyright (C) 2023-2026 QuantumNous

This program is free software: you can redistribute it and/or modify
it under the terms of the GNU Affero General Public License as
published by the Free Software Foundation, either version 3 of the
License, or (at your option) any later version.
*/
import { useMutation } from '@tanstack/react-query'
import { Globe, Share2, ShieldAlert, Trash2 } from 'lucide-react'
import { useEffect, useState } from 'react'
import { useTranslation } from 'react-i18next'
import { toast } from 'sonner'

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
  Table,
  TableBody,
  TableCell,
  TableHead,
  TableHeader,
  TableRow,
} from '@/components/ui/table'
import {
  applyONTDoS,
  applyONTUPnP,
  deleteONTDDNS,
  saveONTDDNS,
  type ONTFeatures,
} from '@/features/dashboard/ont-api'

interface ONTNetworkTabProps {
  features?: ONTFeatures | null
  enabled: boolean
  onUpdated: () => void
}

export function ONTNetworkTab(props: ONTNetworkTabProps) {
  const { t } = useTranslation()
  const ddns = props.features?.ddns
  const upnp = props.features?.upnp
  const dos = props.features?.dos

  // DDNS state
  const [ddnsDomain, setDdnsDomain] = useState('')
  const [wanDomain, setWanDomain] = useState('')
  const [ddnsEnabled, setDdnsEnabled] = useState(true)
  const [provider, setProvider] = useState('no-ip')
  const [hostName, setHostName] = useState('')
  const [domainName, setDomainName] = useState('')
  const [port, setPort] = useState('8245')
  const [username, setUsername] = useState('')
  const [password, setPassword] = useState('')
  const [saltAddress, setSaltAddress] = useState('/cgi-bin/gdipupdt.cgi')

  // DoS state
  const [synFlood, setSynFlood] = useState(Boolean(dos?.syn_flood))
  const [icmpEcho, setIcmpEcho] = useState(Boolean(dos?.icmp_echo_reply))
  const [icmpRedirect, setIcmpRedirect] = useState(Boolean(dos?.icmp_redirect))
  const [land, setLand] = useState(Boolean(dos?.land))
  const [smurf, setSmurf] = useState(Boolean(dos?.smurf))
  const [winnuke, setWinnuke] = useState(Boolean(dos?.winnuke))
  const [pingSweep, setPingSweep] = useState(Boolean(dos?.ping_sweep))
  const [portScan, setPortScan] = useState(Boolean(dos?.port_scan))
  const [fragmentFlood, setFragmentFlood] = useState(
    Boolean(dos?.fragment_flood)
  )
  const [confirmDoSOpen, setConfirmDoSOpen] = useState(false)

  useEffect(() => {
    if (ddns?.wan_options?.length && !wanDomain) {
      setWanDomain(ddns.wan_options[0].domain)
    }
  }, [ddns?.wan_options, wanDomain])

  useEffect(() => {
    if (dos) {
      setSynFlood(dos.syn_flood)
      setIcmpEcho(dos.icmp_echo_reply)
      setIcmpRedirect(dos.icmp_redirect)
      setLand(dos.land)
      setSmurf(dos.smurf)
      setWinnuke(dos.winnuke)
      setPingSweep(dos.ping_sweep)
      setPortScan(dos.port_scan)
      setFragmentFlood(dos.fragment_flood)
    }
  }, [dos])

  const ddnsSaveMut = useMutation({
    mutationFn: saveONTDDNS,
    onSuccess: () => {
      setDdnsDomain('')
      setPassword('')
      toast.success(t('DDNS configuration saved'))
      props.onUpdated()
    },
    onError: (err: Error) => {
      setPassword('')
      toast.error(err.message)
    },
  })

  const ddnsDelMut = useMutation({
    mutationFn: deleteONTDDNS,
    onSuccess: () => {
      toast.success(t('DDNS rule deleted'))
      props.onUpdated()
    },
    onError: (err: Error) => toast.error(err.message),
  })

  const upnpMut = useMutation({
    mutationFn: applyONTUPnP,
    onSuccess: () => {
      toast.success(t('UPnP configuration updated'))
      props.onUpdated()
    },
    onError: (err: Error) => toast.error(err.message),
  })

  const dosMut = useMutation({
    mutationFn: applyONTDoS,
    onSuccess: () => {
      toast.success(t('DoS protection rules updated'))
      props.onUpdated()
    },
    onError: (err: Error) => toast.error(err.message),
  })

  return (
    <div className='space-y-4'>
      <div className='grid gap-4 lg:grid-cols-2'>
        {/* UPnP */}
        <section className='bg-muted/10 space-y-3 rounded-xl border p-4'>
          <div className='flex items-center justify-between gap-2'>
            <div className='flex items-center gap-2'>
              <Share2 className='size-4 text-sky-500' aria-hidden='true' />
              <h5 className='text-sm font-semibold'>
                {t('UPnP port forwarding')}
              </h5>
            </div>
            <div className='flex items-center gap-2'>
              <Label htmlFor='upnp-toggle' className='text-xs'>
                {upnp?.enabled ? t('Enabled') : t('Disabled')}
              </Label>
              <Switch
                id='upnp-toggle'
                checked={Boolean(upnp?.enabled)}
                disabled={!props.enabled || !upnp?.available || upnpMut.isPending}
                onCheckedChange={(checked) => upnpMut.mutate(checked)}
              />
            </div>
          </div>
          {upnp?.port_mappings && upnp.port_mappings.length > 0 ? (
            <Table>
              <TableHeader>
                <TableRow>
                  <TableHead>{t('Protocol')}</TableHead>
                  <TableHead>{t('External -> Internal')}</TableHead>
                  <TableHead>{t('Client IP')}</TableHead>
                  <TableHead>{t('Description')}</TableHead>
                </TableRow>
              </TableHeader>
              <TableBody>
                {upnp.port_mappings.map((m) => (
                  <TableRow
                    key={`${m.protocol}-${m.external_port}-${m.internal_port}-${m.internal_client}-${m.description}`}
                  >
                    <TableCell className='font-mono text-xs'>
                      {m.protocol}
                    </TableCell>
                    <TableCell className='font-mono text-xs'>
                      {m.external_port} → {m.internal_port}
                    </TableCell>
                    <TableCell className='font-mono text-xs'>
                      {m.internal_client || '—'}
                    </TableCell>
                    <TableCell className='text-xs break-all'>
                      {m.description || '—'}
                    </TableCell>
                  </TableRow>
                ))}
              </TableBody>
            </Table>
          ) : (
            <p className='text-muted-foreground text-xs'>
              {t('No active UPnP port mappings.')}
            </p>
          )}
        </section>

        {/* DoS Protection */}
        <section className='bg-muted/10 space-y-3 rounded-xl border p-4'>
          <div className='flex flex-wrap items-center justify-between gap-2'>
            <div className='flex items-center gap-2'>
              <ShieldAlert
                className='size-4 text-amber-500'
                aria-hidden='true'
              />
              <h5 className='text-sm font-semibold'>
                {t('DoS attack protection')}
              </h5>
            </div>
            {dos?.available && (
              <Badge variant='outline' className='text-[10px]'>
                {t('Firewall level')}: {dos.firewall_level}
              </Badge>
            )}
          </div>
          <div className='grid grid-cols-1 gap-2 sm:grid-cols-2'>
            {[
              { id: 'syn', label: t('Prevent SYN flood'), val: synFlood, set: setSynFlood },
              {
                id: 'icmp-echo',
                label: t('Block ICMP echo attack'),
                val: icmpEcho,
                set: setIcmpEcho,
              },
              {
                id: 'icmp-redir',
                label: t('Prevent ICMP redirect'),
                val: icmpRedirect,
                set: setIcmpRedirect,
              },
              { id: 'land', label: t('Prevent LAND attack'), val: land, set: setLand },
              { id: 'smurf', label: t('Prevent Smurf attack'), val: smurf, set: setSmurf },
              { id: 'winnuke', label: t('Prevent WinNuke attack'), val: winnuke, set: setWinnuke },
              { id: 'pingsweep', label: t('Prevent Ping sweep'), val: pingSweep, set: setPingSweep },
            ].map((item) => (
              <label
                key={item.id}
                className='flex items-center justify-between rounded-lg border px-2.5 py-1.5 text-xs'
              >
                <span>{item.label}</span>
                <Switch
                  checked={item.val}
                  disabled={!props.enabled || !dos?.editable}
                  onCheckedChange={item.set}
                />
              </label>
            ))}
            {dos?.port_scan_supported && (
              <>
                <label className='flex items-center justify-between rounded-lg border px-2.5 py-1.5 text-xs'>
                  <span>{t('Prevent port scan')}</span>
                  <Switch
                    checked={portScan}
                    disabled={!props.enabled || !dos?.editable}
                    onCheckedChange={setPortScan}
                  />
                </label>
                <label className='flex items-center justify-between rounded-lg border px-2.5 py-1.5 text-xs'>
                  <span>{t('Prevent fragment flood')}</span>
                  <Switch
                    checked={fragmentFlood}
                    disabled={!props.enabled || !dos?.editable}
                    onCheckedChange={setFragmentFlood}
                  />
                </label>
              </>
            )}
          </div>
          <Button
            size='sm'
            disabled={
              !props.enabled ||
              !dos?.available ||
              !dos?.editable ||
              dosMut.isPending
            }
            onClick={() => setConfirmDoSOpen(true)}
          >
            {t('Apply DoS protection')}
          </Button>
        </section>
      </div>

      {/* DDNS */}
      <section className='bg-muted/10 space-y-3 rounded-xl border p-4'>
        <div className='flex items-center gap-2'>
          <Globe className='size-4 text-emerald-500' aria-hidden='true' />
          <h5 className='text-sm font-semibold'>
            {t('Dynamic DNS (DDNS)')}
          </h5>
        </div>
        {(ddns?.rules ?? []).map((rule) => (
          <div
            key={rule.domain}
            className='bg-background flex flex-wrap items-center justify-between gap-2 rounded-lg border px-3 py-2 text-xs'
          >
            <div className='space-y-0.5'>
              <div className='flex flex-wrap items-center gap-2'>
                <span className='font-mono font-semibold'>
                  {rule.domain_name}
                </span>
                <Badge variant='outline' className='text-[10px]'>
                  {rule.provider}
                </Badge>
                <Badge variant='outline' className='text-[10px]'>
                  {rule.enabled ? t('Enabled') : t('Disabled')}
                </Badge>
                {rule.status && (
                  <span className='text-muted-foreground font-mono text-[11px]'>
                    {rule.status}
                  </span>
                )}
              </div>
              <p className='text-muted-foreground text-[11px]'>
                {rule.wan_name || rule.wan_domain} · {rule.host_name}:
                {rule.port} · {rule.username}
                {rule.last_error && rule.last_error !== 'None'
                  ? ` · ${rule.last_error}`
                  : ''}
              </p>
            </div>
            <div className='flex gap-1'>
              <Button
                size='sm'
                variant='ghost'
                className='h-7 px-2 text-xs'
                onClick={() => {
                  setDdnsDomain(rule.domain)
                  setWanDomain(rule.wan_domain)
                  setDdnsEnabled(rule.enabled)
                  setProvider(rule.provider)
                  setHostName(rule.host_name)
                  setDomainName(rule.domain_name)
                  setPort(String(rule.port || 8245))
                  setUsername(rule.username)
                  setPassword('')
                  setSaltAddress(rule.salt_address || '/cgi-bin/gdipupdt.cgi')
                }}
              >
                {t('Edit')}
              </Button>
              <Button
                size='sm'
                variant='ghost'
                className='h-7 px-2 text-rose-500'
                disabled={!props.enabled || ddnsDelMut.isPending}
                onClick={() => ddnsDelMut.mutate(rule.domain)}
              >
                <Trash2 className='size-3.5' />
              </Button>
            </div>
          </div>
        ))}
        <div className='grid gap-2 sm:grid-cols-2 lg:grid-cols-4'>
          <div className='space-y-1'>
            <Label htmlFor='ddns-wan' className='text-[11px]'>
              {t('WAN interface')}
            </Label>
            <NativeSelect
              id='ddns-wan'
              value={wanDomain}
              disabled={Boolean(ddnsDomain)}
              onChange={(e) => setWanDomain(e.target.value)}
              className='h-8 w-full text-xs'
            >
              {(ddns?.wan_options ?? []).map((w) => (
                <option key={w.domain} value={w.domain}>
                  {w.name} ({w.service_list})
                </option>
              ))}
            </NativeSelect>
          </div>
          <div className='space-y-1'>
            <Label htmlFor='ddns-provider' className='text-[11px]'>
              {t('Service provider')}
            </Label>
            <NativeSelect
              id='ddns-provider'
              value={provider}
              onChange={(e) => setProvider(e.target.value)}
              className='h-8 w-full text-xs'
            >
              {(
                ddns?.supported_providers ?? [
                  'dyndns',
                  'dyndns-static',
                  'dyndns-custom',
                  'qdns',
                  'qdns-static',
                  'gnudip',
                  'gnudip.http',
                  'no-ip',
                  'easydns',
                  'ORAY',
                ]
              ).map((p) => (
                <option key={p} value={p}>
                  {p}
                </option>
              ))}
            </NativeSelect>
          </div>
          <div className='space-y-1'>
            <Label htmlFor='ddns-host' className='text-[11px]'>
              {t('Server host')}
            </Label>
            <Input
              id='ddns-host'
              value={hostName}
              onChange={(e) => setHostName(e.target.value)}
              placeholder='dynupdate.no-ip.com'
              className='h-8 text-xs'
            />
          </div>
          <div className='space-y-1'>
            <Label htmlFor='ddns-port' className='text-[11px]'>
              {t('Service port')}
            </Label>
            <Input
              id='ddns-port'
              type='number'
              value={port}
              onChange={(e) => setPort(e.target.value)}
              className='h-8 font-mono text-xs'
            />
          </div>
          <div className='space-y-1'>
            <Label htmlFor='ddns-domain' className='text-[11px]'>
              {t('Domain name')}
            </Label>
            <Input
              id='ddns-domain'
              value={domainName}
              onChange={(e) => setDomainName(e.target.value)}
              placeholder='home.example.org'
              className='h-8 text-xs'
            />
          </div>
          <div className='space-y-1'>
            <Label htmlFor='ddns-user' className='text-[11px]'>
              {t('Username')}
            </Label>
            <Input
              id='ddns-user'
              value={username}
              onChange={(e) => setUsername(e.target.value)}
              className='h-8 text-xs'
            />
          </div>
          <div className='space-y-1'>
            <Label htmlFor='ddns-pass' className='text-[11px]'>
              {ddnsDomain ? t('New password (optional)') : t('Password')}
            </Label>
            <Input
              id='ddns-pass'
              type='password'
              value={password}
              onChange={(e) => setPassword(e.target.value)}
              className='h-8 text-xs'
            />
          </div>
          {provider === 'gnudip.http' && (
            <div className='space-y-1'>
              <Label htmlFor='ddns-salt' className='text-[11px]'>
                {t('Salt URL path')}
              </Label>
              <Input
                id='ddns-salt'
                value={saltAddress}
                onChange={(e) => setSaltAddress(e.target.value)}
                className='h-8 font-mono text-xs'
              />
            </div>
          )}
        </div>
        <div className='flex flex-wrap items-center justify-between gap-2'>
          <label className='flex items-center gap-2 text-xs'>
            <Switch checked={ddnsEnabled} onCheckedChange={setDdnsEnabled} />
            {t('Enabled')}
          </label>
          <div className='flex gap-2'>
            {ddnsDomain && (
              <Button
                size='sm'
                variant='ghost'
                onClick={() => {
                  setDdnsDomain('')
                  setPassword('')
                }}
              >
                {t('Cancel edit')}
              </Button>
            )}
            <Button
              size='sm'
              disabled={
                !props.enabled || !ddns?.available || ddnsSaveMut.isPending
              }
              onClick={() =>
                ddnsSaveMut.mutate({
                  domain: ddnsDomain || undefined,
                  wan_domain: wanDomain,
                  enabled: ddnsEnabled,
                  provider,
                  username,
                  password: password || undefined,
                  port: Number.parseInt(port, 10) || 8245,
                  domain_name: domainName,
                  host_name: hostName,
                  salt_address: provider === 'gnudip.http' ? saltAddress : '',
                })
              }
            >
              {ddnsDomain ? t('Update DDNS rule') : t('Add DDNS rule')}
            </Button>
          </div>
        </div>
      </section>

      <AlertDialog open={confirmDoSOpen} onOpenChange={setConfirmDoSOpen}>
        <AlertDialogContent>
          <AlertDialogHeader>
            <AlertDialogTitle>
              {t('Apply DoS protection settings?')}
            </AlertDialogTitle>
            <AlertDialogDescription>
              {t(
                'DoS filter rules directly control router packet filtering and ICMP responses.'
              )}
            </AlertDialogDescription>
          </AlertDialogHeader>
          <AlertDialogFooter>
            <AlertDialogCancel>{t('Cancel')}</AlertDialogCancel>
            <AlertDialogAction
              onClick={() => {
                dosMut.mutate({
                  syn_flood: synFlood,
                  icmp_echo_reply: icmpEcho,
                  icmp_redirect: icmpRedirect,
                  land,
                  smurf,
                  winnuke,
                  ping_sweep: pingSweep,
                  port_scan: portScan,
                  fragment_flood: fragmentFlood,
                })
                setConfirmDoSOpen(false)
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
