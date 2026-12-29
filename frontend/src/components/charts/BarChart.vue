<template>
  <div ref="box" class="chart" :style="{ height: height + 'px' }" @pointerleave="hover = -1">
    <svg v-if="width" :width="width" :height="height" role="img" :aria-label="ariaLabel">
      <!-- grid and the axis -->
      <g class="grid">
        <g v-for="tick in ticks" :key="tick">
          <line :x1="padLeft" :x2="width" :y1="y(tick)" :y2="y(tick)" />
          <text :x="padLeft - 8" :y="y(tick) + 4" text-anchor="end">{{ short(tick) }}</text>
        </g>
      </g>

      <!-- the band under the pointer -->
      <rect v-if="hover >= 0" class="band" :x="bandX(hover) + 1" :y="padTop - 6" :width="band - 2"
        :height="plotHeight + 6" rx="6" />

      <g v-for="(_, i) in labels" :key="i" class="group" :class="{ dim: hover >= 0 && hover !== i }">
        <path v-for="(s, si) in series" :key="s.name" class="bar"
          :class="[s.tone || 'primary', { best: si === mainIndex && i === highlight }]"
          :d="barPath(i, si)" :style="{ animationDelay: i * 25 + 'ms' }" />
        <text v-if="valueLabels && main[i] && barWidth >= 14" class="value" :x="barX(i, mainIndex) + barWidth / 2"
          :y="y(main[i]) - 6" text-anchor="middle">{{ short(main[i]) }}</text>
      </g>

      <text v-for="(label, i) in labels" v-show="i % every === 0 || i === hover" :key="'l' + i" class="label"
        :class="{ on: i === hover }" :x="bandX(i) + band / 2" :y="height - 6" text-anchor="middle">{{ label }}</text>

      <!-- hit areas: the whole band, bigger than the bars -->
      <rect v-for="(_, i) in labels" :key="'h' + i" class="hit" :class="{ clickable }" :x="bandX(i)" :y="0"
        :width="band" :height="height" tabindex="0" :aria-label="aria(i)" @pointerenter="hover = i"
        @focus="hover = i" @blur="hover = -1" @click="select(i)" @keydown.enter="select(i)" />
    </svg>

    <ChartTooltip :visible="hover >= 0" :x="bandX(hover) + band / 2" :y="tipY" :width="width"
      v-bind="hover >= 0 ? tooltip(hover) : {}" :hint="clickable && hover >= 0 ? hint : ''" />

    <table class="sr-only">
      <tbody>
        <tr v-for="(label, i) in labels" :key="i">
          <th>{{ label }}</th>
          <td v-for="s in series" :key="s.name">{{ s.name }}: {{ s.values[i] }}</td>
        </tr>
      </tbody>
    </table>
  </div>
</template>

<script setup>
import { computed, ref } from 'vue'
import ChartTooltip from './ChartTooltip.vue'
import { niceScale, useWidth } from './useWidth'
import { number } from '../../format'

const props = defineProps({
  labels: { type: Array, required: true },
  // [{ name, values, tone: 'primary' | 'soft' }], the first one is the main series
  series: { type: Array, required: true },
  height: { type: Number, default: 200 },
  highlight: { type: Number, default: -1 },
  labelEvery: { type: Number, default: 1 },
  valueLabels: { type: Boolean, default: false },
  clickable: { type: Boolean, default: false },
  hint: { type: String, default: 'нажмите, чтобы открыть' },
  ariaLabel: { type: String, default: '' },
  // i -> { title, rows: [{ name, value, color }] }
  tooltip: { type: Function, required: true },
})

const emit = defineEmits(['select'])

const box = ref(null)
const width = useWidth(box)
const hover = ref(-1)

const padLeft = 40
const padTop = 22
const padBottom = 26
const plotHeight = computed(() => props.height - padTop - padBottom)

const mainIndex = 0
const main = computed(() => props.series[mainIndex]?.values || [])

const scale = computed(() => niceScale(Math.max(1, ...props.series.flatMap((s) => s.values))))
const ticks = computed(() => {
  const list = []
  for (let tick = 0; tick <= scale.value.max; tick += scale.value.step) list.push(tick)
  return list
})

const y = (value) => padTop + plotHeight.value * (1 - value / scale.value.max)

const band = computed(() => (width.value - padLeft) / Math.max(1, props.labels.length))
const bandX = (i) => padLeft + band.value * Math.max(0, i)

// on a narrow screen the labels are thinned out so that they do not overlap
const every = computed(() => Math.max(props.labelEvery, Math.ceil(30 / Math.max(1, band.value))))

// thin bars: at most 24px, 2px of the air between the bars of a group
const barWidth = computed(() => {
  const count = props.series.length
  return Math.max(2, Math.min(24, (band.value * 0.72 - 2 * (count - 1)) / count))
})

function barX(i, si) {
  const count = props.series.length
  const group = barWidth.value * count + 2 * (count - 1)
  return bandX(i) + (band.value - group) / 2 + si * (barWidth.value + 2)
}

// the rounded data end, the square base
function barPath(i, si) {
  const value = props.series[si].values[i] || 0
  if (!value) return ''

  const x = barX(i, si)
  const w = barWidth.value
  const base = padTop + plotHeight.value
  const top = Math.min(y(value), base - 2)
  const r = Math.min(4, w / 2, base - top)

  return `M${x},${base} V${top + r} Q${x},${top} ${x + r},${top} H${x + w - r} Q${x + w},${top} ${x + w},${top + r} V${base} Z`
}

const tipY = computed(() => {
  if (hover.value < 0) return 0
  const top = Math.max(...props.series.map((s) => s.values[hover.value] || 0))
  return Math.max(padTop, y(top)) - 4
})

const short = (value) => (value >= 10000 ? Math.round(value / 1000) + 'к' : number(value))

function aria(i) {
  return `${props.labels[i]}: ` + props.series.map((s) => `${s.name} ${s.values[i] || 0}`).join(', ')
}

function select(i) {
  if (props.clickable) emit('select', i)
}
</script>

<style scoped>
.chart {
  position: relative;
  width: 100%;
  user-select: none;
}

svg {
  display: block;
  overflow: visible;
}

.grid line {
  stroke: var(--grid);
  stroke-width: 1;
}

.grid text,
.label {
  fill: var(--muted);
  font-size: 11px;
}

.label.on {
  fill: var(--text);
  font-weight: 600;
}

.band {
  fill: var(--primary-faint);
}

.bar {
  transform-box: fill-box;
  transform-origin: bottom;
  animation: grow 0.5s cubic-bezier(0.2, 0.8, 0.3, 1) both;
  transition: opacity 0.15s;
}

.bar.primary {
  fill: var(--primary);
}

.bar.primary.best {
  fill: var(--primary-dark);
}

.bar.soft {
  fill: var(--primary-soft);
}

.group.dim .bar {
  opacity: 0.45;
}

.value {
  fill: var(--text-soft);
  font-size: 11px;
  font-weight: 500;
}

.hit {
  fill: transparent;
  outline: none;
}

.hit.clickable {
  cursor: pointer;
}

@keyframes grow {
  from {
    transform: scaleY(0);
  }
}

@media (prefers-reduced-motion: reduce) {
  .bar {
    animation: none;
  }
}
</style>
