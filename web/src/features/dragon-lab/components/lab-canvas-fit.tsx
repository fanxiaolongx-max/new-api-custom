import { useLayoutEffect, useRef, useState } from 'react'

import { CANVAS_HEIGHT, CANVAS_WIDTH } from '../topology'

// The topology is drawn at its design size and scaled as one picture, so
// cards, labels and wires keep their proportions in any row height.
export function LabCanvasFit(props: { children: React.ReactNode }) {
  const shell = useRef<HTMLDivElement>(null)
  const [scale, setScale] = useState(1)
  useLayoutEffect(() => {
    const element = shell.current
    if (!element) return
    const measure = () => {
      const width = element.clientWidth
      const height = element.clientHeight
      if (width <= 0 || height <= 0) return
      const next = Math.min(width / CANVAS_WIDTH, height / CANVAS_HEIGHT, 1.4)
      setScale((previous) =>
        Math.abs(previous - next) < 0.005 ? previous : next
      )
    }
    measure()
    const observer = new ResizeObserver(measure)
    observer.observe(element)
    return () => observer.disconnect()
  }, [])
  return (
    <div className='lab-topology-shell' ref={shell}>
      <div
        className='lab-canvas-frame'
        style={{ width: CANVAS_WIDTH * scale, height: CANVAS_HEIGHT * scale }}
      >
        <div
          className='lab-canvas'
          style={{
            width: CANVAS_WIDTH,
            height: CANVAS_HEIGHT,
            transform: `scale(${scale})`,
          }}
        >
          {props.children}
        </div>
      </div>
    </div>
  )
}
