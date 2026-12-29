<template>
  <div class="page">
    <div class="head">
      <div>
        <h1>Отчёт за неделю</h1>
        <div v-if="report" class="range">
          {{ rangeTitle }}
          <span v-if="!report.is_complete" class="badge">неделя ещё идёт</span>
        </div>
      </div>
      <div v-if="report" class="nav">
        <button class="btn btn-ghost btn-small" @click="go(report.prev_week)">
          <Icon name="left" :size="16" /> Предыдущая
        </button>
        <button class="btn btn-ghost btn-small" :disabled="!report.next_week" @click="go(report.next_week)">
          Следующая <Icon name="right" :size="16" />
        </button>
      </div>
    </div>

    <div v-if="!report && !error" class="spinner" />
    <div v-if="error" class="alert alert-error">{{ error }}</div>

    <template v-if="report">
      <div v-if="!report.current.scrobbles" class="card empty">
        За эту неделю прослушиваний нет.
      </div>

      <template v-else>
        <div class="kpis">
          <div v-for="kpi in kpis" :key="kpi.title" class="card kpi">
            <div class="kpi-title">{{ kpi.title }}</div>
            <div class="kpi-value">{{ kpi.value }}</div>
            <div v-if="kpi.delta !== undefined" class="kpi-delta" :class="deltaClass(kpi.delta)">
              <template v-if="kpi.delta === null">новое</template>
              <template v-else>
                <Icon v-if="kpi.delta" :name="kpi.delta > 0 ? 'up' : 'down'" :size="13" />
                {{ kpi.delta > 0 ? '+' : '' }}{{ kpi.delta }}%
              </template>
              <span class="muted">к прошлой неделе</span>
            </div>
            <div v-else-if="kpi.note" class="kpi-delta muted">{{ kpi.note }}</div>
          </div>
        </div>

        <div class="charts">
          <section class="card">
            <div class="section-title">
              <h2>По дням</h2>
              <div class="legend small">
                <span><i class="dot current" /> эта неделя</span>
                <span><i class="dot previous" /> прошлая</span>
              </div>
            </div>
            <BarChart :labels="dayLabels" :series="daySeries" :highlight="busiestIndex" :height="210" value-labels
              clickable hint="нажмите, чтобы открыть историю дня" aria-label="Прослушивания по дням"
              :tooltip="dayTooltip" @select="openDay" />
            <p v-if="report.busiest_day" class="note">
              Самый активный день — <b>{{ weekdaysFull[report.busiest_day.weekday] }}</b>,
              {{ playsLabel(report.busiest_day.scrobbles) }} ({{ duration(report.busiest_day.seconds) }}).
            </p>
          </section>

          <section class="card">
            <div class="section-title"><h2>Время суток</h2></div>
            <BarChart :labels="hourLabels" :series="hourSeries" :highlight="peakHour" :height="210" :label-every="3"
              aria-label="Прослушивания по часам" :tooltip="hourTooltip" />
            <p class="note">
              Чаще всего вы слушали музыку <b>{{ dayPart }}</b>, пик — в {{ pad(peakHour) }}:00.
              <span class="muted">Часовой пояс: {{ report.timezone }}</span>
            </p>
          </section>
        </div>

        <div class="tops">
          <section class="card">
            <div class="section-title"><h2>Исполнители</h2></div>
            <RankList :items="report.top_artists" kind="artists" compact />
          </section>
          <section class="card">
            <div class="section-title"><h2>Композиции</h2></div>
            <RankList :items="report.top_tracks" kind="tracks" compact />
          </section>
        </div>

        <section class="card block">
          <div class="section-title"><h2>Альбомы</h2></div>
          <AlbumGrid :items="report.top_albums.slice(0, 12)" />
        </section>

        <section class="card block">
          <div class="section-title">
            <h2>Новые исполнители</h2>
            <span class="muted small">впервые прослушаны на этой неделе</span>
          </div>
          <div v-if="report.new_artists.length" class="chips">
            <span v-for="artist in report.new_artists" :key="artist.id" class="chip">
              <Cover :src="artist.image_url" :name="artist.name" :size="26" round />
              {{ artist.name }}
              <b>{{ artist.count }}</b>
            </span>
            <span v-if="report.new_artists_count > report.new_artists.length" class="muted small more">
              и ещё {{ report.new_artists_count - report.new_artists.length }}
            </span>
          </div>
          <div v-else class="empty">На этой неделе — только знакомые исполнители.</div>
        </section>
      </template>
    </template>
  </div>
</template>

<script setup>
import { computed, ref, watch } from 'vue'
import { useRoute, useRouter } from 'vue-router'
import Icon from '../components/Icon.vue'
import Cover from '../components/Cover.vue'
import RankList from '../components/RankList.vue'
import AlbumGrid from '../components/AlbumGrid.vue'
import BarChart from '../components/charts/BarChart.vue'
import { api } from '../api'
import { delta, duration, number, playsLabel, shortDate, weekdays, weekdaysFull } from '../format'

const route = useRoute()
const router = useRouter()

const report = ref(null)
const error = ref('')

async function load() {
  error.value = ''
  try {
    const week = route.query.week ? `?week=${encodeURIComponent(route.query.week)}` : ''
    report.value = await api.get('/stats/weekly' + week)
  } catch (e) {
    error.value = e.message
  }
}

watch(() => route.query.week, load, { immediate: true })

function go(week) {
  if (week) router.push({ query: { week } })
}

const rangeTitle = computed(() => {
  const { week_start: start, week_end: end } = report.value
  const sameYear = start.slice(0, 4) === end.slice(0, 4)
  return `${shortDate(start, !sameYear)} — ${shortDate(end, true)}`
})

const kpis = computed(() => {
  const { current, previous, avg_per_day: avg } = report.value
  return [
    { title: 'Прослушивания', value: number(current.scrobbles), delta: delta(current.scrobbles, previous.scrobbles) },
    { title: 'Время прослушивания', value: duration(current.seconds), delta: delta(current.seconds, previous.seconds) },
    { title: 'Исполнители', value: number(current.artists), delta: delta(current.artists, previous.artists) },
    { title: 'Альбомы', value: number(current.albums), delta: delta(current.albums, previous.albums) },
    { title: 'Композиции', value: number(current.tracks), delta: delta(current.tracks, previous.tracks) },
    { title: 'Новые исполнители', value: number(report.value.new_artists_count), note: `в среднем ${avg.toFixed(1).replace('.', ',')} прослушиваний в день` },
  ]
})

const deltaClass = (value) => (value === null || value > 0 ? 'up' : value < 0 ? 'down' : '')

const dayLabels = weekdays
const daySeries = computed(() => [
  { name: 'эта неделя', values: report.value.days.map((d) => d.scrobbles), tone: 'primary' },
  { name: 'прошлая', values: report.value.days.map((d) => d.prev_scrobbles), tone: 'soft' },
])
const busiestIndex = computed(() => report.value.days.findIndex((d) => d.date === report.value.busiest_day?.date))

function dayTooltip(i) {
  const day = report.value.days[i]
  const rows = [
    { value: number(day.scrobbles), name: 'эта неделя', color: 'var(--primary)' },
    { value: number(day.prev_scrobbles), name: 'неделей ранее', color: 'var(--primary-soft)' },
  ]
  if (day.seconds) rows.push({ value: duration(day.seconds), name: 'музыки' })
  const title = weekdaysFull[day.weekday]
  return { title: `${title.charAt(0).toUpperCase() + title.slice(1)}, ${shortDate(day.date)}`, rows }
}

function openDay(i) {
  const { date } = report.value.days[i]
  router.push({ path: '/history', query: { from: date, to: date } })
}

const hourLabels = Array.from({ length: 24 }, (_, hour) => String(hour).padStart(2, '0'))
const hourSeries = computed(() => [{ name: 'прослушивания', values: report.value.hours, tone: 'primary' }])

function hourTooltip(hour) {
  const count = report.value.hours[hour]
  const total = report.value.current.scrobbles
  const share = total ? Math.round((count / total) * 100) + '% недели' : ''
  return { title: `${pad(hour)}:00–${pad(hour)}:59`, rows: [{ value: playsLabel(count), name: share }] }
}
const peakHour = computed(() => report.value.hours.indexOf(Math.max(...report.value.hours)))

const dayPart = computed(() => {
  const parts = [
    ['ночью', [0, 1, 2, 3, 4, 5]],
    ['утром', [6, 7, 8, 9, 10, 11]],
    ['днём', [12, 13, 14, 15, 16, 17]],
    ['вечером', [18, 19, 20, 21, 22, 23]],
  ]
  const sums = parts.map(([name, hours]) => [name, hours.reduce((sum, h) => sum + report.value.hours[h], 0)])
  return sums.sort((a, b) => b[1] - a[1])[0][0]
})

const pad = (value) => String(value).padStart(2, '0')
</script>

<style scoped>
.head {
  display: flex;
  justify-content: space-between;
  align-items: flex-end;
  flex-wrap: wrap;
  gap: 14px;
  margin-bottom: 20px;
}

.range {
  margin-top: 4px;
  color: var(--text-soft);
  font-size: 16px;
}

.badge {
  margin-left: 8px;
  padding: 2px 10px;
  border-radius: 12px;
  background: var(--primary-faint);
  color: var(--primary);
  font-size: 12px;
  font-weight: 500;
}

.nav {
  display: flex;
  gap: 8px;
}

.kpis {
  display: grid;
  grid-template-columns: repeat(6, minmax(0, 1fr));
  gap: 14px;
}

.kpi {
  padding: 16px 18px;
}

.kpi-title {
  font-size: 12px;
  color: var(--muted);
  text-transform: uppercase;
  letter-spacing: 0.5px;
}

.kpi-value {
  margin-top: 4px;
  font-size: 24px;
  font-weight: 600;
  white-space: nowrap;
}

.kpi-delta {
  margin-top: 4px;
  font-size: 12px;
  display: flex;
  align-items: center;
  flex-wrap: wrap;
  gap: 4px;
}

.kpi-delta.up {
  color: var(--ok);
}

.kpi-delta.down {
  color: var(--danger);
}

.charts,
.tops {
  display: grid;
  grid-template-columns: 1fr 1fr;
  gap: 20px;
  margin-top: 20px;
}

.block {
  margin-top: 20px;
}

.legend {
  display: flex;
  gap: 16px;
  color: var(--muted);
}

.dot {
  display: inline-block;
  width: 10px;
  height: 10px;
  border-radius: 3px;
  margin-right: 4px;
  vertical-align: -1px;
}

.dot.current {
  background: var(--primary);
}

.dot.previous {
  background: var(--primary-soft);
}

.section-title {
  flex-wrap: wrap;
  gap: 8px;
}

.note {
  margin: 14px 0 0;
  font-size: 14px;
  color: var(--text-soft);
}

.note .muted {
  display: block;
  font-size: 12px;
  margin-top: 2px;
}

.chips {
  display: flex;
  flex-wrap: wrap;
  gap: 8px;
  align-items: center;
}

.chip {
  display: inline-flex;
  align-items: center;
  gap: 8px;
  padding: 4px 12px 4px 4px;
  border-radius: 20px;
  background: #f5f2ee;
  font-size: 13px;
  font-weight: 500;
}

.chip b {
  color: var(--primary);
  font-weight: 600;
}

@media (max-width: 1100px) {
  .kpis {
    grid-template-columns: repeat(3, minmax(0, 1fr));
  }
}

@media (max-width: 560px) {
  .kpis {
    grid-template-columns: repeat(2, minmax(0, 1fr));
  }

  .kpi-value {
    font-size: 20px;
  }
}

@media (max-width: 900px) {
  .charts,
  .tops {
    grid-template-columns: 1fr;
  }
}
</style>
