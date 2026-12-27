import { useTranslation } from 'react-i18next'

import type { LabNodeConfig } from '../api'
import { labNodeStatus, NODE_ICONS } from '../node-status'
import { CANVAS_HEIGHT, CANVAS_WIDTH, type LAB_NODES } from '../topology'

/** A device on the topology: name, address and state. Selecting it opens its consoles in the side panel. */
export function LabNodeCard(props: {
  definition: (typeof LAB_NODES)[number]
  config?: LabNodeConfig
  vmState?: string
  instanceName?: string
  authorized: boolean
  paused: boolean
  serialReady: boolean
  executing: boolean
  selected: boolean
  onSelect: () => void
}) {
  const { t } = useTranslation()
  const node = props.definition
  const Icon = NODE_ICONS[node.id]
  const status = labNodeStatus(t, {
    authorized: props.authorized,
    paused: props.paused,
    vmState: props.vmState,
    config: props.config,
    serialReady: props.serialReady,
  })
  let tone = 'idle'
  if (status.running || status.bound) tone = 'up'
  if (props.vmState && !['running', 'unknown'].includes(props.vmState)) {
    tone = 'stopped'
  }
  const address = props.authorized
    ? props.config?.address || t('Not configured')
    : t('Addresses visible after sign-in')
  return (
    <button
      type='button'
      className={`lab-node-card lab-node-card-${node.id}`}
      style={{
        left: `${(node.box[0] / CANVAS_WIDTH) * 100}%`,
        top: `${(node.box[1] / CANVAS_HEIGHT) * 100}%`,
        width: `${(node.box[2] / CANVAS_WIDTH) * 100}%`,
        minHeight: `${(node.box[3] / CANVAS_HEIGHT) * 100}%`,
      }}
      aria-pressed={props.selected}
      data-executing={props.executing || undefined}
      title={`${t(node.title)} · ${status.label}`}
      onClick={props.onSelect}
    >
      <span className={`lab-device-icon lab-device-icon-${node.id}`}>
        <Icon size={15} aria-hidden />
      </span>
      <span className='lab-node-card-text'>
        <strong>
          <i className={`lab-state-dot is-${tone}`} aria-hidden />
          {t(node.title)}
        </strong>
        <span className='lab-mono'>{address}</span>
        {props.instanceName && <small>{props.instanceName}</small>}
      </span>
      <span className='sr-only'>{status.label}</span>
    </button>
  )
}
