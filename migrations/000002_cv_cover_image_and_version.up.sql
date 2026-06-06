ALTER TABLE cvs
    ADD COLUMN cover_image_url TEXT,
    ADD COLUMN version INT NOT NULL DEFAULT 1;
