-- Remove basic seed data from valid_institutions table
-- This rollback removes all institutions added in the corresponding up migration

TRUNCATE TABLE valid_institutions;
