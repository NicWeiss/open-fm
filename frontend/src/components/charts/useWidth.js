import { onBeforeUnmount, onMounted, ref } from 'vue'

// the width of the element, follows its resizes
export function useWidth(element) {
  const width = ref(0)
  let observer = null

  onMounted(() => {
    width.value = element.value?.clientWidth || 0
    observer = new ResizeObserver(([entry]) => {
      width.value = Math.floor(entry.contentRect.width)
    })
    if (element.value) observer.observe(element.value)
  })

  onBeforeUnmount(() => observer?.disconnect())

  return width
}

// 5 levels of the sequential ramp; 0 - no plays. The square root spreads
// the usual days over the levels: a few record days do not wash them out.
export function heatLevel(value, max, linear = false) {
  if (!value) return 0
  const share = linear ? value / max : Math.sqrt(value / max)
  return Math.min(5, Math.max(1, Math.ceil(share * 5)))
}

// "round" scale end and step for the axis: 0, step, 2*step...
export function niceScale(max, ticks = 4) {
  if (max <= 0) return { max: 1, step: 1 }

  const raw = max / ticks
  const power = 10 ** Math.floor(Math.log10(raw))
  const step = [1, 2, 2.5, 5, 10].map((m) => m * power).find((s) => s >= raw && (s >= 1 || power < 1)) || power * 10
  const rounded = Math.max(1, step % 1 === 0 ? step : Math.ceil(step))

  return { max: Math.ceil(max / rounded) * rounded, step: rounded }
}
