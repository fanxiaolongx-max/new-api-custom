/*
Copyright (C) 2023-2026 QuantumNous

This program is free software: you can redistribute it and/or modify
it under the terms of the GNU Affero General Public License as
published by the Free Software Foundation, either version 3 of the
License, or (at your option) any later version.
*/
import { useMutation, useQueryClient } from '@tanstack/react-query'
import {
  Activity,
  Cpu,
  Globe,
  RefreshCw,
  Wrench,
} from 'lucide-react'
import { useState } from 'react'
import { useTranslation } from 'react-i18next'
import { toast } from 'sonner'

import { Button } from '@/components/ui/button'
import { Tabs, TabsContent, TabsList, TabsTrigger } from '@/components/ui/tabs'
import {
  refreshONTSection,
  type ONTOverview,
} from '@/features/dashboard/ont-api'

import { ONTAdvancedCaptureTab } from './ont-advanced-capture-tab'
import { ONTAdvancedMediaTab } from './ont-advanced-media-tab'
import { ONTDiagnosticsTab } from './ont-diagnostics-tab'
import { ONTNetworkTab } from './ont-network-tab'

interface ONTFeatureHubProps {
  overview: ONTOverview
}

export function ONTFeatureHub(props: ONTFeatureHubProps) {
  const { t } = useTranslation()
  const queryClient = useQueryClient()
  const [tab, setTab] = useState('diagnostics')
  const [advancedSubTab, setAdvancedSubTab] = useState('media')
  const enabled = props.overview.config.enabled

  const invalidateONT = () => {
    void queryClient.invalidateQueries({ queryKey: ['system', 'ont'] })
  }

  const refreshGroupMut = useMutation({
    mutationFn: async (currentTab: string) => {
      const sectionMap: Record<string, string[]> = {
        diagnostics: ['optic', 'ethernet', 'device', 'collect'],
        advanced:
          advancedSubTab === 'media'
            ? ['led', 'usb', 'dlna']
            : ['mirror_port', 'remote_mirror', 'easymesh', 'lan_public_ip'],
        network: ['ddns', 'upnp', 'dos'],
      }
      const sections = sectionMap[currentTab] ?? ['optic']
      for (const sec of sections) {
        await refreshONTSection(sec)
      }
    },
    onSuccess: () => {
      toast.success(t('ONT section refreshed'))
      invalidateONT()
    },
    onError: (err: Error) => toast.error(err.message),
  })

  return (
    <section
      aria-label={t('ONT management workspace')}
      className='space-y-4 border-t pt-5'
    >
      <div className='flex flex-wrap items-center justify-between gap-3'>
        <div className='flex items-center gap-2'>
          <span className='rounded-md bg-emerald-500/10 p-1.5 text-emerald-500'>
            <Cpu className='size-4' aria-hidden='true' />
          </span>
          <div>
            <h4 className='text-sm font-semibold'>
              {t('ONT management & diagnostics')}
            </h4>
            <p className='text-muted-foreground text-[10px]'>
              {t(
                'Hardware diagnostics, packet capture, LED/USB/DLNA/Mesh tools, and firewall/DDNS/UPnP controls.'
              )}
            </p>
          </div>
        </div>
        <Button
          size='sm'
          variant='outline'
          disabled={!enabled || refreshGroupMut.isPending}
          onClick={() => refreshGroupMut.mutate(tab)}
        >
          <RefreshCw
            className={
              refreshGroupMut.isPending
                ? 'size-3.5 animate-spin'
                : 'size-3.5'
            }
          />
          {t('Sync active tab')}
        </Button>
      </div>

      <Tabs value={tab} onValueChange={setTab}>
        <TabsList className='flex flex-wrap'>
          <TabsTrigger value='diagnostics'>
            <Activity className='size-3.5' />
            {t('Diagnostics & export')}
          </TabsTrigger>
          <TabsTrigger value='advanced'>
            <Wrench className='size-3.5' />
            {t('Advanced & tools')}
          </TabsTrigger>
          <TabsTrigger value='network'>
            <Globe className='size-3.5' />
            {t('Network & security')}
          </TabsTrigger>
        </TabsList>

        <TabsContent value='diagnostics' className='mt-3'>
          <ONTDiagnosticsTab
            features={props.overview.features}
            enabled={enabled}
            onUpdated={invalidateONT}
          />
        </TabsContent>

        <TabsContent value='advanced' className='mt-3 space-y-3'>
          <Tabs value={advancedSubTab} onValueChange={setAdvancedSubTab}>
            <TabsList>
              <TabsTrigger value='media'>
                {t('LED, USB/FTP/SFTP & DLNA')}
              </TabsTrigger>
              <TabsTrigger value='capture'>
                {t('Packet mirror, EasyMesh & Public IP')}
              </TabsTrigger>
            </TabsList>
            <TabsContent value='media' className='mt-3'>
              <ONTAdvancedMediaTab
                features={props.overview.features}
                enabled={enabled}
                onUpdated={invalidateONT}
              />
            </TabsContent>
            <TabsContent value='capture' className='mt-3'>
              <ONTAdvancedCaptureTab
                features={props.overview.features}
                enabled={enabled}
                onUpdated={invalidateONT}
              />
            </TabsContent>
          </Tabs>
        </TabsContent>

        <TabsContent value='network' className='mt-3'>
          <ONTNetworkTab
            features={props.overview.features}
            enabled={enabled}
            onUpdated={invalidateONT}
          />
        </TabsContent>
      </Tabs>
    </section>
  )
}
