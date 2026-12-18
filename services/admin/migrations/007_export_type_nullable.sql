-- analytics_export_tasks: Go inserts use the newer `type` column; the
-- legacy export_type NOT NULL (no default) rejects those inserts.
ALTER TABLE analytics_export_tasks ALTER COLUMN export_type DROP NOT NULL;
UPDATE analytics_export_tasks SET export_type = type WHERE (export_type IS NULL OR export_type = '') AND type <> '';
