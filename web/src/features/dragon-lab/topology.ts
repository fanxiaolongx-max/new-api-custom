import type { LabLinkID, LabNodeID } from './api'

/** Canvas units: cards, wires, labels and port dots share this coordinate space. */
export const CANVAS_WIDTH = 880
export const CANVAS_HEIGHT = 560

/**
 * M-LAG management plane: PC → EOR → SW1 + SW2, every iBMC cabled to both
 * management TORs. The business switch and OS sit on the bottom row. Cards are
 * small summaries; the selected device's consoles open in the side panel.
 */
export const LAB_NODES: {
  id: LabNodeID
  title: string
  subtitle: string
  kind: 'physical' | 'simulated'
  /** Card box in canvas units: x, y, width, height. */
  box: [number, number, number, number]
}[] = [
  {
    id: 'pc',
    title: 'Operations & installation PC',
    subtitle: 'win7 · .bat / .ps1',
    kind: 'physical',
    box: [0, 246, 150, 68],
  },
  {
    id: 'eor',
    title: 'EOR · aggregation switch',
    subtitle: 'eNSP · S5700 · pass-through',
    kind: 'physical',
    box: [210, 246, 130, 68],
  },
  {
    id: 'sw1',
    title: 'SW1 · management switch',
    subtitle: 'eNSP · S5700-LSW1 · VRP',
    kind: 'physical',
    box: [420, 98, 150, 68],
  },
  {
    id: 'swm2',
    title: 'SW2 · management switch',
    subtitle: 'eNSP · S5700 · M-LAG peer',
    kind: 'physical',
    box: [420, 298, 150, 68],
  },
  {
    id: 'ibmc',
    title: 'iBMC · management plane',
    subtitle: '{{name}} · SSH simulator → SOL → OS',
    kind: 'simulated',
    box: [690, 198, 190, 68],
  },
  {
    id: 'sw2',
    title: 'SW3 · business switch',
    subtitle: 'eNSP · S5700 · LACP',
    kind: 'physical',
    box: [420, 466, 150, 68],
  },
  {
    id: 'os',
    title: 'TaiShan OS · openEuler',
    subtitle: '{{name}} · Bond4 · 2 × 10G target',
    kind: 'physical',
    box: [690, 466, 190, 68],
  },
]
export const LAB_LINKS: {
  id: LabLinkID
  /** The cards the wire connects, source first (link ids predate the EOR). */
  between: [LabNodeID, LabNodeID]
  title: string
  kind: 'management' | 'business' | 'sol'
  path: string
  /** Wire endpoints (source, target) in canvas units, where port status dots sit. */
  ends: [[number, number], [number, number]]
  x: number
  y: number
}[] = [
  {
    id: 'pc-eor',
    between: ['pc', 'eor'],
    ends: [
      [150, 280],
      [210, 280],
    ],
    title: 'Management access',
    kind: 'management',
    path: 'M150 280 H210',
    x: 180,
    y: 226,
  },
  {
    id: 'pc-sw1',
    between: ['eor', 'sw1'],
    ends: [
      [340, 270],
      [420, 132],
    ],
    title: 'Uplink to SW1',
    kind: 'management',
    path: 'M340 270 H380 V132 H420',
    x: 380,
    y: 196,
  },
  {
    id: 'pc-swm2',
    between: ['eor', 'swm2'],
    ends: [
      [340, 290],
      [420, 332],
    ],
    title: 'Uplink to SW2',
    kind: 'management',
    path: 'M340 290 H380 V332 H420',
    x: 380,
    y: 322,
  },
  {
    id: 'sw1-ibmc',
    between: ['sw1', 'ibmc'],
    ends: [
      [570, 132],
      [690, 222],
    ],
    title: 'Access VLAN',
    kind: 'management',
    path: 'M570 132 H630 V222 H690',
    x: 630,
    y: 160,
  },
  {
    id: 'swm2-ibmc',
    between: ['swm2', 'ibmc'],
    ends: [
      [570, 332],
      [690, 242],
    ],
    title: 'SW2 Access VLAN',
    kind: 'management',
    path: 'M570 332 H630 V242 H690',
    x: 630,
    y: 304,
  },
  {
    id: 'pc-sw2',
    between: ['pc', 'sw2'],
    ends: [
      [75, 314],
      [420, 500],
    ],
    title: 'Installation network',
    kind: 'business',
    path: 'M75 314 V500 H420',
    x: 250,
    y: 500,
  },
  {
    id: 'sw2-os-a',
    between: ['sw2', 'os'],
    ends: [
      [570, 488],
      [690, 488],
    ],
    title: 'LACP member A',
    kind: 'business',
    path: 'M570 488 H690',
    x: 630,
    y: 470,
  },
  {
    id: 'sw2-os-b',
    between: ['sw2', 'os'],
    ends: [
      [570, 512],
      [690, 512],
    ],
    title: 'LACP member B',
    kind: 'business',
    path: 'M570 512 H690',
    x: 630,
    y: 532,
  },
  {
    id: 'ibmc-os',
    between: ['ibmc', 'os'],
    ends: [
      [785, 266],
      [785, 466],
    ],
    title: 'Serial over LAN',
    kind: 'sol',
    path: 'M785 266 V466',
    x: 785,
    y: 366,
  },
]
export const STATE_KEYS: Record<string, string> = {
  running: 'Running',
  paused: 'Paused',
  saved: 'Saved',
  powered_off: 'Powered off',
  aborted: 'Aborted',
  error: 'Error',
}
