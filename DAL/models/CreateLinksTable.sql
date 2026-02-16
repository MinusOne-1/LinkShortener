-- Table: public.links

DROP TABLE IF EXISTS public.links;

CREATE TABLE IF NOT EXISTS public.links
(
    short_id character varying(%d) NOT NULL,
    original_url text NOT NULL,
    CONSTRAINT links_pkey PRIMARY KEY (short_id, original_url)
)

TABLESPACE pg_default;

ALTER TABLE IF EXISTS public.links
    OWNER to postgres;