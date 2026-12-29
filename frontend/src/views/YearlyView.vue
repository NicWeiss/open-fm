<template>
  <div class="page">
    <div class="head">
      <div>
        <h1>{{ report ? `Итоги ${report.year} года` : 'Итоги года' }}</h1>
        <div v-if="report" class="range">
          <template v-if="report.is_complete">1 января — 31 декабря {{ report.year }}</template>
          <template v-else>1 января — {{ shortDate(today) }}<span class="badge">год ещё идёт</span></template>
        </div>
      </div>
      <div v-if="report" class="nav">
        <button class="btn btn-ghost btn-small" :disabled="!report.prev_year" @click="go(report.prev_year)">
          <Icon name="left" :size="16" />
        </button>
        <div class="years">
          <button v-for="year in visibleYears" :key="year" class="year" :class="{ active: year === report.year }"
            @click="go(year)">
            {{ year }}
          </button>
        </div>
        <button class="btn btn-ghost btn-small" :disabled="!report.next_year" @click="go(report.next_year)">
          <Icon name="right" :size="16" />
        </button>
      </div>
    </div>

    <div v-if="!report && !error" class="spinner" />
    <div v-if="error" class="alert alert-error">{{ error }}</div>

    <template v-if="report">
      <div v-if="!report.current.scrobbles" class="card empty">
        В {{ report.year }} году прослушиваний нет.
      </div>

      <div v-else :class="{ loading }">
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
              <span class="muted">к {{ report.year - 1 }}</span>
            </div>
            <div v-else-if="kpi.note" class="kpi-delta muted">{{ kpi.note }}</div>
          </div>
        </div>

        <div class="facts">
          <div v-if="report.busiest_month" class="card fact">
            <Icon name="calendar" :size="20" />
            <div>
              <div class="fact-title">Самый активный месяц</div>
              <div class="fact-value">{{ monthsFull[report.busiest_month.month - 1] }}</div>
              <div class="muted small">{{ playsLabel(report.busiest_month.scrobbles) }}</div>
            </div>
          </div>
          <RouterLink v-if="report.busiest_day" class="card fact link" :to="dayLink(report.busiest_day.date)">
            <Icon name="fire" :size="20" />
            <div>
              <div class="fact-title">Рекордный день</div>
              <div class="fact-value">{{ shortDate(report.busiest_day.date) }}</div>
              <div class="muted small">
                {{ playsLabel(report.busiest_day.scrobbles) }} · {{ duration(report.busiest_day.seconds) }}
              </div>
            </div>
          </RouterLink>
          <div class="card fact">
            <Icon name="music" :size="20" />
            <div>
              <div class="fact-title">Дней с музыкой</div>
              <div class="fact-value">{{ report.active_days }} <span class="of">из {{ report.past_days }}</span></div>
              <div class="progress"><i :style="{ width: (report.active_days / report.past_days) * 100 + '%' }" /></div>
            </div>
          </div>
          <div v-if="report.streak" class="card fact">
            <Icon name="chain" :size="20" />
            <div>
              <div class="fact-title">Самая длинная серия</div>
              <div class="fact-value">{{ report.streak.days }} {{ daysWord(report.streak.days) }} подряд</div>
              <div class="muted small">{{ shortDate(report.streak.from) }} — {{ shortDate(report.streak.to) }}</div>
            </div>
          </div>
        </div>

        <section class="card block">
          <div class="section-title">
            <h2>По месяцам</h2>
            <div class="legend small">
              <span><i class="dot current" /> {{ report.year }}</span>
              <span><i class="dot previous" /> {{ report.year - 1 }}</span>
            </div>
          </div>
          <BarChart :labels="monthsShort" :series="monthSeries" :highlight="busiestMonthIndex" :height="240"
            value-labels clickable hint="нажмите, чтобы открыть историю месяца" aria-label="Прослушивания по месяцам"
            :tooltip="monthTooltip" @select="openMonth" />

          <div class="month-artists">
            <div class="small muted caption">Исполнитель месяца</div>
            <div class="strip">
              <div v-for="month in report.months" :key="month.month" class="month-artist"
                :class="{ none: !month.top_artist }" :title="month.top_artist ? `${month.top_artist.name}: ${playsLabel(month.top_artist.count)}` : ''">
                <Cover :src="month.top_artist?.image_url" :name="month.top_artist?.name || '—'" :size="44" round />
                <div class="ellipsis name">{{ month.top_artist?.name || '—' }}</div>
                <div class="muted tiny">{{ monthsShort[month.month - 1] }}</div>
              </div>
            </div>
          </div>
        </section>

        <section class="card block">
          <div class="section-title">
            <h2>Каждый день года</h2>
            <span class="muted small">в среднем {{ avg }} в день</span>
          </div>
          <CalendarHeatmap :year="report.year" :days="report.days" :seconds="report.day_seconds"
            :today="report.is_complete ? '' : today" @select="(date) => router.push(dayLink(date))" />
        </section>

        <section class="card block">
          <div class="section-title">
            <h2>Когда вы слушаете</h2>
            <span class="muted small">часовой пояс: {{ report.timezone }}</span>
          </div>
          <div class="when">
            <HourHeatmap :values="report.weekday_hours" />
            <div class="when-side">
              <div>
                <div class="fact-title">Любимый день недели</div>
                <div class="fact-value">{{ capitalize(weekdaysFull[peak.weekday]) }}</div>
                <div class="muted small">{{ share(peak.weekdayCount) }} всех прослушиваний</div>
              </div>
              <div>
                <div class="fact-title">Любимый час</div>
                <div class="fact-value">{{ pad(peak.hour) }}:00</div>
                <div class="muted small">чаще всего — {{ dayPart }}</div>
              </div>
              <div>
                <div class="fact-title">Будни / выходные</div>
                <div class="split">
                  <i :style="{ flex: peak.workdays }" /><i class="weekend" :style="{ flex: peak.weekend }" />
                </div>
                <div class="muted small">
                  {{ share(peak.workdays) }} в будни, {{ share(peak.weekend) }} в выходные
                </div>
              </div>
            </div>
          </div>
        </section>

        <div class="tops">
          <section class="card">
            <div class="section-title"><h2>Исполнители года</h2></div>
            <RankList :items="report.top_artists" kind="artists" compact />
          </section>
          <section class="card">
            <div class="section-title"><h2>Композиции года</h2></div>
            <RankList :items="report.top_tracks" kind="tracks" compact />
          </section>
        </div>

        <section class="card block">
          <div class="section-title"><h2>Альбомы года</h2></div>
          <AlbumGrid :items="report.top_albums.slice(0, 12)" />
        </section>

        <section class="card block">
          <div class="section-title">
            <h2>Открытия года</h2>
            <span class="muted small">{{ number(report.new_artists_count) }} новых исполнителей, вот самые прослушиваемые</span>
          </div>
          <div v-if="report.new_artists.length" class="chips">
            <span v-for="artist in report.new_artists" :key="artist.id" class="chip">
              <Cover :src="artist.image_url" :name="artist.name" :size="26" round />
              {{ artist.name }}
              <b>{{ artist.count }}</b>
            </span>
          </div>
          <div v-else class="empty">В этом году — только знакомые исполнители.</div>
        </section>
      </div>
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
import CalendarHeatmap from '../components/charts/CalendarHeatmap.vue'
import HourHeatmap from '../components/charts/HourHeatmap.vue'
import { api } from '../api'
import { dayKey, delta, duration, number, playsLabel, shortDate, weekdaysFull } from '../format'

const route = useRoute()
const router = useRouter()

const report = ref(null)
const error = ref('')
const loading = ref(false)

const monthsShort = ['янв', 'фев', 'мар', 'апр', 'май', 'июн', 'июл', 'авг', 'сен', 'окт', 'ноя', 'дек']
const monthsFull = ['Январь', 'Февраль', 'Март', 'Апрель', 'Май', 'Июнь', 'Июль', 'Август', 'Сентябрь', 'Октябрь', 'Ноябрь', 'Декабрь']

async function load() {
  error.value = ''
  loading.value = true
  try {
    const year = route.query.year ? `?year=${encodeURIComponent(route.query.year)}` : ''
    report.value = await api.get('/stats/yearly' + year)
  } catch (e) {
    error.value = e.message
  } finally {
    loading.value = false
  }
}

watch(() => route.query.year, load, { immediate: true })

function go(year) {
  if (year) router.push({ query: { year } })
}

const today = computed(() => dayKey(new Date().toISOString(), report.value?.timezone))

// the last 6 years around the shown one
const visibleYears = computed(() => {
  const years = report.value.years.length ? report.value.years : [report.value.year]
  const index = Math.max(0, years.indexOf(report.value.year))
  const from = Math.max(0, Math.min(index - 2, years.length - 6))
  return years.slice(from, from + 6)
})

const plural = (n, one, few, many) => {
  const mod10 = n % 10
  const mod100 = n % 100
  if (mod10 === 1 && mod100 !== 11) return one
  if (mod10 >= 2 && mod10 <= 4 && (mod100 < 10 || mod100 >= 20)) return few
  return many
}
const daysWord = (n) => plural(n, 'день', 'дня', 'дней')

const kpis = computed(() => {
  const { current, previous } = report.value
  const hasPrevious = previous.scrobbles > 0
  const withDelta = (now, before) => (hasPrevious ? delta(now, before) : undefined)
  const days = current.seconds / 86400

  return [
    { title: 'Прослушивания', value: number(current.scrobbles), delta: withDelta(current.scrobbles, previous.scrobbles), note: 'первый год в истории' },
    { title: 'Время прослушивания', value: `${number(Math.round(current.seconds / 3600))} ч`, delta: withDelta(current.seconds, previous.seconds), note: `≈ ${days.toFixed(1).replace('.', ',')} суток` },
    { title: 'Исполнители', value: number(current.artists), delta: withDelta(current.artists, previous.artists) },
    { title: 'Альбомы', value: number(current.albums), delta: withDelta(current.albums, previous.albums) },
    { title: 'Композиции', value: number(current.tracks), delta: withDelta(current.tracks, previous.tracks) },
    { title: 'Новые исполнители', value: number(report.value.new_artists_count), note: `${share(report.value.new_artists_count, current.artists)} всех за год` },
  ]
})

const deltaClass = (value) => (value === null || value > 0 ? 'up' : value < 0 ? 'down' : '')

const avg = computed(() => {
  const value = report.value.avg_per_day
  return `${value.toFixed(value < 10 ? 1 : 0).replace('.', ',')} ${value >= 5 ? 'прослушиваний' : 'прослушивания'}`
})

// ---- months ----

const monthSeries = computed(() => [
  { name: String(report.value.year), values: report.value.months.map((m) => m.scrobbles), tone: 'primary' },
  { name: String(report.value.year - 1), values: report.value.months.map((m) => m.prev_scrobbles), tone: 'soft' },
])

const busiestMonthIndex = computed(() => (report.value.busiest_month ? report.value.busiest_month.month - 1 : -1))

function monthTooltip(i) {
  const month = report.value.months[i]
  const rows = [
    { value: number(month.scrobbles), name: `в ${report.value.year}`, color: 'var(--primary)' },
    { value: number(month.prev_scrobbles), name: `в ${report.value.year - 1}`, color: 'var(--primary-soft)' },
  ]
  if (month.scrobbles) rows.push({ value: duration(month.seconds), name: `· ${number(month.artists)} исп.` })
  if (month.top_artist) rows.push({ value: month.top_artist.name, name: `· ${month.top_artist.count}` })

  return { title: `${monthsFull[i]} ${report.value.year}`, rows }
}

function openMonth(i) {
  const year = report.value.year
  const last = new Date(Date.UTC(year, i + 1, 0)).getUTCDate()
  const mm = String(i + 1).padStart(2, '0')
  router.push({ path: '/history', query: { from: `${year}-${mm}-01`, to: `${year}-${mm}-${last}` } })
}

const dayLink = (date) => ({ path: '/history', query: { from: date, to: date } })

// ---- time of the day ----

const pad = (value) => String(value).padStart(2, '0')
const capitalize = (value) => value.charAt(0).toUpperCase() + value.slice(1)

const totalPlays = computed(() => report.value.weekday_hours.flat().reduce((sum, value) => sum + value, 0))
const share = (value, total = totalPlays.value) => (total ? Math.round((value / total) * 100) : 0) + '%'

const peak = computed(() => {
  const grid = report.value.weekday_hours
  const byWeekday = grid.map((row) => row.reduce((sum, value) => sum + value, 0))
  const byHour = Array.from({ length: 24 }, (_, hour) => grid.reduce((sum, row) => sum + row[hour], 0))
  const weekday = byWeekday.indexOf(Math.max(...byWeekday))

  return {
    weekday,
    weekdayCount: byWeekday[weekday],
    hour: byHour.indexOf(Math.max(...byHour)),
    byHour,
    workdays: byWeekday.slice(0, 5).reduce((sum, value) => sum + value, 0),
    weekend: byWeekday[5] + byWeekday[6],
  }
})

const dayPart = computed(() => {
  const parts = [
    ['ночью', [0, 1, 2, 3, 4, 5]],
    ['утром', [6, 7, 8, 9, 10, 11]],
    ['днём', [12, 13, 14, 15, 16, 17]],
    ['вечером', [18, 19, 20, 21, 22, 23]],
  ]
  const sums = parts.map(([name, hours]) => [name, hours.reduce((sum, h) => sum + peak.value.byHour[h], 0)])
  return sums.sort((a, b) => b[1] - a[1])[0][0]
})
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
  align-items: center;
  gap: 6px;
  min-width: 0;
  max-width: 100%;
}

.years {
  display: flex;
  min-width: 0;
  overflow-x: auto;
  scrollbar-width: none;
  gap: 4px;
  padding: 3px;
  border-radius: 20px;
  background: #ecebe7;
}

.year {
  border: 0;
  background: transparent;
  padding: 4px 12px;
  border-radius: 16px;
  font: inherit;
  font-size: 13px;
  color: var(--text-soft);
  cursor: pointer;
}

.year:hover {
  color: var(--primary);
}

.year.active {
  background: var(--card);
  color: var(--primary);
  font-weight: 600;
  box-shadow: 0 1px 3px rgba(0, 0, 0, 0.08);
}

.loading {
  opacity: 0.55;
  transition: opacity 0.2s;
}

.kpis {
  display: grid;
  grid-template-columns: repeat(6, minmax(0, 1fr));
  gap: 14px;
}

.kpi {
  padding: 16px 18px;
}

.kpi-title,
.fact-title {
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

.facts {
  display: grid;
  grid-template-columns: repeat(4, minmax(0, 1fr));
  gap: 14px;
  margin-top: 14px;
}

.fact {
  display: flex;
  gap: 14px;
  align-items: flex-start;
  padding: 16px 18px;
  color: var(--text);
}

.fact > div {
  flex: 1;
  min-width: 0;
}

.fact > svg {
  flex: none;
  padding: 8px;
  box-sizing: content-box;
  border-radius: 10px;
  background: var(--primary-faint);
  color: var(--primary);
}

.fact.link {
  text-decoration: none;
  transition: box-shadow 0.15s, transform 0.15s;
}

.fact.link:hover {
  transform: translateY(-1px);
  box-shadow: 0 6px 20px rgba(0, 0, 0, 0.08);
}

.fact-value {
  margin-top: 2px;
  font-size: 18px;
  font-weight: 600;
}

.of {
  font-size: 13px;
  font-weight: 400;
  color: var(--muted);
}

.progress,
.split {
  display: flex;
  gap: 2px;
  height: 6px;
  margin: 6px 0 4px;
  border-radius: 3px;
  background: var(--heat-0);
  overflow: hidden;
  width: 100%;
  min-width: 120px;
}

.progress i,
.split i {
  display: block;
  background: var(--primary);
  border-radius: 3px;
}

.split i.weekend {
  background: var(--primary-soft);
}

.block {
  margin-top: 20px;
}

.section-title {
  flex-wrap: wrap;
  gap: 8px;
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

.month-artists {
  margin-top: 18px;
  padding-top: 14px;
  border-top: 1px solid var(--line);
}

.caption {
  margin-bottom: 10px;
}

.strip {
  display: grid;
  grid-template-columns: repeat(12, minmax(0, 1fr));
  gap: 8px;
}

.month-artist {
  display: flex;
  flex-direction: column;
  align-items: center;
  text-align: center;
  min-width: 0;
}

.month-artist.none {
  opacity: 0.35;
}

.month-artist .name {
  max-width: 100%;
  margin-top: 6px;
  font-size: 12px;
  font-weight: 500;
}

.tiny {
  font-size: 11px;
}

.when {
  display: grid;
  grid-template-columns: minmax(0, 1fr) 220px;
  gap: 28px;
  align-items: center;
}

.when-side {
  display: flex;
  flex-direction: column;
  gap: 18px;
}

.tops {
  display: grid;
  grid-template-columns: 1fr 1fr;
  gap: 20px;
  margin-top: 20px;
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

  .facts {
    grid-template-columns: repeat(2, minmax(0, 1fr));
  }
}

@media (max-width: 900px) {
  .tops,
  .when {
    grid-template-columns: 1fr;
  }

  .strip {
    grid-template-columns: repeat(6, minmax(0, 1fr));
    row-gap: 14px;
  }
}

@media (max-width: 560px) {
  .kpis {
    grid-template-columns: repeat(2, minmax(0, 1fr));
  }

  .facts {
    grid-template-columns: 1fr;
  }

  .kpi-value {
    font-size: 20px;
  }

  .strip {
    grid-template-columns: repeat(4, minmax(0, 1fr));
  }
}
</style>
