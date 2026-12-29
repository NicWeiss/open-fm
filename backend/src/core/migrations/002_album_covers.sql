-- background search of the album covers (Cover Art Archive, iTunes, MusicBrainz)
alter table album add column if not exists cover_source varchar;
alter table album add column if not exists cover_checked_at timestamp;

create index if not exists ix_album_no_cover on album (cover_checked_at)
    where image_url is null or image_url = '';
