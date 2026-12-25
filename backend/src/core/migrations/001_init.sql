-- Initial schema of open-fm. All timestamps are stored in UTC.

create table if not exists users (
    id serial primary key,
    name varchar not null,
    email varchar not null,
    password varchar not null,
    timezone varchar not null default 'UTC',
    created_at timestamp not null default (now() at time zone 'utc')
);

create unique index if not exists ux_users_name on users (lower(name));
create unique index if not exists ux_users_email on users (lower(email));

-- codes of the registration and of the password restoring
create table if not exists reg_code (
    id serial primary key,
    code varchar not null,
    email varchar not null,
    expire_at timestamp not null
);

create index if not exists ix_reg_code_email on reg_code (email);

-- sessions of the web interface
create table if not exists session (
    id serial primary key,
    session varchar not null,
    user_id integer not null references users (id) on delete cascade,
    client jsonb,
    expire_at timestamp not null,
    created_at timestamp not null default (now() at time zone 'utc')
);

create unique index if not exists ux_session_session on session (session);

-- API tokens of the scrobblers. A token is the last.fm "session key" (sk):
-- only its hashes are stored, the token itself is shown once.
--   token_hash - sha256, used for the lookup
--   token_md5  - md5, needed by the Audioscrobbler 1.2 handshake
--                (it signs requests with md5(md5(password) + timestamp))
create table if not exists api_token (
    id serial primary key,
    user_id integer not null references users (id) on delete cascade,
    name varchar not null,
    token_hash varchar not null,
    token_md5 varchar not null,
    token_hint varchar not null,
    client varchar,
    created_at timestamp not null default (now() at time zone 'utc'),
    last_used_at timestamp,
    revoked_at timestamp
);

create unique index if not exists ux_api_token_hash on api_token (token_hash);
create index if not exists ix_api_token_user on api_token (user_id);

-- tokens of the last.fm desktop/web authorization flow
-- (auth.getToken -> /api/auth?token=... -> auth.getSession)
create table if not exists auth_request (
    id serial primary key,
    token varchar not null,
    api_key varchar not null default '',
    user_id integer references users (id) on delete cascade,
    approved_at timestamp,
    expire_at timestamp not null
);

create unique index if not exists ux_auth_request_token on auth_request (token);

-- legacy Audioscrobbler 1.2 sessions
create table if not exists legacy_session (
    id serial primary key,
    session varchar not null,
    user_id integer not null references users (id) on delete cascade,
    api_token_id integer not null references api_token (id) on delete cascade,
    expire_at timestamp not null
);

create unique index if not exists ux_legacy_session on legacy_session (session);

create table if not exists artist (
    id serial primary key,
    name varchar not null,
    mbid varchar
);

create unique index if not exists ux_artist_name on artist (lower(name));

create table if not exists album (
    id serial primary key,
    artist_id integer not null references artist (id),
    title varchar not null,
    mbid varchar,
    image_url varchar
);

create unique index if not exists ux_album_title on album (artist_id, lower(title));

create table if not exists track (
    id serial primary key,
    artist_id integer not null references artist (id),
    title varchar not null,
    mbid varchar,
    duration integer
);

create unique index if not exists ux_track_title on track (artist_id, lower(title));

create table if not exists scrobble (
    id bigserial primary key,
    user_id integer not null references users (id) on delete cascade,
    track_id integer not null references track (id),
    album_id integer references album (id),
    played_at timestamp not null,
    duration integer,
    source varchar not null default 'api',
    created_at timestamp not null default (now() at time zone 'utc')
);

-- the same track can't be played twice in the same second: protects from
-- the repeated submissions and makes the import idempotent
create unique index if not exists ux_scrobble on scrobble (user_id, played_at, track_id);
create index if not exists ix_scrobble_user_track on scrobble (user_id, track_id);
create index if not exists ix_scrobble_user_album on scrobble (user_id, album_id);

create table if not exists now_playing (
    user_id integer primary key references users (id) on delete cascade,
    track_id integer not null references track (id),
    album_id integer references album (id),
    started_at timestamp not null,
    expire_at timestamp not null
);

create table if not exists loved_track (
    user_id integer not null references users (id) on delete cascade,
    track_id integer not null references track (id),
    created_at timestamp not null default (now() at time zone 'utc'),
    primary key (user_id, track_id)
);

-- import of the history from last.fm (or from a file)
create table if not exists import_job (
    id serial primary key,
    user_id integer not null references users (id) on delete cascade,
    kind varchar not null,
    status varchar not null,
    lastfm_user varchar,
    api_key varchar,
    api_url varchar,
    file_name varchar,
    from_ts bigint,
    to_ts bigint,
    page integer not null default 0,
    total_pages integer not null default 0,
    total integer not null default 0,
    imported integer not null default 0,
    skipped integer not null default 0,
    error varchar,
    created_at timestamp not null default (now() at time zone 'utc'),
    updated_at timestamp not null default (now() at time zone 'utc'),
    finished_at timestamp
);

create index if not exists ix_import_job_status on import_job (status);
