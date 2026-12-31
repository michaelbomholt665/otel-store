-- internal/database/queries/identity_exists.sql
-- Check whether the span identity migration has run.

SELECT EXISTS(
    SELECT 1
    FROM information_schema.columns
    WHERE table_schema = CURRENT_SCHEMA() AND table_name = 'spans' AND column_name = 'project'
);
