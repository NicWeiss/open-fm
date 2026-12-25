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
            <div class="section-title"><h2>По дням</h2></div>
            <div class="legend small">
              <span><i class="dot current" /> эта неделя</span>
              <span><i class="dot previous" /> прошлая</span>
            </div>
            <div class="days">
              <div v-for="day in report.days" :key="day.date" class="day"
                :title="`${weekdaysFull[day.weekday]}, ${shortDate(day.date)}: ${playsLabel(day.scrobbles)} (неделей ранее ${day.prev_scrobbles})`">
                <div class="bars">
                  <div class="bar previous" :style="{ height: pct(day.prev_scrobbles, dayMax) }" />
                  <div class="bar current" :class="{ best: report.busiest_day?.date === day.date }"
                    :style="{ height: pct(day.scrobbles, dayMax) }">
                    <span v-if="day.scrobbles">{{ day.scrobbles }}</span>
                  </div>
                </div>
                <div class="label">{{ weekdays[day.weekday] }}</div>
              </div>
            </div>
            <p v-if="report.busiest_day" class="note">
              Самый активный день — <b>{{ weekdaysFull[report.busiest_day.weekday] }}</b>,
              {{ playsLabel(report.busiest_day.scrobbles) }} ({{ duration(report.busiest_day.seconds) }}).
            </p>
          </section>

          <section class="card">
            <div class="section-title"><h2>Время суток</h2></div>
            <div class="hours">
              <div v-for="(count, hour) in report.hours" :key="hour" class="hour"
                :title="`${pad(hour)}:00–${pad(hour)}:59: ${playsLabel(count)}`">
                <div class="hour-bar" :class="{ best: hour === peakHour }" :style="{ height: pct(count, hourMax) }" />
              </div>
            </div>
            <div class="hour-labels small muted">
              <span>00</span><span>06</span><span>12</span><span>18</span><span>23</span>
            </div>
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

const dayMax = computed(() => Math.max(1, ...report.value.days.flatMap((d) => [d.scrobbles, d.prev_scrobbles])))
const hourMax = computed(() => Math.max(1, ...report.value.hours))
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

const pct = (value, max) => (value ? Math.max(2, (value / max) * 100) : 0) + '%'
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
  margin: -6px 0 10px;
}

.dot {
  display: inline-block;
  width: 10px;
  height: 10px;
  border-radius: 3px;
  margin-right: 4px;
  vertical-align: -1px;
}

.dot.current,
.bar.current {
  background: var(--primary);
}

.dot.previous,
.bar.previous {
  background: var(--primary-soft);
}

.days {
  display: grid;
  grid-template-columns: repeat(7, 1fr);
  gap: 10px;
  height: 190px;
}

.day {
  display: flex;
  flex-direction: column;
}

.bars {
  flex: 1;
  display: flex;
  align-items: flex-end;
  justify-content: center;
  gap: 3px;
  border-bottom: 1px solid var(--line);
}

.bar {
  width: 42%;
  max-width: 26px;
  border-radius: 5px 5px 0 0;
  position: relative;
  transition: height 0.3s;
}

.bar.current.best {
  background: var(--primary-dark);
}

.bar span {
  position: absolute;
  top: -18px;
  left: 50%;
  transform: translateX(-50%);
  font-size: 11px;
  color: var(--text-soft);
}

.label {
  margin-top: 6px;
  text-align: center;
  font-size: 12px;
  color: var(--muted);
}

.hours {
  display: grid;
  grid-template-columns: repeat(24, 1fr);
  gap: 3px;
  height: 168px;
  align-items: end;
  border-bottom: 1px solid var(--line);
}

.hour {
  height: 100%;
  display: flex;
  align-items: flex-end;
}

.hour-bar {
  width: 100%;
  border-radius: 3px 3px 0 0;
  background: var(--band);
}

.hour-bar.best {
  background: var(--primary);
}

.hour-labels {
  display: flex;
  justify-content: space-between;
  margin-top: 6px;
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
