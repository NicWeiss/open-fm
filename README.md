# open.fm — открытый скробблер #

Свой сервис статистики прослушиваний с совместимым с last.fm API: плееры шлют скробблы
по тем же контрактам, а сайт показывает историю, топы и отчёт за неделю.

Стек: Go (gin + lib/pq) · Vue 3 (Vite) · PostgreSQL.

  ## Установка: ##
    - install Docker and docker-compose in your system
    - cp backend/.env.example backend/.env  (и заполнить: SMTP_URI, SENDER_EMAIL, PUBLIC_URL)
    - make build

  ## Запуск: ##

    - make start        — postgres + backend + фронт с hot reload: http://localhost:8193
    - make start_prod   — фронт собран и отдаётся nginx: http://localhost:8190

more commands - make help

Миграции (`backend/src/core/migrations/*.sql`) применяются при старте бэкэнда.
Новая миграция: `make migration_create msg=add_field`.

## Возможности ##

* **Главная** — недавние прослушивания (с «сейчас играет»), топ исполнителей за всё время,
  альбомы и лучшие композиции за 7 дней.
* **История** — все прослушивания с пагинацией и фильтром по датам, удаление ошибочных.
* **Топ** — композиции / исполнители / альбомы за 7, 30, 90, 180 дней, год или всё время, с пагинацией.
* **Отчёт за неделю** — как в бесплатном last.fm: прослушивания и время с динамикой к прошлой неделе,
  по дням и по часам, топы недели, новые исполнители. Недели — с понедельника по часовому поясу профиля.
* **Итоги года** — то же за год, в сравнении с прошлым: месяцы и исполнитель каждого месяца, календарь
  всех дней, карта «день недели × час», рекордный день, самая длинная серия, топ-20 и открытия года.
  По умолчанию текущий год (в январе — прошлый). Графики интерактивные: подсказки при наведении,
  клик по дню или месяцу открывает историю за этот период.
* **Импорт** с last.fm — через API в фоне (переживает перезапуск, повторы не дублируются,
  режим «только новые») или из CSV/JSON-выгрузки (lastfm-to-csv, lastfm.ghan.nl). Из файла можно
  восстановить и любимые треки (`lovedtracks-*.csv`) — с исходными датами лайков.
* **Обложки** — от скробблеров (yaradio шлёт обложки Яндекс.Музыки) и фоновая подтяжка для альбомов
  без обложки: Cover Art Archive по MusicBrainz ID → iTunes Search API → поиск релиз-группы в MusicBrainz;
  если строгий поиск ничего не дал — ослабленный: iTunes по трекам альбома, по всем альбомам исполнителя
  и MusicBrainz по названию с мягким сравнением.
  Сначала самые прослушиваемые, лимиты сервисов соблюдаются (iTunes ~20 запросов/мин, MusicBrainz 1/с),
  ненайденные проверяются снова через 30 дней. Прогресс — на странице «Импорт». Выключить: `COVER_SEARCH=false`.
* **Профиль** — имя, часовой пояс, пароль, выпуск и отзыв API-токенов.
* **Вход по email** — как в нотифаере: код из письма при регистрации, ссылка для восстановления пароля.
  Почта — любой SMTP без авторизации, подходит postfix нотифаера (`SMTP_URI`).
  После регистрации владельца можно закрыть регистрацию: `DISABLE_SIGN_UP=true`.

## Протоколы скробблинга ##

API-токен из профиля — это одновременно `sk` (session key) last.fm и user token ListenBrainz.
В базе хранятся только хэши токенов, сам токен показывается один раз.

| Протокол | Адрес | Авторизация |
|---|---|---|
| last.fm API 2.0 | `/2.0/` (GET/POST, `format=json` или XML по умолчанию) | `sk` = токен |
| Audioscrobbler 1.2 | `/1.2/?hs=true…` | пароль = токен |
| ListenBrainz | `/1/submit-listens`, `/1/validate-token` | `Authorization: Token <токен>` |

Методы last.fm: `auth.getMobileSession`, `auth.getToken`, `auth.getSession`, `track.scrobble`
(пачки до 50), `track.updateNowPlaying`, `track.love`, `track.unlove`, `user.getInfo`,
`user.getRecentTracks`, `user.getTopArtists`, `user.getTopAlbums`, `user.getTopTracks`.

* `api_key` и `api_sig` принимаются, но не проверяются — регистрации приложений нет.
* Расширение: обложка альбома — `albumArt` (`albumArt[i]` в пачке) в `track.scrobble` и
  `track.updateNowPlaying`, в ListenBrainz — `additional_info.release_cover_url`. Принимаются только
  http(s)-ссылки; обложка сохраняется, если у альбома её ещё нет. yaradio шлёт обложки Яндекс.Музыки сам.
* `auth.getMobileSession`: `username` — имя или email, `password` — токен (вернётся он же)
  или пароль аккаунта (выпустится новый токен «Mobile session»).
* Desktop/web-авторизация: страница подтверждения — `/api/auth/?api_key=…&token=…`
  (или `&cb=…` для web-flow), после неё `auth.getSession` выдаёт отдельный токен.
* Методы чтения `user.*` приватны: токен передаётся в `sk` или в `api_key`.
  Поэтому другой open-fm можно указать как источник импорта (URL `…/2.0/`, ключ — его токен).

### yaradio ###

```python
# backend/lib/lastfm.py
self.lastfm_url = "https://fm.example.com/2.0/?format=json"
```

```yaml
# config/config.yaml
lastfm:
  user: "<имя в open.fm>"
  password: "<API-токен>"
```

`auth.getMobileSession` вернёт тот же токен, остальной код менять не нужно.

## Прод ##

https://fm.nic-weiss.tech — `ssh myvps`, каталог `/root/projects/open-fm` (копия конфигов — в `deploy/`).

* образы: `harbor.nic-weiss.tech/open-fm/{backend,frontend}`; новая версия — запись в `CHANGES.log`,
  `make publish` (нужен `docker login harbor.nic-weiss.tech -u admin`), затем на сервере поменять
  `VERSION` в `Makefile` и выполнить `make start`
* бэкенд подключён к сети нотифаера `nas_prod_default` и шлёт почту через `prod_notifier_postfix:25`
  (от `fm@nic-weiss.tech`). Поэтому сервисы адресуются по именам контейнеров (`prod_openfm_postgres`):
  алиас `postgres` в той сети принадлежит базе нотифаера
* nginx: `/etc/nginx/conf.d/open-fm.conf` → `127.0.0.1:8291`, сертификат Let's Encrypt (certbot, автопродление)
* `make start` делает `down` перед `up`: старый docker-compose v1 на сервере падает при пересоздании контейнеров
* секреты — в `.env` и `.env.postgres` на сервере (не в репозитории)

### Бэкапы ###

Скрипты — в `deploy/backup/`.

* VPS: `/root/projects/open-fm/backup.sh` по cron в 03:30 UTC снимает `pg_dump -Fc`, проверяет его
  `pg_restore --list` и хранит 14 последних в `/root/projects/open-fm/backups/` (лог — `backup.log` там же)
* Orange Pi (`ssh root@192.168.100.5`, только локальная сеть): `/root/openfm_backup.sh` по cron в 11:15
  (Новосибирск, +7) забирает новые дампы `rsync`-ом в `/mnt/nvme/openfm_backups/` и хранит 60 дней;
  проверяет, что последний дамп — архив pg_dump и что он не старше 26 часов
* дамп ~4 МБ на ~200 тыс. прослушиваний

Восстановление (в пустую базу):

```bash
createdb -h <host> -U openfm openfm
```

```bash
pg_restore -h <host> -U openfm -d openfm --no-owner openfm-YYYYMMDD-HHMM.dump
```

На сервере, в контейнер: `docker exec -i prod_openfm_postgres pg_restore -U openfm -d openfm --clean --if-exists < dump`
(предварительно остановить бэкенд: `docker stop prod_openfm_backend`).

## Разработка ##

запуск бэкэнда локально (с автоперезапуском, нужен postgres из compose)
```bash
cd docker
docker-compose up postgres
cd ../backend
bash run.sh
```

фронт
```bash
cd frontend
npm install
BACKEND_URL=http://localhost:8800 npm run dev
```

тесты
```bash
make test
```

## Устройство ##

```
backend/src
  api/v1/endpoints   — API сайта (/api/v1)
  api/scrobbler      — протоколы скробблеров (/2.0, /1.2, /1)
  services           — логика (auth, токены, скробблы, статистика, импорт)
  repo/crud          — SQL
  core/migrations    — схема БД
  tasks              — фоновые задачи: импорт, очистка
frontend/src
  views              — страницы
  components         — списки треков, топы, обложки, пагинация
docker               — Dockerfile бэкэнда и фронта (nginx), docker-compose
```

Каталог (исполнители, альбомы, треки) общий, имена сравниваются без учёта регистра.
Повторный скроббл того же трека в ту же секунду игнорируется — поэтому импорт можно запускать повторно.
