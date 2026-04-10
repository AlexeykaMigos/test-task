ALTER TABLE tasks ADD COLUMN IF NOT EXISTS recurrence_type TEXT DEFAULT '';
ALTER TABLE tasks ADD COLUMN IF NOT EXISTS recurrence_interval INTEGER DEFAULT 0;
ALTER TABLE tasks ADD COLUMN IF NOT EXISTS recurrence_days_of_month INTEGER[] DEFAULT '{}';
ALTER TABLE tasks ADD COLUMN IF NOT EXISTS recurrence_specific_dates TEXT[] DEFAULT '{}';
ALTER TABLE tasks ADD COLUMN IF NOT EXISTS recurrence_day_parity TEXT DEFAULT '';
ALTER TABLE tasks ADD COLUMN IF NOT EXISTS recurrence_start_date DATE;
ALTER TABLE tasks ADD COLUMN IF NOT EXISTS recurrence_end_date DATE;
ALTER TABLE tasks ADD COLUMN IF NOT EXISTS recurring_template_id BIGINT REFERENCES tasks(id);

CREATE INDEX IF NOT EXISTS idx_tasks_recurring_template_id ON tasks(recurring_template_id);