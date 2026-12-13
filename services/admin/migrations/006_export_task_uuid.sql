-- analytics_export_tasks.id: BIGINT identity -> UUID (Go entity uses uuid.UUID).
ALTER TABLE analytics_export_tasks ALTER COLUMN id DROP IDENTITY IF EXISTS;
ALTER TABLE analytics_export_tasks ALTER COLUMN id TYPE UUID USING gen_random_uuid();
ALTER TABLE analytics_export_tasks ALTER COLUMN id SET DEFAULT gen_random_uuid();
