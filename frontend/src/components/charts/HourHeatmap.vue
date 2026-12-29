<template>
  <div class="hours" @pointerleave="hover = null">
    <div class="grid">
      <template v-for="(row, weekday) in values" :key="weekday">
        <div class="day small muted">{{ weekdays[weekday] }}</div>
        <div v-for="(count, hour) in row" :key="hour" class="cell" :class="['l' + heatLevel(count, max, true), { on: isOn(weekday, hour) }]"
          tabindex="0" :aria-label="`${weekdaysFull[weekday]}, ${pad(hour)}:00: ${playsLabel(count)}`"
          @pointerenter="show($event, weekday, hour)" @focus="show($event, weekday, hour)" @blur="hover = null" />
      </template>
      <div />
      <div v-for="hour in 24" :key="'h' + hour" class="hour small muted">
        {{ (hour - 1) % 3 === 0 ? pad(hour - 1) : '' }}
      </div>
    </div>

    <ChartTooltip :visible="!!hover" :x="hover?.x || 0" :y="hover?.y || 0" :width="hover?.width || 0"
      :title="hover?.title" :rows="hover ? [{ value: playsLabel(hover.count), name: hover.share }] : []" />
  </div>
</template>

<script setup>
import { computed, ref } from 'vue'
import ChartTooltip from './ChartTooltip.vue'
import { heatLevel } from './useWidth'
import { playsLabel, weekdays, weekdaysFull } from '../../format'

const props = defineProps({
  // [weekday (0 - monday)][hour]
  values: { type: Array, required: true },
})

const hover = ref(null)

const max = computed(() => Math.max(1, ...props.values.flat()))
const total = computed(() => props.values.flat().reduce((sum, value) => sum + value, 0))

const pad = (value) => String(value).padStart(2, '0')
const isOn = (weekday, hour) => hover.value?.weekday === weekday && hover.value?.hour === hour

function show(event, weekday, hour) {
  const cell = event.target.getBoundingClientRect()
  const box = event.target.closest('.hours').getBoundingClientRect()
  const count = props.values[weekday][hour]
  const share = total.value ? ((count / total.value) * 100).toFixed(1).replace('.', ',') + '% от всех' : ''
  const day = weekdaysFull[weekday]

  hover.value = {
    weekday,
    hour,
    count,
    share,
    title: `${day.charAt(0).toUpperCase() + day.slice(1)}, ${pad(hour)}:00–${pad(hour)}:59`,
    x: cell.left - box.left + cell.width / 2,
    y: cell.top - box.top,
    width: box.width,
  }
}
</script>

<style scoped>
.hours {
  position: relative;
}

.grid {
  display: grid;
  grid-template-columns: 26px repeat(24, minmax(0, 1fr));
  gap: 3px;
}

.day {
  align-self: center;
}

.cell {
  aspect-ratio: 1;
  max-height: 26px;
  border-radius: 3px;
  outline: none;
  transition: box-shadow 0.12s;
}

.cell.on {
  box-shadow: 0 0 0 2px var(--text);
}

.hour {
  text-align: left;
  margin-top: 2px;
  font-size: 11px;
}

.l0 {
  background: var(--heat-0);
}
.l1 {
  background: var(--heat-1);
}
.l2 {
  background: var(--heat-2);
}
.l3 {
  background: var(--heat-3);
}
.l4 {
  background: var(--heat-4);
}
.l5 {
  background: var(--heat-5);
}
</style>
