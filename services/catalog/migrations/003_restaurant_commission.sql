-- Restaurant commission rate (percentage, e.g. 15.00 = 15%)
ALTER TABLE restaurants ADD COLUMN IF NOT EXISTS commission_rate NUMERIC(5,2);
