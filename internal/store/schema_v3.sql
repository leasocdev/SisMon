-- Web access: web_scheme '' (off), 'http' or 'https'; web_port NULL = default.
ALTER TABLE devices ADD COLUMN web_scheme TEXT NOT NULL DEFAULT '';
ALTER TABLE devices ADD COLUMN web_port INTEGER;
