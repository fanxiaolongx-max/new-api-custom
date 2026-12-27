import { Monitor, Network, Server, Terminal } from 'lucide-react'

import { labConsoleURL, type LabNodeConfig } from './api'
import { STATE_KEYS } from './topology'

export const NODE_ICONS = {
  pc: Monitor,
  sw1: Network,
  sw2: Network,
  swm2: Network,
  eor: Network,
  ibmc: Terminal,
  os: Server,
}

/** The runtime badge a device shows, on its topology card and in its panel. */
export function labNodeStatus(
  t: (key: string) => string,
  input: {
    authorized: boolean
    paused: boolean
    vmState?: string
    config?: LabNodeConfig
    serialReady: boolean
  }
) {
  const config = input.config
  const bound = Boolean(
    config &&
    ((config.console_mode === 'remote' && labConsoleURL(config.console_id)) ||
      (config.console_mode === 'sol' && input.serialReady))
  )
  let label = t('Awaiting setup')
  if (!input.authorized) label = t('Private')
  else if (input.paused) label = t('Paused')
  else if (input.vmState) label = t(STATE_KEYS[input.vmState] ?? 'Unknown')
  else if (bound) label = t('Console bound')
  return {
    bound,
    label,
    running: input.vmState === 'running' && !input.paused,
  }
}
