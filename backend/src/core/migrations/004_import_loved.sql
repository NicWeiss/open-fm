-- a file can contain the plays or the loved tracks
alter table import_job add column if not exists target varchar not null default 'scrobbles';
