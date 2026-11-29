import type { LabLinkID, LabNodeID } from './api'

/** Canvas units: cards, wires, labels and port dots share this coordinate space. */
export const CANVAS_WIDTH = 1440
export const CANVAS_HEIGHT = 1000

/**
 * M-LAG management plane: PC → EOR → SW1 + SW2, every iBMC cabled to both
 * management TORs. The business switch and OS sit on the bottom row.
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
    box: [0, 0, 330, 380],
  },
  {
    id: 'eor',
    title: 'EOR · aggregation switch',
    subtitle: 'eNSP · S5700 · pass-through',
    kind: 'physical',
    box: [450, 200, 190, 260],
  },
  {
    id: 'sw1',
    title: 'SW1 · management switch',
    subtitle: 'eNSP · S5700-LSW1 · VRP',
    kind: 'physical',
    box: [750, 0, 280, 290],
  },
  {
    id: 'swm2',
    title: 'SW2 · management switch',
    subtitle: 'eNSP · S5700 · M-LAG peer',
    kind: 'physical',
    box: [750, 350, 280, 290],
  },
  {
    id: 'ibmc',
    title: 'iBMC · management plane',
    subtitle: '{{name}} · SSH simulator → SOL → OS',
    kind: 'simulated',
    box: [1150, 0, 290, 300],
  },
  {
    id: 'sw2',
    title: 'SW3 · business switch',
    subtitle: 'eNSP · S5700 · LACP',
    kind: 'physical',
    box: [750, 720, 280, 280],
  },
  {
    id: 'os',
    title: 'TaiShan OS · openEuler',
    subtitle: '{{name}} · Bond4 · 2 × 10G target',
    kind: 'physical',
    box: [1150, 700, 290, 300],
  },
]
/** The workbench panel below the PC card, in canvas units. */
export const READINESS_BOX: [number, number, number, number] = [
  0, 420, 390, 580,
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
      [330, 230],
      [450, 230],
    ],
    title: 'Management access',
    kind: 'management',
    path: 'M330 230 H450',
    x: 390,
    y: 230,
  },
  {
    id: 'pc-sw1',
    between: ['eor', 'sw1'],
    ends: [
      [640, 280],
      [750, 145],
    ],
    title: 'Uplink to SW1',
    kind: 'management',
    path: 'M640 280 H695 V145 H750',
    x: 695,
    y: 195,
  },
  {
    id: 'pc-swm2',
    between: ['eor', 'swm2'],
    ends: [
      [640, 380],
      [750, 495],
    ],
    title: 'Uplink to SW2',
    kind: 'management',
    path: 'M640 380 H695 V495 H750',
    x: 695,
    y: 450,
  },
  {
    id: 'sw1-ibmc',
    between: ['sw1', 'ibmc'],
    ends: [
      [1030, 145],
      [1150, 145],
    ],
    title: 'Access VLAN',
    kind: 'management',
    path: 'M1030 145 H1150',
    x: 1090,
    y: 145,
  },
  {
    id: 'swm2-ibmc',
    between: ['swm2', 'ibmc'],
    ends: [
      [1030, 495],
      [1150, 250],
    ],
    title: 'SW2 Access VLAN',
    kind: 'management',
    path: 'M1030 495 H1090 V250 H1150',
    x: 1090,
    y: 400,
  },
  {
    id: 'pc-sw2',
    between: ['pc', 'sw2'],
    ends: [
      [330, 345],
      [750, 860],
    ],
    title: 'Installation network',
    kind: 'business',
    path: 'M330 345 H410 V860 H750',
    x: 580,
    y: 860,
  },
  {
    id: 'sw2-os-a',
    between: ['sw2', 'os'],
    ends: [
      [1030, 830],
      [1150, 830],
    ],
    title: 'LACP member A',
    kind: 'business',
    path: 'M1030 830 H1150',
    x: 1090,
    y: 830,
  },
  {
    id: 'sw2-os-b',
    between: ['sw2', 'os'],
    ends: [
      [1030, 920],
      [1150, 920],
    ],
    title: 'LACP member B',
    kind: 'business',
    path: 'M1030 920 H1150',
    x: 1090,
    y: 920,
  },
  {
    id: 'ibmc-os',
    between: ['ibmc', 'os'],
    ends: [
      [1295, 300],
      [1295, 700],
    ],
    title: 'Serial over LAN',
    kind: 'sol',
    path: 'M1295 300 V700',
    x: 1295,
    y: 500,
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
