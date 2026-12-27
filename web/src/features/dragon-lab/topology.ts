import type { LabLinkID, LabNodeID } from './api'

/** Canvas units: cards, wires, labels and port dots share this coordinate space. */
export const CANVAS_WIDTH = 1000
export const CANVAS_HEIGHT = 340

/**
 * M-LAG management plane: PC → EOR → SW1 + SW2, every iBMC cabled to both
 * management TORs. The business switch and OS sit on the bottom row. The
 * canvas is wide and short so the selected device's console below it gets
 * most of the screen height.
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
    box: [0, 140, 150, 60],
  },
  {
    id: 'eor',
    title: 'EOR · aggregation switch',
    subtitle: 'eNSP · S5700 · pass-through',
    kind: 'physical',
    box: [230, 140, 150, 60],
  },
  {
    id: 'sw1',
    title: 'SW1 · management switch',
    subtitle: 'eNSP · S5700-LSW1 · VRP',
    kind: 'physical',
    box: [470, 10, 170, 60],
  },
  {
    id: 'swm2',
    title: 'SW2 · management switch',
    subtitle: 'eNSP · S5700 · M-LAG peer',
    kind: 'physical',
    box: [470, 140, 170, 60],
  },
  {
    id: 'ibmc',
    title: 'iBMC · management plane',
    subtitle: '{{name}} · SSH simulator → SOL → OS',
    kind: 'simulated',
    box: [790, 10, 210, 60],
  },
  {
    id: 'sw2',
    title: 'SW3 · business switch',
    subtitle: 'eNSP · S5700 · LACP',
    kind: 'physical',
    box: [470, 270, 170, 60],
  },
  {
    id: 'os',
    title: 'TaiShan OS · openEuler',
    subtitle: '{{name}} · Bond4 · 2 × 10G target',
    kind: 'physical',
    box: [790, 270, 210, 60],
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
      [150, 170],
      [230, 170],
    ],
    title: 'Management access',
    kind: 'management',
    path: 'M150 170 H230',
    x: 190,
    y: 150,
  },
  {
    id: 'pc-sw1',
    between: ['eor', 'sw1'],
    ends: [
      [380, 160],
      [470, 40],
    ],
    title: 'Uplink to SW1',
    kind: 'management',
    path: 'M380 160 H425 V40 H470',
    x: 425,
    y: 100,
  },
  {
    id: 'pc-swm2',
    between: ['eor', 'swm2'],
    ends: [
      [380, 180],
      [470, 180],
    ],
    title: 'Uplink to SW2',
    kind: 'management',
    path: 'M380 180 H470',
    x: 425,
    y: 198,
  },
  {
    id: 'sw1-ibmc',
    between: ['sw1', 'ibmc'],
    ends: [
      [640, 40],
      [790, 40],
    ],
    title: 'Access VLAN',
    kind: 'management',
    path: 'M640 40 H790',
    x: 715,
    y: 22,
  },
  {
    id: 'swm2-ibmc',
    between: ['swm2', 'ibmc'],
    ends: [
      [640, 170],
      [850, 70],
    ],
    title: 'SW2 Access VLAN',
    kind: 'management',
    path: 'M640 170 H850 V70',
    x: 745,
    y: 170,
  },
  {
    id: 'pc-sw2',
    between: ['pc', 'sw2'],
    ends: [
      [75, 200],
      [470, 300],
    ],
    title: 'Installation network',
    kind: 'business',
    path: 'M75 200 V300 H470',
    x: 270,
    y: 300,
  },
  {
    id: 'sw2-os-a',
    between: ['sw2', 'os'],
    ends: [
      [640, 290],
      [790, 290],
    ],
    title: 'LACP member A',
    kind: 'business',
    path: 'M640 290 H790',
    x: 715,
    y: 272,
  },
  {
    id: 'sw2-os-b',
    between: ['sw2', 'os'],
    ends: [
      [640, 310],
      [790, 310],
    ],
    title: 'LACP member B',
    kind: 'business',
    path: 'M640 310 H790',
    x: 715,
    y: 328,
  },
  {
    id: 'ibmc-os',
    between: ['ibmc', 'os'],
    ends: [
      [940, 70],
      [940, 270],
    ],
    title: 'Serial over LAN',
    kind: 'sol',
    path: 'M940 70 V270',
    x: 940,
    y: 170,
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
