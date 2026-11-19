CREATE TABLE links (
    code text PRIMARY KEY, 
    orig_link text NOT NULL, 
    created_at timestamptz DEFAULT now() NOT NULL,
    clicks bigint DEFAULT 0)
;