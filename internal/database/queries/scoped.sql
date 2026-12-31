-- internal/database/queries/scoped.sql
-- Define the span scope shared by diagnostic queries.

-- SQL prefix. Go appends the command-specific SELECT.
-- noqa: disable=PRS
WITH scoped AS (
    SELECT * FROM spans
    WHERE ($1 IS NULL OR project = $1) AND ($2 = '' OR service = $2) -- noqa: ST10
)
