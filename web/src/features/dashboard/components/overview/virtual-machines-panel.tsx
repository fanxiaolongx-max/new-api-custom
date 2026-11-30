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
import { useMutation, useQuery, useQueryClient } from '@tanstack/react-query'
import {
  CircleStop,
  MonitorPlay,
  Pause,
  Play,
  Power,
  RefreshCw,
  Terminal,
} from 'lucide-react'
import { lazy, Suspense, useState } from 'react'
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
import {
  Field,
  FieldDescription,
  FieldError,
  FieldGroup,
  FieldLabel,
} from '@/components/ui/field'
import { IconBadge } from '@/components/ui/icon-badge'
import { Input } from '@/components/ui/input'
import { Spinner } from '@/components/ui/spinner'
import {
  controlVirtualMachine,
  getVirtualMachineSettings,
  getVirtualMachines,
  updateVirtualMachineSettings,
  type VirtualMachine,
  type VirtualMachineAction,
} from '@/features/dashboard/api'
import { labConsoleURL } from '@/features/dragon-lab/api'
import { cn } from '@/lib/utils'

import { KindleScreen } from './kindle-screen'
import { VirtualMachineConsole } from './virtual-machine-console'
import { displayVirtualMachineName } from './virtual-machine-names'

const IBMCPanel = lazy(() => import('./ibmc-panel'))

const VM_QUERY_KEY = ['system', 'virtual-machines'] as const
const VM_SETTINGS_QUERY_KEY = [
  'system',
  'virtual-machines',
  'settings',
] as const
const WEB_CONSOLE_PATHS: Readonly<Record<string, string>> = {
  win7: '/guacamole/#/client/MQBjAHBvc3RncmVzcWw',
  winXP: '/guacamole/#/client/MgBjAHBvc3RncmVzcWw',
  win11: '/guacamole/#/client/MwBjAHBvc3RncmVzcWw',
  feiniu: '/guacamole/#/client/NABjAHBvc3RncmVzcWw',
  mafuli: '/guacamole/#/client/MTIAYwBwb3N0Z3Jlc3Fs',
  root: '/guacamole/#/client/MTMAYwBwb3N0Z3Jlc3Fs',
  openEuler: '/guacamole/#/client/NgBjAHBvc3RncmVzcWw',
}
const SWITCH_CONSOLES = [
  { name: 'S5700-LSW1', id: 7 },
  { name: 'S5700-LSW2', id: 8 },
]
const ACTIVE_VM_STATES = new Set([
  'running',
  'paused',
  'starting',
  'restoring',
  'stopping',
  'saving',
])

function stateLabelKey(state: string): string {
  const labels: Record<string, string> = {
    running: 'Running',
    powered_off: 'Powered off',
    saved: 'Saved',
    paused: 'Paused',
    aborted: 'Aborted',
    stopped: 'Stopped',
    offline: 'Offline',
    error: 'Error',
    starting: 'Starting virtual machine…',
    restoring: 'Restoring saved state…',
  }
  return labels[state] ?? 'Unknown'
}

function WorkspaceStatusBadge({ state }: { state?: string }) {
  const { t } = useTranslation()
  if (!state) return null
  const running = state === 'running'
  return (
    <Badge variant={running ? 'default' : 'secondary'} className='gap-1.5'>
      <span
        className={cn(
          'size-2 shrink-0 rounded-full',
          running ? 'bg-emerald-400' : 'bg-muted-foreground/45'
        )}
        aria-hidden='true'
      />
      {t(stateLabelKey(state))}
    </Badge>
  )
}

function MachineRow(props: {
  machine: VirtualMachine
  consoleID?: number
  rootConsoleID?: number
  companionLocked: boolean
  pendingAction?: VirtualMachineAction
  actionsDisabled: boolean
  commandFailed: boolean
  onAction: (action: VirtualMachineAction) => void
  onConsole: () => void
  onForcePowerOff: () => void
}) {
  const { t } = useTranslation()
  const [account, setAccount] = useState('dragon')
  const starting = props.pendingAction === 'start'
  const running = props.machine.state === 'running' && !starting
  const progressLabel =
    props.machine.state === 'saved'
      ? t('Restoring saved state…')
      : t('Starting virtual machine…')
  const consoleID =
    account === 'root' && props.rootConsoleID
      ? props.rootConsoleID
      : props.consoleID
  const webConsolePath = consoleID
    ? labConsoleURL(consoleID)
    : WEB_CONSOLE_PATHS[props.machine.name]
  const canStart =
    starting ||
    (['powered_off', 'saved', 'aborted'].includes(props.machine.state) &&
      !props.companionLocked)

  return (
    <article className='bg-background/55 flex flex-col gap-3 rounded-xl border p-3 lg:flex-row lg:items-center lg:justify-between'>
      <div className='flex min-w-0 items-center gap-3'>
        <span
          className={cn(
            'size-2.5 shrink-0 rounded-full',
            running ? 'bg-emerald-500' : 'bg-muted-foreground/45'
          )}
          aria-hidden='true'
        />
        <div className='min-w-0'>
          <div className='flex flex-wrap items-center gap-2'>
            <h4 className='font-medium'>
              {displayVirtualMachineName(props.machine.name)}
            </h4>
            <Badge variant={running ? 'default' : 'secondary'}>
              {t(stateLabelKey(props.machine.state))}
            </Badge>
          </div>
          <p className='text-muted-foreground mt-0.5 text-xs'>
            {t('{{cpu}} vCPU · {{memory}} MB RAM · {{os}}', {
              cpu: props.machine.cpu_count,
              memory: props.machine.memory_mb,
              os: props.machine.os_type,
            })}
          </p>
        </div>
      </div>

      <div className='flex min-w-0 flex-wrap items-center gap-2 lg:justify-end'>
        {starting && (
          <div
            className='text-muted-foreground flex w-36 min-w-0 flex-col gap-1.5 text-xs'
            role='status'
          >
            <span className='truncate' title={progressLabel}>
              {progressLabel}
            </span>
            <div
              className='bg-primary/15 h-1 w-full overflow-hidden rounded-full'
              role='progressbar'
              aria-label={progressLabel}
            >
              <div className='vm-start-shimmer via-primary motion-reduce:bg-primary h-full w-1/2 rounded-full bg-linear-to-r from-transparent to-transparent motion-reduce:animate-none' />
            </div>
          </div>
        )}
        {props.commandFailed && (
          <p role='alert' className='text-destructive max-w-xs text-xs'>
            {t(
              'Command response failed. Refresh to confirm the virtual machine state.'
            )}
          </p>
        )}
        {canStart && (
          <Button
            size='sm'
            onClick={() => props.onAction('start')}
            disabled={props.actionsDisabled}
          >
            <Play data-icon='inline-start' />
            {t('Start')}
          </Button>
        )}
        {running && (
          <>
            {props.rootConsoleID && (
              <label className='flex items-center gap-2 text-sm'>
                {t('Username')}
                <select
                  className='bg-background rounded-md border px-2 py-1'
                  value={account}
                  onChange={(event) => setAccount(event.target.value)}
                >
                  <option value='dragon'>dragon</option>
                  <option value='root'>root</option>
                </select>
              </label>
            )}
            {webConsolePath ? (
              <>
                <Button
                  size='sm'
                  render={
                    <a href={webConsolePath} target='_blank' rel='noreferrer' />
                  }
                  nativeButton={false}
                >
                  <MonitorPlay data-icon='inline-start' />
                  {t('Remote control')}
                </Button>
                <Button variant='outline' size='sm' onClick={props.onConsole}>
                  {t('Basic console mode')}
                </Button>
              </>
            ) : (
              <Button size='sm' onClick={props.onConsole}>
                <MonitorPlay data-icon='inline-start' />
                {t('Remote control')}
              </Button>
            )}
            <Button
              variant='outline'
              size='sm'
              onClick={() => props.onAction('shutdown')}
              disabled={props.actionsDisabled}
            >
              <Power data-icon='inline-start' />
              {t('Shut down')}
            </Button>
            <Button
              variant='outline'
              size='sm'
              onClick={() => props.onAction('save')}
              disabled={props.actionsDisabled}
            >
              <Pause data-icon='inline-start' />
              {t('Save state')}
            </Button>
            <Button
              variant='ghost'
              size='sm'
              onClick={props.onForcePowerOff}
              disabled={props.actionsDisabled}
            >
              <CircleStop data-icon='inline-start' />
              {t('Force power off')}
            </Button>
          </>
        )}
        {props.machine.state === 'paused' && (
          <>
            <Button
              size='sm'
              onClick={() => props.onAction('save')}
              disabled={props.actionsDisabled}
            >
              <Pause data-icon='inline-start' />
              {t('Save state')}
            </Button>
            <Button
              variant='ghost'
              size='sm'
              onClick={props.onForcePowerOff}
              disabled={props.actionsDisabled}
            >
              <CircleStop data-icon='inline-start' />
              {t('Force power off')}
            </Button>
          </>
        )}
      </div>
    </article>
  )
}

function IdleSaveSettings({ minutes }: { minutes: number }) {
  const { t } = useTranslation()
  const queryClient = useQueryClient()
  const [value, setValue] = useState(String(minutes))
  const parsedValue = Number(value)
  const valid = /^\d+$/.test(value) && parsedValue >= 0 && parsedValue <= 1440

  const mutation = useMutation({
    mutationFn: () =>
      updateVirtualMachineSettings({ idle_save_minutes: parsedValue }),
    onSuccess: async () => {
      toast.success(t('Automatic save timeout updated'))
      await queryClient.invalidateQueries({ queryKey: VM_SETTINGS_QUERY_KEY })
    },
  })

  return (
    <FieldGroup className='bg-muted/30 rounded-xl border p-3'>
      <Field orientation='responsive' data-invalid={!valid || undefined}>
        <div className='min-w-0 flex-1'>
          <FieldLabel htmlFor='vm-idle-save-minutes'>
            {t('Inactivity timeout (minutes)')}
          </FieldLabel>
          <FieldDescription>
            {t(
              'Use 0 to disable. Running Windows machines are saved after this many minutes without an RDP or basic-console connection.'
            )}
          </FieldDescription>
          {!valid && (
            <FieldError>{t('Enter a whole number from 0 to 1440.')}</FieldError>
          )}
        </div>
        <div className='flex w-full gap-2 @md/field-group:w-auto'>
          <Input
            id='vm-idle-save-minutes'
            className='w-full @md/field-group:w-28'
            type='number'
            min={0}
            max={1440}
            step={1}
            value={value}
            aria-invalid={!valid}
            onChange={(event) => setValue(event.target.value)}
          />
          <Button
            type='button'
            variant='outline'
            disabled={!valid || mutation.isPending || parsedValue === minutes}
            onClick={() => mutation.mutate()}
          >
            {mutation.isPending && <Spinner data-icon='inline-start' />}
            {t('Save timeout')}
          </Button>
        </div>
      </Field>
    </FieldGroup>
  )
}

export function VirtualMachinesPanel() {
  const { t } = useTranslation()
  const queryClient = useQueryClient()
  const [debianAccount, setDebianAccount] = useState<'mafuli' | 'root'>(
    'mafuli'
  )
  const [ibmcOpen, setIbmcOpen] = useState(false)
  const [consoleMachine, setConsoleMachine] = useState<string | null>(null)
  const [kindleScreenOpen, setKindleScreenOpen] = useState(false)
  const [forcePowerOffMachine, setForcePowerOffMachine] = useState<
    string | null
  >(null)

  const machinesQuery = useQuery({
    queryKey: [...VM_QUERY_KEY, 'workspace'],
    queryFn: getVirtualMachines,
    refetchInterval: 5000,
    retry: 1,
  })
  const settingsQuery = useQuery({
    queryKey: VM_SETTINGS_QUERY_KEY,
    queryFn: async () => (await getVirtualMachineSettings()).data,
    retry: 1,
  })

  const actionMutation = useMutation({
    mutationFn: (request: { name: string; action: VirtualMachineAction }) =>
      controlVirtualMachine(request.name, request.action),
    onSuccess: (_, request) => {
      toast.success(
        t('Virtual machine {{name}} command accepted', {
          name: displayVirtualMachineName(request.name),
        })
      )
    },
    onError: () => {
      toast.error(
        t(
          'Command response failed. Refresh to confirm the virtual machine state.'
        )
      )
    },
    onSettled: () => queryClient.invalidateQueries({ queryKey: VM_QUERY_KEY }),
  })

  const runAction = (name: string, action: VirtualMachineAction) => {
    actionMutation.mutate({ name, action })
  }
  const win11IsActive = Boolean(
    machinesQuery.data?.data.some(
      (machine) =>
        machine.name === 'win11' && ACTIVE_VM_STATES.has(machine.state)
    )
  )

  return (
    <section className='bg-card overflow-hidden rounded-2xl border shadow-xs'>
      <div className='flex flex-wrap items-center justify-between gap-3 border-b px-4 py-3 sm:px-5'>
        <div className='flex items-center gap-2.5'>
          <IconBadge tone='chart-4' size='sm'>
            <MonitorPlay className='size-4' aria-hidden='true' />
          </IconBadge>
          <div>
            <h3 className='text-sm font-semibold'>{t('Remote workspaces')}</h3>
            <p className='text-muted-foreground text-xs'>
              {t(
                'Starting Win11 saves fnOS automatically; fnOS resumes after Win11 stops.'
              )}
            </p>
          </div>
        </div>
        <div className='flex flex-wrap items-center gap-2'>
          <Button variant='outline' size='sm' onClick={() => setIbmcOpen(true)}>
            {t('Virtual iBMC')}
          </Button>
          <Button
            variant='outline'
            size='sm'
            render={
              <a
                href='/guacamole/#/client/NQBjAHBvc3RncmVzcWw'
                target='_blank'
                rel='noreferrer'
              />
            }
            nativeButton={false}
          >
            <MonitorPlay data-icon='inline-start' />
            {t('Debian desktop')}
          </Button>
          <Button
            variant='ghost'
            size='sm'
            onClick={() => machinesQuery.refetch()}
            disabled={machinesQuery.isFetching}
          >
            <RefreshCw
              data-icon='inline-start'
              className={cn(machinesQuery.isFetching && 'animate-spin')}
            />
            {t('Refresh')}
          </Button>
        </div>
      </div>

      <div className='space-y-3 p-4 sm:p-5'>
        {machinesQuery.isPending && (
          <p
            role='status'
            className='text-muted-foreground flex items-center gap-2 text-sm'
          >
            <Spinner aria-hidden='true' />
            {t('Loading')}
          </p>
        )}
        {(machinesQuery.isError || settingsQuery.isError) && (
          <div className='border-destructive/30 bg-destructive/5 text-destructive rounded-lg border p-3 text-sm'>
            {t('The host virtual machine agent is unavailable.')}
          </div>
        )}
        {settingsQuery.data && (
          <IdleSaveSettings
            key={settingsQuery.data.idle_save_minutes}
            minutes={settingsQuery.data.idle_save_minutes}
          />
        )}
        {machinesQuery.data?.data.map((machine) => (
          <MachineRow
            key={machine.name}
            machine={machine}
            rootConsoleID={
              machinesQuery.data?.consoles?.root_consoles?.[machine.name]
            }
            consoleID={machinesQuery.data?.consoles?.vm_consoles[machine.name]}
            companionLocked={machine.name === 'feiniu' && win11IsActive}
            pendingAction={
              actionMutation.isPending &&
              actionMutation.variables?.name === machine.name
                ? actionMutation.variables.action
                : undefined
            }
            actionsDisabled={actionMutation.isPending || machinesQuery.isError}
            commandFailed={
              actionMutation.isError &&
              actionMutation.variables?.name === machine.name
            }
            onAction={(action) => runAction(machine.name, action)}
            onConsole={() => setConsoleMachine(machine.name)}
            onForcePowerOff={() => setForcePowerOffMachine(machine.name)}
          />
        ))}
        {machinesQuery.isSuccess && machinesQuery.data.data.length === 0 && (
          <p className='text-muted-foreground text-sm'>
            {t('No managed virtual machines were found.')}
          </p>
        )}
        <article className='bg-background/55 flex flex-col gap-3 rounded-xl border p-3 lg:flex-row lg:items-center lg:justify-between'>
          <div className='flex min-w-0 items-center gap-3'>
            <Terminal
              className='text-muted-foreground size-4 shrink-0'
              aria-hidden='true'
            />
            <div>
              <div className='flex flex-wrap items-center gap-2'>
                <h4 className='font-medium'>Kindle</h4>
                <WorkspaceStatusBadge
                  state={machinesQuery.data?.workspaces?.['Kindle']?.state}
                />
                <Badge variant='secondary'>{t('SSH terminal')}</Badge>
              </div>
              <p className='text-muted-foreground mt-0.5 text-xs'>
                {t('Sign in as kindle with the Kindle SSH password.')}
              </p>
            </div>
          </div>
          <div className='flex flex-wrap gap-2'>
            <Button
              size='sm'
              variant='outline'
              onClick={() => setKindleScreenOpen(true)}
            >
              <MonitorPlay data-icon='inline-start' />
              {t('View screen')}
            </Button>
            <Button
              size='sm'
              render={
                <a
                  href='/kindle-terminal/#/client/a2luZGxlAGMAa2luZGxlLXRlcm1pbmFs'
                  target='_blank'
                  rel='noreferrer'
                />
              }
              nativeButton={false}
            >
              <Terminal data-icon='inline-start' />
              {t('Open terminal')}
            </Button>
          </div>
        </article>
        <article className='bg-background/55 flex flex-col gap-3 rounded-xl border p-3 lg:flex-row lg:items-center lg:justify-between'>
          <div className='flex min-w-0 items-center gap-3'>
            <Terminal
              className='text-muted-foreground size-4 shrink-0'
              aria-hidden='true'
            />
            <div className='min-w-0'>
              <div className='flex flex-wrap items-center gap-2'>
                <h4 className='font-medium'>Debian</h4>
                <WorkspaceStatusBadge
                  state={machinesQuery.data?.workspaces?.['Debian']?.state}
                />
                <Badge variant='secondary'>{t('SSH terminal')}</Badge>
              </div>
              <p className='text-muted-foreground mt-0.5 text-xs'>
                {t('Debian system account')}
              </p>
            </div>
          </div>
          <div className='flex flex-wrap items-center gap-2'>
            <label className='flex items-center gap-2 text-sm'>
              {t('Username')}
              <select
                className='bg-background rounded-md border px-2 py-1'
                value={debianAccount}
                onChange={(event) =>
                  setDebianAccount(
                    event.target.value === 'root' ? 'root' : 'mafuli'
                  )
                }
              >
                <option value='mafuli'>mafuli</option>
                <option value='root'>root</option>
              </select>
            </label>
            <Button
              size='sm'
              render={
                <a
                  href={WEB_CONSOLE_PATHS[debianAccount]}
                  target='_blank'
                  rel='noreferrer'
                />
              }
              nativeButton={false}
            >
              <Terminal data-icon='inline-start' />
              {t('Open terminal')}
            </Button>
          </div>
        </article>
        {(machinesQuery.data?.consoles?.switches ?? SWITCH_CONSOLES).map(
          ({ name, id }) => (
            <article
              key={id}
              className='bg-background/55 flex flex-col gap-3 rounded-xl border p-3 lg:flex-row lg:items-center lg:justify-between'
            >
              <div className='flex min-w-0 items-center gap-3'>
                <Terminal
                  className='text-muted-foreground size-4 shrink-0'
                  aria-hidden='true'
                />
                <div className='min-w-0'>
                  <div className='flex flex-wrap items-center gap-2'>
                    <h4 className='font-medium'>{name}</h4>
                    <WorkspaceStatusBadge
                      state={machinesQuery.data?.workspaces?.[name]?.state}
                    />
                    <Badge variant='secondary'>{t('Telnet console')}</Badge>
                  </div>
                  <p className='text-muted-foreground mt-0.5 text-xs'>
                    {t(
                      'Huawei eNSP switch in win7. Start win7 and the device in eNSP first.'
                    )}
                  </p>
                </div>
              </div>
              <Button
                size='sm'
                render={
                  <a
                    href={labConsoleURL(id)}
                    target='_blank'
                    rel='noreferrer'
                  />
                }
                nativeButton={false}
              >
                <Terminal data-icon='inline-start' />
                {t('Open terminal')}
              </Button>
            </article>
          )
        )}
      </div>

      {ibmcOpen && (
        <Suspense fallback={<p role='status'>{t('Loading...')}</p>}>
          <IBMCPanel onClose={() => setIbmcOpen(false)} />
        </Suspense>
      )}
      <VirtualMachineConsole
        machineName={consoleMachine}
        onOpenChange={(open) => {
          if (!open) setConsoleMachine(null)
        }}
      />
      <KindleScreen
        open={kindleScreenOpen}
        onOpenChange={setKindleScreenOpen}
      />

      <AlertDialog
        open={Boolean(forcePowerOffMachine)}
        onOpenChange={(open) => {
          if (!open) setForcePowerOffMachine(null)
        }}
      >
        <AlertDialogContent>
          <AlertDialogHeader>
            <AlertDialogTitle>{t('Force power off?')}</AlertDialogTitle>
            <AlertDialogDescription>
              {t(
                'This is equivalent to unplugging the computer and can corrupt unsaved data. Use normal shutdown first.'
              )}
            </AlertDialogDescription>
          </AlertDialogHeader>
          <AlertDialogFooter>
            <AlertDialogCancel>{t('Cancel')}</AlertDialogCancel>
            <AlertDialogAction
              variant='destructive'
              onClick={() => {
                if (forcePowerOffMachine) {
                  runAction(forcePowerOffMachine, 'poweroff')
                }
                setForcePowerOffMachine(null)
              }}
            >
              {t('Force power off')}
            </AlertDialogAction>
          </AlertDialogFooter>
        </AlertDialogContent>
      </AlertDialog>
    </section>
  )
}
