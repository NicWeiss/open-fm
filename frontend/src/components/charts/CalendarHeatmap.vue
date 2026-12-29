<template>
  <div class="calendar">
    <div ref="box" class="scroll" @pointerleave="hover = null">
      <svg v-if="width" :width="svgWidth" :height="svgHeight" role="img" :aria-label="`Прослушивания по дням ${year} года`">
        <text v-for="month in monthLabels" :key="month.index" class="axis" :x="month.x" y="11">{{ month.name }}</text>
        <text v-for="row in [0, 2, 4]" :key="row" class="axis" x="0" :y="top + row * step + cell - 2">
          {{ weekdays[row] }}
        </text>

        <rect v-for="day in cells" :key="day.index" class="cell" :class="['l' + day.level, { future: day.future, on: hover?.index === day.index }]"
          :x="left + day.week * step" :y="top + day.weekday * step" :width="cell" :height="cell" rx="3"
          :tabindex="day.future ? -1 : 0" :aria-label="`${day.title}: ${playsLabel(day.count)}`"
          @pointerenter="!day.future && (hover = day)" @focus="hover = day" @blur="hover = null"
          @click="select(day)" @keydown.enter="select(day)" />
      </svg>

      <ChartTooltip :visible="!!hover" :x="hover ? left + hover.week * step + cell / 2 : 0"
        :y="hover ? pad + top + hover.weekday * step : 0" :width="svgWidth" :title="hover?.title"
        :rows="hover ? [{ value: playsLabel(hover.count), name: hover.seconds ? duration(hover.seconds) : '' }] : []"
        :hint="hover?.count ? 'нажмите, чтобы открыть историю' : ''" />
    </div>

    <div class="legend small muted">
      <span>меньше</span>
      <i v-for="level in 6" :key="level" class="swatch" :class="'l' + (level - 1)" />
      <span>больше</span>
    </div>
  </div>
</template>

<script setup>
import { computed, ref } from 'vue'
import ChartTooltip from './ChartTooltip.vue'
import { heatLevel, useWidth } from './useWidth'
import { duration, playsLabel, weekdays, weekdaysFull } from '../../format'

const props = defineProps({
  year: { type: Number, required: true },
  // plays of every day from the 1st of january
  days: { type: Array, required: true },
  seconds: { type: Array, default: () => [] },
  // the days after it are in the future (YYYY-MM-DD)
  today: { type: String, default: '' },
})

const emit = defineEmits(['select'])

const box = ref(null)
const width = useWidth(box)
const hover = ref(null)

const months = ['янв', 'фев', 'мар', 'апр', 'май', 'июн', 'июл', 'авг', 'сен', 'окт', 'ноя', 'дек']
const monthsGenitive = ['января', 'февраля', 'марта', 'апреля', 'мая', 'июня', 'июля', 'августа', 'сентября', 'октября', 'ноября', 'декабря']

const left = 24
// the room above the grid for the tooltip (see .scroll)
const pad = 64
const top = 18
const gap = 3

// the weekday of the 1st of january, 0 - monday
const firstWeekday = computed(() => (new Date(Date.UTC(props.year, 0, 1)).getUTCDay() + 6) % 7)
const weeks = computed(() => Math.ceil((props.days.length + firstWeekday.value) / 7))

// the cells fill the width, but stay between 9 and 18 px (a phone scrolls)
const cell = computed(() => Math.max(9, Math.min(18, Math.floor((width.value - left) / weeks.value) - gap)))
const step = computed(() => cell.value + gap)
const svgWidth = computed(() => left + weeks.value * step.value)
const svgHeight = computed(() => top + 7 * step.value)

const max = computed(() => Math.max(1, ...props.days))

const cells = computed(() =>
  props.days.map((count, index) => {
    const date = new Date(Date.UTC(props.year, 0, 1 + index))
    const key = date.toISOString().slice(0, 10)
    const weekday = (date.getUTCDay() + 6) % 7
    return {
      index,
      key,
      count,
      seconds: props.seconds[index] || 0,
      weekday,
      week: Math.floor((index + firstWeekday.value) / 7),
      level: heatLevel(count, max.value),
      future: props.today !== '' && key > props.today,
      title: `${date.getUTCDate()} ${monthsGenitive[date.getUTCMonth()]}, ${weekdaysFull[weekday]}`,
    }
  }),
)

const monthLabels = computed(() =>
  months.map((name, index) => {
    const dayOfYear = Math.round((Date.UTC(props.year, index, 1) - Date.UTC(props.year, 0, 1)) / 86400000)
    const week = Math.floor((dayOfYear + firstWeekday.value) / 7)
    // the label goes to the first full week of the month
    const x = left + (week + ((dayOfYear + firstWeekday.value) % 7 ? 1 : 0)) * step.value
    return { index, name, x }
  }),
)

function select(day) {
  if (day.count) emit('select', day.key)
}
</script>

<style scoped>
.scroll {
  position: relative;
  overflow-x: auto;
  overflow-y: visible;
  padding-top: 64px;
  margin-top: -64px;
}

svg {
  display: block;
}

.axis {
  fill: var(--muted);
  font-size: 11px;
}

.cell {
  cursor: pointer;
  transition: opacity 0.15s;
  outline: none;
}

.cell.future {
  fill: transparent;
  stroke: var(--grid);
  cursor: default;
}

.cell.on {
  stroke: var(--text);
  stroke-width: 2;
}

.l0 {
  fill: var(--heat-0);
  background: var(--heat-0);
}
.l1 {
  fill: var(--heat-1);
  background: var(--heat-1);
}
.l2 {
  fill: var(--heat-2);
  background: var(--heat-2);
}
.l3 {
  fill: var(--heat-3);
  background: var(--heat-3);
}
.l4 {
  fill: var(--heat-4);
  background: var(--heat-4);
}
.l5 {
  fill: var(--heat-5);
  background: var(--heat-5);
}

.legend {
  display: flex;
  justify-content: flex-end;
  align-items: center;
  gap: 4px;
  margin-top: 10px;
}

.legend span {
  margin: 0 4px;
}

.swatch {
  width: 12px;
  height: 12px;
  border-radius: 3px;
}
</style>
