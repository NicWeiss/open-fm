-- the albums without a cover are searched again with the relaxed pass
update album set cover_checked_at = null
where coalesce(image_url, '') = '' and cover_checked_at is not null;
